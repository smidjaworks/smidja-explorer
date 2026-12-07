package models

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/tokenize"
	"reflib/internal/vectors"
	"reflib/internal/worker"
)

// The known-answer check at install (ADR 0047 §1, §16): fixed images, and
// for an embedder of text fixed phrases, through the real runners and the
// worker, compared with what the reference implementation gave. A model
// that passes is ready; one that does not is failed_check and never used.
// The images are written into the model's own folder (check\) and stay
// with its files.

//go:embed testdata/known-answer/*.png testdata/known-answer/expected.json
var knownFS embed.FS

const knownDir = "testdata/known-answer"

// knownAnswers is expected.json: the phrases and, per image, each
// reference model's answer under its key.
type knownAnswers struct {
	Phrases []knownPhrase `json:"phrases"`
	Images  []knownRecord `json:"images"`
}

// knownRecord is one image in expected.json: its file, its SHA-256, and
// each reference model's answer under its key.
type knownRecord struct {
	File, SHA256 string
	Answers      map[string]json.RawMessage
}

func (r *knownRecord) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, &r.Answers); err != nil {
		return err
	}
	if err := json.Unmarshal(r.Answers["file"], &r.File); err != nil {
		return fmt.Errorf("a known image without its file: %w", err)
	}
	if sum, ok := r.Answers["sha256"]; ok {
		return json.Unmarshal(sum, &r.SHA256)
	}
	return nil
}

type knownPhrase struct {
	Text      string    `json:"text"`
	IDs       []int32   `json:"ids"`
	Embedding []float32 `json:"embedding_l2"`
}

type knownTag struct {
	Name  string  `json:"name"`
	Score float64 `json:"score"`
}

// knownImage is one image: its file in the model's check folder and the
// reference's answer.
type knownImage struct {
	name, path string
	answer     json.RawMessage
}

func readKnown() (knownAnswers, error) {
	data, err := knownFS.ReadFile(knownDir + "/expected.json")
	if err != nil {
		return knownAnswers{}, err
	}
	var k knownAnswers
	return k, json.Unmarshal(data, &k)
}

// check runs the known-answer check of an installed model and stores its
// outcome; it waits, in the state checking, for a worker and a pack.
func (m *Manager) check(ctx context.Context, id string) error {
	row, e, err := m.installed(ctx, id)
	if err != nil {
		return err
	}
	if e.RunsIn == RunsInLlama {
		return m.checkOnServer(ctx, id, e)
	}
	rt, wait := m.checkReady(ctx, e)
	if wait != "" {
		m.waitToCheck(ctx, id, wait)
		return nil
	}
	dir := modelDir(m.rootPath(ctx), id)
	detail, err := runCheck(ctx, rt, e, e.Runner(dir, row.Labels), dir, filepath.Join(dir, "check"))
	return m.checked(ctx, id, detail, err)
}

// checkRetry is how long a check that waits (for the worker, a pack,
// llama-server or the card's memory) waits before it looks again.
const checkRetry = 30 * time.Second

// waitToCheck stores what a check waits for, in the state checking, and
// runs it again after checkRetry while the model still waits: the card's
// memory frees, the worker starts, without a restart of the app.
func (m *Manager) waitToCheck(ctx context.Context, id, detail string) {
	m.setState(ctx, id, c.ModelChecking, detail)
	after := m.checkRetry
	if after <= 0 {
		after = checkRetry
	}
	time.AfterFunc(after, func() { m.begin(id, m.checkWaiting) })
}

// checkWaiting runs the check of a model that still waits in the state
// checking; one removed, paused or checked meanwhile is left as it is.
func (m *Manager) checkWaiting(ctx context.Context, id string) error {
	row, err := m.store.Model(ctx, id)
	switch {
	case errors.Is(err, c.ErrNoRow):
		return nil // removed while it waited
	case err != nil:
		return err
	case row.State != c.ModelChecking || row.StateDetail == "":
		return nil
	}
	return m.check(ctx, id)
}

// checked stores a check's outcome: ready (with unreferenced when it was
// a sanity check), failed_check with what differed, or failed when the
// model could not be run.
func (m *Manager) checked(ctx context.Context, id, detail string, err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return err // checked again at the next start
	case err != nil:
		m.setState(ctx, id, c.ModelFailed, DetailLoad+errorCode(err))
		return err
	case detail == "" || detail == DetailUnreferenced:
		m.setState(ctx, id, c.ModelReady, detail)
	default:
		m.setState(ctx, id, c.ModelFailedCheck, detail)
	}
	return nil
}

// checkReady is the worker with the runtime loaded, or what the check
// waits for.
func (m *Manager) checkReady(ctx context.Context, e CatalogueEntry) (Runtime, string) {
	rt := m.runtime()
	if rt == nil {
		return nil, DetailWaitingWorker
	}
	params, ok := m.RuntimeParams(ctx)
	if !ok {
		return nil, DetailWaitingRuntime
	}
	if m.CanLoad != nil {
		if ok, why := m.CanLoad(e.VRAMMB); !ok {
			return nil, DetailWaiting + why
		}
	}
	if rt.State().Runtime != worker.RuntimeLoaded {
		if _, err := rt.LoadRuntime(ctx, params); err != nil {
			return nil, DetailWaitingRuntime
		}
	}
	return rt, ""
}

// errorCode is a worker error's code, or "internal".
func errorCode(err error) string {
	var werr *c.WorkerError
	if errors.As(err, &werr) {
		return werr.Code
	}
	return c.ErrInternal
}

// runCheck runs the entry's check, with the model's files in dir and the
// images written to checkDir, and returns "" when it passed, or a code for
// what differed. The model is unloaded after.
func runCheck(ctx context.Context, rt Runtime, e CatalogueEntry, runner Entry, dir, checkDir string) (string, error) {
	if e.Faces != nil {
		return checkFaceModel(ctx, rt, e, runner, checkDir)
	}
	images, err := writeCheckImages(checkDir, e.Check.Ref)
	if err != nil {
		return "", err
	}
	defer func() { _ = rt.UnloadModel(context.WithoutCancel(ctx), e.ID) }()
	if e.Producer() == c.ProducerEmbedder {
		return checkEmbedder(ctx, rt, e, runner, dir, images)
	}
	return checkTagger(ctx, rt, e, runner, images)
}

// writeCheckImages writes the known images into out, each with its
// reference answer.
func writeCheckImages(out, ref string) ([]knownImage, error) {
	known, err := readKnown()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, err
	}
	images := make([]knownImage, 0, len(known.Images))
	for _, img := range known.Images {
		data, err := knownFS.ReadFile(knownDir + "/" + img.File)
		if err != nil {
			return nil, err
		}
		path := filepath.Join(out, img.File)
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return nil, err
		}
		images = append(images, knownImage{name: img.File, path: path, answer: img.Answers[ref]})
	}
	return images, nil
}

// imageInputs are the images as the runners take them.
func imageInputs(images []knownImage) []c.Input {
	in := make([]c.Input, len(images))
	for i, img := range images {
		in[i] = c.Input{View: c.View{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: img.path}}
	}
	return in
}

// checkEmbedder compares each image's vector, and each phrase's tokens and
// vector, with the reference.
func checkEmbedder(ctx context.Context, rt Runtime, e CatalogueEntry, runner Entry, dir string, images []knownImage) (string, error) {
	var tok *tokenize.Tokenizer
	if e.Tokenizer != "" {
		t, err := tokenize.Open(filepath.Join(dir, filepath.FromSlash(e.Tokenizer)), e.TextLength)
		if err != nil {
			return "", err
		}
		tok = t
	}
	emb := NewWorkerEmbedder(runner, rt, tok)
	res, err := emb.Embed(ctx, imageInputs(images))
	if err != nil {
		return "", err
	}
	for i, r := range res {
		if detail := vectorDiffers(r, images[i], e); detail != "" {
			return detail, nil
		}
	}
	if e.Check.Kind == CheckEmbedding && e.Check.Text && tok != nil {
		return checkPhrases(ctx, emb, tok, e)
	}
	if e.Check.Kind == CheckSanity {
		return DetailUnreferenced, nil
	}
	return "", nil
}

// vectorDiffers is "" for a vector close enough to the image's reference,
// or one that passes the sanity check when there is no reference.
func vectorDiffers(r c.EmbedResult, img knownImage, e CatalogueEntry) string {
	if failed(r.Err) {
		return detailError + img.name
	}
	if e.Check.Kind == CheckSanity || len(img.answer) == 0 {
		if !unitVector(r.Vector, e.Dim) {
			return detailVector + img.name
		}
		return ""
	}
	var want struct {
		Embedding []float32 `json:"embedding_l2"`
	}
	if err := json.Unmarshal(img.answer, &want); err != nil {
		return detailReference + img.name
	}
	if cos := vectors.Cosine(r.Vector, want.Embedding); cos < e.Check.MinCosine {
		return detailCosine + strconv.FormatFloat(cos, 'f', 4, 64) + ":" + img.name
	}
	return ""
}

// unitVector says whether v is a vector of dim numbers and of length one:
// the sanity check of a vector without a reference.
func unitVector(v []float32, dim int) bool {
	return len(v) == dim && math.Abs(math.Sqrt(float64(vectors.Dot32(v, v)))-1) <= 0.01
}

// embedPhrases embeds the known phrases: their vectors, or the detail of
// the phrase the model failed on.
func embedPhrases(ctx context.Context, emb c.Embedder, phrases []knownPhrase) ([][]float32, string, error) {
	texts := make([]string, len(phrases))
	for i, p := range phrases {
		texts[i] = p.Text
	}
	vecs, err := EmbedTexts(ctx, emb, texts)
	var failedText *TextFailed
	if errors.As(err, &failedText) {
		return nil, detailError + detailPhrase + strconv.Itoa(failedText.At), nil
	}
	return vecs, "", err
}

// checkPhrases compares the phrases' token IDs and vectors.
func checkPhrases(ctx context.Context, emb *WorkerEmbedder, tok *tokenize.Tokenizer, e CatalogueEntry) (string, error) {
	known, err := readKnown()
	if err != nil {
		return "", err
	}
	for i, p := range known.Phrases {
		if !slices.Equal(tok.Encode(p.Text), p.IDs) {
			return detailTokens + strconv.Itoa(i), nil
		}
	}
	vecs, detail, err := embedPhrases(ctx, emb, known.Phrases)
	if detail != "" || err != nil {
		return detail, err
	}
	for i, vec := range vecs {
		if cos := vectors.Cosine(vec, known.Phrases[i].Embedding); cos < e.Check.MinCosine {
			return detailCosine + strconv.FormatFloat(cos, 'f', 4, 64) + ":" + detailPhrase + strconv.Itoa(i), nil
		}
	}
	return "", nil
}

// checkTagger compares each image's tags with the reference's, by top
// tags rather than number for number, since the worker resizes with
// libvips and the reference with Pillow (a checkerboard moves PixAI's
// scores by up to 0.18): every tag the reference scores at MinScore or
// more is there, at MinScore less the tolerance or more, and no tag the
// reference does not list scores above its lowest by more than the
// tolerance.
func checkTagger(ctx context.Context, rt Runtime, e CatalogueEntry, runner Entry, images []knownImage) (string, error) {
	if e.Check.Kind == CheckTags {
		floor := float32(max(e.Check.MinScore-e.Check.ScoreTol, 0.01))
		runner.Info.Vocabulary.Thresholds, runner.Info.Vocabulary.Floor = nil, floor
	}
	res, err := NewWorkerTagger(runner, rt).Tag(ctx, imageInputs(images))
	if err != nil {
		return "", err
	}
	for i, r := range res {
		if failed(r.Err) {
			return detailError + images[i].name, nil
		}
		if e.Check.Kind != CheckTags {
			continue
		}
		if detail := tagsDiffer(r.Tags, images[i], e.Check); detail != "" {
			return detail, nil
		}
	}
	if e.Check.Kind == CheckSanity {
		return DetailUnreferenced, nil
	}
	return "", nil
}

// tagsDiffer is "" when an image's tags match its reference.
func tagsDiffer(got []c.RawTag, img knownImage, spec CheckSpec) string {
	var want []knownTag
	if err := json.Unmarshal(img.answer, &want); err != nil || len(want) == 0 {
		return detailReference + img.name
	}
	scores := map[string]float64{}
	for _, t := range got {
		scores[t.Text] = float64(t.Score)
	}
	lowest := want[len(want)-1].Score
	listed := map[string]bool{}
	for _, w := range want {
		listed[w.Name] = true
		if _, ok := scores[w.Name]; w.Score >= spec.MinScore && !ok {
			return detailTag + w.Name + ":" + img.name
		}
	}
	for name, score := range scores {
		if !listed[name] && score > lowest+spec.ScoreTol {
			return detailExtra + name + ":" + img.name
		}
	}
	return ""
}

// failed says whether an input failed: the check's answer, not its error.
func failed(err error) bool { return err != nil }

// knownImageSums are the SHA-256 of the known images, as expected.json
// names them: a test holds the files to them.
func knownImageSums() (map[string][2]string, error) {
	known, err := readKnown()
	if err != nil {
		return nil, err
	}
	out := map[string][2]string{}
	for _, img := range known.Images {
		data, err := knownFS.ReadFile(knownDir + "/" + img.File)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", img.File, err)
		}
		sum := sha256.Sum256(data)
		out[img.File] = [2]string{img.SHA256, hex.EncodeToString(sum[:])}
	}
	return out, nil
}
