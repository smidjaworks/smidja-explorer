package extensions

import (
	"context"
	"errors"
	"testing"
	"time"

	"reflib/internal/app/base"

	c "reflib/internal/contracts"
)

// Each write of files' tags tells what it put on and took off, a file
// once; one that changes nothing tells nothing.
func TestATagWriteTellsWhatItChanged(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	cat, dog := k.tag(t, "cat"), k.tag(t, "dog")
	one := []c.FileID{k.a}
	must(t, k.w.SettleTags(tctx, k.step, one, []c.TagDecision{{Tag: cat, State: c.TagConfirmed}, {Tag: dog, State: c.TagRejected}}))
	k.wantTold(t, "SettleTags", `tags.changed `+ref(k.a)+`,"added":["cat"],"removed":[]}`)
	must(t, k.w.SetState(tctx, k.step, one, cat, c.TagConfirmed))
	k.wantTold(t, "a tag it has")
	must(t, k.w.TakeOff(tctx, k.step, one, cat))
	k.wantTold(t, "TakeOff", `tags.changed `+ref(k.a)+`,"added":[],"removed":["cat"]}`)
}

// The owner's rules may put several tags on a file in one write: it is
// told once, with all of them. A run taken back is a reset.
func TestAFileOfSeveralAutomaticTagsIsToldOnce(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	cat, dog := k.tag(t, "cat"), k.tag(t, "dog")
	run := time.UnixMilli(1000)
	_, err := k.w.AutoTag(tctx, run, []c.TagAssignment{{File: k.a, Tag: cat}, {File: k.a, Tag: dog}, {File: k.b, Tag: cat}})
	must(t, err)
	k.wantTold(t, "AutoTag",
		`tags.changed `+ref(k.a)+`,"added":["cat","dog"],"removed":[]}`,
		`tags.changed `+ref(k.b)+`,"added":["cat"],"removed":[]}`)
	_, err = k.w.TakeBackAutoRun(tctx, k.step, cat, run)
	must(t, err)
	k.wantTold(t, "TakeBackAutoRun", "tags.changed reset")
	_, err = k.w.TakeBackAutoRun(tctx, k.step, cat, run)
	must(t, err)
	k.wantTold(t, "a run with nothing left")
}

// Tags merged and removed are told by the names they had.
func TestAVocabularyWriteNamesTheTags(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	_, err := k.lib.DeleteEmptyTags(tctx, k.step, nil) // the tags a new library starts with
	must(t, err)
	cat, kitten, dog := k.tag(t, "cat"), k.tag(t, "kitten"), k.tag(t, "dog")
	k.tag(t, "unused")
	must(t, k.lib.SetState(tctx, k.step, []c.FileID{k.a}, cat, c.TagConfirmed))
	must(t, k.w.MergeTags(tctx, k.step, kitten, cat))
	k.wantTold(t, "MergeTags", `vocabulary.changed {"kind":"merged","tag":"kitten","to":"cat"}`, "tags.changed reset")
	must(t, k.w.DeleteTag(tctx, k.step, dog))
	k.wantTold(t, "DeleteTag", `vocabulary.changed {"kind":"removed","tag":"dog"}`, "tags.changed reset")
	_, err = k.w.DeleteEmptyTags(tctx, k.step, nil)
	must(t, err)
	k.wantTold(t, "DeleteEmptyTags", `vocabulary.changed {"kind":"removed","tag":"unused"}`)
}

// A tag the never-send rules name is never named: not on a file, not as a
// tag made, renamed or removed; a tag merged into one is gone.
func TestANeverSendTagIsNeverNamed(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	secret, cat, dog := k.tag(t, "secret"), k.tag(t, "cat"), k.tag(t, "dog")
	k.hold(nil, secret)
	one := []c.FileID{k.a}
	must(t, k.w.SetState(tctx, k.step, one, secret, c.TagConfirmed))
	k.wantTold(t, "SetState of it")
	must(t, k.w.SettleTags(tctx, k.step, one, []c.TagDecision{{Tag: secret, State: c.TagRejected}, {Tag: cat, State: c.TagConfirmed}}))
	k.wantTold(t, "SettleTags", `tags.changed `+ref(k.a)+`,"added":["cat"],"removed":[]}`)
	_, err := k.w.PutTag(tctx, k.step, c.Tag{ID: secret, Type: c.TagGeneral, Name: "hidden"})
	must(t, err)
	k.wantTold(t, "its new name")
	must(t, k.w.MergeTags(tctx, k.step, dog, secret))
	k.wantTold(t, "a tag merged into it", `vocabulary.changed {"kind":"removed","tag":"dog"}`, "tags.changed reset")
	must(t, k.w.DeleteTag(tctx, k.step, secret))
	k.wantTold(t, "DeleteTag of it", "tags.changed reset")
}

// failingLib refuses the tag writes, and the reads of files' tags.
type failingLib struct{ c.Library }

var errFails = errors.New("fails")

func (failingLib) DeleteTag(context.Context, c.StepID, c.TagID) error { return errFails }

func (failingLib) TagsOf(context.Context, []c.FileID) (map[c.FileID][]c.TagID, error) {
	return nil, errFails
}

// A write that failed tells nothing; one whose change cannot be read is a
// reset, as is one of more files than a batch names.
func TestAWriteNotKnownIsAReset(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	cat := k.tag(t, "cat")
	w := Watch(failingLib{k.lib})
	w.Use(k.x)
	if err := w.DeleteTag(tctx, k.step, cat); !errors.Is(err, errFails) {
		t.Errorf("the write's error %v", err)
	}
	k.wantTold(t, "a failed write")
	must(t, w.SetState(tctx, k.step, []c.FileID{k.a}, cat, c.TagConfirmed))
	k.wantTold(t, "tags not read", "tags.changed reset")

	many := make([]c.FileID, eventCap+1)
	for i := range many {
		many[i] = c.FileID(i + 1)
	}
	must(t, k.w.TakeOff(tctx, k.step, many, cat))
	k.wantTold(t, "many files", "tags.changed reset")
}

// The writes over many tables are resets of what they may change.
func TestAWideWriteIsAReset(t *testing.T) {
	t.Parallel()
	k := newWatchRig(t)
	cat := k.tag(t, "cat")
	step, err := k.lib.NewStep(tctx, base.StepOf("tag", 1))
	must(t, err)
	must(t, k.lib.SetState(tctx, step, []c.FileID{k.a}, cat, c.TagConfirmed))
	both := []string{"tags.changed reset", "vocabulary.changed reset"}
	_, err = k.w.UndoStep(tctx, step)
	must(t, err)
	k.wantTold(t, "UndoStep", both...)
	_, err = k.w.RedoStep(tctx, step)
	must(t, err)
	k.wantTold(t, "RedoStep", both...)
	_, err = k.w.ImportFiles(tctx, k.step, []c.ImportFile{{File: k.b, Note: "a note"}})
	must(t, err)
	k.wantTold(t, "ImportFiles", both...)
	must(t, k.w.MergeDuplicate(tctx, k.step, k.b, k.a))
	k.wantTold(t, "MergeDuplicate", "tags.changed reset")
}
