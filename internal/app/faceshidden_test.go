package app

import (
	"slices"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Hiding a group of strangers (ADR 0070 §4, board 151's section 13):
// the group leaves the list and the count, comes back by Show again or
// the undo, takes the faces that fall into it later, and lets go of a
// face that is named.

// hideFirst hides the largest group and gives its representative.
func (v faceView) hideFirst(t *testing.T) api.FaceRef {
	t.Helper()
	rep := v.overview(t).Groups[0].Group
	n, err := v.svc.Hide(rep)
	must(t, err)
	if n != 3 {
		t.Errorf("faces hidden: %d, want 3", n)
	}
	return rep
}

func (v faceView) hiddenStored(t *testing.T) []c.FaceSpot {
	t.Helper()
	got, err := v.r.lib.FacesHidden(tctx)
	must(t, err)
	return got
}

func TestHidingAGroupTakesItOutOfTheList(t *testing.T) {
	t.Parallel()
	v := newFaceView(t)
	rep := v.hideFirst(t)
	got := v.overview(t)
	if len(got.Groups) != 1 || len(got.Hidden) != 1 || got.Hidden[0].Group != rep || got.Hidden[0].Since != 0 {
		t.Fatalf("after Hide: groups %+v, hidden %+v", got.Groups, got.Hidden)
	}
	sum := got.People[0].Faces + got.Waiting + got.Loose + got.Small + got.Unread + got.Failed
	for _, g := range slices.Concat(got.Groups, got.Hidden) {
		sum += g.Faces
	}
	if sum != got.Faces {
		t.Errorf("the sets hold %d faces of %d", sum, got.Faces)
	}
	set := api.FaceSet{Kind: api.FaceSetHidden, Group: rep}
	members := pageOf(t, v.svc, set)
	if len(members) != 3 {
		t.Fatalf("the hidden group's faces: %+v", members)
	}
	if of, err := v.svc.SetOf(members[1]); err != nil || of != set {
		t.Errorf("the set of a hidden face: %+v, %v", of, err)
	}
	if len(v.hiddenStored(t)) != 3 {
		t.Errorf("stored: %+v", v.hiddenStored(t))
	}
	if _, err := v.svc.Hide(rep); err == nil {
		t.Error("a hidden group was hidden again")
	}
}

func TestAHiddenGroupComesBackByShowAgainOrUndo(t *testing.T) {
	t.Parallel()
	v := newFaceView(t)
	v.hideFirst(t)
	if _, err := newUndo(v.r.core).Undo(); err != nil {
		t.Fatal(err)
	}
	must(t, v.r.core.FaceGroups.Refresh(tctx))
	if got := v.overview(t); len(got.Groups) != 2 || len(got.Hidden) != 0 {
		t.Errorf("after the undo: groups %+v, hidden %+v", got.Groups, got.Hidden)
	}
	rep := v.hideFirst(t)
	n, err := v.svc.Show(rep)
	must(t, err)
	if got := v.overview(t); n != 3 || len(got.Groups) != 2 || len(got.Hidden) != 0 || len(v.hiddenStored(t)) != 0 {
		t.Errorf("after Show again (%d): groups %+v, hidden %+v", n, got.Groups, got.Hidden)
	}
	if _, err := v.svc.Show(rep); err == nil {
		t.Error("a group shown was shown again")
	}
}

func TestANewFaceLikeAHiddenGroupIsHidden(t *testing.T) {
	t.Parallel()
	v := newFaceView(t)
	rep := v.hideFirst(t)
	members := pageOf(t, v.svc, api.FaceSet{Kind: api.FaceSetHidden, Group: rep})
	dir := 1
	if slices.Contains(refsOf(v.ring[1]), members[0]) {
		dir = 2
	}
	// A tenth picture of one face, found again and read like the group.
	extra := v.r.oneFace(t, 10)[9]
	found := c.FileFaces{Width: 640, Height: 480, Faces: v.r.facesIn(t, extra)}
	must(t, v.r.vecs.PutFaces(tctx, yunetID, extra, found))
	v.r.facesOf(t, dir, extra)
	must(t, v.r.core.FaceGroups.Refresh(tctx))
	got := v.overview(t)
	if len(got.Groups) != 1 || len(got.Hidden) != 1 || got.Hidden[0].Faces != 4 || got.Hidden[0].Since != 1 {
		t.Errorf("after a face like it: groups %+v, hidden %+v", got.Groups, got.Hidden)
	}
}

func TestAHiddenFaceNamedLeavesTheHiddenFaces(t *testing.T) {
	t.Parallel()
	v := newFaceView(t)
	rep := v.hideFirst(t)
	members := pageOf(t, v.svc, api.FaceSet{Kind: api.FaceSetHidden, Group: rep})
	_, err := v.svc.Name(members[:1], int64(v.anna), "")
	must(t, err)
	if got := v.hiddenStored(t); len(got) != 2 || slices.ContainsFunc(got, func(s c.FaceSpot) bool { return int64(s.File) == members[0].File }) {
		t.Errorf("after Name…: %+v", got)
	}
	// From the viewer, This is… on one face.
	box := v.r.facesIn(t, c.FileID(members[1].File))[0].Box()
	must(t, NewTagService(v.r.core).SetFace(members[1].File, int64(v.anna), api.FaceBox(box), string(c.FaceYes)))
	if got := v.hiddenStored(t); len(got) != 1 {
		t.Errorf("after This is…: %+v", got)
	}
}
