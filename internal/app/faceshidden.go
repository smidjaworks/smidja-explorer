package app

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Hiding a group of strangers (ADR 0070 §4, board 151's section 13): the
// owner's answer about the grouping only. Each face of the group is kept
// by its picture and box (face_hidden); when the groups are made again, a
// group with half or more of its faces hidden is hidden, and the faces
// that fell into it since are hidden with it. A hidden group leaves the
// list and the count of faces to name (People's badge); Show again takes
// the answer back for all its faces. Nothing here is read by the recogniser or a person's
// rule: the groups are made as before, and only shown apart.

// hiddenGroup is a group hidden, with how many of its faces came since:
// those in it with no answer of their own.
type hiddenGroup struct {
	c.FaceGroup
	since int
}

// faceHiddenReader is what the split reads of the library.
type faceHiddenReader interface {
	FacesHidden(ctx context.Context) ([]c.FaceSpot, error)
}

// splitHidden parts the groups into those shown and those hidden, by the
// faces the owner hid.
func splitHidden(ctx context.Context, lib faceHiddenReader, cen *faceCensus, groups []c.FaceGroup) ([]c.FaceGroup, []hiddenGroup, error) {
	spots, err := lib.FacesHidden(ctx)
	if err != nil {
		return nil, nil, err
	}
	hid := map[c.FaceRef]bool{}
	for _, s := range spots {
		if ref, ok := cen.refAt(s.File, s.Box); ok {
			hid[ref] = true
		}
	}
	shown, hidden := []c.FaceGroup{}, []hiddenGroup{}
	for _, g := range groups {
		n := 0
		for _, f := range g.Members {
			if hid[f] {
				n++
			}
		}
		if n > 0 && 2*n >= len(g.Members) {
			hidden = append(hidden, hiddenGroup{FaceGroup: g, since: len(g.Members) - n})
		} else {
			shown = append(shown, g)
		}
	}
	return shown, hidden, nil
}

// hiddenGroupOf is the hidden group a representative names.
func (m *facesMade) hiddenGroupOf(rep c.FaceRef) (c.FaceGroup, bool) {
	at := slices.IndexFunc(m.hidden, func(g hiddenGroup) bool { return g.Face == rep })
	if at < 0 {
		return c.FaceGroup{}, false
	}
	return m.hidden[at].FaceGroup, true
}

// shownGroupOf is the group shown a representative names.
func (m *facesMade) shownGroupOf(rep c.FaceRef) (c.FaceGroup, bool) {
	at := slices.IndexFunc(m.groups, func(g c.FaceGroup) bool { return g.Face == rep })
	if at < 0 {
		return c.FaceGroup{}, false
	}
	return m.groups[at], true
}

func errGroupGone() error {
	return fail(api.APINotFound, api.ReasonFaceGone, "This group is no longer among those made", nil)
}

// Hide hides a group of strangers (FacesAPI.Hide).
func (s *FacesService) Hide(group api.FaceRef) (int, error) {
	return s.core.hideOrShow(group, true)
}

// Show shows a hidden group again (FacesAPI.Show).
func (s *FacesService) Show(group api.FaceRef) (int, error) {
	return s.core.hideOrShow(group, false)
}

// hideOrShow writes the answer for every face of the group, in one step,
// and makes the groups again at once.
func (k *Core) hideOrShow(group api.FaceRef, hide bool) (int, error) {
	ctx := context.Background()
	sets, _, err := k.faceSets(ctx)
	if err != nil {
		return 0, err
	}
	if sets == nil {
		return 0, errNoFaceModels()
	}
	of := sets.hiddenGroupOf
	if hide {
		of = sets.shownGroupOf
	}
	g, ok := of(faceRefOf(group))
	if !ok {
		return 0, errGroupGone()
	}
	spots, err := sets.whole.census.spots(conv.Map(sets.wholeGroup(g).Members, faceRefDTO))
	if err != nil {
		return 0, err
	}
	action, write := "faces.show", k.Lib.ClearFacesHidden
	if hide {
		action, write = "faces.hide", k.Lib.SetFacesHidden
	}
	err = k.InStep(ctx, stepOf(action, g.Size), func(step c.StepID) error {
		return faceError(write(ctx, step, spots), c.Tag{})
	})
	if err != nil {
		return 0, err
	}
	logError("faces: the groups after an answer", k.FaceGroups.Regroup(ctx))
	return g.Size, nil
}

// unhide takes the faces named out of the faces hidden, in the step of
// the name: a hidden face named leaves its hidden group.
func (k *Core) unhide(ctx context.Context, step c.StepID, spots []c.FaceSpot) error {
	return storeError(k.Lib.ClearFacesHidden(ctx, step, spots), errFileUnknown())
}
