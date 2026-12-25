package app

import (
	"context"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// neverSent says whether a tag's files are kept from an assistant.
func (r *identityRig) neverSent(t *testing.T, tag c.TagID) bool {
	t.Helper()
	scope, err := r.core.scope(tctx, false)
	must(t, err)
	return !scope.tagShown(tag)
}

// firstHidden says whether an assistant is kept from the first file.
func (r *identityRig) firstHidden(t *testing.T) bool {
	t.Helper()
	scope, err := r.core.scope(tctx, false)
	must(t, err)
	seen, err := scope.visible(tctx, r.files[:1])
	must(t, err)
	return len(seen) == 0
}

// redoLib calls a func before it does a step again.
type redoLib struct {
	c.Library
	redoing func()
}

func (l *redoLib) RedoStep(ctx context.Context, step c.StepID) (c.UndoResult, error) {
	l.redoing()
	return l.Library.RedoStep(ctx, step)
}

// However a never-sent tag is merged away, its files stay kept back: the
// tag that stays is on the list, the step says so, an undo keeps both back,
// and a redo puts it on again after the owner took it off.
func TestAMergeOfANeverSentTagKeepsItsFilesBack(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		into  c.TagType
		merge func(r *identityRig, from, into int64) error
	}{
		stepMerge:     {c.TagGeneral, func(r *identityRig, from, into int64) error { return r.tags.Merge(from, into) }},
		stepKindMerge: {c.TagCharacter, func(r *identityRig, from, into int64) error { return r.tags.ChangeKindAndMerge(from, into) }},
		stepMergeMany: {c.TagGeneral, func(r *identityRig, from, into int64) error {
			third, err := r.tags.Create(string(c.TagGeneral), "third")
			if err != nil {
				return err
			}
			return r.tags.MergeMany([]int64{third.ID, from}, into, "")
		}},
	}
	for action, tc := range cases {
		t.Run(action, func(t *testing.T) {
			t.Parallel()
			r := newIdentityRig(t, 2)
			privacy, undo := NewPrivacyService(r.core), newUndo(r.core)
			secret, work := r.tag(t, c.TagGeneral, "secret"), r.tag(t, tc.into, "work")
			must(t, r.lib.SetState(tctx, 0, r.files[:1], secret, c.TagConfirmed))
			must(t, privacy.AddNeverSendTag(int64(secret)))
			must(t, tc.merge(r, int64(secret), int64(work)))
			if !r.neverSent(t, work) || !r.firstHidden(t) {
				t.Error("after the merge the files of the tag merged away are sent")
			}
			hist, err := undo.History(1)
			must(t, err)
			if top := hist.Steps[0]; top.Action != action || top.Args[argState] != stateNeverSent {
				t.Errorf("the step does not say it: %+v", top)
			}
			mustTurn(t, undo.Undo, api.StepUndone)
			if !r.neverSent(t, secret) || !r.neverSent(t, work) || !r.firstHidden(t) {
				t.Error("after the undo a rule is gone")
			}
			must(t, privacy.RemoveNeverSendTag(int64(work)))
			before := false
			r.core.Lib = &redoLib{Library: r.core.Lib, redoing: func() { before = r.neverSent(t, work) }}
			mustTurn(t, undo.Redo, api.StepDone)
			if !r.neverSent(t, work) || !r.firstHidden(t) {
				t.Error("after the redo the files are sent")
			}
			if !before {
				t.Error("the rule came only after the redo")
			}
		})
	}
}

func TestAMergeOfOtherTagsPutsNothingOnTheList(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 1)
	a, b := r.tag(t, c.TagGeneral, "a"), r.tag(t, c.TagGeneral, "b")
	must(t, r.tags.Merge(int64(a), int64(b)))
	hist, err := newUndo(r.core).History(1)
	must(t, err)
	if r.neverSent(t, b) || hist.Steps[0].Args[argState] != "" {
		t.Errorf("put on the list by a merge of a tag not on it: %+v", hist.Steps[0])
	}
}

// An other name of a never-sent tag made a tag of its own is never sent
// either, whether the tag is new or was there; the step says so, and so it
// is after an undo and a redo.
func TestASplitOffANeverSentTagIsNeverSentEither(t *testing.T) {
	t.Parallel()
	for name, there := range map[string]bool{"a new tag": false, "a tag that was there": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newIdentityRig(t, 1)
			privacy, undo := NewPrivacyService(r.core), newUndo(r.core)
			secret := r.tag(t, c.TagGeneral, "secret")
			must(t, r.lib.PutAlias(tctx, 0, c.Alias{Text: "mystery", Tag: secret}))
			if there {
				r.tag(t, c.TagArtist, "Mystery")
			}
			must(t, privacy.AddNeverSendTag(int64(secret)))
			got, err := r.tags.SplitAlias(int64(secret), "mystery", string(c.TagArtist), "Mystery")
			must(t, err)
			made := c.TagID(got.ID)
			if !r.neverSent(t, made) {
				t.Error("the tag split off is sent")
			}
			hist, err := undo.History(1)
			must(t, err)
			if top := hist.Steps[0]; top.Action != stepSplit || top.Args[argState] != stateNeverSent {
				t.Errorf("the step does not say it: %+v", top)
			}
			mustTurn(t, undo.Undo, api.StepUndone)
			must(t, privacy.RemoveNeverSendTag(int64(made)))
			before := false
			r.core.Lib = &redoLib{Library: r.core.Lib, redoing: func() { before = r.neverSent(t, made) }}
			mustTurn(t, undo.Redo, api.StepDone)
			if !r.neverSent(t, made) || before != there {
				t.Errorf("after the redo never sent: %v, before it: %v", r.neverSent(t, made), before)
			}
		})
	}
}

func TestASplitOffAnotherTagPutsNothingOnTheList(t *testing.T) {
	t.Parallel()
	r := newIdentityRig(t, 1)
	open := r.tag(t, c.TagGeneral, "open")
	must(t, r.lib.PutAlias(tctx, 0, c.Alias{Text: "other", Tag: open}))
	got, err := r.tags.SplitAlias(int64(open), "other", string(c.TagArtist), "other")
	must(t, err)
	hist, err := newUndo(r.core).History(1)
	must(t, err)
	if r.neverSent(t, c.TagID(got.ID)) || hist.Steps[0].Args[argState] != "" {
		t.Errorf("put on the list by a split of a tag not on it: %+v", hist.Steps[0])
	}
}
