package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/library/memlib"
	"reflib/internal/merge"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/platform/platformtest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The scheduler of model work, the registry and the merge per model
// (ADR 0047 §15, Testing), on the in-memory library and vectors, with fake
// taggers and an embedder in the registry. Functional only: no timings.

const (
	siglipID = "siglip2-so400m-16-384-v1"
	pixaiID  = "pixai-tagger-v0.9"
	joyID    = "joytag-v1"
	wdID     = "wd-eva02-large-v3"
)

var testLabels = []c.Label{
	{Name: "1girl", NS: "general"},
	{Name: "portrait", NS: "general"},
	{Name: "hatsune_miku", NS: "character", Series: []string{"vocaloid"}},
	{Name: "smile", NS: "general"},
	{Name: "new_thing", NS: "general"},
	{Name: "rare_thing", NS: "general"},
}

func taggerInfo(id string, trust float64) c.ModelInfo {
	return c.ModelInfo{
		ID: id, Name: id, Producer: c.ProducerTagger, FileKinds: []c.MediaKind{c.KindImage},
		Inputs: []c.ViewKind{c.ViewImage}, Trust: trust, Licence: c.Licence{SPDX: "Apache-2.0"},
		Vocabulary: c.Vocabulary{Namespaces: map[string]c.TagType{"character": c.TagCharacter}, Floor: 0.1},
	}
}

func embedderInfo(id string) c.ModelInfo {
	return c.ModelInfo{
		ID: id, Name: id, Producer: c.ProducerEmbedder, FileKinds: []c.MediaKind{c.KindImage},
		Inputs: []c.ViewKind{c.ViewImage}, Dim: 8, Trust: 1, Licence: c.Licence{SPDX: "Apache-2.0"},
	}
}

// modelRig is a library of settled image files on disk, the models
// installed and their fakes, the registry, the scheduler and the merge.
type modelRig struct {
	lib      *memlib.Library
	vecs     *vectors.Memory
	texts    *vectors.Memory // textvectors.db
	core     *Core
	roles    *ModelRoles
	describe *Describe
	merge    *Merge
	gov      *fakeGovernor
	files    []c.FileID
	dir      c.DirID
	infos    map[string]c.ModelInfo
	whens    map[string]*models.When
	taggers  map[string]*modeltest.FakeTagger
	embedder *modeltest.FakeEmbedder
	onEmbed  func() // called after each batch the embedder answers
	embedErr error  // when set, each batch of the embedder fails with it
	// inEmbed, when set, is called as each batch reaches the embedder, with
	// the batch's context; its error fails the batch, as a model call does.
	inEmbed func(ctx context.Context) error
	// The models on a server: the fake captioner, the fake server.
	captioner *modeltest.FakeCaptioner
	server    *fakeModelServer
	// The description model's other tasks on the server.
	resolver *modeltest.FakeResolver
	matcher  *modeltest.FakeMatcher
	// The face models (ADR 0065): the fakes by ID, and an error each batch
	// of the detector fails with, when set.
	detector    *modeltest.FakeFaceDetector
	recognisers map[string]*modeltest.FakeFaceRecogniser
	detectErr   error
	// The real face models of real_faces_test.go, by ID, and the worker
	// they run in; none in every other test.
	realFaces  map[string]models.Entry
	realScales map[string]models.Scale // each real recogniser's calibration, by its entry
	realWorker models.Worker
}

func newModelRig(t *testing.T, n int) *modelRig {
	t.Helper()
	r := &modelRig{
		lib: memlib.New(), vecs: vectors.NewMemory(), texts: vectors.NewMemory(), gov: &fakeGovernor{},
		infos: map[string]c.ModelInfo{}, whens: map[string]*models.When{}, taggers: map[string]*modeltest.FakeTagger{},
		server: &fakeModelServer{},
	}
	r.core = NewCore(r.lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	t.Cleanup(r.core.TagsChanged.Close)
	r.merge = NewMerge(r.lib)
	r.core.UseMerge(r.merge)
	r.roles = NewModelRoles(r.lib, r.read, models.Runners{
		Tagger: r.tagger, Embedder: r.embed, Server: r.serve, FaceDetector: r.detect, FaceRecogniser: r.recognise,
	})
	r.describe = NewDescribe(r.lib, r.vecs, r.roles.Registry, platformtest.NewFake(), aRun())
	r.describe.UseGovernor(r.gov)
	r.describe.UseTexts(r.texts)
	r.core.UseModels(r.roles, r.describe, NewCensus(r.lib, r.roles.Registry))
	r.core.UseSuggest()
	r.describe.describeAll.Store(true) // the rig describes the whole library, as with the switch on (board 97)
	r.library(t, n)
	return r
}

// library makes n image files on disk in a library folder, each read and
// claimed.
func (r *modelRig) library(t *testing.T, n int) {
	t.Helper()
	r.dir, r.files = settledImages(t, r.lib, n)
}

// settledImages makes n image files on disk in a library folder of lib,
// each read and claimed: the folder and the files, oldest first.
func settledImages(t *testing.T, lib c.Library, n int) (c.DirID, []c.FileID) {
	t.Helper()
	ctx := tctx
	root := t.TempDir()
	d, err := lib.EnsureDir(ctx, root)
	must(t, err)
	must(t, lib.SetLibrary(ctx, d.ID, true))
	entries := make([]c.ScanEntry, n)
	for i := range n {
		name := fmt.Sprintf("img%03d.png", i)
		must(t, os.WriteFile(filepath.Join(root, name), []byte(name), 0o644))
		entries[i] = c.ScanEntry{Name: name, Kind: c.KindImage, Size: int64(i + 1), CreatedAt: time.Unix(int64(i), 0), ModifiedAt: time.Unix(int64(i), 0)}
	}
	must(t, lib.UpsertScan(ctx, root, entries))
	ids, err := lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, Order: []c.SortBy{{Key: c.SortCreated, Ascending: true}}})
	must(t, err)
	for i, id := range ids {
		must(t, lib.SetProbe(ctx, id, c.ProbeInfo{Width: 4, Height: 4, MD5: fmt.Sprintf("md5-%d", i)}))
		_, err := lib.ClaimNew(ctx, id)
		must(t, err)
	}
	return d.ID, ids
}

func (r *modelRig) read(m c.InstalledModel) (models.Installed, error) {
	info, ok := r.infos[m.ID]
	if !ok {
		return models.Installed{}, fmt.Errorf("no entry for %s", m.ID)
	}
	in := models.Installed{Entry: models.Entry{Info: info}, When: r.whens[m.ID]}
	if info.Producer == c.ProducerFaceRecogniser {
		in.Scale, in.GroupCut = models.Scale{Logit: faceScale.Logit, Bias: faceScale.Bias, Examples: faceMeasuredWith}, faceGroupCut
	}
	if trained, ok := r.realFaces[m.ID]; ok {
		in.Entry, in.Scale = trained, r.realScales[m.ID]
	}
	if served(info) {
		in.Server = &models.ServerModel{Entry: models.CatalogueEntry{ID: info.ID}}
	}
	return in, nil
}

func (r *modelRig) tagger(e models.Entry) c.Tagger {
	if r.taggers[e.Info.ID] == nil {
		r.taggers[e.Info.ID] = modeltest.NewFakeTagger(e.Info)
	}
	return r.taggers[e.Info.ID]
}

func (r *modelRig) embed(e models.Entry) c.Embedder {
	r.embedder = modeltest.NewFakeEmbedder(e.Info)
	return hookedEmbedder{r.embedder, func(ctx context.Context) error {
		if r.inEmbed != nil {
			return r.inEmbed(ctx)
		}
		return nil
	}, func() error {
		if r.onEmbed != nil {
			r.onEmbed()
		}
		return r.embedErr
	}}
}

// hookedEmbedder calls before as each batch comes and after once it is
// answered.
type hookedEmbedder struct {
	*modeltest.FakeEmbedder
	before func(ctx context.Context) error
	after  func() error
}

func (h hookedEmbedder) Embed(ctx context.Context, in []c.Input) ([]c.EmbedResult, error) {
	if err := h.before(ctx); err != nil {
		return nil, err
	}
	out, err := h.FakeEmbedder.Embed(ctx, in)
	if failed := h.after(); failed != nil {
		return nil, failed
	}
	return out, err
}

// install installs a model, ready, with its labels, and puts it in a role.
func (r *modelRig) install(t *testing.T, info c.ModelInfo, role c.ModelRole) {
	t.Helper()
	ctx := tctx
	labels := []c.Label(nil)
	if info.Producer == c.ProducerTagger {
		labels = testLabels
	}
	r.infos[info.ID] = info
	must(t, r.lib.PutModel(ctx, c.InstalledModel{ID: info.ID, Role: role, Manifest: json.RawMessage(`{}`), Labels: labels, State: c.ModelReady}))
	must(t, r.lib.SetActive(ctx, role, info.ID))
	must(t, r.roles.Rebuild(ctx))
}

// drain fills the jobs and runs them until none is left.
func (r *modelRig) drain(t *testing.T) {
	t.Helper()
	untilIdle(t, "the jobs", func() int { return r.turn(t, false) })
}

// turn is one round of the line as the loop runs it: the asks fed first
// when asks says so, then the backlog, then a turn. It returns how many
// files the turn took.
func (r *modelRig) turn(t *testing.T, asks bool) int {
	t.Helper()
	running := r.describe.running()
	if asks {
		r.describe.feedAsks(tctx)
	}
	must(t, r.describe.fill(tctx, running))
	n, err := r.describe.turn(tctx, running)
	must(t, err)
	return n
}

// untilIdle calls step until it does nothing, and fails the test when
// what has not ended after a hundred rounds.
func untilIdle(t *testing.T, what string, step func() int) {
	t.Helper()
	for range 100 {
		if step() == 0 {
			return
		}
	}
	t.Fatalf("%s never ended", what)
}

// evidenceOf is a file's evidence of one model.
func (r *modelRig) evidenceOf(t *testing.T, file c.FileID, model string) []c.Evidence {
	t.Helper()
	ev, err := r.lib.EvidenceFor(tctx, file)
	must(t, err)
	var out []c.Evidence
	for _, e := range ev {
		if e.Model == model {
			out = append(out, e)
		}
	}
	return out
}

// fakeGovernor holds heavy work when told to.
type fakeGovernor struct {
	mu     sync.Mutex
	paused bool
	fns    []func(c.WorkClass, c.Allowance, string)
}

func (g *fakeGovernor) Allow(class c.WorkClass) (c.Allowance, string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.paused && class == c.WorkHeavy {
		return c.AllowPaused, reasonGPU
	}
	return c.AllowRun, ""
}

func (g *fakeGovernor) hold() {
	g.mu.Lock()
	g.paused = true
	fns := g.fns
	g.mu.Unlock()
	for _, fn := range fns {
		fn(c.WorkHeavy, c.AllowPaused, reasonGPU)
	}
}

func (g *fakeGovernor) OnChange(fn func(c.WorkClass, c.Allowance, string)) {
	g.mu.Lock()
	g.fns = append(g.fns, fn)
	g.mu.Unlock()
}

func (g *fakeGovernor) RunNow(time.Duration)       {}
func (g *fakeGovernor) PauseFor(time.Duration)     {}
func (g *fakeGovernor) CanLoad(int) (bool, string) { return true, "" }
func (g *fakeGovernor) heavyHeld() bool            { a, _ := g.Allow(c.WorkHeavy); return a == c.AllowPaused }

var _ c.Governor = (*fakeGovernor)(nil)

func TestTheBacklogWritesEvidenceUnderEachModelAndView(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 20)
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	r.drain(t)
	ctx := tctx
	has, err := r.vecs.HasVectors(ctx, siglipID, r.files)
	must(t, err)
	labels := labelIndex(testLabels)
	for _, f := range r.files {
		if !has[f] {
			t.Errorf("file %d has no vector", f)
		}
		marks := r.evidenceOf(t, f, siglipID)
		if len(marks) != 1 || marks[0].Kind != c.EvidenceEmbedding || marks[0].View != (c.ViewRef{Kind: c.ViewImage}) || string(marks[0].Payload) != "{}" {
			t.Errorf("file %d's marker: %+v", f, marks)
		}
		tags := r.evidenceOf(t, f, pixaiID)
		if len(tags) != 1 || tags[0].Kind != c.EvidenceLabelScores || tags[0].Producer != c.ProducerTagger || tags[0].View != (c.ViewRef{Kind: c.ViewImage}) {
			t.Fatalf("file %d's tags: %+v", f, tags)
		}
		path, err := r.lib.Path(ctx, f)
		must(t, err)
		want := mustTagAnswer(t, r.taggers[pixaiID], f, path)
		_, payload := tagPayload(want, labels)
		if string(tags[0].Payload) != string(payload) {
			t.Errorf("file %d: %s, the tagger said %s", f, tags[0].Payload, payload)
		}
	}
	for _, id := range []string{siglipID, pixaiID} {
		counts, err := r.lib.CountModelJobs(ctx, producerOf(id), id)
		must(t, err)
		if counts != (c.JobCounts{}) {
			t.Errorf("%s's jobs left: %+v", id, counts)
		}
	}
	for _, b := range r.taggers[pixaiID].Batches() {
		if len(b) > describeBatch {
			t.Errorf("a batch of %d", len(b))
		}
	}
}

func producerOf(id string) string {
	if id == siglipID {
		return c.ProducerEmbedder
	}
	return c.ProducerTagger
}

// mustTagAnswer is the fake tagger's answer for a file, asked again.
func mustTagAnswer(t *testing.T, tg *modeltest.FakeTagger, f c.FileID, path string) []c.RawTag {
	t.Helper()
	res, err := tg.Tag(tctx, []c.Input{{File: f, View: c.View{Ref: c.ViewRef{Kind: c.ViewImage}, ImagePath: path}}})
	must(t, err)
	return res[0].Tags
}

func TestASecondTaggerWritesBesideTheFirstAndBothCount(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 5)
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	r.install(t, taggerInfo(joyID, 0.8), c.RoleTaggerImagePhoto)
	r.drain(t)
	for _, f := range r.files {
		if len(r.evidenceOf(t, f, pixaiID)) != 1 || len(r.evidenceOf(t, f, joyID)) != 1 {
			t.Errorf("file %d: pixai %d rows, joytag %d", f, len(r.evidenceOf(t, f, pixaiID)), len(r.evidenceOf(t, f, joyID)))
		}
	}
	rules := r.merge.Rules()
	for _, id := range []string{pixaiID, joyID} {
		if _, ok := rules.Trust(c.ProducerTagger, id); !ok {
			t.Errorf("%s is not counted", id)
		}
	}
}

func TestAHoldStopsBetweenBatches(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 20)
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	r.onEmbed = r.gov.hold // the governor holds heavy work while the first batch runs
	ctx := tctx
	running := r.roles.Registry().Running(c.KindImage)
	must(t, r.describe.fill(ctx, running))
	if _, err := r.describe.turn(ctx, running); err != nil {
		t.Fatal(err)
	}
	if n := len(r.embedder.Batches()); n != 1 {
		t.Errorf("the embedder answered %d batches, want the one in flight", n)
	}
	if n := len(r.taggers[pixaiID].Batches()); n != 0 {
		t.Errorf("the tagger answered %d batches after the hold", n)
	}
	counts, err := r.lib.CountModelJobs(ctx, c.ProducerTagger, pixaiID)
	must(t, err)
	if counts.Running != 0 || counts.Pending != 20 {
		t.Errorf("the tagger's jobs after the hold: %+v", counts)
	}
	if r.describe.mayRun() || !r.gov.heavyHeld() {
		t.Errorf("heavy work may still run")
	}
}

// labelRows writes a tagger's answer for files: the labels at the scores
// in thousandths.
func (r *modelRig) labelRows(t *testing.T, model string, files []c.FileID, labels []int32, scores []uint16) {
	t.Helper()
	rows := make([]c.Evidence, 0, len(files))
	for _, f := range files {
		payload, _ := json.Marshal(c.LabelScores{Labels: labels, Scores: scores})
		rows = append(rows, c.Evidence{File: f, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerTagger, Model: model, Kind: c.EvidenceLabelScores, Payload: payload})
	}
	must(t, r.lib.PutEvidence(tctx, rows))
}

// suggested is the confidence the merge gives a tag on a file now, -1
// for none.
func (r *modelRig) suggested(t *testing.T, file c.FileID, tag c.TagID) float64 {
	t.Helper()
	ctx := tctx
	in, err := r.lib.MergeInputs(ctx, []c.FileID{file})
	must(t, err)
	v, err := readVocabulary(ctx, r.lib)
	must(t, err)
	for _, cand := range merge.Candidates(in[0].Evidence, v, r.merge.Rules()) {
		if cand.Tag == tag {
			return cand.Confidence
		}
	}
	return -1
}

func TestTheMergeUsesEachModelsTrust(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	portrait, err := r.lib.PutTag(tctx, 0, c.Tag{Type: c.TagGeneral, Name: "portrait"})
	must(t, err)
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	r.install(t, taggerInfo(joyID, 0.6), c.RoleTaggerImagePhoto)
	r.labelRows(t, pixaiID, r.files, []int32{1}, []uint16{500})
	r.labelRows(t, joyID, r.files, []int32{1}, []uint16{500})
	want := 1 - (1-0.9*0.5)*(1-0.6*0.5) // under the cap of rank 4
	if got := r.suggested(t, r.files[0], portrait); math.Abs(got-want) > 1e-6 {
		t.Errorf("portrait: %v, want %v", got, want)
	}
	before := r.merge.Rules().Version()
	r.infos[joyID] = taggerInfo(joyID, 0.7) // a catalogue with another trust
	must(t, r.roles.Rebuild(tctx))
	if r.merge.Rules().Version() == before {
		t.Errorf("the version did not follow the trust")
	}
}

func TestSwitchingTheActiveTaggerKeepsTheOldEvidence(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	ctx := tctx
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	r.drain(t)
	r.infos[wdID] = taggerInfo(wdID, 0.9)
	must(t, r.lib.PutModel(ctx, c.InstalledModel{ID: wdID, Role: c.RoleTaggerImage, Manifest: json.RawMessage(`{}`), Labels: testLabels, State: c.ModelReady}))
	must(t, r.lib.SetActive(ctx, c.RoleTaggerImage, wdID))
	must(t, r.roles.Rebuild(ctx))
	if _, ok := r.merge.Rules().Trust(c.ProducerTagger, pixaiID); ok {
		t.Errorf("the old tagger is still counted")
	}
	r.drain(t)
	for _, f := range r.files {
		if len(r.evidenceOf(t, f, pixaiID)) != 1 {
			t.Errorf("file %d lost the old tagger's evidence", f)
		}
		if len(r.evidenceOf(t, f, wdID)) != 1 {
			t.Errorf("file %d has no evidence of the new tagger", f)
		}
	}
}

func TestThePhotoTaggerWaitsForTheScoreThenRuns(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	ctx := tctx
	photo, err := r.lib.PutTag(ctx, 0, c.Tag{Type: c.TagMedium, Name: "photo"})
	must(t, err)
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.whens[joyID] = &models.When{TagType: c.TagMedium, TagName: "photo", Min: 0.5}
	r.install(t, taggerInfo(joyID, 0.8), c.RoleTaggerImagePhoto)
	r.drain(t)
	for _, f := range r.files {
		if n := len(r.evidenceOf(t, f, joyID)); n != 0 {
			t.Errorf("file %d was tagged before it was scored", f)
		}
	}
	must(t, r.lib.PutConditionScores(ctx, photo, siglipID, map[c.FileID]float32{r.files[0]: 0.9, r.files[1]: 0.2}))
	r.describe.Kick()
	r.drain(t)
	got := [3]int{len(r.evidenceOf(t, r.files[0], joyID)), len(r.evidenceOf(t, r.files[1], joyID)), len(r.evidenceOf(t, r.files[2], joyID))}
	if got != [3]int{1, 0, 0} {
		t.Errorf("the photo tagger's rows per file: %v, want [1 0 0]", got)
	}
}

func TestTheCensusGatesNewNamesEndToEnd(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 25)
	ctx := tctx
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	r.labelRows(t, pixaiID, r.files, []int32{4}, []uint16{900})              // new_thing on 25 files
	r.labelRows(t, pixaiID, r.files[:19], []int32{4, 5}, []uint16{900, 900}) // rare_thing on 19
	r.mergeAll(t)
	if r.hasNewName(t, "new thing") || r.hasNewName(t, "rare thing") {
		t.Fatalf("a new general name was listed before the census")
	}
	census := NewCensus(r.lib, r.roles.Registry)
	must(t, census.Run(ctx, taggerRules(r.roles.Registry())))
	r.mergeAll(t)
	if !r.hasNewName(t, "new thing") {
		t.Errorf("a name on 25 files is not listed after the census")
	}
	if r.hasNewName(t, "rare thing") {
		t.Errorf("a name on 19 files is listed")
	}
}

// secondWalkFails is the library whose second stream of the taggers'
// evidence cannot be read: the census' walk for the files of the names that
// reached the gate.
type secondWalkFails struct {
	*memlib.Library
	walks int
}

func (l *secondWalkFails) EvidenceAfter(ctx context.Context, producer string, after c.FileID, limit int) ([]c.Evidence, error) {
	if after == 0 {
		l.walks++
	}
	if l.walks == 2 {
		return nil, errors.New("the disk is gone")
	}
	return l.Library.EvidenceAfter(ctx, producer, after, limit)
}

// A census that fails before the files of a name at the gate are marked
// stores no count: the next one finds the name reaching the gate again.
func TestACensusThatFailsHalfWayIsMadeAgain(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 25)
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	r.labelRows(t, pixaiID, r.files, []int32{4}, []uint16{900}) // new_thing on 25 files
	r.mergeAll(t)
	census := NewCensus(&secondWalkFails{Library: r.lib}, r.roles.Registry)
	if err := census.maybeRun(tctx); err == nil {
		t.Fatal("the census did not fail")
	}
	if n, err := r.lib.CensusCounts(tctx, []string{"new thing"}); err != nil || len(n) != 0 {
		t.Errorf("counts stored without the marks: %v, %v", n, err)
	}
	must(t, census.maybeRun(tctx))
	r.mergeAll(t)
	if !r.hasNewName(t, "new thing") {
		t.Error("the name is not listed after the census that went through")
	}
}

// mergeAll merges every file due.
func (r *modelRig) mergeAll(t *testing.T) {
	t.Helper()
	must(t, r.merge.checkRules(tctx))
	untilIdle(t, "the merge", func() int {
		n, _, err := r.merge.chunk(tctx, time.Now())
		must(t, err)
		return n
	})
}

// hasNewName says whether any file has a review item for a new name.
func (r *modelRig) hasNewName(t *testing.T, name string) bool {
	t.Helper()
	for _, f := range r.files {
		items, err := r.lib.ReviewOf(tctx, f)
		must(t, err)
		for _, it := range items {
			if it.Kind == c.ReviewUnresolved && it.Proposed != nil && it.Proposed.Name == name {
				return true
			}
		}
	}
	return false
}

func TestTheClassifierRunsOnTheActiveEmbedderAndScoresWhatIsEmbedded(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	cl := NewClassifier(r.lib, r.vecs, nil)
	r.core.UseClassifier(cl)
	if _, ok := cl.Model(); ok {
		t.Fatalf("a model without an embedder in its role")
	}
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	m, ok := cl.Model()
	if !ok || m.Embedder.Info().ID != siglipID {
		t.Fatalf("the classifier's model: %v", ok)
	}
	r.drain(t)
	queued := cl.queued.waiting.Len()
	if queued != len(r.files) {
		t.Errorf("%d files queued for the classifier, want %d", queued, len(r.files))
	}
	rules := r.merge.Rules()
	if _, ok := rules.Trust(c.ProducerClassifier, "centroid:"+siglipID); !ok {
		t.Errorf("the classifier's evidence on the active embedder is not counted")
	}
}

func TestABatchTheHoldCutsShortCostsNoAttempt(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 20)
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.onEmbed = r.gov.hold // the card is freed while the batch runs
	r.embedErr = &c.WorkerError{Code: c.ErrNoRuntime, Message: "load_runtime has not succeeded"}
	ctx := tctx
	running := r.roles.Registry().Running(c.KindImage)
	must(t, r.describe.fill(ctx, running))
	if _, err := r.describe.turn(ctx, running); err != nil {
		t.Fatal(err)
	}
	jobs, err := r.lib.Jobs(ctx)
	must(t, err)
	for _, j := range jobs {
		if j.Model == siglipID && (j.State != c.JobPending || j.Attempts != 0 || !j.NotBefore.IsZero()) {
			t.Fatalf("a job of the batch the hold cut short: %+v", j)
		}
	}
}

// evidenceWrites counts the library's writes of evidence.
type evidenceWrites struct {
	*memlib.Library
	writes []int // the rows of each PutEvidenceIfSame
}

func (l *evidenceWrites) PutEvidenceIfSame(ctx context.Context, rows []c.Evidence, read []c.FileVersion) ([]c.FileID, error) {
	l.writes = append(l.writes, len(rows))
	return l.Library.PutEvidenceIfSame(ctx, rows, read)
}

// A batch's evidence is written in one transaction, not one per file.
func TestABatchWritesItsEvidenceAtOnce(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, describeBatch+4)
	lib := &evidenceWrites{Library: r.lib}
	r.describe.lib = lib
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.drain(t)
	if !slices.Equal(lib.writes, []int{describeBatch, 4}) {
		t.Errorf("evidence written in parts of %v rows, want one per batch: [%d 4]", lib.writes, describeBatch)
	}
}

// endedWrites is the in-memory library as SQLite is: a write under an
// ended context fails.
type endedWrites struct{ *memlib.Library }

func (l endedWrites) PutEvidenceIfSame(ctx context.Context, rows []c.Evidence, read []c.FileVersion) ([]c.FileID, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return l.Library.PutEvidenceIfSame(ctx, rows, read)
}

func (l endedWrites) Complete(ctx context.Context, id c.JobID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return l.Library.Complete(ctx, id)
}

func (l endedWrites) Retry(ctx context.Context, id c.JobID, at time.Time, reason string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return l.Library.Retry(ctx, id, at, reason)
}

func (l endedWrites) Release(ctx context.Context, ids []c.JobID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return l.Library.Release(ctx, ids)
}

// The app's end during a batch whose answers came keeps them and ends
// the jobs: none is left running, none costs an attempt (review GA-5).
func TestTheAppsEndDuringABatchLeavesNoJobRunning(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 4)
	r.describe.lib = endedWrites{r.lib}
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	ctx, cancel := context.WithCancel(tctx)
	defer cancel()
	r.onEmbed = cancel
	running := r.roles.Registry().Running(c.KindImage)
	must(t, r.describe.fill(ctx, running))
	if _, err := r.describe.turn(ctx, running); err != nil {
		t.Fatal(err)
	}
	jobs, err := r.lib.Jobs(tctx)
	must(t, err)
	for _, j := range jobs {
		if j.Model == siglipID && (j.State == c.JobRunning || j.Attempts != 0) {
			t.Errorf("a job of the batch the app's end cut: %+v", j)
		}
	}
	has, err := r.vecs.HasVectors(tctx, siglipID, r.files)
	if err != nil || len(has) != 4 {
		t.Errorf("the batch's vectors: %v, %v", has, err)
	}
}

// The app's end halts the scheduler while a batch waits on the model: the
// call ends with the halt, the loop ends at once, and the batch's jobs go
// back as they were, none running, none costing an attempt.
func TestAHaltEndsTheBatchOnTheModelAtOnce(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 4)
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	asked := make(chan struct{})
	var once sync.Once
	r.inEmbed = func(ctx context.Context) error {
		once.Do(func() { close(asked) })
		<-ctx.Done() // a model call that would take long
		return ctx.Err()
	}
	r.describe.Start()
	t.Cleanup(r.describe.Stop)
	select {
	case <-asked:
	case <-time.After(testkit.Patience):
		t.Fatal("no batch reached the model")
	}
	began := time.Now()
	r.describe.Halt()
	r.describe.Stop()
	if took := time.Since(began); took > time.Second {
		t.Errorf("the scheduler took %s to stop with a batch on the model", took)
	}
	jobs, err := r.lib.Jobs(tctx)
	must(t, err)
	for _, j := range jobs {
		if j.Model == siglipID && (j.State != c.JobPending || j.Attempts != 0) {
			t.Errorf("a job of the batch the halt cut: %+v", j)
		}
	}
}
