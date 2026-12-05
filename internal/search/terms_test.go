package search

import (
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

func TestIsCJKIsALetterOrDigitOfTheScriptsHeldInPairs(t *testing.T) {
	for _, r := range "猫初中한あミー五〇" {
		if !isCJK(r) {
			t.Errorf("isCJK(%q) = false", r)
		}
	}
	for _, r := range "aé9 、。・「!я" {
		if isCJK(r) {
			t.Errorf("isCJK(%q) = true", r)
		}
	}
}

func TestCJKPiecesAreThePairsThenTheLastCharacter(t *testing.T) {
	cases := []struct {
		n    int
		open bool
		want [][2]int
	}{
		{0, false, [][2]int{}},
		{0, true, [][2]int{}},
		{1, false, [][2]int{{0, 1}}},
		{1, true, [][2]int{{0, 1}}}, // the only one stays
		{2, false, [][2]int{{0, 2}, {1, 2}}},
		{2, true, [][2]int{{0, 2}}},
		{4, false, [][2]int{{0, 2}, {1, 3}, {2, 4}, {3, 4}}},
		{4, true, [][2]int{{0, 2}, {1, 3}, {2, 4}}},
	}
	for _, tc := range cases {
		if got := cjkPieces(tc.n, tc.open); got == nil || !slices.Equal(got, tc.want) {
			t.Errorf("cjkPieces(%d, %v) = %v, want %v", tc.n, tc.open, got, tc.want)
		}
	}
}

func TestTermsAreTheWordAsTheIndexHoldsIt(t *testing.T) {
	cases := []struct {
		w      c.SearchWord
		text   string
		prefix bool
	}{
		{c.SearchWord{Text: "armor"}, "armor", false},
		{c.SearchWord{Text: "arm", Prefix: true}, "arm", true},
		{c.SearchWord{Text: "初音ミク"}, " 初音 音ミ ミク ", false},
		{c.SearchWord{Text: "初音ミク", Prefix: true}, " 初音 音ミ ミク ", true},
		{c.SearchWord{Text: "猫"}, " 猫 ", true},           // alone: the start of a pair, or a run's end
		{c.SearchWord{Text: "cat 猫"}, "cat  猫 ", true},   // alone at the end of what was typed
		{c.SearchWord{Text: "cat 猫!"}, "cat  猫 !", true}, // what is no letter or digit ends nothing
		{c.SearchWord{Text: "猫 cat"}, " 猫  cat", false},  // a word follows: the run is whole
		{c.SearchWord{Text: "初音 cat"}, " 初音 音  cat", false},
		{c.SearchWord{Text: ""}, "", false},
	}
	for _, tc := range cases {
		if text, prefix := Terms(tc.w); text != tc.text || prefix != tc.prefix {
			t.Errorf("Terms(%+v) = %q, %v, want %q, %v", tc.w, text, prefix, tc.text, tc.prefix)
		}
	}
}

func TestEndsWithLoneCJK(t *testing.T) {
	cases := map[string]bool{
		"": false, "cat": false, "猫": true, "猫。": true, "初音": false, "cat猫": true, "猫cat": false, "初 音": true, "...": false,
	}
	for text, want := range cases {
		if got := endsWithLoneCJK(text); got != want {
			t.Errorf("endsWithLoneCJK(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestMatchIsEmptyForAWordTheIndexHasNoTokenFor(t *testing.T) {
	cases := []struct {
		w    c.SearchWord
		want string
	}{
		{c.SearchWord{Text: "..."}, ""},
		{c.SearchWord{Text: ""}, ""},
		{c.SearchWord{Text: `say "hi"`}, `"say ""hi"""`},
		{c.SearchWord{Text: "arm", Prefix: true, Negated: true}, `"arm"*`},
	}
	for _, tc := range cases {
		if got := Match(tc.w); got != tc.want {
			t.Errorf("Match(%+v) = %s, want %s", tc.w, got, tc.want)
		}
		if (Match(tc.w) != "") != tc.w.Indexed() {
			t.Errorf("Match(%+v) and Indexed disagree", tc.w)
		}
	}
	words := []c.SearchWord{{Text: "golden"}, {Text: "..."}, {Text: "red", Negated: true}, {Text: "arm", Prefix: true}}
	if got := RankMatch(words); got != `"golden" OR "arm"*` {
		t.Errorf("RankMatch = %s", got)
	}
	if got := RankMatch(words[1:3]); got != "" || (c.Query{Words: words[1:3]}).Ranked() {
		t.Errorf("RankMatch of no word the index ranks by = %q", got)
	}
}
