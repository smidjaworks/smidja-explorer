package app

import (
	"maps"
	"slices"

	"reflib/internal/facegroups"

	c "reflib/internal/contracts"
)

// A Yes or a No of the owner's for faces, put into the census the Faces
// view reads (ADR 0070 §5): the face answered leaves the person's
// suggested at once, with nothing read from a store and no group made
// again, and every other face stays where it was. The census is copied
// before it is changed, since the view's reads hold the old one. An
// update of the groups that was reading while the answer came gets it
// too, when it swaps its census in (FaceGroups.swap). Also here: the
// persons whose suggestions are being made again.
//
// A name for faces (Name…) is put in the same way: each face is the
// person's, another person's Yes for it taken back, the person is among
// those recognised by face, and the faces leave the groups they were in;
// a group left with fewer faces than a group holds is no longer one. The
// groups themselves are made again by the job, in the background.

// faceSaid is one answer: yes or no, for the faces and a person; named is
// Name…, a Yes that takes another person's Yes for the face back.
type faceSaid struct {
	tag   c.TagID
	spots []c.FaceSpot
	yes   bool
	named bool
}

// Said puts an answer into what the view reads.
func (g *FaceGroups) Said(a faceSaid) {
	if g == nil || len(a.spots) == 0 {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.updating {
		g.said = append(g.said, a)
	}
	if g.made == nil {
		return
	}
	cen := g.made.census.copied()
	taken := a.into(cen)
	g.made = g.made.without(cen, taken)
}

// copied is the census with the sets an answer changes copied; the rest
// is shared, and never written.
func (fc *faceCensus) copied() *faceCensus {
	out := *fc
	out.person, out.waiting, out.said = maps.Clone(fc.person), maps.Clone(fc.waiting), maps.Clone(fc.said)
	out.tags, out.off = slices.Clone(fc.tags), slices.Clone(fc.off)
	return &out
}

// without is what was made on the census given, the faces taken out of
// the groups shown and hidden; a group left with fewer faces than a group
// holds is dropped, and one whose first face was taken is named by the
// first of those left. Nothing taken keeps the groups as they were.
func (m *facesMade) without(cen *faceCensus, taken map[c.FaceRef]bool) *facesMade {
	out := &facesMade{census: cen, groups: m.groups, hidden: m.hidden}
	if len(taken) == 0 {
		return out
	}
	out.groups = make([]c.FaceGroup, 0, len(m.groups))
	for _, g := range m.groups {
		if g, ok := groupWithout(g, taken); ok {
			out.groups = append(out.groups, g)
		}
	}
	out.hidden = make([]hiddenGroup, 0, len(m.hidden))
	for _, h := range m.hidden {
		if g, ok := groupWithout(h.FaceGroup, taken); ok {
			out.hidden = append(out.hidden, hiddenGroup{FaceGroup: g, since: min(h.since, g.Size)})
		}
	}
	return out
}

// groupWithout is a group without the faces taken; ok is false when fewer
// than a group's least are left.
func groupWithout(g c.FaceGroup, taken map[c.FaceRef]bool) (c.FaceGroup, bool) {
	if !slices.ContainsFunc(g.Members, func(r c.FaceRef) bool { return taken[r] }) {
		return g, true
	}
	g.Members = slices.DeleteFunc(slices.Clone(g.Members), func(r c.FaceRef) bool { return taken[r] })
	g.Size = len(g.Members)
	if g.Size < facegroups.MinSize {
		return g, false
	}
	if taken[g.Face] {
		g.Face = g.Members[0]
	}
	return g, true
}

// into puts the answer into a census no one else reads yet, and returns
// the faces it made someone's: they are free no longer. Twice is as once.
func (a faceSaid) into(fc *faceCensus) map[c.FaceRef]bool {
	answer := c.FaceNo
	if a.yes {
		answer = c.FaceYes
	}
	if a.named {
		fc.recognised(a.tag)
	}
	taken := map[c.FaceRef]bool{}
	for _, sp := range a.spots {
		ref, ok := fc.refAt(sp.File, sp.Box)
		if !ok {
			continue
		}
		fc.said[ref] = a.saidFor(fc.said[ref], answer)
		switch {
		case a.yes && fc.sayYes(ref, a.tag, a.named):
			taken[ref] = true
		case !a.yes:
			fc.sayNo(ref, a.tag)
		}
	}
	return taken
}

// saidFor is a face's answers with this one put in: a name takes another
// person's Yes back.
func (a faceSaid) saidFor(had map[c.TagID]c.FaceAnswer, answer c.FaceAnswer) map[c.TagID]c.FaceAnswer {
	said := maps.Clone(had)
	if said == nil {
		said = map[c.TagID]c.FaceAnswer{}
	}
	if a.named {
		maps.DeleteFunc(said, func(tag c.TagID, was c.FaceAnswer) bool { return tag != a.tag && was == c.FaceYes })
	}
	said[a.tag] = answer
	return said
}

// recognised puts a person named for faces among those recognised by
// face: Name… makes a person, or switches it on.
func (fc *faceCensus) recognised(tag c.TagID) {
	fc.off = slices.DeleteFunc(fc.off, func(t c.TagID) bool { return t == tag })
	if !slices.Contains(fc.tags, tag) {
		fc.tags = append(fc.tags, tag)
	}
}

// sayYes makes the face the person's, unless the owner named another for
// it and this is no name: it waits no longer, and a face of the picture
// the person's pick took without an answer is no longer the person's. It
// says whether the face is the person's.
func (fc *faceCensus) sayYes(ref c.FaceRef, tag c.TagID, named bool) bool {
	if p, held := fc.person[ref]; held && p.Said && p.Tag != tag && !named {
		return false
	}
	fc.person[ref] = personFace{Tag: tag, Said: true}
	delete(fc.waiting, ref)
	for i := range fc.found[ref.File].Faces {
		other := c.FaceRef{File: ref.File, Face: i + 1}
		if other != ref && fc.person[other] == (personFace{Tag: tag}) {
			delete(fc.person, other)
		}
	}
	return true
}

// sayNo takes the face from the person and from what waits under it.
func (fc *faceCensus) sayNo(ref c.FaceRef, tag c.TagID) {
	if p, held := fc.person[ref]; held && p.Tag == tag {
		delete(fc.person, ref)
	}
	if w, waits := fc.waiting[ref]; waits && w.Tag == tag {
		delete(fc.waiting, ref)
	}
}

// kept is what was last made for the face models, the answers since put
// in; nil when nothing was made for them.
func (g *FaceGroups) kept(m FaceModels) *facesMade {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.made != nil && g.made.census.m == m {
		return g.made
	}
	return nil
}

// begin starts an update: the answers given from now on are kept for its
// swap. It returns the persons marked so far, each with its mark.
func (g *FaceGroups) begin() map[c.TagID]int {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.updating, g.said = true, nil
	return maps.Clone(g.changing)
}

// end ends an update, swapped or failed.
func (g *FaceGroups) end() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.updating, g.said = false, nil
}

// swap replaces what the view reads by what an update made, the answers
// given while it read put in, and says whether faces wait that did not
// before. The persons marked before it began and not due when it read
// have their suggestions made again: they are no longer changing.
func (g *FaceGroups) swap(made *facesMade, marked map[c.TagID]int, due map[c.TagID]bool) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for tag, mark := range marked {
		if g.changing[tag] == mark && !due[tag] {
			delete(g.changing, tag)
		}
	}
	if made == nil {
		g.made = nil
		return false
	}
	taken := map[c.FaceRef]bool{}
	for _, a := range g.said {
		maps.Copy(taken, a.into(made.census))
	}
	made = made.without(made.census, taken)
	suggested := g.made != nil && newlyWaiting(g.made.census.waiting, made.census.waiting)
	g.made = made
	return suggested
}

// Changing marks a person whose fit was marked due: its suggestions are
// being made again until an update reads the census after the fit.
func (g *FaceGroups) Changing(tag c.TagID) {
	if g == nil {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.marks++
	g.changing[tag] = g.marks
}

// Awaited are the persons whose suggestions are being made again, by ID.
func (g *FaceGroups) Awaited() []c.TagID {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Sorted(maps.Keys(g.changing))
}
