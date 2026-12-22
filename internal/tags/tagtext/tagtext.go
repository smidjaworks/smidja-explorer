// Package tagtext matches the library's tags against a picture's
// description (ADR 0036, board 111): a tag's passage, which the text model
// embeds, the phrases its words are found by, and the ranking of the tags'
// vectors against a description's. It is pure.
//
// The job is internal/app/captionmatch*.go.
package tagtext

import (
	"maps"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"reflib/internal/tags/tagkey"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// Version is the version of the passage and the words: when it changes,
// every tag is read again and every description matched again.
const Version = 1

// Passage is what the text model reads of a tag: its name, its other names
// in brackets, then its description after a colon when it has one.
func Passage(name string, aliases []string, description string) string {
	s := name
	if len(aliases) > 0 {
		s += " (" + strings.Join(aliases, ", ") + ")"
	}
	if d := strings.TrimSpace(description); d != "" {
		s += ": " + d
	}
	return s
}

// Phrases are the phrases a tag's words are found by: its name, its other
// names and the phrases quoted in its description (straight or curly
// quotes), each once, in that order; a phrase without a word is left out.
func Phrases(name string, aliases []string, description string) []string {
	var out []string
	for _, p := range append(append([]string{name}, aliases...), quoted(description)...) {
		p = strings.TrimSpace(p)
		if len(words(p)) > 0 && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// quoted are the texts between quotes in a description.
func quoted(text string) []string {
	text = strings.NewReplacer("“", `"`, "”", `"`).Replace(text)
	parts := strings.Split(text, `"`)
	var out []string
	for i := 1; i < len(parts)-1; i += 2 {
		out = append(out, parts[i])
	}
	return out
}

// word is a word of a text, folded as search folds it and without a
// plural s, and where it is in the text, in bytes.
type word struct {
	key        string
	start, end int
}

// words are a text's words: runs of letters and digits.
func words(text string) []word {
	var out []word
	start := -1
	for i, r := range text + " " {
		inside := unicode.IsLetter(r) || unicode.IsDigit(r)
		switch {
		case inside && start < 0:
			start = i
		case !inside && start >= 0:
			out = append(out, word{key: keyOf(text[start:i]), start: start, end: i})
			start = -1
		}
	}
	return out
}

// keyOf is a word folded, a plural s taken off a word of four letters or
// more: "plates" finds "plate".
func keyOf(w string) string {
	k := tagkey.Fold(w)
	if utf8.RuneCountInString(k) > 3 && strings.HasSuffix(k, "s") && !strings.HasSuffix(k, "ss") {
		return k[:len(k)-1]
	}
	return k
}

// Span is where a phrase was found in a text, in bytes.
type Span struct{ Start, End int }

// Hit is a tag whose phrase a text has, and where.
type Hit struct {
	Tag  c.TagID
	Span Span
}

// Words finds the tags' phrases in descriptions as whole words in order.
// It does not read a negation: "there is no fog" has fog.
type Words struct {
	byFirst map[string][]phrase
}

// phrase is a tag's phrase as words.
type phrase struct {
	tag  c.TagID
	keys []string
}

// NewWords is the finder of the tags' phrases, by tag.
func NewWords(phrases map[c.TagID][]string) *Words {
	w := &Words{byFirst: map[string][]phrase{}}
	for _, tag := range slices.Sorted(maps.Keys(phrases)) {
		for _, p := range phrases[tag] {
			ws := words(p)
			if len(ws) == 0 {
				continue
			}
			keys := make([]string, len(ws))
			for i, x := range ws {
				keys[i] = x.key
			}
			w.byFirst[keys[0]] = append(w.byFirst[keys[0]], phrase{tag: tag, keys: keys})
		}
	}
	return w
}

// Find lists every place a tag's phrase is in the text, in the order of
// the text, a tag's longer phrase first where two start at one word.
func (w *Words) Find(text string) []Hit {
	ws := words(text)
	var out []Hit
	for i, x := range ws {
		for _, p := range w.byFirst[x.key] {
			if i+len(p.keys) <= len(ws) && sameKeys(ws[i:i+len(p.keys)], p.keys) {
				out = append(out, Hit{Tag: p.tag, Span: Span{x.start, ws[i+len(p.keys)-1].end}})
			}
		}
	}
	return out
}

// Tags are the tags whose phrase the text has, each once, by ID.
func (w *Words) Tags(text string) []c.TagID {
	var out []c.TagID
	for _, h := range w.Find(text) {
		if !slices.Contains(out, h.Tag) {
			out = append(out, h.Tag)
		}
	}
	slices.Sort(out)
	return out
}

// sameKeys says whether the words are the phrase's.
func sameKeys(ws []word, keys []string) bool {
	for i, k := range keys {
		if ws[i].key != k {
			return false
		}
	}
	return true
}

// Scored is a tag and its estimate against a description, 0 to 1.
type Scored struct {
	Tag      c.TagID
	Estimate float64
}

// Rank are the tags whose vectors are nearest a description's, best
// first, at most top, each at floor or more by estimate (the text model's
// calibration of a cosine); of two alike, the one listed first.
func Rank(desc []float32, tags []c.TagVector, top int, floor float64, estimate func(cosine float64) float64) []Scored {
	out := make([]Scored, 0, top+1)
	for _, t := range tags {
		e := estimate(float64(vectors.Dot32(desc, t.Vec)))
		if e < floor || top <= 0 || (len(out) == top && e <= out[top-1].Estimate) {
			continue
		}
		at := slices.IndexFunc(out, func(s Scored) bool { return s.Estimate < e })
		if at < 0 {
			at = len(out)
		}
		out = slices.Insert(out, at, Scored{Tag: t.Tag, Estimate: e})
		out = out[:min(len(out), top)]
	}
	return out
}
