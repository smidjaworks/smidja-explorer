package app

import (
	"slices"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Not a face on the People page (board 212) and a person with Recognise by
// face off (board 214), through the scheduler's fakes.

func (v suggestedView) yesCount(t *testing.T, files []c.FileID) int {
	t.Helper()
	n := 0
	for _, f := range files {
		said, err := v.r.lib.FileTagFaces(tctx, f)
		must(t, err)
		for _, a := range said {
			if a.Answer == c.FaceYes {
				n++
			}
		}
	}
	return n
}

func TestNotFaceOnManyFacesIsOneStep(t *testing.T) {
	t.Parallel()
	v := newSuggestedView(t)
	_, err := v.svc.Answer(refsOf(v.one[5:]), int64(v.anna), "yes")
	must(t, err)
	marked := refsOf(v.one[4:7])
	n, err := v.svc.NotFace(marked)
	must(t, err)
	if n != 3 {
		t.Errorf("faces marked: %d", n)
	}
	if got := v.yesCount(t, v.one[5:7]); got != 0 {
		t.Errorf("the confirmed faces marked keep %d Yes; want them taken back in the step", got)
	}
	if got := v.overview(t).NotFaces; got != 3 {
		t.Errorf("Marked not a face counts %d", got)
	}
	if got := pageOf(t, v.svc, api.FaceSet{Kind: api.FaceSetNotFace}); !slices.Equal(got, marked) {
		t.Errorf("the faces marked not a face: %+v; want %+v", got, marked)
	}
	for _, ref := range pageOf(t, v.svc, v.person()) {
		if slices.Contains(marked, ref) {
			t.Errorf("a face marked is still anna's: %+v", ref)
		}
	}
	if _, err := newUndo(v.r.core).Undo(); err != nil {
		t.Fatal(err)
	}
	must(t, v.r.core.FaceGroups.Refresh(tctx))
	if got := v.overview(t).NotFaces; got != 0 || v.yesCount(t, v.one[5:7]) != 2 {
		t.Errorf("one undo brings the faces and their Yes back: %d marked, %d Yes", got, v.yesCount(t, v.one[5:7]))
	}
	if _, err := v.svc.NotFace([]api.FaceRef{{File: 999999, Face: 1}}); err == nil {
		t.Error("a face not found was marked")
	}
}

func (v suggestedView) overview(t *testing.T) api.FacesOverview {
	t.Helper()
	got, err := v.svc.Overview()
	must(t, err)
	return got
}

func TestAPersonWithTheSwitchOffKeepsTheirFaces(t *testing.T) {
	t.Parallel()
	v := newSuggestedView(t)
	_, err := v.svc.Answer(refsOf(v.one[5:]), int64(v.anna), "yes")
	must(t, err)
	must(t, v.r.lib.SetTagByFace(tctx, 0, v.anna, false))
	must(t, v.r.core.FaceGroups.Refresh(tctx))
	o := v.overview(t)
	at := slices.IndexFunc(o.People, func(p api.FacePerson) bool { return p.Tag == int64(v.anna) })
	if at < 0 {
		t.Fatalf("anna, off, with faces said: not in the list %+v", o.People)
	}
	if p := o.People[at]; p.ByFace || p.Faces != 3 || p.Waiting != 0 {
		t.Errorf("anna with the switch off: %+v; want her three faces said, none waiting", p)
	}
	if got := pageOf(t, v.svc, v.person()); !slices.Equal(got, refsOf(v.one[5:])) {
		t.Errorf("anna's faces with the switch off: %+v", got)
	}
}

// A person is being matched until the fit ran and the groups of faces
// read the suggestions it made.
func TestMatchingListsAPersonUntilTheirSuggestionsAreMadeAgain(t *testing.T) {
	t.Parallel()
	v := newSuggestedView(t)
	matching := func() []int64 {
		t.Helper()
		got, err := v.svc.Matching()
		must(t, err)
		return got
	}
	if got := matching(); len(got) != 0 {
		t.Errorf("fitted: matching %v; want none", got)
	}
	tags := NewTagService(v.r.core)
	must(t, tags.SetByFace(int64(v.anna), false))
	must(t, tags.SetByFace(int64(v.anna), true))
	if got := matching(); !slices.Equal(got, []int64{int64(v.anna)}) {
		t.Errorf("turned on: matching %v; want anna", got)
	}
	must(t, v.cl.pass(tctx))
	if got := matching(); !slices.Equal(got, []int64{int64(v.anna)}) {
		t.Errorf("fitted, the suggestions not read yet: matching %v; want anna", got)
	}
	must(t, v.r.core.FaceGroups.Refresh(tctx))
	if got := matching(); len(got) != 0 {
		t.Errorf("after the pass and the groups: matching %v; want none", got)
	}
}
