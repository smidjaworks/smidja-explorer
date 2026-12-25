package app

import (
	"reflect"
	"testing"

	"reflib/internal/api"
	c "reflib/internal/contracts"
)

// Recognise by face (ADR 0065 §6): one step, on a person only, and
// nothing written when it is already so.
func TestOnlyAPersonIsRecognisedByFace(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	red, _ := tags.AddNew([]int64{o.rows[0].ID}, "red")
	mira, err := tags.AddNew([]int64{o.rows[0].ID}, "person:Mira Hoshi")
	must(t, err)
	if mira.Type != string(c.TagPerson) || mira.ByFace {
		t.Fatalf("the new person %+v: the switch is off at first", mira)
	}
	if got := refusal(tags.SetByFace(red.ID, true)); got != api.ReasonTagFaceNotPerson {
		t.Errorf("a general tag: %s", got)
	}
	if got := refusal(tags.SetByFace(999, true)); got != api.ReasonTagUnknown {
		t.Errorf("an unknown tag: %s", got)
	}
	must(t, tags.SetByFace(red.ID, false)) // already so: nothing to refuse
	on := func() bool {
		list, err := tags.Tags()
		must(t, err)
		for _, tag := range list {
			if tag.ID == mira.ID {
				return tag.ByFace
			}
		}
		t.Fatalf("the person is not among %+v", list)
		return false
	}
	must(t, tags.SetByFace(mira.ID, true))
	must(t, tags.SetByFace(mira.ID, true)) // already so: no step
	if !on() {
		t.Error("the switch stayed off")
	}
	undo := newUndo(core)
	if hist, _ := undo.History(10); hist.Undo.Action != "tag.by_face" || hist.Undo.Args["tag"] != "Mira Hoshi" || hist.Undo.Args["state"] != "on" {
		t.Errorf("the step: %+v", hist.Undo)
	}
	mustTurn(t, undo.Undo, api.StepUndone)
	if on() {
		t.Error("undone: the switch stayed on")
	}
	mustTurn(t, undo.Redo, api.StepDone)
	if !on() {
		t.Error("done again: the switch stayed off")
	}
}

// The owner's answer for a face (board 147): yes confirms the tag on the
// file in the same step, no leaves the file's tags as they are.
func TestAnAnswerForAFaceIsOneStep(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags, undo := NewTagService(core), newUndo(core)
	a, b := o.rows[0].ID, o.rows[1].ID
	mira, err := tags.Create(string(c.TagPerson), "Mira Hoshi")
	must(t, err)
	left, again := api.FaceBox{X: 0.1, Y: 0.2, W: 0.2, H: 0.3}, api.FaceBox{X: 0.11, Y: 0.21, W: 0.2, H: 0.3}
	if got := refusal(tags.SetFace(a, mira.ID, left, "yes")); got != api.ReasonTagFaceOff {
		t.Errorf("with the switch off: %s", got)
	}
	must(t, tags.SetByFace(mira.ID, true))
	confirmed := func(file int64) bool {
		on, err := core.Lib.TagsOf(tctx, []c.FileID{c.FileID(file)})
		must(t, err)
		return len(on[c.FileID(file)]) == 1
	}
	faces := func(file int64) []api.TagFace {
		got, err := tags.FacesOf(file)
		must(t, err)
		return got
	}

	must(t, tags.SetFace(a, mira.ID, left, "yes"))
	want := []api.TagFace{{File: a, Tag: mira.ID, Box: left, Answer: "yes"}}
	if got := faces(a); !reflect.DeepEqual(got, want) || !confirmed(a) {
		t.Errorf("yes: the answers %+v, the tag confirmed %v", got, confirmed(a))
	}
	if hist, _ := undo.History(10); hist.Undo.Action != "face.yes" || hist.Undo.Args["tag"] != "Mira Hoshi" || hist.Undo.Files != 1 {
		t.Errorf("the step: %+v", hist.Undo)
	}
	mustTurn(t, undo.Undo, api.StepUndone)
	if got := faces(a); len(got) != 0 || confirmed(a) {
		t.Errorf("undone: the answers %+v, the tag confirmed %v", got, confirmed(a))
	}
	mustTurn(t, undo.Redo, api.StepDone)

	must(t, tags.SetFace(a, mira.ID, again, "no")) // the same face, answered again
	want = []api.TagFace{{File: a, Tag: mira.ID, Box: again, Answer: "no"}}
	if got := faces(a); !reflect.DeepEqual(got, want) || !confirmed(a) {
		t.Errorf("no in place of yes: the answers %+v, the tag confirmed %v; no leaves the tag", got, confirmed(a))
	}
	must(t, tags.SetFace(b, mira.ID, left, "no"))
	if confirmed(b) || len(faces(b)) != 1 {
		t.Errorf("no on another file: the answers %+v, the tag confirmed %v", faces(b), confirmed(b))
	}
	must(t, tags.ClearFace(a, mira.ID, left))
	if got := faces(a); len(got) != 0 || !confirmed(a) {
		t.Errorf("cleared: the answers %+v, the tag confirmed %v", got, confirmed(a))
	}
	if hist, _ := undo.History(10); hist.Undo.Action != "face.clear" {
		t.Errorf("the step of a clear: %+v", hist.Undo)
	}
}

// A face is one person's: a yes for another takes the first one's back, in
// the same step, and leaves their tag on the picture.
func TestAYesTakesTheFaceFromAnotherPerson(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags, file := NewTagService(core), o.rows[0].ID
	var who [2]int64
	for i, name := range []string{"Mira Hoshi", "Kei Arima"} {
		made, err := tags.Create(string(c.TagPerson), name)
		must(t, err)
		must(t, tags.SetByFace(made.ID, true))
		who[i] = made.ID
	}
	box, again := api.FaceBox{X: 0.1, Y: 0.2, W: 0.2, H: 0.3}, api.FaceBox{X: 0.11, Y: 0.21, W: 0.2, H: 0.3}
	elsewhere := api.FaceBox{X: 0.6, Y: 0.6, W: 0.2, H: 0.3}
	must(t, tags.SetFace(file, who[0], box, "yes"))
	must(t, tags.SetFace(file, who[0], elsewhere, "yes"))
	yes := func() map[int64]int {
		got, err := tags.FacesOf(file)
		must(t, err)
		out := map[int64]int{}
		for _, f := range got {
			if f.Answer == "yes" {
				out[f.Tag]++
			}
		}
		return out
	}
	must(t, tags.SetFace(file, who[1], again, "yes"))
	if got, want := yes(), map[int64]int{who[0]: 1, who[1]: 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("the faces said yes, by person: %v, want %v", got, want)
	}
	if on, err := core.Lib.TagsOf(tctx, []c.FileID{c.FileID(file)}); err != nil || len(on[c.FileID(file)]) != 2 {
		t.Errorf("the tags of the picture: %v, %v; the first person's stays", on, err)
	}
	mustTurn(t, newUndo(core).Undo, api.StepUndone)
	if got, want := yes(), map[int64]int{who[0]: 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("undone: %v, want %v", got, want)
	}
}

func TestAnAnswerForAFaceIsRefused(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	a := o.rows[0].ID
	red, _ := tags.AddNew([]int64{a}, "red")
	mira, err := tags.Create(string(c.TagPerson), "Mira Hoshi")
	must(t, err)
	must(t, tags.SetByFace(mira.ID, true))
	box := api.FaceBox{X: 0.1, Y: 0.2, W: 0.2, H: 0.3}
	for _, tc := range []struct {
		what   string
		err    error
		reason string
	}{
		{"a general tag", tags.SetFace(a, red.ID, box, "yes"), api.ReasonTagFaceNotPerson},
		{"an unknown tag", tags.SetFace(a, 999, box, "yes"), api.ReasonTagUnknown},
		{"an unknown file", tags.SetFace(999_999, mira.ID, box, "yes"), api.ReasonFileUnknown},
		{"an unknown file, no", tags.SetFace(999_999, mira.ID, box, "no"), api.ReasonFileUnknown},
		{"a box outside the picture", tags.SetFace(a, mira.ID, api.FaceBox{X: 0.9, Y: 0.2, W: 0.2, H: 0.3}, "yes"), api.ReasonTagFaceRefused},
		{"another answer", tags.SetFace(a, mira.ID, box, "maybe"), api.ReasonTagFaceRefused},
		{"a clear of an unknown tag", tags.ClearFace(a, 999, box), api.ReasonTagUnknown},
	} {
		if got := refusal(tc.err); got != tc.reason {
			t.Errorf("%s: %q, want %q", tc.what, got, tc.reason)
		}
	}
	if got, err := tags.FacesOf(a); err != nil || len(got) != 0 {
		t.Errorf("a refused answer wrote %+v, %v", got, err)
	}
	if on, _ := core.Lib.TagsOf(tctx, []c.FileID{c.FileID(a)}); len(on[c.FileID(a)]) != 1 {
		t.Errorf("a refused answer changed the file's tags: %v", on)
	}
}

// unkick takes a kick that waits, so the next is seen.
func unkick(l *jobLoop) {
	select {
	case <-l.Wake:
	default:
	}
}

// An undo or a redo of an answer for a face, or of the switch, has the tag
// fitted again at once, as the change itself does (ADR 0065 §7).
func TestUndoOfAFaceAnswerOrTheSwitchFitsTheTagAgainAtOnce(t *testing.T) {
	t.Parallel()
	r, cl := matchRig(t, 40)
	tags, undo := NewTagService(r.core), newUndo(r.core)
	examples := r.oneFace(t, 6)
	anna := r.person(t, "anna", examples[:5]...)
	r.drain(t)
	must(t, cl.pass(tctx))
	box := api.FaceBox(r.facesIn(t, examples[5])[0].Box())
	must(t, tags.SetFace(int64(examples[5]), int64(anna), box, "yes"))
	must(t, cl.pass(tctx))
	positives := func(want int) {
		t.Helper()
		if _, got := faceStateOf(t, r, anna); got.RulePositives != want || got.Due {
			t.Fatalf("the rule: %+v, want %d example faces and nothing due", got, want)
		}
	}
	positives(6)
	turned := func(what string, turn func() (api.UndoResult, error), state string) {
		t.Helper()
		unkick(&cl.jobLoop)
		unkick(&r.describe.jobLoop)
		mustTurn(t, turn, state)
		if _, got := faceStateOf(t, r, anna); !got.Due && got.State != api.FaceStateModels {
			t.Errorf("%s: the tag is not due: %+v", what, got)
		}
		if !cl.Kicked() || !r.describe.Kicked() {
			t.Errorf("%s: the classifier and the scheduler were not woken", what)
		}
		must(t, cl.pass(tctx))
	}
	turned("the answer undone", undo.Undo, api.StepUndone)
	positives(5)
	turned("the answer done again", undo.Redo, api.StepDone)
	positives(6)

	must(t, tags.SetByFace(int64(anna), false))
	must(t, cl.pass(tctx))
	if got, err := tags.Scoring(); err != nil || len(got.Faces.Tags) != 0 {
		t.Fatalf("with the switch off: %+v, %v", got.Faces, err)
	}
	turned("the switch undone", undo.Undo, api.StepUndone)
	positives(6)
}
