package app

import (
	"context"
	"reflect"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The Faces view (ADR 0070, board 151) through the scheduler's fakes: the
// gate, the sets, Name… (its faces out of their group at once, the groups
// made again in the background) and Not the same person (the groups made
// again at once).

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
	reads := 0
	read := v.r.core.FaceGroups.census
	v.r.core.FaceGroups.census = func(ctx context.Context) (*faceCensus, error) {
		reads++
		return read(ctx)
	}
	bea, err := v.svc.Name(refsOf(v.ring[0]), 0, "Bea")
	must(t, err)
	if reads != 0 {
		t.Errorf("the name read the census %d times; the groups are made again in the background", reads)
	}
	tag, err := v.r.core.knownTag(tctx, bea)
	must(t, err)
	if tag.Type != c.TagPerson || !tag.ByFace {
		t.Errorf("the new person: %+v", tag)
	}
	got := v.overview(t)
	if len(got.Groups) != 1 || len(got.People) != 2 || got.People[1].Name != "Bea" || got.People[1].Faces != 3 {
		t.Errorf("after Name…: %+v and %+v", got.People, got.Groups)
	}
	if rows, err := v.svc.People([]int64{bea}); err != nil || len(rows) != 1 || !reflect.DeepEqual(rows[0], got.People[1]) {
		t.Errorf("Bea's row read alone: %+v, %v; the overview's %+v", rows, err, got.People[1])
	}
	must(t, v.r.core.FaceGroups.Refresh(tctx)) // the job, in the background
	if again := v.overview(t); len(again.Groups) != 1 || again.People[1].Faces != 3 {
		t.Errorf("after the groups were made again: %+v and %+v", again.People, again.Groups)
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

// Name… on part of a group: the face named leaves it at once; a group
// named down to fewer faces than a group holds is no longer listed, its
// other faces in no group until the groups are made again.
func TestNamingPartOfAGroupLeavesTheRest(t *testing.T) {
	t.Parallel()
	v := newFaceView(t)
	before := v.overview(t)
	rep := before.Groups[0].Group
	_, err := v.svc.Name([]api.FaceRef{rep}, int64(v.anna), "")
	must(t, err)
	got := v.overview(t)
	if len(got.Groups) != 1 || got.Groups[0].Group != before.Groups[1].Group || got.People[0].Faces != 4 || got.Loose != before.Loose+2 {
		t.Errorf("a group of three less one named: %+v, anna %+v, loose %d", got.Groups, got.People[0], got.Loose)
	}
}

// A group without faces taken is named by the first face left, and is no
// group with fewer than a group holds; a group none was taken from is
// the same.
func TestAGroupWithoutTheFacesTaken(t *testing.T) {
	t.Parallel()
	ref := func(f int) c.FaceRef { return c.FaceRef{File: c.FileID(f), Face: 1} }
	g := c.FaceGroup{Face: ref(1), Members: []c.FaceRef{ref(1), ref(2), ref(3), ref(4)}, Size: 4}
	got, ok := groupWithout(g, map[c.FaceRef]bool{ref(1): true})
	if !ok || got.Face != ref(2) || got.Size != 3 || len(g.Members) != 4 {
		t.Errorf("less its first face: %+v, %v; the group held %+v", got, ok, g)
	}
	if _, ok := groupWithout(g, map[c.FaceRef]bool{ref(2): true, ref(3): true}); ok {
		t.Error("two faces left are a group")
	}
	if same, ok := groupWithout(g, map[c.FaceRef]bool{ref(9): true}); !ok || same.Face != g.Face || same.Size != 4 {
		t.Errorf("none taken: %+v", same)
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
