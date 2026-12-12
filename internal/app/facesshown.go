package app

import (
	"context"
	"maps"
	"slices"

	c "reflib/internal/contracts"
)

// The Faces view while files marked NSFW are hidden (ADR 0079): the census
// and the groups are made of every picture, and the view reads them
// without the hidden ones. A group with fewer than two faces left is not
// shown: its face is among those in no group. A group whose face is hidden
// is named by the first of those shown.

// shownMade is what was made without the pictures hidden now.
func (k *Core) shownMade(ctx context.Context, made *facesMade) (*facesMade, error) {
	hidden, err := k.HiddenFiles(ctx, made.census.files)
	if err != nil || len(hidden) == 0 {
		return made, err
	}
	out := &facesMade{census: made.census.without(hidden), groups: []c.FaceGroup{}, hidden: []hiddenGroup{}}
	for _, g := range made.groups {
		if g, ok := shownFaceGroup(g, hidden); ok {
			out.groups = append(out.groups, g)
		}
	}
	for _, h := range made.hidden {
		if g, ok := shownFaceGroup(h.FaceGroup, hidden); ok {
			out.hidden = append(out.hidden, hiddenGroup{FaceGroup: g, since: min(h.since, g.Size)})
		}
	}
	return out, nil
}

// without is the census without some pictures: their faces are in no set,
// and count for no person.
func (fc *faceCensus) without(files map[c.FileID]bool) *faceCensus {
	out := *fc
	out.files = slices.DeleteFunc(slices.Clone(fc.files), func(f c.FileID) bool { return files[f] })
	out.found = maps.Clone(fc.found)
	maps.DeleteFunc(out.found, func(f c.FileID, _ c.FileFaces) bool { return files[f] })
	out.person = maps.Clone(fc.person)
	maps.DeleteFunc(out.person, func(r c.FaceRef, _ personFace) bool { return files[r.File] })
	return &out
}

// shownFaceGroup is a group without the faces of hidden pictures; ok is
// false with fewer than two left.
func shownFaceGroup(g c.FaceGroup, hidden map[c.FileID]bool) (c.FaceGroup, bool) {
	g.Members = slices.DeleteFunc(slices.Clone(g.Members), func(r c.FaceRef) bool { return hidden[r.File] })
	g.Size = len(g.Members)
	if g.Size < 2 {
		return g, false
	}
	if hidden[g.Face.File] {
		g.Face = g.Members[0]
	}
	return g, true
}

// wholeGroup is a group shown with its hidden faces: who hides a group
// hides all of it.
func (s *faceSets) wholeGroup(g c.FaceGroup) c.FaceGroup {
	has := func(w c.FaceGroup) bool { return slices.Contains(w.Members, g.Face) }
	for _, w := range s.whole.groups {
		if has(w) {
			return w
		}
	}
	for _, w := range s.whole.hidden {
		if has(w.FaceGroup) {
			return w.FaceGroup
		}
	}
	return g
}
