package merge

import (
	"slices"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The kind of an incoming name (ADR 0049 §5): stated by its source, or
// guessed for a bare name, with the reason; and the series proposed with a
// character (§4, §8).

// readArtists reads the file's stated artists: a key that joins known
// artists with " and " is each of them, and a bare name with a stated
// artist's key is read as that artist (rule 1), not proposed again as a
// general name.
func (v *Vocabulary) readArtists(obs []observation) []observation {
	out := make([]observation, 0, len(obs))
	artists := map[string]bool{}
	for _, o := range obs {
		if o.kind != c.TagArtist || o.Stated != c.TagArtist {
			out = append(out, o)
			continue
		}
		key := tagkey.Alias(o.Text)
		parts := v.artistParts(key)
		if len(parts) == 0 {
			artists[key] = true
			out = append(out, o)
			continue
		}
		for _, p := range parts {
			one := o
			one.Text = p
			artists[p] = true
			out = append(out, one)
		}
	}
	for i, o := range out {
		if o.kind == "" && !o.split && o.tag == 0 && artists[tagkey.Alias(o.Text)] {
			out[i].kind = c.TagArtist
		}
	}
	return out
}

// photo says whether the file is a photo: its medium or subject, suggested
// here or confirmed by the owner, is photo or cosplay.
func (v *Vocabulary) photo(cands []Candidate, decided []c.TagAssignment, r Rules) bool {
	for _, cand := range cands {
		if cand.Tag != 0 && cand.Confidence >= r.Suggest && isPhoto(cand.Type, cand.Key) {
			return true
		}
	}
	for _, a := range decided {
		if t, ok := v.byID[a.Tag]; ok && a.State == c.TagConfirmed && isPhoto(t.Type, tagkey.Alias(t.Name)) {
			return true
		}
	}
	return false
}

// isPhoto says whether a medium or subject of this key makes a photo.
func isPhoto(kind c.TagType, key string) bool {
	return (kind == c.TagMedium || kind == c.TagSubject) && photoKeys[key]
}

// kindOf sets a new name's kind: the one its strongest stated piece
// states, else a guess, photo saying whether the file is a photo; and a
// character's series proposed.
func (v *Vocabulary) kindOf(cand *Candidate, photo bool) {
	if kind, ok := statedKind(cand.Pieces); ok {
		cand.Type, cand.KindSource, cand.KindReason = kind, c.KindStated, ""
	} else {
		cand.Type, cand.KindReason = v.guess(*cand, photo)
		cand.KindSource = c.KindGuessed
	}
	if cand.Type == c.TagCharacter {
		cand.Series = v.newSeries(*cand)
	}
}

// statedKind is the kind the strongest piece that states one states.
func statedKind(pieces []Piece) (c.TagType, bool) {
	var kind c.TagType
	best := -1.0
	for _, p := range pieces {
		if p.Stated != "" && p.P > best {
			kind, best = p.Stated, p.P
		}
	}
	return kind, kind != ""
}

// guess is a bare new name's kind and why, the first rule that holds
// (ADR 0049 §5). Rules 1 and 2 never reach here: a bare name with a stated
// artist's key is read as that artist, and one known in one kind is that
// tag.
func (v *Vocabulary) guess(cand Candidate, photo bool) (c.TagType, c.KindRule) {
	if kind, ok := v.censusKind(cand.Key); ok {
		return kind, c.RuleCensus
	}
	if _, ok := v.seriesForm(cand.Key); ok {
		return c.TagCharacter, c.RuleNameSeries
	}
	if fromAccount(cand.Pieces) {
		if photo {
			return c.TagPerson, c.RuleAccount
		}
		return c.TagArtist, c.RuleAccount
	}
	if kind, ok := v.hints.Labels[cand.Key]; ok {
		return kind, c.RuleTagger
	}
	return c.TagGeneral, c.RuleGeneral
}

// fromAccount says whether a piece is a site's account with no role.
func fromAccount(pieces []Piece) bool {
	return slices.ContainsFunc(pieces, func(p Piece) bool { return p.From == FromAccount })
}

// newSeries are the known series proposed with a new character: the one
// its "name (series)" form names, and those a tagger's labels file names
// with it, by ID, each once.
func (v *Vocabulary) newSeries(cand Candidate) []c.TagID {
	var out []c.TagID
	if s, ok := v.seriesForm(cand.Key); ok {
		out = append(out, s.ID)
	}
	for _, p := range cand.Pieces {
		for _, name := range p.Series {
			if s, ok := v.Lookup(tagkey.Alias(name), c.TagSeries); ok {
				out = append(out, s.ID)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// proposeSeries proposes each stored series of a suggested character at
// the character's confidence (ADR 0049 §8): a series not a candidate
// becomes one, one weaker is raised.
func (v *Vocabulary) proposeSeries(cands []Candidate, r Rules) []Candidate {
	at := map[c.TagID]int{}
	for i, cand := range cands {
		if cand.Tag != 0 {
			at[cand.Tag] = i
		}
	}
	n := len(cands)
	for i := range n {
		char := cands[i]
		if char.Tag == 0 || char.Type != c.TagCharacter || char.Confidence < r.Suggest {
			continue
		}
		for _, id := range v.byID[char.Tag].Series {
			s, ok := v.byID[id]
			if !ok {
				continue
			}
			j, have := at[id]
			if !have {
				cands = append(cands, known(s))
				j = len(cands) - 1
				at[id] = j
			}
			cands[j].Pieces = append(cands[j].Pieces, seriesPieces(char)...)
			cands[j].Confidence = max(cands[j].Confidence, char.Confidence)
		}
	}
	return cands
}

// seriesPieces are a character's pieces as its series' support: from the
// series, stating nothing.
func seriesPieces(char Candidate) []Piece {
	out := make([]Piece, len(char.Pieces))
	for i, p := range char.Pieces {
		p.From, p.Stated, p.Series, p.Held = FromSeries, "", nil, ""
		out[i] = p
	}
	return out
}
