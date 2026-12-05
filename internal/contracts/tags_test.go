package contracts_test

import (
	"fmt"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

func TestAnsweredAreTheProducersOfAnAnswer(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		s    c.TagState
		want []string
	}{
		{"confirmed gains the owner", []string{c.ProducerTagger}, c.TagConfirmed, []string{c.ProducerTagger, c.ProducerManual}},
		{"the owner once", []string{c.ProducerManual, c.ProducerTagger}, c.TagConfirmed, []string{c.ProducerManual, c.ProducerTagger}},
		{"rejected keeps its producers", []string{c.ProducerTagger}, c.TagRejected, []string{c.ProducerTagger}},
		{"confirmed with none", nil, c.TagConfirmed, []string{c.ProducerManual}},
		{"rejected with none is the owner's", nil, c.TagRejected, []string{c.ProducerManual}},
	}
	for _, tc := range cases {
		if got := c.Answered(tc.in, tc.s); !slices.Equal(got, tc.want) {
			t.Errorf("%s: Answered = %v, want %v", tc.name, got, tc.want)
		}
	}
	in := make([]string, 1, 4)
	in[0] = c.ProducerTagger
	c.Answered(in, c.TagConfirmed)
	if got := in[:2]; got[1] != "" {
		t.Errorf("Answered wrote into the producers it was given: %v", got)
	}
}

func links(n int) []c.TagLink {
	out := make([]c.TagLink, n)
	for i := range out {
		out[i] = c.TagLink{URL: fmt.Sprintf("https://example.com/%d", i)}
	}
	return out
}

func TestCleanTagLinksAreTheLinksAsStored(t *testing.T) {
	cases := []struct {
		name string
		in   []c.TagLink
		want []c.TagLink
		ok   bool
	}{
		{"none", nil, []c.TagLink{}, true},
		{
			"trimmed",
			[]c.TagLink{{URL: " https://example.com/a ", Title: "\tA page \n"}},
			[]c.TagLink{{URL: "https://example.com/a", Title: "A page"}},
			true,
		},
		{
			"an address twice kept once, the first",
			[]c.TagLink{{URL: "https://example.com/a", Title: "one"}, {URL: "http://example.com/b"}, {URL: " https://example.com/a", Title: "two"}},
			[]c.TagLink{{URL: "https://example.com/a", Title: "one"}, {URL: "http://example.com/b"}},
			true,
		},
		{"the most", links(c.MaxTagLinks), links(c.MaxTagLinks), true},
		{"the most, one of them twice", append(links(c.MaxTagLinks), links(1)...), links(c.MaxTagLinks), true},
		{"one more than the most", links(c.MaxTagLinks + 1), links(c.MaxTagLinks + 1), false},
		{"not http or https", []c.TagLink{{URL: "https://example.com/a"}, {URL: "file:///c:/a.png"}}, nil, false},
		{"no host", []c.TagLink{{URL: "https://"}}, nil, false},
		{"no address", []c.TagLink{{Title: "A page"}}, nil, false},
	}
	for _, tc := range cases {
		got, ok := c.CleanTagLinks(tc.in)
		if ok != tc.ok || !slices.Equal(got, tc.want) || (tc.want != nil) != (got != nil) {
			t.Errorf("%s: CleanTagLinks = %v, %v, want %v, %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

func TestJoinTagLinksAreBothTagsLinksOnce(t *testing.T) {
	a, b, b2, d := c.TagLink{URL: "https://a"}, c.TagLink{URL: "https://b", Title: "into's"}, c.TagLink{URL: "https://b", Title: "from's"}, c.TagLink{URL: "https://d"}
	cases := []struct {
		name       string
		into, from []c.TagLink
		want       []c.TagLink
	}{
		{"into's, then from's", []c.TagLink{a}, []c.TagLink{d}, []c.TagLink{a, d}},
		{"one of both is into's", []c.TagLink{a, b}, []c.TagLink{b2, d}, []c.TagLink{a, b, d}},
		{"from none", []c.TagLink{a}, nil, []c.TagLink{a}},
		{"into none", nil, []c.TagLink{d, a}, []c.TagLink{d, a}},
		{"neither", nil, nil, nil},
		{"at most MaxTagLinks, into's first", links(c.MaxTagLinks - 1), []c.TagLink{a, d}, append(links(c.MaxTagLinks-1), a)},
	}
	for _, tc := range cases {
		into := slices.Clone(tc.into)
		if got := c.JoinTagLinks(tc.into, tc.from); !slices.Equal(got, tc.want) {
			t.Errorf("%s: JoinTagLinks = %v, want %v", tc.name, got, tc.want)
		}
		if !slices.Equal(tc.into, into) {
			t.Errorf("%s: JoinTagLinks changed into: %v", tc.name, tc.into)
		}
	}
}
