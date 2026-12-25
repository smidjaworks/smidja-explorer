package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"
	"reflib/internal/models/serve"

	c "reflib/internal/contracts"
)

// A describe job's life where it is cut: the store fails under it, the
// picture or the description changes while a model reads it, the server
// goes away midway. No job is left running, and nothing is kept of what is
// no longer there.

// cutLib is the library of the scheduler: Files fails while down is set,
// and before is called once, just before an answer is written.
// StaleVectors fails while stale is set.
type cutLib struct {
	*memlib.Library
	down   bool
	stale  bool
	before func()
}

var errStoreDown = errors.New("the database is locked")

func (l *cutLib) Files(ctx context.Context, ids []c.FileID) ([]c.File, error) {
	if l.down {
		return nil, errStoreDown
	}
	return l.Library.Files(ctx, ids)
}

func (l *cutLib) StaleVectors(ctx context.Context, n int) ([]c.FileID, error) {
	if l.stale {
		return nil, errStoreDown
	}
	return l.Library.StaleVectors(ctx, n)
}

func (l *cutLib) PutEvidenceIfSame(ctx context.Context, rows []c.Evidence, read []c.FileVersion) ([]c.FileID, error) {
	if f := l.before; f != nil {
		l.before = nil
		f()
	}
	return l.Library.PutEvidenceIfSame(ctx, rows, read)
}

// cut puts a cutLib under the rig's scheduler.
func (r *modelRig) cut() *cutLib {
	l := &cutLib{Library: r.lib}
	r.describe.lib = l
	return l
}

// oneTurn fills the line and runs one turn, whatever it ends with.
func (r *modelRig) oneTurn(t *testing.T, fail func()) error {
	t.Helper()
	running := r.describe.running()
	must(t, r.describe.fill(tctx, running))
	fail()
	_, err := r.describe.turn(tctx, running)
	return err
}

// allTriedLater fails for a job that is not pending with an attempt spent.
func (r *modelRig) allTriedLater(t *testing.T, want int) {
	t.Helper()
	all := jobs(t, r.lib)
	if len(all) != want {
		t.Errorf("%d jobs, want %d", len(all), want)
	}
	for _, j := range all {
		if j.State != c.JobPending || j.Attempts != 1 {
			t.Errorf("a job after the store failed: %+v; want it tried again later", j)
		}
	}
}

// contentChanges has a scan see new content of the file.
func (r *modelRig) contentChanges(t *testing.T, file c.FileID) {
	t.Helper()
	rows, err := r.lib.Files(tctx, []c.FileID{file})
	must(t, err)
	path, err := r.lib.Path(tctx, file)
	must(t, err)
	entry := rows[0].ScanEntry
	entry.Size += 1000
	must(t, r.lib.UpsertScan(tctx, filepath.Dir(path), []c.ScanEntry{entry}))
}

func TestAStoreThatFailsBeforeABatchLeavesNoJobRunning(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	lib := r.cut()
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	if err := r.oneTurn(t, func() { lib.down = true }); !errors.Is(err, errStoreDown) {
		t.Fatalf("the turn ended with %v", err)
	}
	r.allTriedLater(t, 3)
}

func TestAStoreThatFailsBeforeTheChecksLeavesNoJobRunning(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	r.describe.describeAll.Store(false)
	lib := r.cut()
	rim := r.describedTag(t, "rim light", rimDescription)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	role, _ := r.core.matcherRole()
	must(t, r.core.queueChecks(tctx, role, r.files, strconv.FormatInt(int64(rim), 10), api.JobNow{}))
	if err := r.oneTurn(t, func() { lib.down = true }); !errors.Is(err, errStoreDown) {
		t.Fatalf("the turn ended with %v", err)
	}
	r.allTriedLater(t, 2)
}

// fullVectors takes one vector, then none.
type fullVectors struct {
	c.VectorStore
	puts int
}

func (v *fullVectors) PutVector(ctx context.Context, model string, file c.FileID, view c.ViewRef, vec []float32) error {
	if v.puts++; v.puts > 1 {
		return errStoreDown
	}
	return v.VectorStore.PutVector(ctx, model, file, view, vec)
}

func TestVectorsThatCannotBeWrittenLeaveNoJobRunning(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 4)
	r.describe.vectors = &fullVectors{VectorStore: r.vecs}
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	if err := r.oneTurn(t, func() {}); !errors.Is(err, errStoreDown) {
		t.Fatalf("the turn ended with %v", err)
	}
	r.allTriedLater(t, 4)
}

// The vectors of changed pictures that cannot be dropped hold the models
// that write vectors, not the taggers.
func TestStaleVectorsThatStayHoldOnlyTheEmbedder(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	lib := r.cut()
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.install(t, taggerInfo(pixaiID, 0.9), c.RoleTaggerImage)
	lib.stale = true
	if err := r.oneTurn(t, func() {}); !errors.Is(err, errStoreDown) {
		t.Fatalf("the embedder's turn ended with %v", err)
	}
	must(t, r.oneTurn(t, func() {})) // the embedder's jobs wait to be tried again
	for _, f := range r.files {
		if len(r.evidenceOf(t, f, pixaiID)) != 1 || len(r.evidenceOf(t, f, siglipID)) != 0 {
			t.Errorf("file %d: want it tagged and not embedded", f)
		}
	}
	r.allTriedLater(t, 2)
}

// Two tags' checks of one picture in one batch: both answers are kept.
func TestTwoChecksOfAPictureInOneBatchAreBothKept(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	rim := r.describedTag(t, "rim light", rimDescription)
	fog := r.describedTag(t, "fog", "Mist that hides what is far away.")
	no := r.describedTag(t, "rain", "Drops of water falling.")
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.matcher.No[no] = true
	role, _ := r.core.matcherRole()
	for _, tag := range []c.TagID{rim, no, fog} {
		must(t, r.core.queueChecks(tctx, role, r.files, strconv.FormatInt(int64(tag), 10), api.JobNow{}))
	}
	r.drain(t)
	if n := len(r.matcher.Batches()); n != 1 {
		t.Fatalf("%d batches; want the three checks in one", n)
	}
	r.mergeAll(t)
	states := r.states(t, r.files[0])
	if states[rim] != c.TagSuggested || states[fog] != c.TagSuggested {
		t.Errorf("the tags of the picture: %v; want both that fit suggested", states)
	}
	if _, ok := states[no]; ok {
		t.Errorf("the tag that does not fit: %v", states[no])
	}
}

// A picture saved again while a model reads it: its answer is of what it
// was, so it is not kept, and the job is there again, no attempt spent.
func TestAPictureChangedWhileAModelReadsItIsReadAgain(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	lib := r.cut()
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	must(t, r.oneTurn(t, func() { lib.before = func() { r.contentChanges(t, r.files[0]) } }))
	if ev := r.evidenceOf(t, r.files[0], siglipID); len(ev) != 0 {
		t.Errorf("the answer about the old content was kept: %+v", ev)
	}
	left := jobs(t, r.lib)
	if len(left) != 1 || left[0].File != r.files[0] || left[0].State != c.JobPending || left[0].Attempts != 0 {
		t.Errorf("the jobs left: %+v; want the changed picture's, as it was", left)
	}
	r.drain(t)
	for _, f := range r.files {
		if len(r.evidenceOf(t, f, siglipID)) != 1 {
			t.Errorf("file %d has no marker in the end", f)
		}
	}
	if stale, err := r.lib.StaleVectors(tctx, -1); err != nil || len(stale) != 0 {
		t.Errorf("still stale: %v, %v", stale, err)
	}
}

// A picture changed while nothing ran: the repair at the start does not
// take its old vector for the new content's, and it is embedded again.
func TestAChangedPictureIsEmbeddedAgainAfterARestart(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.drain(t)
	r.contentChanges(t, r.files[0])
	must(t, thumbwork.NewVectorRepair(r.lib, r.vecs, nil).Run(tctx))
	if ev := r.evidenceOf(t, r.files[0], siglipID); len(ev) != 0 {
		t.Fatalf("the repair marked the old vector: %+v", ev)
	}
	must(t, r.describe.dropStaleVectors(tctx))
	has, err := r.vecs.HasVectors(tctx, siglipID, r.files)
	must(t, err)
	if has[r.files[0]] || !has[r.files[1]] {
		t.Errorf("vectors of %v; want the unchanged picture's alone", has)
	}
	r.describe.Kick()
	r.drain(t)
	if len(r.evidenceOf(t, r.files[0], siglipID)) != 1 {
		t.Error("the changed picture was not embedded again")
	}
}

// The owner's words on a picture the model never described are read by a
// text model that comes later.
func TestATextModelLaterReadsTheOwnersWords(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	must(t, NewDescriptionsService(r.core).Edit(int64(r.files[0]), "My fox."))
	r.install(t, textEmbedderInfo(), c.RoleEmbedderText)
	r.drain(t)
	has, err := r.texts.HasVectors(tctx, textID, r.files)
	must(t, err)
	if !has[r.files[0]] || has[r.files[1]] {
		t.Errorf("vectors of %v; want the described picture's alone", has)
	}
}

// The owner's words taken away, with no other description, take with them
// what was made of them.
func TestWordsTakenAwayAreNotFoundByMeaning(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	file := r.files[0]
	svc := NewDescriptionsService(r.core)
	r.install(t, textEmbedderInfo(), c.RoleEmbedderText)
	must(t, svc.Edit(int64(file), "My fox."))
	r.drain(t)
	must(t, r.lib.PutEvidence(tctx, []c.Evidence{{
		File: file, View: c.ViewRef{Kind: c.ViewText}, Producer: c.ProducerCaptionMatch, Model: c.CaptionMatchWords,
		Kind: c.EvidenceTagScores, Payload: []byte(`{}`),
	}}))
	var told []c.FileID
	r.describe.textsRead.Add(func(files []c.FileID) { told = append(told, files...) })
	must(t, svc.Remove(int64(file)))
	r.drain(t)
	if has, err := r.texts.HasVectors(tctx, textID, r.files); err != nil || has[file] {
		t.Errorf("the vector of the words is still there: %v, %v", has, err)
	}
	if ev, err := r.lib.EvidenceFor(tctx, file); err != nil || len(ev) != 0 {
		t.Errorf("made of the words and left: %+v, %v", ev, err)
	}
	if !slices.Equal(told, r.files) {
		t.Errorf("told of %v; want the picture", told)
	}
	if left := jobs(t, r.lib); len(left) != 0 {
		t.Errorf("jobs left: %+v", left)
	}
}

// Words written while the text model reads the ones before are read next:
// the edit makes no job beside the one running.
func TestWordsWrittenWhileTheModelReadsAreReadNext(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	lib := r.cut()
	svc := NewDescriptionsService(r.core)
	r.install(t, textEmbedderInfo(), c.RoleEmbedderText)
	must(t, svc.Edit(int64(r.files[0]), "My fox."))
	must(t, r.oneTurn(t, func() { lib.before = func() { must(t, svc.Edit(int64(r.files[0]), "My red fox.")) } }))
	if left := jobs(t, r.lib); len(left) != 1 || left[0].State != c.JobPending || left[0].Model != textID {
		t.Errorf("the jobs after the edit: %+v; want the text model's again", left)
	}
}

// A server that goes away in the middle of a batch: what it answered is
// kept, and the rest wait for it, no attempt spent.
func TestAServerGoneMidBatchKeepsTheAnswersMade(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	path, err := r.lib.Path(tctx, r.files[0])
	must(t, err)
	r.captioner.Fail[path] = &serve.BatchEnded{Err: errors.New("connection refused")}
	must(t, r.oneTurn(t, func() {}))
	if _, ok := r.captionOf(t, r.files[1]); !ok {
		t.Error("the answer made was thrown away")
	}
	left := jobs(t, r.lib)
	if len(left) != 1 || left[0].State != c.JobPending || left[0].Attempts != 0 || left[0].LastError != api.ReasonServerDown {
		t.Errorf("the jobs left: %+v; want the other's, waiting for the server", left)
	}
	if got := r.describe.waitOf(captionerID); got != api.ReasonServerDown {
		t.Errorf("the line waits for %q", got)
	}
}
