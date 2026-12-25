package app

import (
	"maps"
	"slices"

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

// faceSaid is one answer: yes or no, for the faces and a person.
type faceSaid struct {
	tag   c.TagID
	spots []c.FaceSpot
	yes   bool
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
	a.into(cen)
	g.made = &facesMade{census: cen, groups: g.made.groups, hidden: g.made.hidden}
}

// copied is the census with the sets an answer changes copied; the rest
// is shared, and never written.
func (fc *faceCensus) copied() *faceCensus {
	out := *fc
	out.person, out.waiting, out.said = maps.Clone(fc.person), maps.Clone(fc.waiting), maps.Clone(fc.said)
	return &out
}

// into puts the answer into a census no one else reads yet. Twice is as
// once.
func (a faceSaid) into(fc *faceCensus) {
	answer := c.FaceNo
	if a.yes {
		answer = c.FaceYes
	}
	for _, sp := range a.spots {
		ref, ok := fc.refAt(sp.File, sp.Box)
		if !ok {
			continue
		}
		said := maps.Clone(fc.said[ref])
		if said == nil {
			said = map[c.TagID]c.FaceAnswer{}
		}
		if a.yes { // a face is one person's: another's Yes was taken back
			maps.DeleteFunc(said, func(_ c.TagID, was c.FaceAnswer) bool { return was == c.FaceYes })
		}
		said[a.tag] = answer
		fc.said[ref] = said
		if a.yes {
			fc.sayYes(ref, a.tag)
		} else {
			fc.sayNo(ref, a.tag)
		}
	}
}

// sayYes makes the face the person's, whoever had it: it waits no longer,
// and a face of the picture the person's pick took without an answer is no
// longer the person's.
func (fc *faceCensus) sayYes(ref c.FaceRef, tag c.TagID) {
	fc.person[ref] = personFace{Tag: tag, Said: true}
	delete(fc.waiting, ref)
	for i := range fc.found[ref.File].Faces {
		other := c.FaceRef{File: ref.File, Face: i + 1}
		if other != ref && fc.person[other] == (personFace{Tag: tag}) {
			delete(fc.person, other)
		}
	}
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
	for _, a := range g.said {
		a.into(made.census)
	}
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
