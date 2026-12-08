package app

import (
	"encoding/json"
	"math"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/library/memlib"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/platform/platformtest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// sentenceLib is a library folder of knight_*.png and dusk_*.png files,
// each with a vector of the embedder "m". The sentence's own vector is on
// knight_c.png; dusk_b.png is the nearest of the dusk files.
type sentenceLib struct {
	core   *Core
	dir    c.DirID
	byName map[string]c.FileID
	model  *modeltest.FakeEmbedder // the embedder in its role
}

const (
	sentence    = "a knight in red armour at dusk"
	sentenceDim = 16
)

func newSentenceLib(t *testing.T, scale models.Scale) *sentenceLib {
	t.Helper()
	lib := memlib.New()
	root := filepath.Join(t.TempDir(), "lib")
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	var entries []c.ScanEntry
	for _, prefix := range []string{"knight_", "dusk_"} {
		for i := range 4 {
			name := prefix + string(rune('a'+i)) + ".png"
			entries = append(entries, c.ScanEntry{Name: name, Kind: c.KindImage, Size: int64(i + 1), ModifiedAt: at})
		}
	}
	must(t, lib.UpsertScan(tctx, root, entries))
	dir, err := lib.EnsureDir(tctx, root)
	must(t, err)
	must(t, lib.SetLibrary(tctx, dir.ID, true))
	core := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	store := vectors.NewMemory()
	core.Held = vectors.NewLoader(store)
	core.Vectors = core.Held.Watch(store)
	s := &sentenceLib{core: core, dir: dir.ID, byName: map[string]c.FileID{}}
	s.model = useSentenceModel(t, core, scale)
	s.fill(t)
	return s
}

// useSentenceModel puts the fake embedder "m", of images and text, in its
// role with the calibration given, and returns it.
func useSentenceModel(t *testing.T, core *Core, scale models.Scale) *modeltest.FakeEmbedder {
	t.Helper()
	must(t, core.Lib.PutModel(tctx, c.InstalledModel{
		ID: "m", Role: c.RoleEmbedderImage, State: c.ModelReady, Manifest: json.RawMessage(`{}`),
	}))
	must(t, core.Lib.SetActive(tctx, c.RoleEmbedderImage, "m"))
	info := c.ModelInfo{
		ID: "m", Name: "Image model", Producer: c.ProducerEmbedder, FileKinds: []c.MediaKind{c.KindImage},
		Inputs: []c.ViewKind{c.ViewImage, c.ViewText}, Dim: sentenceDim, Trust: 1,
	}
	read := func(c.InstalledModel) (models.Installed, error) {
		return models.Installed{Entry: models.Entry{Info: info}, Scale: scale}, nil
	}
	var made *modeltest.FakeEmbedder
	run := models.Runners{Embedder: func(e models.Entry) c.Embedder {
		made = modeltest.NewFakeEmbedder(e.Info)
		return made
	}}
	core.Models = NewModelRoles(core.Lib, read, run)
	must(t, core.Models.Rebuild(tctx))
	return made
}

// fill gives knight_c the sentence's vector, dusk_b one near it, the
// others their own.
func (s *sentenceLib) fill(t *testing.T) {
	t.Helper()
	files, err := s.core.Lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{s.dir}})
	must(t, err)
	rows, err := s.core.Lib.Files(tctx, files)
	must(t, err)
	target := modeltest.Vector(sentence, sentenceDim)
	for _, f := range rows {
		s.byName[f.Name] = f.ID
		vec := modeltest.Vector(f.Name, sentenceDim)
		switch f.Name {
		case "knight_c.png":
			vec = target
		case "dusk_b.png":
			vec = slices.Clone(target)
			vec[0] += 0.5
			vec, _ = vectors.Normalised(vec)
		}
		must(t, s.core.Vectors.PutVector(tctx, "m", f.ID, c.ViewRef{Kind: c.ViewImage}, vec))
	}
}

func (s *sentenceLib) query(t *testing.T, text string, order ...api.SortBy) api.QueryResult {
	t.Helper()
	res, err := NewLibraryService(s.core).Query(tctx, api.Filter{Text: text, Dirs: []int64{int64(s.dir)}, Order: order})
	must(t, err)
	return res
}

var (
	bestMatch = api.SortBy{Key: api.SortMatch}
	byName    = api.SortBy{Key: "name", Ascending: true}
	calibrate = models.Scale{Logit: 10, Bias: -5}
)

func TestASentenceOrdersTheFilesByTheModelsEstimate(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, calibrate)
	res := s.query(t, `like:"`+sentence+`"`, bestMatch, byName)
	if len(res.IDs) != 8 || len(res.Fit) != 8 {
		t.Fatalf("%d files and %d fits, want 8 of each", len(res.IDs), len(res.Fit))
	}
	if c.FileID(res.IDs[0]) != s.byName["knight_c.png"] || c.FileID(res.IDs[1]) != s.byName["dusk_b.png"] {
		t.Errorf("not best first: %v", res.IDs)
	}
	if want := 1 / (1 + math.Exp(-5)); math.Abs(res.Fit[0]-want) > 1e-3 {
		t.Errorf("the fit %v, want the model's estimate %v", res.Fit[0], want)
	}
	if !slices.IsSortedFunc(res.Fit, func(a, b float64) int { return int(math.Copysign(1, b-a)) }) {
		t.Errorf("the fits fall and rise: %v", res.Fit)
	}
	st := res.Search.Sentence
	if !st.Ready || !st.Asked || st.Reason != "" || st.TooLong || st.Images != 8 || st.Read != 8 || !res.Search.Active {
		t.Errorf("state %+v", res.Search)
	}
}

func TestTheOtherTermsNarrowAndTheSentenceOrders(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, calibrate)
	res := s.query(t, `dusk like:"`+sentence+`"`, bestMatch)
	if len(res.IDs) != 4 || c.FileID(res.IDs[0]) != s.byName["dusk_b.png"] {
		t.Errorf("found %v; want the four dusk files, dusk_b first", res.IDs)
	}
	if res.Search.Sentence.Images != 4 {
		t.Errorf("images in scope %d, want 4", res.Search.Sentence.Images)
	}
}

func TestWithoutBestMatchTheFilesFoundKeepTheViewsOrder(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, calibrate)
	res := s.query(t, `like:"`+sentence+`"`, byName)
	rows, err := s.core.Lib.Files(tctx, conv.Typed[c.FileID](res.IDs))
	must(t, err)
	names := conv.Map(rows, func(f c.File) string { return f.Name })
	if !slices.IsSorted(names) || len(names) != 8 {
		t.Errorf("names %v, want the eight by name", names)
	}
	at := slices.Index(res.IDs, int64(s.byName["knight_c.png"]))
	if res.Fit[at] < 0.99 {
		t.Errorf("the fit stays with its file: %v", res.Fit)
	}
}

func TestWithoutAModelThatReadsASentenceNothingIsSearched(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, models.Scale{})
	res := s.query(t, `like:"`+sentence+`"`)
	st := res.Search.Sentence
	if len(res.IDs) != 0 || st.Ready || !st.Asked || st.Reason != api.ReasonNoEmbedder {
		t.Errorf("found %v with %+v", res.IDs, st)
	}
	if plain := s.query(t, "dusk"); len(plain.IDs) != 4 || plain.Search.Sentence.Asked || len(plain.Fit) != 0 {
		t.Errorf("a search without a sentence: %v %+v", plain.IDs, plain.Search.Sentence)
	}
}

func TestTheStateSaysWhetherASentenceCanBeSearchedWithEveryQuery(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, calibrate)
	if res := s.query(t, ""); !res.Search.Sentence.Ready || res.Search.Sentence.Asked {
		t.Errorf("a folder listed: %+v", res.Search.Sentence)
	}
}

func TestTheSameSentenceInAnotherOrderOrScopeIsEmbeddedOnce(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, calibrate)
	like := `like:"` + sentence + `"`
	s.query(t, like, bestMatch, byName)
	s.query(t, like, byName)
	s.query(t, like+" knight", bestMatch)
	if n := len(s.model.Batches()); n != 1 {
		t.Errorf("the sentence was embedded %d times, want once", n)
	}
	s.query(t, `like:"a horse"`, bestMatch)
	if n := len(s.model.Batches()); n != 2 {
		t.Errorf("another sentence: %d embeds, want 2", n)
	}
}

// countOf is a tag's confirmed count among the tags in view; 0 when absent.
func countOf(in []api.TagInView, tag c.TagID) int {
	for _, t := range in {
		if t.Tag == int64(tag) {
			return t.Count
		}
	}
	return 0
}

func TestWithASentenceTheCountsAreOfTheFilesShown(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, calibrate)
	lib := s.core.Lib
	shown, unread := s.byName["knight_c.png"], s.byName["dusk_d.png"]
	// dusk_d is not read by the model, so the sentence does not show it.
	must(t, s.core.Vectors.DeleteFileVectors(tctx, []c.FileID{unread}))
	armour, err := lib.PutTag(tctx, 0, c.Tag{Type: c.TagGeneral, Name: "armour"})
	must(t, err)
	must(t, lib.SetState(tctx, 0, []c.FileID{shown, unread}, armour, c.TagConfirmed))
	media, err := lib.Tags(tctx, c.TagMedium)
	must(t, err)
	medium := map[string]c.TagID{}
	for _, m := range media {
		medium[m.Name] = m.ID
	}
	must(t, lib.SetState(tctx, 0, []c.FileID{unread}, medium["sketch"], c.TagConfirmed))
	must(t, lib.SetState(tctx, 0, []c.FileID{shown}, medium["photo"], c.TagConfirmed))

	tags := NewTagService(s.core)
	filter := func(text string) api.Filter { return api.Filter{Text: text, Dirs: []int64{int64(s.dir)}} }
	for text, want := range map[string]int{"": 2, `like:"` + sentence + `"`: 1} {
		in, err := tags.InView(filter(text))
		must(t, err)
		if got := countOf(in, armour); got != want {
			t.Errorf("%q: armour on %d files in view, want %d", text, got, want)
		}
	}
	got, err := tags.MediaInView(filter(`like:"` + sentence + `"`))
	must(t, err)
	if got[0].Key != "photo" || got[0].Count != 1 || got[1].Key != "art" || got[1].Count != 0 {
		t.Errorf("the media of the files shown: %+v", got)
	}
	if n := len(s.model.Batches()); n != 1 {
		t.Errorf("the counts embedded the sentence again: %d embeds", n)
	}
}

// useTextModel puts the fake text model "t" in its role, run on a fake
// server, with the descriptions' vectors held: knight_a's description is
// the sentence's, though its image is far from it (ADR 0059 §4).
func (s *sentenceLib) useTextModel(t *testing.T) {
	t.Helper()
	k := s.core
	for _, m := range []c.InstalledModel{
		{ID: "m", Role: c.RoleEmbedderImage}, {ID: "t", Role: c.RoleEmbedderText},
	} {
		m.State, m.Manifest = c.ModelReady, json.RawMessage(`{}`)
		must(t, k.Lib.PutModel(tctx, m))
		must(t, k.Lib.SetActive(tctx, m.Role, m.ID))
	}
	infos := map[string]c.ModelInfo{
		"m": {ID: "m", Producer: c.ProducerEmbedder, FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewImage, c.ViewText}, Dim: sentenceDim, Trust: 1},
		"t": {ID: "t", Producer: c.ProducerEmbedder, FileKinds: []c.MediaKind{c.KindImage}, Inputs: []c.ViewKind{c.ViewText}, Dim: sentenceDim, Trust: 1},
	}
	read := func(m c.InstalledModel) (models.Installed, error) {
		in := models.Installed{Entry: models.Entry{Info: infos[m.ID]}, Scale: calibrate}
		if m.ID == "t" {
			in.Scale = models.Scale{}
			in.Server = &models.ServerModel{Entry: models.CatalogueEntry{ID: "t"}}
		}
		return in, nil
	}
	run := models.Runners{
		Embedder: func(e models.Entry) c.Embedder { return modeltest.NewFakeEmbedder(e.Info) },
		Server: func(m models.ServerModel) (models.Served, error) {
			return models.Served{Embedder: modeltest.NewFakeEmbedder(infos[m.Entry.ID]), Server: &fakeModelServer{}}, nil
		},
	}
	k.Models = NewModelRoles(k.Lib, read, run)
	must(t, k.Models.Rebuild(tctx))
	texts := vectors.NewMemory()
	k.TextHeld = vectors.NewLoader(texts)
	k.Texts = k.TextHeld.Watch(texts)
	for name, f := range s.byName {
		vec := modeltest.Vector("the description of "+name, sentenceDim)
		if name == "knight_a.png" {
			vec = modeltest.Vector(sentence, sentenceDim)
		}
		must(t, k.Texts.PutVector(tctx, "t", f, c.ViewRef{Kind: c.ViewText}, vec))
	}
}

func TestASentenceFindsPicturesByTheirDescriptionsToo(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, calibrate)
	s.useTextModel(t)
	res := s.query(t, `like:"`+sentence+`"`, bestMatch, byName)
	if len(res.IDs) != 8 {
		t.Fatalf("%d files", len(res.IDs))
	}
	top := conv.Typed[c.FileID](res.IDs[:3])
	if !slices.Contains(top, s.byName["knight_a.png"]) || !slices.Contains(top, s.byName["knight_c.png"]) {
		t.Errorf("the best three %v lack the picture found by its description or by its image", top)
	}
	if !res.Search.Sentence.Ready {
		t.Error("not ready")
	}
}

func TestTheDescriptionsAloneSearchASentence(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, models.Scale{}) // the image model has no calibration
	s.useTextModel(t)
	must(t, s.core.Lib.SetActive(tctx, c.RoleEmbedderImage, ""))
	must(t, s.core.Models.Rebuild(tctx))
	res := s.query(t, `like:"`+sentence+`"`, bestMatch)
	if len(res.IDs) == 0 || c.FileID(res.IDs[0]) != s.byName["knight_a.png"] || res.Fit[0] < 0.99 {
		t.Errorf("found %v %v; want knight_a first by its description", res.IDs, res.Fit)
	}
}

func TestEachFileFoundSaysWhichSourcesFoundItWithTheirEstimates(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, calibrate)
	s.useTextModel(t)
	res := s.query(t, `like:"`+sentence+`"`, bestMatch, byName)
	if len(res.FitBy) != len(res.IDs) {
		t.Fatalf("%d estimates by source for %d files", len(res.FitBy), len(res.IDs))
	}
	for i, id := range res.IDs {
		by := res.FitBy[i]
		if len(by) == 0 || len(by) > 2 {
			t.Fatalf("file %d by %+v", id, by)
		}
		best := 0.0
		for _, f := range by {
			best = max(best, f.Estimate)
		}
		if math.Abs(best-res.Fit[i]) > 1e-9 {
			t.Errorf("file %d: the badge %v is not the best of %+v", id, res.Fit[i], by)
		}
		if c.FileID(id) == s.byName["knight_c.png"] && by[0].Source != api.FitImage {
			t.Errorf("knight_c by %+v, want the pictures' source first", by)
		}
	}
	st := res.Search.Sentence
	if !slices.Equal(st.Sources, []string{api.FitImage, api.FitCaption}) || st.Described != 8 || st.Read != 8 {
		t.Errorf("state %+v", st)
	}
}

func TestWithTheDescriptionsAloneTheirCountIsTheOneRead(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, models.Scale{})
	s.useTextModel(t)
	must(t, s.core.Lib.SetActive(tctx, c.RoleEmbedderImage, ""))
	must(t, s.core.Models.Rebuild(tctx))
	res := s.query(t, `like:"`+sentence+`"`, bestMatch)
	st := res.Search.Sentence
	if !slices.Equal(st.Sources, []string{api.FitCaption}) || st.Described != 8 || st.Read != 8 {
		t.Errorf("state %+v", st)
	}
	if len(res.FitBy) == 0 || len(res.FitBy[0]) != 1 || res.FitBy[0][0].Source != api.FitCaption {
		t.Errorf("by %+v", res.FitBy)
	}
}

// The Descriptions tab's Meaning is the search line's search (board 135):
// the same sentence gives the same order, by the picture and by the
// description joined, each with the same estimate.
func TestTheDescriptionsTabSearchesByMeaningAsTheSearchLine(t *testing.T) {
	t.Parallel()
	s := newSentenceLib(t, calibrate)
	s.useTextModel(t)
	line := s.query(t, `like:"`+sentence+`"`, bestMatch, byName)
	q := api.DescriptionQuery{Text: sentence, Meaning: true, State: api.ShowNone, Sort: api.SortBestMatch}
	page, err := NewDescriptionsService(s.core).List(tctx, q, -1, 100) // an offset before the first is the first
	must(t, err)
	if len(page.Rows) != len(line.IDs) {
		t.Fatalf("the tab found %d, the search line %d", len(page.Rows), len(line.IDs))
	}
	for i, row := range page.Rows {
		if row.File != line.IDs[i] || math.Abs(row.Score-line.Fit[i]) > 1e-9 {
			t.Errorf("place %d: the tab has %d at %.3f, the search line %d at %.3f", i, row.File, row.Score, line.IDs[i], line.Fit[i])
		}
	}
}
