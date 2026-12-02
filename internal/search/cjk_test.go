package search

import (
	"reflect"
	"testing"

	c "reflib/internal/contracts"
)

func TestIndexFormWritesRunsAsPairs(t *testing.T) {
	cases := []struct{ in, want string }{
		{"golden armor", "golden armor"},
		{"初音ミク", " 初音 音ミ ミク ク "},
		{"猫", " 猫 "},
		{"miku初音ミク v2", "miku 初音 音ミ ミク ク  v2"},
		{"黒い猫と白い犬", " 黒い い猫 猫と と白 白い い犬 犬 "},
		{"中文搜索", " 中文 文搜 搜索 索 "},
		{"한국어 검색", " 한국 국어 어   검색 색 "},
		{"コーヒー", " コー ーヒ ヒー ー "},
	}
	for _, tc := range cases {
		if got := c.IndexForm(tc.in); got != tc.want {
			t.Errorf("IndexForm(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestMatchTurnsARunIntoItsPairs(t *testing.T) {
	cases := []struct{ in, want string }{
		{"golden", `"golden"`},
		{"arm*", `"arm"*`},
		{`"golden armor"`, `"golden armor"`},
		{"初音ミク", `" 初音 音ミ ミク "`},
		{"ミク", `" ミク "`},
		{"猫", `" 猫 "*`},
		{"猫*", `" 猫 "*`},
		{`"猫 cat"`, `" 猫  cat"`},
		{`"cat 猫"`, `"cat  猫 "*`},
		{"初音ミクv2", `" 初音 音ミ ミク ク v2"`},
		{"miku初音", `"miku 初音 "`},
		{"ｍｉｋｕ初音", `"miku 初音 "`},
		{"中文", `" 中文 "`},
	}
	for _, tc := range cases {
		w := Parse(tc.in).Words
		if len(w) != 1 {
			t.Fatalf("Parse(%q) = %+v", tc.in, w)
		}
		if got := w[0].Match(); got != tc.want {
			t.Errorf("Match(%q) = %s, want %s", tc.in, got, tc.want)
		}
	}
}

// The tokens Go finds in the text as written are those the index holds of
// it, folded and in its form: the excerpt and the in-memory store agree
// with SQLite.
func TestIndexTokensAreTheTokensOfTheIndexForm(t *testing.T) {
	for _, text := range []string{
		"Golden Ärmor at dusk",
		"初音ミク miku初音ミクv2 コーヒー",
		"ｶﾞｷﾞｸﾞ ㍿ ㈱テスト",
		"黒い猫と白い犬。中文搜索！한국어 검색",
		"ＡＢＣ漢字ｄｅｆ",
	} {
		var got []string
		for _, tok := range IndexTokens(text) {
			got = append(got, tok.Key)
		}
		want := Keys(c.IndexForm(Fold(text)))
		if !reflect.DeepEqual(got, want) {
			t.Errorf("IndexTokens(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestCountFindsAnyPartOfARun(t *testing.T) {
	doc := c.IndexForm(Fold("初音ミクの絵 miku初音ミク 中文搜索"))
	cases := []struct {
		query string
		want  int
	}{
		{"初音ミク", 2},
		{"音ミ", 2},
		{"ク", 2},        // the end of a run, one character
		{"の", 1},        // within a run, one character
		{"初音ミクの絵です", 0}, // longer than the text
		{"ミクの", 1},
		{"搜索", 1},
		{"中", 1},
		{"miku初音", 1},
		{`"初音ミク miku"`, 0},
		{"文搜*", 1},
		{"みく", 0}, // hiragana is not katakana
	}
	for _, tc := range cases {
		w := Parse(tc.query).Words[0]
		if got := Count(doc, w); got != tc.want {
			t.Errorf("Count(%q) = %d, want %d", tc.query, got, tc.want)
		}
	}
}

func TestWhereMarksTheCharactersAsWritten(t *testing.T) {
	d := Document{
		{Column: ColName, Field: FieldName, Text: "IMG_0001.jpg"},
		{Column: ColSource, Field: FieldCaption, Text: "今日の初音ミクさん、ｶﾞﾝﾊﾞﾚ！"},
	}
	cases := []struct {
		query string
		want  []string
	}{
		{"初音ミク", []string{"初音ミク"}},
		{"ミク", []string{"ミク"}},
		{"の", []string{"の"}},
		{"ん", []string{"ん"}},
		{"ガンバ", []string{"ｶﾞﾝﾊﾞ"}},
		{"日の 初音", []string{"日の初音"}}, // marks that touch are one
	}
	for _, tc := range cases {
		hit, ok := Where(d, Parse(tc.query).Words)
		if !ok || hit.Field != FieldCaption || hit.Excerpt != d[1].Text {
			t.Fatalf("%q: hit = %+v, %v", tc.query, hit, ok)
		}
		if got := marked(hit); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: marked %q, want %q", tc.query, got, tc.want)
		}
	}
}
