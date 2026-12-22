package tagtext

import (
	"math"
	"reflect"
	"testing"

	"reflib/internal/models/modeltest"

	c "reflib/internal/contracts"
)

func TestThePassageNamesTheTagThenSaysWhatItShows(t *testing.T) {
	got := Passage("rim light", []string{"backlighting", "edge light"}, "  A thin bright outline of light. ")
	if want := "rim light (backlighting, edge light): A thin bright outline of light."; got != want {
		t.Errorf("passage %q; want %q", got, want)
	}
	if got := Passage("fog", nil, ""); got != "fog" {
		t.Errorf("a tag named only: %q", got)
	}
}

func TestPhrasesAreTheNamesAndTheQuotedWords(t *testing.T) {
	got := Phrases("rim light", []string{"backlighting", "rim light"}, `Light from behind; "edge light", “backlit” and an open "quote`)
	want := []string{"rim light", "backlighting", "edge light", "backlit"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("phrases %q; want %q", got, want)
	}
}

func TestWordsAreFoundWholeAndInOrder(t *testing.T) {
	w := NewWords(map[c.TagID][]string{
		1: {"plate armor", "breastplate"},
		2: {"light"},
		3: {"fog"},
		4: {"armor plate"},
	})
	text := "A knight in Plate Armor, his breastplates bright; a light-filled hall, no fog. Lightning."
	hits := w.Find(text)
	var got []string
	for _, h := range hits {
		got = append(got, text[h.Span.Start:h.Span.End])
	}
	want := []string{"Plate Armor", "breastplates", "light", "fog"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("found %q; want %q (whole words, folded, a plural s off; Lightning is not light)", got, want)
	}
	if tags := w.Tags(text); !reflect.DeepEqual(tags, []c.TagID{1, 2, 3}) {
		t.Errorf("tags %v; want 1, 2 and 3: a negation is not read, and 4's words are in another order", tags)
	}
}

func TestRankKeepsTheBestAboveTheFloor(t *testing.T) {
	const dim = 64
	desc := modeltest.Vector("a knight in plate armour", dim)
	tags := []c.TagVector{
		{Tag: 1, Vec: desc},
		{Tag: 2, Vec: modeltest.Vector("fog", dim)},
		{Tag: 3, Vec: desc},
		{Tag: 4, Vec: negate(desc)},
	}
	clamp := func(cos float64) float64 { return math.Min(1, math.Max(0, cos)) }
	got := Rank(desc, tags, 2, 0.3, clamp)
	if len(got) != 2 || got[0].Tag != 1 || got[1].Tag != 3 || math.Abs(got[0].Estimate-1) > 1e-3 {
		t.Errorf("ranked %+v; want 1 then 3, alike, the first listed first", got)
	}
	if got := Rank(desc, tags, 5, 0.99, clamp); len(got) != 2 {
		t.Errorf("above 0.99: %+v; want the two alike alone", got)
	}
	if got := Rank(desc, tags, 0, 0, clamp); len(got) != 0 {
		t.Errorf("none asked: %+v", got)
	}
}

func negate(v []float32) []float32 {
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = -x
	}
	return out
}
