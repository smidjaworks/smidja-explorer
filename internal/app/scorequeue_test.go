package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

var errGone = errors.New("the disk is gone")

// failsOnce is a store of vectors whose first read of a file's fails.
type failsOnce struct {
	c.VectorStore
	of     c.FileID
	failed bool
}

func (v *failsOnce) GetVectors(ctx context.Context, model string, files []c.FileID) (map[c.FileID][]c.ViewVector, error) {
	if !v.failed && slices.Contains(files, v.of) {
		v.failed = true
		return nil, errGone
	}
	return v.VectorStore.GetVectors(ctx, model, files)
}

// lateVector is the rig after a pass over all but one file below the
// cursor, whose vector was stored since.
func lateVector(t *testing.T) (*classifyRig, c.FileID) {
	t.Helper()
	r := newClassifyRig(t)
	must(t, r.lib.SetState(r.ctx, 0, r.files[:5], r.tag, c.TagConfirmed))
	late := r.files[5]
	stored, err := r.vecs.GetVectors(r.ctx, classifyModel, []c.FileID{late})
	must(t, err)
	must(t, r.vecs.DeleteFileVectors(r.ctx, []c.FileID{late}))
	r.pass(t)
	must(t, r.vecs.PutVector(r.ctx, classifyModel, late, c.ViewRef{Kind: c.ViewImage}, stored[late][0].Vec))
	return r, late
}

func TestABatchTheClassifierFailedOnIsScoredNext(t *testing.T) {
	t.Parallel()
	r, late := lateVector(t)
	r.k.vecs = &failsOnce{VectorStore: r.vecs, of: late}
	r.k.Enqueue([]c.FileID{late})
	if err := r.k.pass(r.ctx); !errors.Is(err, errGone) {
		t.Fatalf("the pass: %v", err)
	}
	r.pass(t)
	if got := r.scored(t, r.tag, c.RuleCentroid)[late]; got < 500 {
		t.Errorf("the file of the failed batch scored %d", got)
	}
}

// The files waiting when the app ends are scored at its next start, though
// the cursor is past them, and only then.
func TestTheClassifiersQueueOutlivesTheApp(t *testing.T) {
	t.Parallel()
	r, late := lateVector(t)
	r.k.Enqueue([]c.FileID{r.files[8]})
	r.k.Enqueue([]c.FileID{late})
	r.k.Enqueue([]c.FileID{r.files[9]})
	model := r.k.Model
	r.k = NewClassifier(r.lib, r.vecs, r.held)
	r.k.Model = model
	r.pass(t)
	if got := r.scored(t, r.tag, c.RuleCentroid)[late]; got < 500 {
		t.Errorf("the file left waiting scored %d", got)
	}
	if low, err := readSetting[c.FileID](r.ctx, r.lib, settingClassifyWaiting); err != nil || low != 0 {
		t.Errorf("still noted as waiting from file %d on, %v", low, err)
	}
}

func TestABatchTheMatchByFaceFailedOnIsScoredNext(t *testing.T) {
	t.Parallel()
	r := newFaceMatchRig(t)
	r.confirm(t, r.photos[:5]...)
	r.pass(t)
	fresh := r.files[10]
	r.putFaces(t, fresh, c.FileFaces{Width: 640, Height: 480, Faces: []c.Face{firstBox}}, [][]float32{r.gen.At(r.centre, 0.8)})
	r.k.Faces.vecs = &failsOnce{VectorStore: r.vecs, of: fresh}
	r.k.Faces.Enqueue([]c.FileID{fresh})
	if err := r.k.pass(r.ctx); !errors.Is(err, errGone) {
		t.Fatalf("the pass: %v", err)
	}
	r.pass(t)
	if _, ok := r.matched(t)[fresh]; !ok {
		t.Error("the picture of the failed batch was not matched")
	}
}

func TestTheDescriptionsOfAFailedBatchAreMatchedNext(t *testing.T) {
	t.Parallel()
	r := newCaptionRig(t)
	must(t, r.k.pass(tctx))
	r.describe(t, 3, "Thick fog at sea.", "")
	texts := r.k.Texts
	r.k.Texts = func(context.Context, []c.FileID) (map[c.FileID]string, error) { return nil, errGone }
	r.k.Enqueue([]c.FileID{r.files[3]})
	if err := r.k.pass(tctx); !errors.Is(err, errGone) {
		t.Fatalf("the pass: %v", err)
	}
	r.k.Texts = texts
	must(t, r.k.pass(tctx))
	if m := r.matched(t, 3, c.CaptionMatchWords); !slices.Equal(m, []c.TagID{r.fog}) {
		t.Errorf("file 3, of the failed batch, matched %v", m)
	}
}

func TestTheDescriptionsWaitingOutliveTheApp(t *testing.T) {
	t.Parallel()
	r := newCaptionRig(t)
	must(t, r.k.pass(tctx))
	r.describe(t, 3, "Thick fog at sea.", "")
	r.k.Enqueue([]c.FileID{r.files[3]})
	was := r.k
	r.k = NewCaptionMatch(r.lib, r.texts)
	r.k.Model, r.k.Texts = was.Model, was.Texts
	must(t, r.k.pass(tctx))
	if m := r.matched(t, 3, c.CaptionMatchWords); !slices.Equal(m, []c.TagID{r.fog}) {
		t.Errorf("file 3, left waiting, matched %v", m)
	}
}

// What the last run left is kept until it is scored from, whatever is told
// and scored before.
func TestWhatTheLastRunLeftIsScoredFromOnce(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	newScoreQueue(lib, "q").Push([]c.FileID{7, 4, 9})
	q := newScoreQueue(lib, "q")
	q.Push([]c.FileID{20})
	n, err := q.Next(tctx, 10, func([]c.FileID) error { return nil })
	if n != 1 || err != nil {
		t.Fatalf("scored %d, %v", n, err)
	}
	var from []c.FileID
	note := func(first c.FileID) error { from = append(from, first); return nil }
	for range 2 {
		must(t, q.Resume(tctx, note))
	}
	must(t, newScoreQueue(lib, "q").Resume(tctx, note))
	if !slices.Equal(from, []c.FileID{4}) {
		t.Errorf("scored again from %v, want from 4 once", from)
	}
}
