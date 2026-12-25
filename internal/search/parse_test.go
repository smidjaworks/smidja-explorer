package search

import (
	"reflect"
	"testing"

	"reflib/internal/palette"

	c "reflib/internal/contracts"
)

func word(text string) c.SearchWord { return c.SearchWord{Text: text} }

func TestParse(t *testing.T) {
	cases := []struct {
		in   string
		want Parsed
	}{
		{"", Parsed{}},
		{"   ", Parsed{}},
		{"golden armor", Parsed{Words: []c.SearchWord{word("golden"), word("armor")}}},
		{"Golden  ARMOR", Parsed{Words: []c.SearchWord{word("golden"), word("armor")}}},
		{"arm*", Parsed{Words: []c.SearchWord{{Text: "arm", Prefix: true}}}},
		{`"golden armor"`, Parsed{Words: []c.SearchWord{word("golden armor")}}},
		{`"golden   armor"*`, Parsed{Words: []c.SearchWord{{Text: "golden armor", Prefix: true}}}},
		{`"golden armor`, Parsed{Words: []c.SearchWord{word("golden armor")}}},
		{"-sketch", Parsed{Words: []c.SearchWord{{Text: "sketch", Negated: true}}}},
		{`-"rough sketch"`, Parsed{Words: []c.SearchWord{{Text: "rough sketch", Negated: true}}}},
		{"- sketch", Parsed{Words: []c.SearchWord{word("sketch")}}},
		{"!!! ...", Parsed{}},
		{"fox\x00wolf \x00", Parsed{Words: []c.SearchWord{word("fox"), word("wolf")}}},
		{"tag:a\x00b", Parsed{Tags: []TagTerm{{Name: "a"}}, Words: []c.SearchWord{word("b")}}},
		{"ＡＲＭＯＲ", Parsed{Words: []c.SearchWord{word("armor")}}},
		{"tag:rim_light", Parsed{Tags: []TagTerm{{Name: "rim_light"}}}},
		{`tag:"rim light"`, Parsed{Tags: []TagTerm{{Name: "rim light"}}}},
		{"TAG:Rim", Parsed{Tags: []TagTerm{{Name: "Rim"}}}},
		{"-tag:wip", Parsed{Tags: []TagTerm{{Name: "wip", Negated: true}}}},
		{"tag:", Parsed{}},
		{"artist:alpha character:miku series:vocaloid", Parsed{Tags: []TagTerm{
			{Name: "alpha", Type: c.TagArtist}, {Name: "miku", Type: c.TagCharacter}, {Name: "vocaloid", Type: c.TagSeries},
		}}},
		{"person:lee medium:photo subject:cosplay general:coat meta:scan copyright:genshin", Parsed{Tags: []TagTerm{
			{Name: "lee", Type: c.TagPerson},
			{Name: "cosplay", Type: c.TagSubject},
			{Name: "coat", Type: c.TagGeneral},
			{Name: "scan", Type: c.TagMeta},
			{Name: "genshin", Type: c.TagSeries},
		}, Media: []MediumTerm{{Value: "photo"}}}},
		{`-Artist:"xyz art" META:wip`, Parsed{Tags: []TagTerm{
			{Name: "xyz art", Type: c.TagArtist, Negated: true}, {Name: "wip", Type: c.TagMeta},
		}}},
		{"medium:AI-generated -medium:ai-generated", Parsed{Media: []MediumTerm{
			{Value: "AI-generated"}, {Value: "ai-generated", Negated: true},
		}}},
		{`medium:art MEDIUM:"3D render" -medium:sketch medium:`, Parsed{Media: []MediumTerm{
			{Value: "art"}, {Value: "3D render"}, {Value: "sketch", Negated: true},
		}}},
		{"artist:re:zero", Parsed{Tags: []TagTerm{{Name: "re:zero", Type: c.TagArtist}}}},
		{"person:", Parsed{}},
		{"a:alpha c:miku wip:coat", Parsed{Words: []c.SearchWord{word("a:alpha"), word("c:miku"), word("wip:coat")}}},
		{"site:Pixiv", Parsed{Site: "pixiv"}},
		{"site:-", Parsed{Site: "-"}},
		{"site:pixiv site:x", Parsed{Site: "x"}},
		{`batch:"armor references"`, Parsed{Batch: "armor references"}},
		{"kind:video", Parsed{Kinds: []c.MediaKind{c.KindVideo}}},
		{"kind:media kind:image", Parsed{Kinds: []c.MediaKind{c.KindImage, c.KindVideo}}},
		{"kind:other", Parsed{Kinds: []c.MediaKind{c.KindDocument, c.KindText, c.KindOther}}},
		{"kind:sculpture", Parsed{BadKind: []string{"sculpture"}}},
		{`like:"a knight in red armour at dusk"`, Parsed{Like: "a knight in red armour at dusk"}},
		{`LIKE:"  Ein Ritter "`, Parsed{Like: "Ein Ritter"}},
		{`like:"a knight at dusk`, Parsed{Like: "a knight at dusk"}},
		{"like:dusk", Parsed{Like: "dusk"}},
		{`like:"first" like:"second"`, Parsed{Like: "second"}},
		{`-like:"a knight"`, Parsed{NoMinus: []string{`-like:"a knight"`}}},
		{"-site:Pixiv -KIND:video -batch:refs golden", Parsed{
			Words: []c.SearchWord{word("golden")}, NoMinus: []string{"-site:Pixiv", "-kind:video", "-batch:refs"},
		}},
		{"-site: -kind:", Parsed{}},
		{`like:"" like:`, Parsed{}},
		{`like:"a knight" tag:knight golden -sketch site:pixiv`, Parsed{
			Words: []c.SearchWord{word("golden"), {Text: "sketch", Negated: true}},
			Tags:  []TagTerm{{Name: "knight"}},
			Site:  "pixiv",
			Like:  "a knight",
		}},
		{"http://example.com", Parsed{Words: []c.SearchWord{word("http://example.com")}}},
		{`golden tag:"rim light" -wip* kind:image`, Parsed{
			Words: []c.SearchWord{word("golden"), {Text: "wip", Prefix: true, Negated: true}},
			Tags:  []TagTerm{{Name: "rim light"}},
			Kinds: []c.MediaKind{c.KindImage},
		}},
	}
	for _, tc := range cases {
		if got := Parse(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Parse(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
	}
}

// An argument a shell took the quotes from is a phrase or a name again; one
// of several terms stays as typed.
func TestQuotedGivesAnArgumentItsQuotesBack(t *testing.T) {
	for arg, want := range map[string]string{
		"armor":                  "armor",
		"red cloak":              `"red cloak"`,
		"golden armor*":          `"golden armor"*`,
		"-rough sketch":          `-"rough sketch"`,
		"tag:rim light":          `tag:"rim light"`,
		"-tag:rim light":         `-tag:"rim light"`,
		"batch:armor refs":       `batch:"armor refs"`,
		"like:a knight at dusk":  `like:"a knight at dusk"`,
		"re:zero art":            `"re:zero art"`,
		"cat -sketch":            "cat -sketch",
		"tag:knight kind:image":  "tag:knight kind:image",
		"arm* knight":            "arm* knight",
		"kind:video armor":       "kind:video armor",
		"sequence:any armor":     "sequence:any armor",
		"-sequence:Any armor":    "-sequence:Any armor",
		"sequence:knight walk":   `sequence:"knight walk"`,
		"width:>=1920 armor":     "width:>=1920 armor",
		`tag:"rim light" golden`: `tag:"rim light" golden`,
		"tag: knight":            "tag: knight",
		"- knight":               "- knight",
		"":                       "",
		" ":                      "",
	} {
		if got := Quoted(arg); got != want {
			t.Errorf("Quoted(%q) = %q, want %q", arg, got, want)
		}
	}
}

func TestMatchQuotesEachTerm(t *testing.T) {
	cases := []struct {
		w    c.SearchWord
		want string
	}{
		{word("armor"), `"armor"`},
		{c.SearchWord{Text: "arm", Prefix: true}, `"arm"*`},
		{word("golden armor"), `"golden armor"`},
		{word(`say "hi"`), `"say ""hi"""`},
		{word("NEAR(a b)"), `"NEAR(a b)"`},
		{word("..."), ""},
	}
	for _, tc := range cases {
		if got := Match(tc.w); got != tc.want {
			t.Errorf("%+v: Match = %q, want %q", tc.w, got, tc.want)
		}
	}
	words := []c.SearchWord{word("golden"), {Text: "wip", Negated: true}, {Text: "arm", Prefix: true}}
	if got := RankMatch(words); got != `"golden" OR "arm"*` {
		t.Errorf("RankMatch = %q", got)
	}
}

func TestEmpty(t *testing.T) {
	if Parse("-site:pixiv").Empty() {
		t.Error("a minus where none goes is not nothing: the search finds nothing")
	}
	if !Parse("  ").Empty() || Parse("kind:x").Empty() || Parse("a").Empty() || Parse(`like:"a"`).Empty() {
		t.Error("Empty is wrong")
	}
}

func TestParseColours(t *testing.T) {
	red, _ := palette.FromHex("#ff0000")
	blue, _ := palette.FromHex("#0000ff")
	cases := []struct {
		in   string
		want Parsed
	}{
		{"color:#ff0000", Parsed{Colours: []c.ColourTerm{{Lab: red}}}},
		{"COLOUR:FF0000 color:f00", Parsed{Colours: []c.ColourTerm{{Lab: red}}}},
		{"color:ff0000,#00f", Parsed{Colours: []c.ColourTerm{{Lab: red}, {Lab: blue}}}},
		{"-color:#0000ff sky", Parsed{Words: []c.SearchWord{word("sky")}, Colours: []c.ColourTerm{{Lab: blue, Negated: true}}}},
		{"color:red color:#12", Parsed{BadColours: []string{"red", "#12"}}},
		{"color:", Parsed{}},
	}
	for _, tc := range cases {
		if got := Parse(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("Parse(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
	}
	if Parse("color:zzz").Empty() {
		t.Error("a colour that is not one is not nothing: the search finds nothing")
	}
}

func TestParseSequences(t *testing.T) {
	cases := []struct {
		in   string
		want []c.SequenceTerm
	}{
		{"sequence:any", []c.SequenceTerm{{}}},
		{"Sequence:Suggested", []c.SequenceTerm{{State: c.SequenceSuggested}}},
		{"-sequence:confirmed", []c.SequenceTerm{{State: c.SequenceConfirmed, Negated: true}}},
		{`sequence:"knight armour"`, []c.SequenceTerm{{Name: "knight armour"}}},
		{`sequence:"any"`, []c.SequenceTerm{{Name: "any"}}},
		{"sequence:", nil},
	}
	for _, tc := range cases {
		if got := Parse(tc.in).Sequences; !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: %+v; want %+v", tc.in, got, tc.want)
		}
	}
	if Parse("sequence:any").Empty() {
		t.Error("a sequence: term is empty")
	}
}
