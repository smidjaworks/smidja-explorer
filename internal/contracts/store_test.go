package contracts_test

import (
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

func keys(order []c.SortBy) []c.SortKey {
	out := []c.SortKey{}
	for _, by := range order {
		out = append(out, by.Key)
	}
	return out
}

func by(keys ...c.SortKey) []c.SortBy {
	out := []c.SortBy{}
	for _, k := range keys {
		out = append(out, c.SortBy{Key: k})
	}
	return out
}

func TestCleanOrderKeepsTheKeysAnOrderMayUse(t *testing.T) {
	cases := []struct {
		name string
		in   []c.SortBy
		want []c.SortKey
	}{
		{"none", nil, []c.SortKey{}},
		{"kept in their order", by(c.SortName, c.SortSize), []c.SortKey{c.SortName, c.SortSize}},
		{"each once, the first", by(c.SortName, c.SortSize, c.SortName), []c.SortKey{c.SortName, c.SortSize}},
		{"an unknown key dropped", by("colour", c.SortKind), []c.SortKey{c.SortKind}},
		{"best match is not a folder's order", by(c.SortMatch, c.SortExt), []c.SortKey{c.SortExt}},
		{"nor a collection's position", by(c.SortPosition), []c.SortKey{}},
		{
			"at most MaxOrderKeys", by(c.SortName, c.SortSize, c.SortKind, c.SortExt, c.SortPixels),
			[]c.SortKey{c.SortName, c.SortSize, c.SortKind},
		},
		{
			"a dropped key does not count to the most", by("x", c.SortName, c.SortName, c.SortSize, c.SortKind, c.SortExt),
			[]c.SortKey{c.SortName, c.SortSize, c.SortKind},
		},
	}
	for _, tc := range cases {
		got := c.CleanOrder(tc.in)
		if got == nil || !slices.Equal(keys(got), tc.want) {
			t.Errorf("%s: CleanOrder = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestCleanOrderKeepsEachKeysDirection(t *testing.T) {
	in := []c.SortBy{{Key: c.SortName, Ascending: true}, {Key: c.SortName}, {Key: c.SortSize}}
	want := []c.SortBy{{Key: c.SortName, Ascending: true}, {Key: c.SortSize}}
	if got := c.CleanOrder(in); !slices.Equal(got, want) {
		t.Errorf("CleanOrder = %v, want %v", got, want)
	}
}

func TestCleanSearchOrderKeepsALeadingMatchOrPosition(t *testing.T) {
	cases := []struct {
		name string
		in   []c.SortBy
		want []c.SortKey
	}{
		{"best match first", by(c.SortMatch, c.SortName), []c.SortKey{c.SortMatch, c.SortName}},
		{"position first", by(c.SortPosition, "x", c.SortSize), []c.SortKey{c.SortPosition, c.SortSize}},
		{"best match after another key is dropped", by(c.SortName, c.SortMatch), []c.SortKey{c.SortName}},
		{"only the first of two", by(c.SortMatch, c.SortMatch), []c.SortKey{c.SortMatch}},
		{"none", nil, []c.SortKey{}},
	}
	for _, tc := range cases {
		if got := keys(c.CleanSearchOrder(tc.in)); !slices.Equal(got, tc.want) {
			t.Errorf("%s: CleanSearchOrder = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestOrderedIsTheQuerysKeysOrTheDefault(t *testing.T) {
	word := []c.SearchWord{{Text: "armor"}}
	cases := []struct {
		name string
		q    c.Query
		want []c.SortKey
	}{
		{"no order", c.Query{}, []c.SortKey{c.SortCreated}},
		{"its own keys", c.Query{Order: by(c.SortName, c.SortSize)}, []c.SortKey{c.SortName, c.SortSize}},
		{"only keys that are none", c.Query{Order: by("x")}, []c.SortKey{c.SortCreated}},
		{"best match with a word", c.Query{Order: by(c.SortMatch, c.SortName), Words: word}, []c.SortKey{c.SortMatch, c.SortName}},
		{"best match without a word", c.Query{Order: by(c.SortMatch, c.SortName)}, []c.SortKey{c.SortName}},
		{"best match alone without a word", c.Query{Order: by(c.SortMatch)}, []c.SortKey{c.SortCreated}},
		{
			"best match with only a negated word",
			c.Query{Order: by(c.SortMatch), Words: []c.SearchWord{{Text: "armor", Negated: true}}},
			[]c.SortKey{c.SortCreated},
		},
		{
			"best match with a word the index has no token for",
			c.Query{Order: by(c.SortMatch), Words: []c.SearchWord{{Text: "..."}}},
			[]c.SortKey{c.SortCreated},
		},
		{"best match with a colour", c.Query{Order: by(c.SortMatch), Colours: []c.ColourTerm{{}}}, []c.SortKey{c.SortMatch}},
		{
			"best match with only a negated colour",
			c.Query{Order: by(c.SortMatch), Colours: []c.ColourTerm{{Negated: true}}},
			[]c.SortKey{c.SortCreated},
		},
		{"position in a collection", c.Query{Order: by(c.SortPosition), Collection: 3}, []c.SortKey{c.SortPosition}},
		{"position outside one", c.Query{Order: by(c.SortPosition, c.SortKind)}, []c.SortKey{c.SortKind}},
	}
	for _, tc := range cases {
		if got := keys(tc.q.Ordered()); !slices.Equal(got, tc.want) {
			t.Errorf("%s: Ordered = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestRankedWantsAWordTheIndexHolds(t *testing.T) {
	cases := []struct {
		name  string
		words []c.SearchWord
		want  bool
	}{
		{"no word", nil, false},
		{"a word", []c.SearchWord{{Text: "armor"}}, true},
		{"a digit", []c.SearchWord{{Text: "2"}}, true},
		{"a CJK character", []c.SearchWord{{Text: "猫"}}, true},
		{"no letter or digit", []c.SearchWord{{Text: "--"}}, false},
		{"negated", []c.SearchWord{{Text: "armor", Negated: true}}, false},
		{"one of them counts", []c.SearchWord{{Text: "armor", Negated: true}, {Text: "?"}, {Text: "arm", Prefix: true}}, true},
	}
	for _, tc := range cases {
		if got := (c.Query{Words: tc.words}).Ranked(); got != tc.want {
			t.Errorf("%s: Ranked = %v, want %v", tc.name, got, tc.want)
		}
	}
}
