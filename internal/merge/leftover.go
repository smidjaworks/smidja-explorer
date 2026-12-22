package merge

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The description model's answers (ADR 0036, 0012 step 3): the matcher's
// yes to a described tag, and the leftover resolver's choice of a known
// tag for a new name. Both are rank 6, at their trust; a no and a choice
// of none write nothing against a tag.

// checkedTags are the matcher's yes answers, each with the hash of the
// description it was checked against: it counts only while the tag's
// description is the same.
func checkedTags(e c.Evidence) []observation {
	var ts c.TagScores
	if json.Unmarshal(e.Payload, &ts) != nil || len(ts.Scores) != len(ts.Tags) || len(ts.Descs) != len(ts.Tags) {
		return nil
	}
	p := trusts[c.ProducerMatcher].p
	var out []observation
	for i, tag := range ts.Tags {
		if ts.Scores[i] == 0 {
			continue
		}
		score := float64(ts.Scores[i]) / 1000
		out = append(out, observation{
			Piece: Piece{Producer: e.Producer, Model: e.Model, From: FromChecked, P: p * score, Raw: score},
			tag:   tag, desc: ts.Descs[i], checked: true,
		})
	}
	return out
}

// pick is a new name's key and the tag the resolver chose for it.
type pick struct {
	key string
	tag c.TagID
}

// picks are the resolver's choices in a row of its evidence; nothing for
// any other row.
func picks(e c.Evidence) []pick {
	if e.Producer != c.ProducerResolver || e.Kind != c.EvidenceResolved {
		return nil
	}
	var r c.Resolved
	if json.Unmarshal(e.Payload, &r) != nil || len(r.Keys) != len(r.Tags) {
		return nil
	}
	var out []pick
	for i, key := range r.Keys {
		if r.Tags[i] != 0 {
			out = append(out, pick{key: key, tag: r.Tags[i]})
		}
	}
	return out
}

// Answered are the keys the resolver was asked on a file, by any model.
func Answered(evidence []c.Evidence) map[string]bool {
	out := map[string]bool{}
	for _, e := range evidence {
		if e.Producer != c.ProducerResolver || e.Kind != c.EvidenceResolved {
			continue
		}
		var r c.Resolved
		if json.Unmarshal(e.Payload, &r) == nil {
			for _, key := range r.Keys {
				out[key] = true
			}
		}
	}
	return out
}

// Unanswered says whether a file's merge left a new name the resolver
// has not been asked about: the file is due for it.
func Unanswered(evidence []c.Evidence, review []c.ReviewItem) bool {
	answered := Answered(evidence)
	for _, it := range review {
		if it.Kind == c.ReviewUnresolved && !answered[it.Key] {
			return true
		}
	}
	return false
}

// MayBe says whether a new name of a kind may be a tag of another: a
// stated kind only one of its family (ADR 0049 §8), a guessed one any.
func MayBe(kind c.TagType, source c.KindSource, tagKind c.TagType) bool {
	return source != c.KindStated || SameFamily(kind, tagKind)
}

// withLeftovers adds the resolver's choices to the candidates: a choice
// counts while its key is still a new name of the file, for a known tag
// the name may be, at the resolver's trust times the name's confidence.
func (v *Vocabulary) withLeftovers(cands []Candidate, evidence []c.Evidence) []Candidate {
	names := map[string]Candidate{}
	at := map[c.TagID]int{}
	for i, cand := range cands {
		if cand.Tag == 0 {
			names[cand.Key] = cand
		} else {
			at[cand.Tag] = i
		}
	}
	if len(names) == 0 {
		return cands
	}
	touched := map[int]bool{}
	for _, e := range evidence {
		for _, p := range picks(e) {
			name, ok := names[p.key]
			t, isTag := v.Tag(p.tag)
			if !ok || !isTag || !MayBe(name.Type, name.KindSource, t.Type) {
				continue
			}
			i, have := at[t.ID]
			if !have {
				cands, i = append(cands, known(t)), len(cands)
				at[t.ID] = i
			}
			from := strongestPiece(name.Pieces)
			cands[i].Pieces = append(cands[i].Pieces, Piece{
				Producer: c.ProducerResolver, Model: e.Model, From: FromResolved, Text: cmp.Or(from.Text, name.Name),
				P: trusts[c.ProducerResolver].p * name.Confidence, Raw: name.Confidence,
				Source: from.Producer, Format: from.Format,
			})
			touched[i] = true
		}
	}
	for i := range touched {
		cands[i].Confidence = combine(cands[i].Pieces)
	}
	return cands
}

// strongestPiece is the piece that counts most, the first on a tie; the zero
// piece for none.
func strongestPiece(pieces []Piece) Piece {
	var out Piece
	for _, p := range pieces {
		if p.P > out.P {
			out = p
		}
	}
	return out
}

// Alike finds the known tags a new name may be (the resolver's candidate
// list): those sharing a word of its key with their name or an other name,
// or whose key is the same without its spaces and marks. Make it once for
// many files with Vocabulary.Alike.
type Alike struct {
	v        *Vocabulary
	words    map[string][]c.TagID
	squashed map[string][]c.TagID
	surfaces map[c.TagID][]string // the keys of each tag's name and other names
}

// Alike indexes the vocabulary's names and other names by their words.
func (v *Vocabulary) Alike() *Alike {
	a := &Alike{v: v, words: map[string][]c.TagID{}, squashed: map[string][]c.TagID{}, surfaces: map[c.TagID][]string{}}
	for _, id := range slices.Sorted(maps.Keys(v.byID)) {
		a.add(id, tagkey.Alias(v.byID[id].Name))
	}
	for _, text := range slices.Sorted(maps.Keys(v.aliases)) {
		if _, ok := v.byID[v.aliases[text]]; ok {
			a.add(v.aliases[text], text)
		}
	}
	return a
}

// add indexes one key of a tag.
func (a *Alike) add(id c.TagID, key string) {
	a.surfaces[id] = append(a.surfaces[id], key)
	for _, w := range wordsOf(key) {
		if !slices.Contains(a.words[w], id) {
			a.words[w] = append(a.words[w], id)
		}
	}
	sq := squashKey(key)
	if sq != "" && !slices.Contains(a.squashed[sq], id) {
		a.squashed[sq] = append(a.squashed[sq], id)
	}
}

// Leftovers are a file's new names not answered yet, in the items'
// order: those with candidates to ask about, and the keys of those with
// none, which have nothing to choose from and are answered none.
func (a *Alike) Leftovers(items []c.ReviewItem, answered map[string]bool) (ask []c.Leftover, none []string) {
	for _, it := range items {
		if it.Kind != c.ReviewUnresolved || answered[it.Key] {
			continue
		}
		name := it.Key
		if it.Proposed != nil && it.Proposed.Name != "" {
			name = it.Proposed.Name
		}
		if cands := a.Candidates(it.Key, it.Type, it.KindSource); len(cands) > 0 {
			ask = append(ask, c.Leftover{Key: it.Key, Name: name, Kind: it.Type, Candidates: cands})
		} else {
			none = append(none, it.Key)
		}
	}
	return ask, none
}

// Candidates are the tags a name of this key and kind may be, the most
// alike first, then by ID, at most c.MaxLeftoverCandidates.
func (a *Alike) Candidates(key string, kind c.TagType, source c.KindSource) []c.Tag {
	words := wordsOf(key)
	score := map[c.TagID]float64{}
	for _, w := range words {
		for _, id := range a.words[w] {
			score[id] = max(score[id], a.overlap(id, words))
		}
	}
	for _, id := range a.squashed[squashKey(key)] {
		score[id] = 2 // the same name, spelled with other spaces and marks
	}
	var out []c.Tag
	for id := range score {
		if t := a.v.byID[id]; MayBe(kind, source, t.Type) && tagkey.Alias(t.Name) != key {
			out = append(out, t)
		}
	}
	slices.SortFunc(out, func(x, y c.Tag) int {
		return cmp.Or(cmp.Compare(score[y.ID], score[x.ID]), cmp.Compare(x.ID, y.ID))
	})
	return out[:min(len(out), c.MaxLeftoverCandidates)]
}

// overlap is how alike a tag's best key is to the words: the words they
// share over the words of both.
func (a *Alike) overlap(id c.TagID, words []string) float64 {
	best := 0.0
	for _, key := range a.surfaces[id] {
		theirs := wordsOf(key)
		shared := 0
		for _, w := range words {
			if slices.Contains(theirs, w) {
				shared++
			}
		}
		if all := len(words) + len(theirs) - shared; all > 0 {
			best = max(best, float64(shared)/float64(all))
		}
	}
	return best
}

// stopWords are too common to make two names alike.
var stopWords = map[string]bool{"the": true, "and": true, "with": true, "for": true, "from": true}

// wordsOf are the words of a key that can make two names alike: of three
// letters or more, or of any letter outside ASCII (a Japanese name is one
// word); each once.
func wordsOf(key string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(key, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }) {
		if stopWords[w] || slices.Contains(out, w) {
			continue
		}
		if utf8.RuneCountInString(w) >= 3 || strings.IndexFunc(w, func(r rune) bool { return r > unicode.MaxASCII }) >= 0 {
			out = append(out, w)
		}
	}
	return out
}

// squashKey is a key without its spaces and marks.
func squashKey(key string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			return r
		}
		return -1
	}, key)
}
