package productsite

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/palette"
)

// Demo is site/demo.json: the pictures of the demo library the home page's wall and its search to try show
// (boards 185 and 187), written by cmd/sitedemo, and the searches the demo offers, written by hand.
type Demo struct {
	Tiles   []DemoTile   `json:"tiles"`
	Samples []DemoSample `json:"samples"`
}

// DemoTile is one picture: its thumbnail in site/, the file of the demo library it is (in credits.json), its
// title, size, the words it is found by (its folder's tag, its kind, its title's words) and its palette as the
// app makes it.
type DemoTile struct {
	ID      string       `json:"id"`
	File    string       `json:"file"`
	From    string       `json:"from"`
	Title   string       `json:"title"`
	Width   int          `json:"width"`
	Height  int          `json:"height"`
	Words   []string     `json:"words"`
	Palette []DemoSwatch `json:"palette"`
}

// DemoSwatch is a colour of a picture's palette and the share of the picture it covers, in thousandths.
type DemoSwatch struct {
	Hex   string `json:"hex"`
	Share int    `json:"share"`
}

// DemoSample is a search the demo types by itself: words and tag: as the app reads them, or a colour, whose
// answer is the app's own colour test run here on the pictures' palettes (board 187, D2).
type DemoSample struct {
	Query  string `json:"query"`
	Swatch string `json:"swatch,omitempty"`
}

// demoScript is what site.js is given of the demo: each tile's words, and each sample with the answer of a
// colour already found.
type demoScript struct {
	Tiles   map[string][]string `json:"tiles"`
	Samples []demoScriptSample  `json:"samples"`
}

type demoScriptSample struct {
	Query   string   `json:"query"`
	Matches []string `json:"matches,omitempty"`
}

// ColourMatches are the demo's pictures that have the colour hex, as the app's color: search tests them, in its
// order of Best match: the most of the picture covered first.
func (d Demo) ColourMatches(hex string) []string {
	lab, ok := palette.FromHex(hex)
	if !ok {
		return nil
	}
	m := palette.ColourMatch(lab)
	type hit struct {
		id    string
		cover int
	}
	var hits []hit
	for _, t := range d.Tiles {
		if p := t.palette(); m.In(p) {
			hits = append(hits, hit{t.ID, m.Cover(p)})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(b.cover, a.cover) })
	return conv.Map(hits, func(h hit) string { return h.id })
}

func (t DemoTile) palette() c.Palette {
	p := c.Palette{Version: palette.Version}
	for _, s := range t.Palette {
		if lab, ok := palette.FromHex(s.Hex); ok {
			p.Swatches = append(p.Swatches, c.Swatch{Lab: lab, Share: s.Share})
		}
	}
	return p
}

// WordMatches are the demo's pictures the words of query find, by the rule site.js uses: each word the start of
// one of a picture's words, a word after minus leaves out, a key before a colon (tag:) read past, words under
// three letters ignored. The tests hold the samples to it.
func (d Demo) WordMatches(query string) []string {
	var out []string
	for _, t := range d.Tiles {
		if demoFinds(t.Words, query) {
			out = append(out, t.ID)
		}
	}
	return out
}

func demoFinds(own []string, query string) bool {
	for w := range strings.FieldsSeq(strings.ToLower(query)) {
		not := strings.HasPrefix(w, "-")
		word := strings.TrimPrefix(w, "-")
		keyed := false
		if k, v, ok := strings.Cut(word, ":"); ok && k != "" {
			word, keyed = v, true
		}
		if len(word) < 3 && !not && !keyed || word == "" {
			continue
		}
		if demoHas(own, word) == not {
			return false
		}
	}
	return true
}

func demoHas(own []string, word string) bool {
	for _, o := range own {
		if strings.HasPrefix(o, word) {
			return true
		}
	}
	return false
}

// script is the demo as site.js reads it, in a <script> element.
func (d Demo) script() string {
	s := demoScript{Tiles: map[string][]string{}}
	for _, t := range d.Tiles {
		s.Tiles[t.ID] = t.Words
	}
	for _, x := range d.Samples {
		one := demoScriptSample{Query: x.Query}
		if x.Swatch != "" {
			one.Matches = d.ColourMatches(x.Swatch)
		}
		s.Samples = append(s.Samples, one)
	}
	data, _ := json.Marshal(s)
	return strings.ReplaceAll(string(data), "</", `<\/`)
}
