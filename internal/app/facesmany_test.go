package app

import (
	"slices"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// A person's faces in two parts, and the answers on many faces at once
// (board 163), through the scheduler's fakes.

// suggestedView is a person, anna, confirmed on five pictures of one
// face, three more pictures of the face the match suggests for her, and
// some faces of the fake's hash vectors it suggests less surely.
type suggestedView struct {
	r    *modelRig
	cl   *Classifier
	svc  *FacesService
	anna c.TagID
	one  []c.FileID
}

func newSuggestedView(t *testing.T) suggestedView {
	t.Helper()
	r, cl := matchRig(t, 40)
	r.core.UseFaceGroups()
	v := suggestedView{r: r, cl: cl, svc: NewFacesService(r.core), one: r.oneFace(t, 8)}
	v.anna = r.person(t, "anna", v.one[:5]...)
	r.drain(t)
	r.alike(t, v.one...)
	must(t, cl.pass(tctx))
	must(t, cl.pass(tctx)) // the faces read are scored after the rule is fitted
	must(t, r.core.FaceGroups.Refresh(tctx))
	return v
}

func (v suggestedView) person() api.FaceSet {
	return api.FaceSet{Kind: api.FaceSetPerson, Tag: int64(v.anna)}
}

func (v suggestedView) suggested() api.FaceSet {
	return api.FaceSet{Kind: api.FaceSetWaiting, Tag: int64(v.anna)}
}

// annaCounts are anna's confirmed and suggested faces in the list.
func (v suggestedView) annaCounts(t *testing.T) (int, int) {
	t.Helper()
	got, err := v.svc.Overview()
	must(t, err)
	for _, p := range got.People {
		if p.Tag == int64(v.anna) {
			return p.Faces, p.Waiting
		}
	}
	t.Fatalf("anna is not in the list: %+v", got.People)
	return 0, 0
}

func TestAPersonsConfirmedFacesAreASetOfTheirOwn(t *testing.T) {
	t.Parallel()
	v := newSuggestedView(t)
	own := pageOf(t, v.svc, v.person())
	if !slices.Equal(own, refsOf(v.one[:5])) {
		t.Errorf("anna's confirmed faces, without those suggested: %+v", own)
	}
	page, err := v.svc.Faces(v.suggested(), 0, 0)
	must(t, err)
	if page.Total < 3 || len(page.Faces) != page.Total {
		t.Fatalf("the faces suggested for anna: %+v", page)
	}
	for i, f := range page.Faces {
		if f.Tag != int64(v.anna) || f.Score <= 0 || f.Said || i < 3 && !slices.Contains(v.one[5:], c.FileID(f.File.ID)) {
			t.Errorf("a face suggested: %+v", f)
		}
		if i > 0 && f.Score > page.Faces[i-1].Score {
			t.Errorf("the surest first: %v after %v", f.Score, page.Faces[i-1].Score)
		}
		if f.Sure != (f.Score*v.r.core.faceTrust() >= v.r.core.mergeRules().Suggest) || i < 3 && f.Like != 5 {
			t.Errorf("sure and like of a face at %v: %+v", f.Score, f)
		}
	}
	// A page of one of each part: the confirmed come however many wait.
	first, err := v.svc.Faces(v.person(), 0, 1)
	must(t, err)
	if first.Total != 5 || len(first.Faces) != 1 || first.Faces[0].Score != 0 {
		t.Errorf("the first page of the confirmed: %+v", first)
	}
}

func TestConfirmingSuggestedFacesIsOneStep(t *testing.T) {
	t.Parallel()
	v := newSuggestedView(t)
	_, before := v.annaCounts(t)
	n, err := v.svc.Answer(refsOf(v.one[5:]), int64(v.anna), "yes")
	must(t, err)
	if n != 3 {
		t.Errorf("faces answered: %d", n)
	}
	if faces, waiting := v.annaCounts(t); faces != 8 || waiting != before-3 {
		t.Errorf("after Confirm: %d confirmed, %d suggested", faces, waiting)
	}
	if got, err := v.svc.Overview(); err != nil || got.People[0].Photos != 8 {
		t.Errorf("the photos of anna's confirmed faces: %+v, %v", got.People, err)
	}
	on, err := v.r.lib.TagsOf(tctx, v.one[5:])
	must(t, err)
	for _, f := range v.one[5:] {
		if !slices.Contains(on[f], v.anna) {
			t.Errorf("anna is not confirmed on %d: %+v", f, on[f])
		}
	}
	if _, err := newUndo(v.r.core).Undo(); err != nil {
		t.Fatal(err)
	}
	must(t, v.r.core.FaceGroups.Refresh(tctx))
	if faces, waiting := v.annaCounts(t); faces != 5 || waiting != before {
		t.Errorf("one undo takes back every answer: %d confirmed, %d suggested", faces, waiting)
	}
}

func TestNotThePersonAndTakeBackOnConfirmedFaces(t *testing.T) {
	t.Parallel()
	v := newSuggestedView(t)
	_, err := v.svc.Answer(refsOf(v.one[5:]), int64(v.anna), "yes")
	must(t, err)
	n, err := v.svc.Answer(refsOf(v.one[:2]), int64(v.anna), "no")
	must(t, err)
	if n != 2 {
		t.Errorf("faces answered: %d", n)
	}
	if faces, _ := v.annaCounts(t); faces != 6 {
		t.Errorf("two taken from photos said not anna: %d confirmed", faces)
	}
	back, err := v.svc.TakeBack(refsOf(v.one[1:]), int64(v.anna))
	must(t, err)
	if back != 4 {
		t.Errorf("answers taken back: %d, want the second picture's no and the three yes", back)
	}
	said := 0
	for _, f := range v.one {
		answers, err := v.r.lib.FileTagFaces(tctx, f)
		must(t, err)
		said += len(answers)
	}
	if said != 1 {
		t.Errorf("answers left: %d, want the first picture's no", said)
	}
	if _, err := v.svc.Answer(refsOf(v.one[:1]), int64(v.anna), "maybe"); err == nil {
		t.Error("an answer neither yes nor no was taken")
	}
	if _, err := v.svc.Answer([]api.FaceRef{{File: 999999, Face: 1}}, int64(v.anna), "yes"); err == nil {
		t.Error("an answer for a face not found was taken")
	}
}

func TestFoundCountsTheFacesOfTheSets(t *testing.T) {
	t.Parallel()
	v := newFaceView(t)
	n, err := v.svc.Found()
	must(t, err)
	if n != v.overview(t).Faces || n != 9 {
		t.Errorf("faces found: %d", n)
	}
}

func TestRejectedSuggestionsLeaveTheSuggestedAtOnce(t *testing.T) {
	t.Parallel()
	v := newSuggestedView(t)
	_, before := v.annaCounts(t)
	n, err := v.svc.Answer(refsOf(v.one[5:]), int64(v.anna), "no")
	must(t, err)
	if n != 3 {
		t.Errorf("faces answered: %d", n)
	}
	for _, ref := range pageOf(t, v.svc, v.suggested()) {
		if slices.Contains(v.one[5:], c.FileID(ref.File)) {
			t.Errorf("a face rejected is still suggested for anna: %+v", ref)
		}
	}
	if faces, waiting := v.annaCounts(t); faces != 5 || waiting != before-3 {
		t.Errorf("after Reject: %d confirmed, %d suggested, want 5 and %d", faces, waiting, before-3)
	}
}

// The face's pane says Yes or Not <name> for one face (board 213) through
// SetFace: the face leaves the suggested as at once as Reject's.
func TestOneFaceSaidNoInThePhotoLeavesTheSuggestedAtOnce(t *testing.T) {
	t.Parallel()
	v := newSuggestedView(t)
	_, before := v.annaCounts(t)
	page, err := v.svc.Faces(v.suggested(), 0, 0)
	must(t, err)
	if len(page.Faces) == 0 {
		t.Fatal("no face is suggested for anna")
	}
	f := page.Faces[0]
	must(t, NewTagService(v.r.core).SetFace(f.File.ID, int64(v.anna), f.Box, "no"))
	for _, ref := range pageOf(t, v.svc, v.suggested()) {
		if ref.File == f.File.ID && ref.Face == f.Number {
			t.Errorf("the face said not anna is still suggested: %+v", ref)
		}
	}
	if _, waiting := v.annaCounts(t); waiting != before-1 {
		t.Errorf("after Not anna in the photo: %d suggested, want %d", waiting, before-1)
	}
}
