package merge

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"reflib/internal/tags/tagkey"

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
	// KindSource says whether a source stated a new name's kind or the
	// merge guessed it, KindReason the rule it guessed by; ADR 0049 §5.
	KindSource c.KindSource
	KindReason c.KindRule
	// Series are the known series proposed with a new character.
	Series []c.TagID
}

// Candidates lists every candidate of a file's evidence with its
// confidence, the most confident first, then known tags by ID and new
// names by key. It leaves nothing out: the review screen explains an item
// with it ("Why").
func Candidates(evidence []c.Evidence, v *Vocabulary, r Rules) []Candidate {
	return candidates(evidence, nil, v, r)
}

// heldUnder is how far under the suggestion threshold a held piece is
// kept (ADR 0049 §8).
const heldUnder = 0.01

// candidates is Candidates, with the tags the owner decided on the file
// for what makes it a photo.
func candidates(evidence []c.Evidence, decided []c.TagAssignment, v *Vocabulary, r Rules) []Candidate {
	out := gather(v.readArtists(observations(evidence, r)), v, r)
	out = v.proposeSeries(out, r)
	photo := v.photo(out, decided, r)
	for i := range out {
		if out[i].Tag == 0 {
			v.kindOf(&out[i], photo)
		}
	}
	out = v.withLeftovers(out, evidence)
	slices.SortFunc(out, func(a, b Candidate) int {
		return cmp.Or(cmp.Compare(b.Confidence, a.Confidence), cmp.Compare(a.id(), b.id()))
	})
	return out
}

// gather resolves the observations into candidates, one per tag or new
// name's key, each with its confidence; a held piece is kept under the
// suggestion threshold.
func gather(obs []observation, v *Vocabulary, r Rules) []Candidate {
	byKey := map[string]*Candidate{}
	for _, o := range obs {
		for _, res := range v.resolve(o) {
			piece := o.Piece
			if res.held != "" {
				piece.Held, piece.P = res.held, min(piece.P, r.Suggest-heldUnder)
			}
			id := res.cand.id()
			if have := byKey[id]; have != nil {
				have.add(piece, o.raw)
				continue
			}
			res.cand.add(piece, o.raw)
			byKey[id] = &res.cand
		}
	}
	out := make([]Candidate, 0, len(byKey))
	for _, cand := range byKey {
		cand.Confidence = combine(cand.Pieces)
		out = append(out, *cand)
	}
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
		cand.add(o.Piece, o.raw)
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
func (cand *Candidate) add(p Piece, raw c.RawTag) {
	if cand.Tag == 0 && (len(cand.Pieces) == 0 || p.P > strongest(cand.Pieces)) {
		cand.Name = spelled(p.Text)
	}
	cand.Pieces = append(cand.Pieces, p)
	if cand.Tag == 0 && !slices.Contains(cand.Raw, raw) {
		cand.Raw = append(cand.Raw, raw)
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

// resolved is a candidate an observation gives, and why its piece is held
// under the suggestion threshold, if it is.
type resolved struct {
	cand Candidate
	held string
}

// resolve turns an observation into its candidates: the known tag of its
// key by kind family, a new name (of its stated kind, even when another
// kind has the name), or, for a Danbooru name's tag part, the known keys in
// it. A bare name a tag or alias has in two kinds gives each, held; so does
// an alias under suspicion. An ignored or empty key gives none.
func (v *Vocabulary) resolve(o observation) []resolved {
	if o.tag != 0 {
		t, ok := v.Tag(o.tag)
		if !ok || (o.checked && c.DescriptionHash(t.Description) != o.desc) {
			return nil // deleted since, or checked against another description
		}
		return []resolved{{cand: known(t)}}
	}
	if o.split {
		var out []resolved
		for _, t := range v.split(o.Text) {
			out = append(out, resolved{cand: known(t)})
		}
		return out
	}
	key := tagkey.Alias(o.Text)
	if key == "" || v.ignored[key] {
		return nil
	}
	var out []resolved
	if o.kind != "" {
		if t, byAlias, ok := v.lookup(key, o.kind); ok {
			return []resolved{{cand: Candidate{Tag: t.ID, Type: t.Type, Key: key}, held: v.heldBy(key, byAlias)}}
		}
		out = []resolved{{cand: Candidate{Type: o.kind, Key: key}}}
	} else {
		out = v.resolveBare(key)
	}
	if o.knownOnly {
		out = slices.DeleteFunc(out, func(r resolved) bool { return r.cand.Tag == 0 })
	}
	return out
}

// resolveBare is what a bare key finds: one tag, each of the tags of two
// kinds held, or a new name.
func (v *Vocabulary) resolveBare(key string) []resolved {
	all := v.anyKind(key)
	if len(all) == 0 {
		return []resolved{{cand: Candidate{Type: c.TagGeneral, Key: key}}}
	}
	out := make([]resolved, 0, len(all))
	for _, f := range all {
		held := v.heldBy(key, f.byAlias)
		if len(all) > 1 {
			held = HeldTwoKinds
		}
		out = append(out, resolved{cand: Candidate{Tag: f.tag.ID, Type: f.tag.Type, Key: key}, held: held})
	}
	return out
}

// heldBy is why a key found by an alias is held: the alias is under
// suspicion.
func (v *Vocabulary) heldBy(key string, byAlias bool) string {
	if byAlias && v.suspect[key] {
		return HeldSuspect
	}
	return ""
}

// known is the candidate of a known tag.
func known(t c.Tag) Candidate { return Candidate{Tag: t.ID, Type: t.Type, Key: tagkey.Alias(t.Name)} }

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
