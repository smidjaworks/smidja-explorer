package modelmanager

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/testkit"
	"reflib/internal/vectors"
	"reflib/internal/worker"
)

// The known-answer check with a fake worker that gives the reference's
// answers, or answers a little off; and with the real worker and models
// when REFLIB_TEST_MODELS is set.

// answering is a Runtime giving expected.json's answers.
type answering struct {
	mu       sync.Mutex
	images   map[string]map[string]json.RawMessage // by file name
	phrases  []models.KnownPhrase
	drop     bool // leaves out the reference's first tag
	extra    bool // adds a tag the reference does not list
	turn     bool // gives each vector reversed
	runtime  string
	ort      string // the ONNX Runtime of its hello
	loaded   []string
	unloaded []string
}

func newAnswering(t *testing.T) *answering {
	t.Helper()
	known, err := models.ReadKnown()
	if err != nil {
		t.Fatal(err)
	}
	a := &answering{images: map[string]map[string]json.RawMessage{}, phrases: known.Phrases, runtime: worker.RuntimeOff}
	for _, img := range known.Images {
		a.images[img.File] = img.Answers
	}
	return a
}

func (a *answering) LoadModel(_ context.Context, p c.LoadModelParams) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.loaded = append(a.loaded, p.Model)
	return nil
}

func (a *answering) Embed(_ context.Context, p c.EmbedParams) (c.EmbedReply, error) {
	var vec []float32
	if p.Input.Kind == c.InputTokens {
		for _, ph := range a.phrases {
			if slices.Equal(ph.IDs, p.Input.IDs) {
				vec = slices.Clone(ph.Embedding)
			}
		}
	} else {
		var ref struct {
			Embedding []float32 `json:"embedding_l2"`
		}
		_ = json.Unmarshal(a.images[filepath.Base(p.Input.Path)]["siglip2_so400m_patch16_384"], &ref)
		vec = ref.Embedding
	}
	if a.turn {
		slices.Reverse(vec)
	}
	return c.EmbedReply{Model: p.Model, VectorF16: vectors.Encode(vec)}, nil
}

func (a *answering) Detect(context.Context, c.DetectParams) (c.DetectReply, error) {
	return c.DetectReply{}, nil
}

func (a *answering) Tag(_ context.Context, p c.TagParams) (c.TagReply, error) {
	var ref []knownTag
	_ = json.Unmarshal(a.images[filepath.Base(p.Input.Path)][p.Model], &ref)
	out := c.TagReply{Model: p.Model}
	if a.drop && len(ref) > 0 {
		ref = ref[1:]
	}
	for _, t := range ref {
		if float32(t.Score) >= p.Threshold {
			out.Tags = append(out.Tags, c.RawTag{Text: t.Name, Score: float32(t.Score)})
		}
	}
	if a.extra {
		out.Tags = append(out.Tags, c.RawTag{Text: "not_in_the_reference", Score: 0.99})
	}
	return out, nil
}

func (a *answering) LoadRuntime(context.Context, c.LoadRuntimeParams) (c.LoadRuntimeResult, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.runtime = worker.RuntimeLoaded
	return c.LoadRuntimeResult{}, nil
}

func (a *answering) UnloadModel(_ context.Context, model string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.unloaded = append(a.unloaded, model)
	return nil
}

func (a *answering) RestartWithoutRuntime(context.Context) error { return nil }
func (a *answering) RetryModel(string)                           {}
func (a *answering) SetPack(c.LoadRuntimeParams)                 {}

func (a *answering) State() worker.State {
	a.mu.Lock()
	defer a.mu.Unlock()
	return worker.State{Runtime: a.runtime, OrtVersion: a.ort}
}

// checkTest installs a catalogue entry's row, as downloaded, and a ready
// pack, and gives the manager the fake worker. The fake answers by the
// catalogue's model ID, so the reference key is the model's name there.
func checkTest(t *testing.T, id string, a *answering) (dl, models.CatalogueEntry) {
	t.Helper()
	m, plat, lib := newTestManager(t)
	ctx := context.Background()
	e, _ := m.Catalogue().Entry(id)
	pack, _ := m.Catalogue().Pack()
	for _, entry := range []models.CatalogueEntry{pack, e} {
		manifest, _ := json.Marshal(entry)
		row := c.InstalledModel{ID: entry.ID, Role: entry.Roles[0], Manifest: manifest, State: c.ModelChecking}
		if entry.Kind == models.KindRuntime {
			row.State = c.ModelReady
		}
		if err := lib.PutModel(ctx, row); err != nil {
			t.Fatal(err)
		}
	}
	if e.Tokenizer != "" {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", "tokenize", "testdata", "tokenizer.model"))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, models.ModelDir(m.rootPath(ctx), id), e.Tokenizer, string(data))
	}
	m.Runtime = func() Runtime { return a }
	return dl{m: m, plat: plat, lib: lib, e: e}, e
}

// tagRef maps the fake's answers to the catalogue's model IDs.
func tagRef(a *answering, id, ref string) {
	for _, img := range a.images {
		img[id] = img[ref]
	}
}

func TestAModelGivingTheKnownAnswersIsReady(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	for _, tc := range []struct{ id, ref string }{
		{"pixai-tagger-v0.9", "pixai_tagger_v0_9"},
		{"joytag-v1", "joytag"},
		{"siglip2-so400m-16-384-v1", ""},
	} {
		a := newAnswering(t)
		tagRef(a, tc.id, tc.ref)
		d, _ := checkTest(t, tc.id, a)
		if err := d.m.check(context.Background(), tc.id); err != nil {
			t.Fatal(tc.id, err)
		}
		row := rowOf(t, d.lib, tc.id)
		if row.State != c.ModelReady || row.StateDetail != "" {
			t.Errorf("%s: %s %q", tc.id, row.State, row.StateDetail)
		}
		if a.runtime != worker.RuntimeLoaded || !slices.Contains(a.unloaded, tc.id) {
			t.Errorf("%s: runtime %s, unloaded %v", tc.id, a.runtime, a.unloaded)
		}
	}
}

func TestAModelGivingOtherAnswersFailsItsCheck(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	for _, off := range []func(*answering){func(a *answering) { a.drop = true }, func(a *answering) { a.extra = true }} {
		a := newAnswering(t)
		tagRef(a, "pixai-tagger-v0.9", "pixai_tagger_v0_9")
		off(a)
		d, _ := checkTest(t, "pixai-tagger-v0.9", a)
		_ = d.m.check(context.Background(), "pixai-tagger-v0.9")
		if row := rowOf(t, d.lib, "pixai-tagger-v0.9"); row.State != c.ModelFailedCheck || row.StateDetail == "" {
			t.Fatalf("other tags: %s %q", row.State, row.StateDetail)
		}
	}
	b := newAnswering(t)
	b.turn = true
	d2, _ := checkTest(t, "siglip2-so400m-16-384-v1", b)
	_ = d2.m.check(context.Background(), "siglip2-so400m-16-384-v1")
	if row := rowOf(t, d2.lib, "siglip2-so400m-16-384-v1"); row.State != c.ModelFailedCheck {
		t.Fatalf("other vectors: %s %q", row.State, row.StateDetail)
	}
}

func TestACheckWaitsForTheWorkerAndThePack(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	a := newAnswering(t)
	d, e := checkTest(t, "joytag-v1", a)
	ctx := context.Background()
	d.m.Runtime = nil
	_ = d.m.check(ctx, e.ID)
	if row := rowOf(t, d.lib, e.ID); row.State != c.ModelChecking || row.StateDetail != models.DetailWaitingWorker {
		t.Fatalf("without a worker: %s %q", row.State, row.StateDetail)
	}
	d.m.Runtime = func() Runtime { return a }
	pack, _ := d.m.Catalogue().Pack()
	if err := d.lib.SetModelState(ctx, pack.ID, c.ModelPaused, ""); err != nil {
		t.Fatal(err)
	}
	_ = d.m.check(ctx, e.ID)
	if row := rowOf(t, d.lib, e.ID); row.State != c.ModelChecking || row.StateDetail != models.DetailWaitingRuntime {
		t.Fatalf("without a pack: %s %q", row.State, row.StateDetail)
	}
}

// A check that waits for the card's memory runs again by itself once the
// memory is free, without a restart of the app.
func TestACheckWaitingForTheCardRunsAgainByItself(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	a := newAnswering(t)
	tagRef(a, "joytag-v1", "joytag")
	d, e := checkTest(t, "joytag-v1", a)
	d.m.checkRetry = 20 * time.Millisecond
	var free atomic.Bool
	d.m.CanLoad = func(int) (bool, string) {
		if free.Load() {
			return true, ""
		}
		return false, "gpu_memory"
	}
	_ = d.m.check(context.Background(), e.ID)
	if row := rowOf(t, d.lib, e.ID); row.State != c.ModelChecking || row.StateDetail != models.DetailWaiting+"gpu_memory" {
		t.Fatalf("without the memory: %s %q", row.State, row.StateDetail)
	}
	free.Store(true)
	// Until the next try ends it, never on a clock (as settle): between
	// tries no job runs, and a try's file reads take as long as the
	// machine makes them. One that never comes is go test's time-out.
	for rowOf(t, d.lib, e.ID).State == c.ModelChecking {
		time.Sleep(10 * time.Millisecond)
	}
	if row := rowOf(t, d.lib, e.ID); row.State != c.ModelReady {
		t.Errorf("once the memory is free: %s %q", row.State, row.StateDetail)
	}
}

func TestTheRealModelsGiveTheKnownAnswers(t *testing.T) {
	t.Parallel()
	dir := modelsFolder(t)
	s := realSupervisor(t, dir)
	cat, _ := models.BuiltIn()
	for id, sub := range map[string]string{"pixai-tagger-v0.9": "pixai", "siglip2-so400m-16-384-v1": "siglip2", "joytag-v1": "joytag"} {
		modelDir := filepath.Join(dir, sub)
		if _, err := os.Stat(modelDir); err != nil {
			continue
		}
		e, _ := cat.Entry(id)
		var labels []c.Label
		if e.Load.LabelsFile != "" {
			l, err := models.ReadLabels(filepath.Join(modelDir, e.Load.LabelsFile), filepath.Ext(e.Load.LabelsFile) == ".csv")
			if err != nil {
				t.Fatal(err)
			}
			labels = l
		}
		detail, err := runCheck(testkit.CtxWithin(t, 30*time.Second), s, e, e.Runner(modelDir, labels), modelDir, t.TempDir())
		if err != nil || detail != "" {
			t.Errorf("%s: %q %v", id, detail, err)
		}
	}
}

func TestAPackOfAnotherOnnxRuntimeIsNotLoaded(t *testing.T) {
	t.Parallel()
	d, p := packTest(t)
	a := newAnswering(t)
	a.ort = "1.99.0"
	d.m.Runtime = func() Runtime { return a }
	d.e.OrtVersion = "1.32.0"
	if err := d.m.VerifyPack(context.Background(), p); err != nil {
		t.Fatalf("a pack without its version named: %v", err)
	}
	pack := d.e
	pack.OrtVersion = "1.32.0"
	manifest, _ := json.Marshal(pack)
	row := rowOf(t, d.lib, pack.ID)
	row.Manifest = manifest
	if err := d.lib.PutModel(context.Background(), row); err != nil {
		t.Fatal(err)
	}
	if err := d.m.VerifyPack(context.Background(), p); err == nil {
		t.Fatal("a pack of another ONNX Runtime passed")
	}
	if row := rowOf(t, d.lib, pack.ID); row.State != c.ModelFailed || row.StateDetail != "ort_version:1.99.0" {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
}

// modelsFolder is REFLIB_TEST_MODELS, or skips the test.
func modelsFolder(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("REFLIB_TEST_MODELS")
	if dir == "" {
		t.Skip("REFLIB_TEST_MODELS is not set")
	}
	return dir
}

// realSupervisor runs the built worker with the folder's runtime loaded.
func realSupervisor(t *testing.T, dir string) *worker.Supervisor {
	t.Helper()
	exe, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "bin", worker.ExeName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(exe); err != nil {
		t.Skip("the worker is not built: ", exe)
	}
	s := worker.NewSupervisor(exe, io.Discard, nil)
	go s.Run()
	t.Cleanup(s.Stop)
	if _, err := s.LoadRuntime(testkit.CtxWithin(t, 30*time.Second), c.LoadRuntimeParams{Dir: filepath.Join(dir, "runtime")}); err != nil {
		t.Fatal(err)
	}
	return s
}

// A check called off gives the card back; one the closing app ends leaves
// the model to the worker, stopped next: an unload would wait for a load
// under way.
func TestACheckEndedByTheAppUnloadsNothing(t *testing.T) {
	t.Parallel()
	a := &answering{}
	base, end := context.WithCancelCause(t.Context())
	ctx, cancel := context.WithCancel(base)
	cancel()
	unloadChecked(ctx, a, "paused")
	closing, stop := context.WithCancel(base)
	defer stop()
	end(errStopping)
	unloadChecked(closing, a, "closing")
	if !slices.Equal(a.unloaded, []string{"paused"}) {
		t.Errorf("unloaded %q, want the one called off alone", a.unloaded)
	}
}
