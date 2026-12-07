package app

import (
	"context"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/faces"

	c "reflib/internal/contracts"
)

// The faces a picture's tags name (ADR 0065 §7 and §8, board 147): a
// picture confirmed for a tag recognised by face has, where the pick of
// the tag's examples takes one of its faces without the owner's answer,
// that face shown as the person. It is the pick the rule is fitted from
// (faces.Pick, FaceMatch.gather) and nothing of it is stored: the tag
// off the picture, and the face is no one's again.

// takenFaces are the tags the file's faces are taken for, by the face's
// number: for each tag recognised by face and confirmed on the file, the
// face its pick takes as an example without an answer of the owner's. A
// face two tags take is the one's whose match scores it higher, then the
// one's with the lower ID.
func (k *Core) takenFaces(ctx context.Context, m FaceModels, file c.FileID, ff c.FileFaces, answers []c.TagFace, r fileRead) (map[int]c.TagID, error) {
	if k.FaceMatch == nil || m.Recogniser == "" || len(r.confirmed) == 0 {
		return nil, nil
	}
	vocab, err := k.vocabulary(ctx)
	if err != nil {
		return nil, err
	}
	one := readFaces{found: map[c.FileID]c.FileFaces{file: ff}, vecs: map[c.FileID][]c.ViewVector{file: r.vecs}}
	out := map[int]c.TagID{}
	for _, tag := range r.confirmed {
		if !byFace(vocab[tag]) {
			continue
		}
		said := slices.DeleteFunc(slices.Clone(answers), func(a c.TagFace) bool { return a.Tag != tag })
		number, err := k.FaceMatch.takenIn(ctx, m, tag, file, one, said)
		if err != nil {
			return nil, err
		}
		box, ok := boxIn(ff)(number)
		if held, had := out[number]; ok && (!had || r.scoreOf(tag, box) > r.scoreOf(held, box)) {
			out[number] = tag
		}
	}
	return out, nil
}

// scoreOf is the match's score of a tag for the file's face of the box,
// 0 when its match on the file is another face or none.
func (r fileRead) scoreOf(tag c.TagID, box c.FaceBox) float64 {
	if hit, ok := r.matched[tag]; ok && hit.Box.SameFace(box) {
		return hit.P
	}
	return 0
}

// takenIn is the number of the file's face the tag's pick takes as an
// example without the owner's answer, 0 for none. The picture alone says
// it when the owner answered for it or it has one face left; one with
// several is answered by the pick over all the tag's pictures (picked).
func (f *FaceMatch) takenIn(ctx context.Context, m FaceModels, tag c.TagID, file c.FileID, one readFaces, said []c.TagFace) (int, error) {
	p, numbers, _ := one.picture(file, said)
	alone := faces.Pick([]faces.Picture{p})
	for _, t := range alone.Examples {
		if !saidYes(p, t.Face) {
			return numbers[t.Face], nil
		}
	}
	if alone.Why[0] != faces.Waiting {
		return 0, nil
	}
	of, err := f.picked(ctx, m, tag)
	return of[file], err
}

// picked are the faces a tag's pick takes without the owner's answer, by
// file: those of its last fit, kept in memory, while the tag is not due;
// else, and for a tag not fitted since the start, its pictures are
// gathered as a fit gathers them, which reads the faces and vectors of
// the tag's confirmed and rejected pictures and no other.
func (f *FaceMatch) picked(ctx context.Context, m FaceModels, tag c.TagID) (map[c.FileID]int, error) {
	tickets, err := f.lib.ClassifierDue(ctx, dueAtMost)
	if err != nil {
		return nil, err
	}
	due := slices.ContainsFunc(tickets, func(tk c.ClassifierTicket) bool { return tk.Tag == tag })
	of, at, ok := f.picks.get(m, tag)
	if ok && !due {
		return of, nil
	}
	g, err := f.gather(ctx, m, tag)
	if err != nil {
		return nil, err
	}
	of = g.unsaid()
	if !due {
		f.picks.keepAt(m, tag, of, at)
	}
	return of, nil
}

// unsaid are the example faces the owner did not answer for, each
// picture's by its file: the face's number.
func (g gathered) unsaid() map[c.FileID]int {
	out := map[c.FileID]int{}
	for _, t := range g.picked.Examples {
		if !saidYes(g.pictures[t.Picture], t.Face) {
			out[g.confirmed[t.Picture]] = g.numbers[t.Picture][t.Face]
		}
	}
	return out
}

// heldPicks keeps, for the face models named, what each tag's last pick
// took without an answer (gathered.unsaid): a number for each of the
// tag's confirmed pictures at most. The zero value holds none. A tag's
// count rises with each pick kept or dropped, so a pick gathered for a
// read is not kept over a newer fit's.
type heldPicks struct {
	mu     sync.Mutex
	models string
	of     map[c.TagID]map[c.FileID]int
	count  map[c.TagID]int
}

// under drops what is held for other face models; call it locked.
func (h *heldPicks) under(m FaceModels) {
	if want := m.Recogniser + "|" + m.Detector; h.models != want || h.of == nil {
		h.models, h.of = want, map[c.TagID]map[c.FileID]int{}
	}
	if h.count == nil {
		h.count = map[c.TagID]int{}
	}
}

// get is the tag's pick held and the tag's count now.
func (h *heldPicks) get(m FaceModels, tag c.TagID) (map[c.FileID]int, int, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.under(m)
	of, ok := h.of[tag]
	return of, h.count[tag], ok
}

// keep holds a fit's pick for the tag; nil drops what is held.
func (h *heldPicks) keep(m FaceModels, tag c.TagID, of map[c.FileID]int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.under(m)
	h.count[tag]++
	if of == nil {
		delete(h.of, tag)
		return
	}
	h.of[tag] = of
}

// keepAt holds a pick gathered for a read, unless the tag was fitted or
// dropped since the count at was read.
func (h *heldPicks) keepAt(m FaceModels, tag c.TagID, of map[c.FileID]int, at int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.under(m)
	if h.count[tag] == at {
		h.of[tag] = of
	}
}

// forget drops every pick held: tickets were cleared without a fit.
func (h *heldPicks) forget() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.models, h.of = "", nil
	for tag := range h.count {
		h.count[tag]++
	}
}

// forgetPicks drops the picks kept, when there is a match to keep them.
func (f *FaceMatch) forgetPicks() {
	if f != nil {
		f.picks.forget()
	}
}

// takenFor is the tag a face is shown as taken for: none for a face the
// owner said is a person, whose answer names it.
func takenFor(taken map[int]c.TagID, number int, answers []api.FaceAnswer) int64 {
	if slices.ContainsFunc(answers, func(a api.FaceAnswer) bool { return a.Answer == string(c.FaceYes) }) {
		return 0
	}
	return int64(taken[number])
}
