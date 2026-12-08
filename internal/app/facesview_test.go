package app

import (
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The Faces view (ADR 0070, board 151) through the scheduler's fakes: the
// gate, the sets, Name… and Not the same person, and the groups made
// again at once.

// facesOf gives the files' first faces vectors of one person, the
// direction dir: alike among themselves and unlike another direction's.
func (r *modelRig) facesOf(t *testing.T, dir int, files ...c.FileID) {
	t.Helper()
	for i, f := range files {
		v := make([]float32, 8)
		v[dir], v[7] = 1, 0.02*float32(i)
		unit, _ := vectors.Normalised(v)
		must(t, r.vecs.PutVector(tctx, sfaceID, f, c.ViewRef{Kind: c.ViewFace, Index: 1}, unit))
	}
}

// faceView is the rig with the groups kept, the faces' service, and nine
// pictures of one face: anna's three, and two groups of three no one is
// named for.
type faceView struct {
	r    *modelRig
	svc  *FacesService
	anna c.TagID
	one  []c.FileID
	ring [2][]c.FileID
}

func newFaceView(t *testing.T) faceView {
	t.Helper()
	r, _ := matchRig(t, 40)
	r.core.UseFaceGroups()
	v := faceView{r: r, svc: NewFacesService(r.core)}
	v.one = r.oneFace(t, 9)
	if got := v.overview(t); got.State != api.FacesViewOff || got.Faces != 0 || got.Asked {
		t.Fatalf("before any tag asks: %+v", got)
	}
	v.anna = r.person(t, "anna", v.one[:3]...)
	r.drain(t)
	// The fake's vectors are a hash's, alike enough in eight numbers to
	// make groups of their own: the other pictures go.
	var others []c.FileID
	for _, f := range r.files {
		if !slices.Contains(v.one, f) {
			others = append(others, f)
		}
	}
	must(t, r.vecs.DeleteFileVectors(tctx, others))
	r.facesOf(t, 0, v.one[:3]...)
	v.ring = [2][]c.FileID{v.one[3:6], v.one[6:9]}
	r.facesOf(t, 1, v.ring[0]...)
	r.facesOf(t, 2, v.ring[1]...)
	must(t, r.core.FaceGroups.Refresh(tctx))
	return v
}

func (v faceView) overview(t *testing.T) api.FacesOverview {
	t.Helper()
	got, err := v.svc.Overview()
	must(t, err)
	return got
}

func refsOf(files []c.FileID) []api.FaceRef {
	out := make([]api.FaceRef, len(files))
	for i, f := range files {
		out[i] = api.FaceRef{File: int64(f), Face: 1}
	}
	return out
}

func pageOf(t *testing.T, svc *FacesService, set api.FaceSet) []api.FaceRef {
	t.Helper()
	got, err := svc.Faces(set, 0, 0)
	must(t, err)
	if got.Total != len(got.Faces) {
		t.Errorf("the set %+v: %d faces of %d", set, len(got.Faces), got.Total)
	}
	out := make([]api.FaceRef, len(got.Faces))
	for i, f := range got.Faces {
		out[i] = api.FaceRef{File: f.File.ID, Face: f.Number}
	}
	return out
}

func TestTheFacesViewListsEachFaceInOneSet(t *testing.T) {
	t.Parallel()
	v := newFaceView(t)
	got := v.overview(t)
	if got.State != api.FacesViewReady || got.Faces != 9 || got.Photos != 9 || !got.Asked {
		t.Fatalf("the heading: %+v", got)
	}
	if len(got.People) != 1 || got.People[0].Tag != int64(v.anna) || got.People[0].Faces != 3 || got.People[0].Face == nil {
		t.Errorf("the people: %+v", got.People)
	}
	if len(got.Groups) != 2 || got.Groups[0].Faces != 3 || got.Groups[0].Photos != 3 {
		t.Fatalf("the groups: %+v", got.Groups)
	}
	sum := got.People[0].Faces + got.Waiting + got.Loose + got.Small + got.Unread + got.Failed
	for _, g := range got.Groups {
		sum += g.Faces
	}
	if sum != got.Faces {
		t.Errorf("the sets hold %d faces of %d: %+v", sum, got.Faces, got)
	}
	for i, ring := range v.ring {
		group := pageOf(t, v.svc, api.FaceSet{Kind: api.FaceSetGroup, Group: got.Groups[i].Group})
		if !slices.Equal(group, refsOf(ring)) && !slices.Equal(group, refsOf(v.ring[1-i])) {
			t.Errorf("group %d: %+v", i, group)
		}
	}
	if anna := pageOf(t, v.svc, api.FaceSet{Kind: api.FaceSetPerson, Tag: int64(v.anna)}); !slices.Equal(anna, refsOf(v.one[:3])) {
		t.Errorf("anna's faces: %+v", anna)
	}
}

func TestNamingAGroupMakesAPersonAndTheGroupLeaves(t *testing.T) {
	t.Parallel()
	v := newFaceView(t)
	bea, err := v.svc.Name(refsOf(v.ring[0]), 0, "Bea")
	must(t, err)
	tag, err := v.r.core.knownTag(tctx, bea)
	must(t, err)
	if tag.Type != c.TagPerson || !tag.ByFace {
		t.Errorf("the new person: %+v", tag)
	}
	got := v.overview(t)
	if len(got.Groups) != 1 || len(got.People) != 2 || got.People[1].Name != "Bea" || got.People[1].Faces != 3 {
		t.Errorf("after Name…: %+v and %+v", got.People, got.Groups)
	}
	for _, f := range v.ring[0] {
		said, err := v.r.lib.FileTagFaces(tctx, f)
		must(t, err)
		if len(said) != 1 || said[0].Tag != c.TagID(bea) || said[0].Answer != c.FaceYes {
			t.Errorf("the answers of %d: %+v", f, said)
		}
	}
	if _, err := newUndo(v.r.core).Undo(); err != nil {
		t.Fatal(err)
	}
	must(t, v.r.core.FaceGroups.Refresh(tctx))
	if got := v.overview(t); len(got.Groups) != 2 || len(got.People) != 1 {
		t.Errorf("after the undo: %+v and %+v", got.People, got.Groups)
	}
}

func TestNotTheSamePersonTakesAFaceOutOfItsGroup(t *testing.T) {
	t.Parallel()
	v := newFaceView(t)
	rep := v.overview(t).Groups[0].Group
	members := pageOf(t, v.svc, api.FaceSet{Kind: api.FaceSetGroup, Group: rep})
	out := members[0]
	if out == rep {
		out = members[1]
	}
	must(t, v.svc.Apart([]api.FaceRef{out}, rep))
	got := v.overview(t)
	if len(got.Groups) != 1 {
		t.Errorf("a group of three less one is none: %+v", got.Groups)
	}
	apart, err := v.r.lib.FacesApart(tctx)
	must(t, err)
	if len(apart) != 1 {
		t.Errorf("the answers kept: %+v", apart)
	}
	if err := v.svc.Apart([]api.FaceRef{{File: 999999, Face: 1}}, rep); err == nil {
		t.Error("an answer for a face not found was taken")
	}
}
