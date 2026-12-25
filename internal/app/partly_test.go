package app

import (
	"context"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// An action of several writes that fails half way keeps what it wrote, as a
// step that can be undone, so what it changed is told all the same.

// failsAt is the library whose merges of tags, answers for faces, takings
// off and reads for a merge fail from the call after the first left.
type failsAt struct {
	c.Library
	left int
}

func (l *failsAt) next() error {
	if l.left--; l.left < 0 {
		return errGone
	}
	return nil
}

func (l *failsAt) MergeTags(ctx context.Context, step c.StepID, from, into c.TagID) error {
	if err := l.next(); err != nil {
		return err
	}
	return l.Library.MergeTags(ctx, step, from, into)
}

func (l *failsAt) SetTagFace(ctx context.Context, step c.StepID, f c.TagFace) error {
	if err := l.next(); err != nil {
		return err
	}
	return l.Library.SetTagFace(ctx, step, f)
}

func (l *failsAt) TakeOff(ctx context.Context, step c.StepID, files []c.FileID, tag c.TagID) error {
	if err := l.next(); err != nil {
		return err
	}
	return l.Library.TakeOff(ctx, step, files, tag)
}

func (l *failsAt) MergeInputs(ctx context.Context, files []c.FileID) ([]c.MergeInput, error) {
	if err := l.next(); err != nil {
		return nil, err
	}
	return l.Library.MergeInputs(ctx, files)
}

// failing makes the core's library fail after left calls, with new events
// to look at.
func (r *identityRig) failing(t *testing.T, left int) *events {
	t.Helper()
	ev := &events{}
	r.core.UseEvents(ev.Add)
	t.Cleanup(r.core.TagsChanged.Close)
	r.core.Lib = &failsAt{Library: r.lib, left: left}
	return ev
}

func toldOfTags(t *testing.T, ev *events) {
	t.Helper()
	eventually(t, "tags.changed after a failure half way", func() bool { return ev.Count(api.EvTagsChanged) > 0 })
}

func TestAMergeOfSeveralThatFailsHalfWayIsTold(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 1)
	a, b, into := r.tag(t, c.TagGeneral, "a"), r.tag(t, c.TagGeneral, "b"), r.tag(t, c.TagGeneral, "into")
	ev := r.failing(t, 1)
	if err := r.tags.MergeMany([]int64{int64(a), int64(b)}, int64(into), ""); err == nil {
		t.Fatal("the merge did not fail")
	}
	toldOfTags(t, ev)
	mustTurn(t, newUndo(r.core).Undo, api.StepUndone)
	if n := r.count(t); n != seeded(t, r)+3 {
		t.Errorf("the undo of the half brought back %d tags", n)
	}
}

func TestTagsTakenOffOnlyInPartAreTold(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 1)
	tags := []c.TagID{r.tag(t, c.TagGeneral, "a"), r.tag(t, c.TagGeneral, "b")}
	for _, tag := range tags {
		must(t, r.lib.SetState(tctx, 0, r.files, tag, c.TagConfirmed))
	}
	ev := r.failing(t, 1)
	if err := r.core.takeOff(tctx, []int64{int64(r.files[0])}, []int64{int64(tags[0]), int64(tags[1])}); err == nil {
		t.Fatal("taking off did not fail")
	}
	toldOfTags(t, ev)
}

// An answer whose last write fails has confirmed the tag on the picture.
func TestAnAnswerThatFailsHalfWayIsTold(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 1)
	mira := r.tag(t, c.TagPerson, "Mira")
	must(t, r.lib.SetTagByFace(tctx, 0, mira, true))
	ev := r.failing(t, 0)
	box := api.FaceBox{X: 0.1, Y: 0.2, W: 0.2, H: 0.3}
	if err := r.tags.SetFace(int64(r.files[0]), int64(mira), box, "yes"); err == nil {
		t.Fatal("the answer did not fail")
	}
	toldOfTags(t, ev)
}

// A failure that wrote nothing tells nothing: there is no step.
func TestAFailureThatWroteNothingIsNotTold(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 1)
	told := false
	err := r.core.InStepPartly(tctx, stepOf("tags.add", 1), func(c.StepID) error { return errGone }, func() { told = true })
	if err == nil || told {
		t.Errorf("told %v after %v", told, err)
	}
}

// A split whose Check again fails stands, and is told.
func TestASplitWhoseCheckFailsIsTold(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 1)
	shenhe := r.tag(t, c.TagCharacter, "Shenhe")
	must(t, r.lib.PutAlias(tctx, 0, c.Alias{Text: "xyz", Tag: shenhe}))
	must(t, r.lib.SetState(tctx, 0, r.files, shenhe, c.TagConfirmed))
	ev := r.failing(t, 0)
	if _, err := r.tags.SplitAlias(int64(shenhe), "xyz", "artist", "xyz"); err == nil {
		t.Fatal("the split did not fail")
	}
	toldOfTags(t, ev)
	if got := r.aliasesOf(t, shenhe); len(got) != 0 {
		t.Errorf("the split did not stand: %v", got)
	}
}
