package merge

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// Candidate is a tag, or a new name, the evidence of a file points at,
// with its confidence and the pieces that support it.
type Candidate struct {
	Tag        c.TagID   // 0 for a new name
	Type       c.TagType // the tag's kind, or the one proposed for a new name
	Key        string    // the name's key (tagkey.Alias)
	Name       string    // a new name as it was found
	Confidence float64
	Pieces     []Piece
	Raw        []c.RawTag // the raw tags of a new name
}

// Candidates lists every candidate of a file's evidence with its
// confidence, the most confident first, then known tags by ID and new
// names by key. It leaves nothing out: the review screen explains an item
// with it ("Why").
func Candidates(evidence []c.Evidence, v *Vocabulary, r Rules) []Candidate {
	byKey := map[string]*Candidate{}
	for _, o := range observations(evidence, r) {
		for _, cand := range v.resolve(o) {
			id := cand.id()
			if have := byKey[id]; have != nil {
				have.add(o)
				continue
			}
			cand.add(o)
			byKey[id] = &cand
		}
	}
	out := make([]Candidate, 0, len(byKey))
	for _, cand := range byKey {
		cand.Confidence = combine(cand.Pieces)
		out = append(out, *cand)
	}
	slices.SortFunc(out, func(a, b Candidate) int {
		return cmp.Or(cmp.Compare(b.Confidence, a.Confidence), cmp.Compare(a.id(), b.id()))
	})
	return out
}

// Ignored lists the names of a file's evidence the merge drops as
// ignored, each once, by key, spelled as the strongest piece has it, with
// their pieces; their confidence is 0. The tags a Danbooru name carries are
// left out: only known ones are read of it.
func Ignored(evidence []c.Evidence, v *Vocabulary, r Rules) []Candidate {
	byKey := map[string]*Candidate{}
	for _, o := range observations(evidence, r) {
		key := tagkey.Alias(o.Text)
		if o.split || key == "" || !v.ignored[key] {
			continue
		}
		cand := byKey[key]
		if cand == nil {
			cand = &Candidate{Key: key}
			byKey[key] = cand
		}
		cand.add(o)
	}
	out := make([]Candidate, 0, len(byKey))
	for _, cand := range byKey {
		out = append(out, *cand)
	}
	slices.SortFunc(out, func(a, b Candidate) int { return cmp.Compare(a.Key, b.Key) })
	return out
}

// id tells candidates apart: a known tag by ID, a new name by key.
func (cand Candidate) id() string {
	if cand.Tag != 0 {
		return c.ReviewKey([]c.TagID{cand.Tag})
	}
	return "n:" + cand.Key
}

// add takes a piece in, and a new name's raw tag and spelling: the one
// of the strongest piece.
func (cand *Candidate) add(o observation) {
	if cand.Tag == 0 && (len(cand.Pieces) == 0 || o.P > strongest(cand.Pieces)) {
		cand.Name = spelled(o.Text)
	}
	cand.Pieces = append(cand.Pieces, o.Piece)
	if cand.Tag == 0 && !slices.Contains(cand.Raw, o.raw) {
		cand.Raw = append(cand.Raw, o.raw)
	}
}

// strongest is the most a piece gives.
func strongest(pieces []Piece) float64 {
	best := 0.0
	for _, p := range pieces {
		best = max(best, p.P)
	}
	return best
}

// spelled is a name as found, for a tag made of it: without a leading
// '#', '_' as a space, one space between words.
func spelled(text string) string {
	text = strings.TrimPrefix(strings.TrimSpace(text), "#")
	return strings.Join(strings.Fields(strings.ReplaceAll(text, "_", " ")), " ")
}

// resolve turns an observation into its candidates: the known tag of its
// key, a new name, or, for a Danbooru name's tag part, the known keys in
// it. An ignored or empty key gives none.
func (v *Vocabulary) resolve(o observation) []Candidate {
	if o.tag != 0 {
		t, ok := v.Tag(o.tag)
		if !ok {
			return nil // deleted since
		}
		return []Candidate{{Tag: t.ID, Type: t.Type, Key: tagkey.Alias(t.Name)}}
	}
	if o.split {
		var out []Candidate
		for _, t := range v.split(o.Text) {
			out = append(out, Candidate{Tag: t.ID, Type: t.Type, Key: tagkey.Alias(t.Name)})
		}
		return out
	}
	key := tagkey.Alias(o.Text)
	if key == "" || v.ignored[key] {
		return nil
	}
	if t, ok := v.Lookup(key, o.kind); ok {
		return []Candidate{{Tag: t.ID, Type: t.Type, Key: key}}
	}
	kind := o.kind
	if kind == "" {
		kind = c.TagGeneral
	}
	return []Candidate{{Type: kind, Key: key}}
}

// producerModel tells producers apart: a producer and, for a model's
// evidence, its model. Two taggers are two producers (ADR 0047 §8).
type producerModel struct {
	producer string
	model    string
}

// combine is a candidate's confidence: each producer's strongest piece,
// a producer being a producer and model; noisy-OR within a rank, capped;
// noisy-OR across the ranks, at most maxConfidence (ADR 0045 §2).
func combine(pieces []Piece) float64 {
	best := map[producerModel]float64{}
	for _, p := range pieces {
		k := producerModel{p.Producer, p.Model}
		best[k] = max(best[k], p.P)
	}
	miss := map[int]float64{}
	for _, producer := range slices.SortedFunc(maps.Keys(best), func(a, b producerModel) int {
		return cmp.Or(cmp.Compare(a.producer, b.producer), cmp.Compare(a.model, b.model))
	}) {
		rank := trusts[producer.producer].rank
		if _, ok := miss[rank]; !ok {
			miss[rank] = 1
		}
		miss[rank] *= 1 - best[producer]
	}
	all := 1.0
	for _, rank := range slices.Sorted(maps.Keys(miss)) {
		all *= 1 - min(caps[rank], 1-miss[rank])
	}
	return min(maxConfidence, 1-all)
}

// producers are the producers of a candidate's pieces, sorted, each once.
func (cand Candidate) producers() []string {
	out := make([]string, 0, len(cand.Pieces))
	for _, p := range cand.Pieces {
		out = append(out, p.Producer)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// assignment is a candidate as a suggested tag.
func (cand Candidate) assignment() c.TagAssignment {
	return c.TagAssignment{
		Tag: cand.Tag, State: c.TagSuggested, Confidence: float32(cand.Confidence), Producers: cand.producers(),
	}
}
