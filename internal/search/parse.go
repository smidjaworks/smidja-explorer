package search

import (
	"slices"
	"strings"
	"unicode"

	"reflib/internal/palette"

	c "reflib/internal/contracts"
)

// The syntax of the search field (ADR 0045):
//
//	golden armor        both words
//	arm*                words starting with "arm"
//	"golden armor"      the phrase
//	-sketch             without the word
//	tag:rim_light       the tag, by name or alias, confirmed on the file
//	tag:"rim light"     the same, quoted
//	-tag:wip            without the tag
//	artist:alpha        a tag of that kind; the keys are TagKind's:
//	                    character:, series:, copyright:, person:,
//	                    cosplayer:, model:, artist:, subject:, general:,
//	                    meta:
//	medium:art          a group of media, or a medium tag (medium.go): by
//	                    the medium confirmed, or suggested or Not sure
//	                    while none is
//	site:pixiv, site:-  a site; - is "not known"
//	batch:"armor refs"  a batch by its label
//	kind:video          a kind of file, as the kind picker
//	like:"a knight"     the pictures that fit the sentence best, by meaning
//	                    (ADR 0059): the other terms narrow, it orders
//	color:#c03030       a colour of the image's palette (ADR 0057): a hex
//	                    code, # optional, three or six digits; colour: is
//	                    the same; several, or c1,c2, all of them
//	width:>=1920        a picture's size as shown (size.go, board 114):
//	                    width:, height:, long:, ratio: and orientation:
//	sequence:any        a step of a sequence (ADR 0061 §4): any,
//	                    confirmed, suggested, or the sequence's name,
//	                    sequence:"knight"
//
// A minus counts before a word, a phrase and a tag. A key the syntax does
// not know ("http:") is part of a word. A word without a letter or digit
// is left out: the index has nothing to find for it.

// TagTerm is a tag the search names.
type TagTerm struct {
	Name    string    // as typed, without quotes
	Type    c.TagType // "" for tag:, any kind
	Negated bool
}

// Parsed is what the text of the search field asks for.
type Parsed struct {
	Words   []c.SearchWord
	Tags    []TagTerm
	Media   []MediumTerm   // the medium: terms, apart from the tags: they read suggested media too
	Site    string         // the last site: given, lower case; "-" is not known
	Batch   string         // the label of the last batch: given
	Kinds   []c.MediaKind  // what the kind: terms name, together
	BadKind []string       // kind: values the picker does not have
	Like    string         // the sentence of the last like: given, as typed; it has no minus
	Colours []c.ColourTerm // the color: terms, each colour once
	// BadColours are color: values that are not hex codes, as typed.
	BadColours []string
	Sizes      []c.SizeTerm // the size terms, in the order typed
	BadSizes   []BadSize    // size values that cannot be read
	Sequences  []c.SequenceTerm
}

// Empty says the text asks for nothing.
func (p Parsed) Empty() bool {
	return len(p.Words) == 0 && len(p.Tags) == 0 && len(p.Media) == 0 && p.Site == "" && p.Batch == "" &&
		len(p.Kinds) == 0 && len(p.BadKind) == 0 && p.Like == "" && len(p.Colours) == 0 && len(p.BadColours) == 0 &&
		len(p.Sizes) == 0 && len(p.BadSizes) == 0 && len(p.Sequences) == 0
}

// kindValues are the values of kind:, as the kind picker shows them.
var kindValues = map[string][]c.MediaKind{
	"image":    {c.KindImage},
	"video":    {c.KindVideo},
	"media":    {c.KindImage, c.KindVideo},
	"document": {c.KindDocument},
	"text":     {c.KindText},
	"other":    {c.KindDocument, c.KindText, c.KindOther},
}

// Parse reads the text of the search field. A control character, such as
// a NUL a paste can carry, is read as a space: none is searchable, and a
// NUL cannot go into SQL.
func Parse(text string) Parsed {
	var p Parsed
	for _, t := range lex(strings.Map(controlAsSpace, text)) {
		p.add(t)
	}
	return p
}

// controlAsSpace is r, or a space for a control character.
func controlAsSpace(r rune) rune {
	if unicode.IsControl(r) {
		return ' '
	}
	return r
}

// term is one piece of the text: an optional minus, a key, a value.
type term struct {
	negated bool
	key     string // lower case; "" for a word or a phrase
	value   string
	quoted  bool
	prefix  bool
}

// add puts one term where it belongs.
func (p *Parsed) add(t term) {
	if t.key == "medium" {
		if value := strings.TrimSpace(t.value); value != "" {
			p.Media = append(p.Media, MediumTerm{Value: value, Negated: t.negated})
		}
		return
	}
	if kind, ok := tagKey(t.key); ok {
		if name := strings.TrimSpace(t.value); name != "" {
			p.Tags = append(p.Tags, TagTerm{Name: name, Type: kind, Negated: t.negated})
		}
		return
	}
	if isSizeKey(t.key) {
		p.addSize(t)
		return
	}
	switch t.key {
	case "site":
		p.Site = strings.ToLower(strings.TrimSpace(t.value))
	case "batch":
		p.Batch = strings.TrimSpace(t.value)
	case "kind":
		p.addKind(strings.ToLower(strings.TrimSpace(t.value)))
	case "like":
		if like := strings.TrimSpace(t.value); like != "" {
			p.Like = like
		}
	case "color", "colour":
		p.addColours(t)
	case "sequence":
		p.addSequence(t)
	default:
		p.addWord(t)
	}
}

func (p *Parsed) addKind(value string) {
	kinds, ok := kindValues[value]
	switch {
	case value == "":
	case !ok:
		p.BadKind = append(p.BadKind, value)
	default:
		for _, k := range kinds {
			if !containsKind(p.Kinds, k) {
				p.Kinds = append(p.Kinds, k)
			}
		}
	}
}

// sequenceStates are the values of sequence: that name a state; any
// other names a sequence.
var sequenceStates = map[string]c.SequenceState{
	"any": "", "confirmed": c.SequenceConfirmed, "suggested": c.SequenceSuggested,
}

// addSequence reads a sequence: term: a state, or a name when quoted or
// not one of the states.
func (p *Parsed) addSequence(t term) {
	value := strings.TrimSpace(t.value)
	if value == "" {
		return
	}
	term := c.SequenceTerm{Name: value, Negated: t.negated}
	if state, ok := sequenceStates[strings.ToLower(value)]; ok && !t.quoted {
		term = c.SequenceTerm{State: state, Negated: t.negated}
	}
	p.Sequences = append(p.Sequences, term)
}

// addColours reads the hex codes of a color: term, split at commas.
func (p *Parsed) addColours(t term) {
	for _, hex := range strings.Split(t.value, ",") {
		hex = strings.TrimSpace(hex)
		v, ok := palette.FromHex(hex)
		switch {
		case hex == "":
		case !ok:
			p.BadColours = append(p.BadColours, hex)
		default:
			term := c.ColourTerm{Lab: v, Negated: t.negated}
			if !slices.Contains(p.Colours, term) {
				p.Colours = append(p.Colours, term)
			}
		}
	}
}

func containsKind(kinds []c.MediaKind, k c.MediaKind) bool {
	for _, have := range kinds {
		if have == k {
			return true
		}
	}
	return false
}

func (p *Parsed) addWord(t term) {
	w := c.SearchWord{Text: strings.Join(strings.Fields(Fold(t.value)), " "), Prefix: t.prefix, Negated: t.negated}
	if w.Match() != "" { // a word without a letter or digit finds nothing to search for
		p.Words = append(p.Words, w)
	}
}

// lex splits the text into terms at white space outside quotes.
func lex(text string) []term {
	var out []term
	rs := []rune(text)
	for i := 0; i < len(rs); {
		if unicode.IsSpace(rs[i]) {
			i++
			continue
		}
		t, next := readTerm(rs, i)
		out = append(out, t)
		i = next
	}
	return out
}

// readTerm reads one term from rs[i], which is not a space, and returns
// where the next one may start.
func readTerm(rs []rune, i int) (term, int) {
	var t term
	if rs[i] == '-' && i+1 < len(rs) && !unicode.IsSpace(rs[i+1]) {
		t.negated = true
		i++
	}
	if key, after, ok := readKey(rs, i); ok {
		t.key = key
		i = after
	}
	value, next, quoted := readValue(rs, i)
	t.value, t.quoted = value, quoted
	if next < len(rs) && rs[next] == '*' && quoted {
		t.prefix = true
		next++
	}
	if !quoted && strings.HasSuffix(t.value, "*") {
		t.prefix = true
		t.value = strings.TrimRight(t.value, "*")
	}
	return t, next
}

// plainKeys are the keys that name no tag.
var plainKeys = map[string]bool{
	"site": true, "batch": true, "kind": true, "like": true, "color": true, "colour": true, "sequence": true,
}

// readKey reads "key:" at rs[i] when key is one the syntax knows.
func readKey(rs []rune, i int) (key string, after int, ok bool) {
	for j := i; j < len(rs) && !unicode.IsSpace(rs[j]) && rs[j] != '"'; j++ {
		if rs[j] != ':' {
			continue
		}
		key = strings.ToLower(string(rs[i:j]))
		if _, tag := tagKey(key); tag || plainKeys[key] || isSizeKey(key) {
			return key, j + 1, true
		}
		return "", i, false
	}
	return "", i, false
}

// readValue reads a quoted value up to its closing quote (or the end), or
// a bare one up to white space.
func readValue(rs []rune, i int) (value string, next int, quoted bool) {
	if i < len(rs) && rs[i] == '"' {
		end := i + 1
		for end < len(rs) && rs[end] != '"' {
			end++
		}
		return string(rs[i+1 : end]), min(end+1, len(rs)), true
	}
	end := i
	for end < len(rs) && !unicode.IsSpace(rs[end]) {
		end++
	}
	return string(rs[i:end]), end, false
}
