package search

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	c "reflib/internal/contracts"
)

func TestTokensFoldAsTheIndexDoes(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"Golden Ärmor", []string{"golden", "armor"}},
		{"ＧＯＬＤＥＮ　ａｒｍｏｒ２", []string{"golden", "armor2"}},
		{"rim_light-01.PNG", []string{"rim", "light", "01", "png"}},
		{"Ελληνικά café naïve", []string{"ελληνικα", "cafe", "naive"}},
		{"初音ミク が", []string{"初音ミク", "が"}},
		{"ｶﾀｶﾅ", []string{"カタカナ"}},
	}
	for _, tc := range cases {
		if got := Keys(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Keys(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func marked(h Hit) []string {
	var out []string
	for _, m := range h.Marks {
		out = append(out, h.Excerpt[m.Start:m.End])
	}
	return out
}

func TestWhereFindsTheWordsWithTheSameFolding(t *testing.T) {
	d := Document{
		{Column: ColName, Field: FieldName, Text: "IMG_0001.jpg"},
		{Column: ColMeta, Field: FieldTitle, Text: "Golden Ärmor at dusk"},
		{Column: ColNote, Field: FieldNote, Text: "ＡＲＭＯＲ study"},
	}
	hit, ok := Where(d, Parse("armor golden").Words, Line)
	if !ok || hit.Field != FieldTitle {
		t.Fatalf("hit = %+v, %v", hit, ok)
	}
	if got := marked(hit); !reflect.DeepEqual(got, []string{"Golden", "Ärmor"}) {
		t.Errorf("marked %q", got)
	}
	hit, _ = Where(d, Parse("armor stud*").Words, Line)
	if hit.Field != FieldNote || !reflect.DeepEqual(marked(hit), []string{"ＡＲＭＯＲ", "study"}) {
		t.Errorf("full-width: %+v %q", hit, marked(hit))
	}
	if got := UTF16(hit.Excerpt, hit.Marks); !reflect.DeepEqual(got, []Span{{0, 5}, {6, 11}}) {
		t.Errorf("UTF-16 offsets %v", got)
	}
}

func TestWhereMatchesAnyPartOfTheNameOnly(t *testing.T) {
	d := Document{
		{Column: ColName, Field: FieldName, Text: "GoldenArmor_v2.png"},
		{Column: ColNote, Field: FieldNote, Text: "armory"},
	}
	hit, ok := Where(d, Parse("armor").Words, Line)
	if !ok || hit.Field != FieldName || !reflect.DeepEqual(marked(hit), []string{"Armor"}) {
		t.Errorf("hit = %+v %q", hit, marked(hit))
	}
	if _, ok := Where(d, Parse("-armor").Words, Line); ok {
		t.Error("a negated word marks nothing")
	}
	if _, ok := Where(d, Parse("dragon").Words, Line); ok {
		t.Error("no part matches dragon")
	}
}

func TestExcerptIsCutAroundTheFirstMark(t *testing.T) {
	long := strings.Repeat("lorem ipsum ", 30) + "golden armor" + strings.Repeat(" dolor", 30)
	hit, ok := Where(Document{{Column: ColNote, Field: FieldNote, Text: long}}, Parse(`"golden armor"`).Words, Line)
	if !ok || !hit.CutStart || !hit.CutEnd {
		t.Fatalf("hit = %+v", hit)
	}
	if got := marked(hit); !reflect.DeepEqual(got, []string{"golden armor"}) {
		t.Errorf("marked %q in %q", got, hit.Excerpt)
	}
	if n := len([]rune(hit.Excerpt)); n > Line.Runes {
		t.Errorf("excerpt of %d characters", n)
	}
	multi, _ := Where(Document{{Column: ColNote, Field: FieldNote, Text: "a\ngolden armor"}}, Parse("armor").Words, Line)
	if multi.Excerpt != "a golden armor" {
		t.Errorf("one line: %q", multi.Excerpt)
	}
}

// The Descriptions tab's cut (board 239): a text whose first mark stands
// in its first lines starts at its beginning; one further in starts a few
// words before it, also when the whole text would fit; 320 characters at
// most.
func TestLinesStartAFewWordsBeforeTheFirstMark(t *testing.T) {
	at := func(text, word string) Hit {
		t.Helper()
		hit, ok := Where(Document{{Column: ColCaption, Field: FieldDescribed, Text: text}}, Parse(word).Words, Lines)
		if !ok || !reflect.DeepEqual(marked(hit), []string{word}) {
			t.Fatalf("%s in %q: %+v", word, text, hit)
		}
		return hit
	}
	near := "A rider in a top hat sits on a standing horse."
	if hit := at(near, "horse"); hit.Excerpt != near || hit.CutStart || hit.CutEnd {
		t.Errorf("a mark in sight: %+v", hit)
	}
	far := "A wide valley at evening, a lake between dark trees in front and a white horse on the bank."
	if hit := at(far, "horse"); hit.Excerpt != "in front and a white horse on the bank." || !hit.CutStart || hit.CutEnd {
		t.Errorf("a mark further in: %+v", hit)
	}
	long := strings.Repeat("lorem ipsum ", 60) + "horse" + strings.Repeat(" dolor", 90)
	hit := at(long, "horse")
	if n := len([]rune(hit.Excerpt)); n != Lines.Runes || !hit.CutStart || !hit.CutEnd || !strings.HasPrefix(hit.Excerpt, "ipsum ") {
		t.Errorf("a long text, %d characters: %+v", n, hit)
	}
	if hit := at(strings.Repeat("天", 60)+" horse", "horse"); !strings.HasPrefix(hit.Excerpt, "horse") {
		t.Errorf("the only space is before the word: %+v", hit)
	}
}

func TestCountIsWholeWordsAndPrefixes(t *testing.T) {
	text := Fold("Golden armor, armory; golden ARMOR")
	cases := map[string]int{"armor": 2, "arm*": 3, `"golden armor"`: 2, "gold": 0, "ärmor": 2}
	for typed, want := range cases {
		if got := Count(text, Parse(typed).Words[0]); got != want {
			t.Errorf("Count(%s) = %d, want %d", typed, got, want)
		}
	}
}

func evidence(producer string, kind c.EvidenceKind, payload any) c.Evidence {
	b, _ := json.Marshal(payload)
	return c.Evidence{Producer: producer, Kind: kind, Payload: b}
}

func TestBuildTakesEachColumnsText(t *testing.T) {
	in := Input{
		File:    c.File{ID: 7, ScanEntry: c.ScanEntry{Name: "goldenArmor_ref.png"}, Note: "For the knight"},
		Tags:    []c.Tag{{ID: 1, Name: "Rim light"}},
		Aliases: map[c.TagID][]string{1: {"rimlight"}},
		Sources: []c.Source{{Author: "Some Artist", Caption: "Dusk study", Hashtags: []string{"armor"}}},
		Evidence: []c.Evidence{
			evidence(c.ProducerSidecar, c.EvidenceRawTags, []c.RawTag{{Text: "hatsune_miku"}}),
			evidence(c.ProducerSidecar, c.EvidenceSource, c.SourceClaim{Artist: "beta"}),
			evidence(c.ProducerMetadata, c.EvidenceMetadata, map[string]string{
				"png.parameters": "knight, gold\nNegative prompt: blurry, lowres\nSteps: 20",
				"png.Title":      "Golden armor",
				"png.workflow":   `{"nodes":[]}`,
			}),
		},
	}
	doc := Build(in).Doc(7)
	want := c.SearchDoc{
		File: 7, Name: "golden armor_ref.png", Note: "for the knight", Tags: "rim light\nrimlight",
		Source: "dusk study\nsome artist\narmor", Meta: "knight, gold\ngolden armor",
		Sidecar: "hatsune_miku\nbeta",
	}
	if !reflect.DeepEqual(doc, want) {
		t.Errorf("doc =\n%+v\nwant\n%+v", doc, want)
	}
}

func TestPrompts(t *testing.T) {
	if got := PositivePrompt("a knight\nSteps: 20, Sampler: Euler"); got != "a knight" {
		t.Errorf("no negative part: %q", got)
	}
	graph := `{"3":{"class_type":"KSampler","inputs":{"positive":["6",0],"negative":["7",0]}},
		"6":{"inputs":{"text":"golden knight"}},"7":{"inputs":{"text":"blurry"}}}`
	if got := graphPrompt(graph); got != "golden knight" {
		t.Errorf("ComfyUI: %q", got)
	}
	if got := graphPrompt("not json"); got != "not json" {
		t.Errorf("plain text: %q", got)
	}
}

// A graph never goes in whole: its negative prompt would be found.
func TestAGraphThatIsNotStrictJSONKeepsItsNegativePartOut(t *testing.T) {
	graph := `{"3":{"inputs":{"positive":["6",0],"negative":["7",0],"cfg":-Infinity},"is_changed":[NaN]},
		"6":{"inputs":{"text":"a \"NaN\" knight"}},"7":{"inputs":{"text":"blurry"}}}`
	if got := graphPrompt(graph); got != `a "NaN" knight` {
		t.Errorf("with NaN: %q", got)
	}
	if got := graphPrompt(graph[:len(graph)-10]); got != "" {
		t.Errorf("cut short: %q", got)
	}
	if got := graphPrompt("{golden} knight"); got != "" {
		t.Errorf("a brace first and no graph: %q", got)
	}
}

func TestTheSDXLEncodersTextsAreThePrompt(t *testing.T) {
	graph := `{"3":{"inputs":{"negative":["7",0]}},
		"6":{"inputs":{"text_g":"golden knight","text_l":"rim light"}},
		"7":{"inputs":{"text_g":"blurry","text_l":"blurry"}},
		"8":{"inputs":{"text_g":"dusk","text_l":"dusk"}}}`
	if got := graphPrompt(graph); got != "golden knight\nrim light\ndusk" {
		t.Errorf("prompt %q", got)
	}
}
