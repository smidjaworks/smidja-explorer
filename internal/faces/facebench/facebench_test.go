package facebench

import (
	"strings"
	"testing"
)

const sample = `0--Parade/a.jpg
2
10 20 50 60 0 0 0 0 0 0
100 100 8 9 0 0 0 1 0 0
0--Parade/none.jpg
0
0 0 0 0 0 0 0 0 0 0
`

func TestReadWiderReadsThePicturesAndFlags(t *testing.T) {
	got, err := ReadWider(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Path != "0--Parade/a.jpg" || len(got[0].Faces) != 2 || len(got[1].Faces) != 0 {
		t.Fatalf("read %+v", got)
	}
	if f := got[0].Faces; f[0].Invalid || !f[1].Invalid || f[0].Box != (Box{10, 20, 50, 60}) {
		t.Fatalf("faces %+v", f)
	}
}

func TestReadWiderRefusesAFileThatEndsEarly(t *testing.T) {
	if _, err := ReadWider(strings.NewReader("a.jpg\n2\n1 2 3 4 0 0 0 0 0 0\n")); err == nil {
		t.Fatal("no error for a missing face line")
	}
}

func TestTallyMatchesEachTruthOnceAndCountsTheFalseThatCount(t *testing.T) {
	tl := NewTally(40)
	truths := []Truth{
		{Box: Box{0, 0, 100, 100}},
		{Box: Box{300, 0, 50, 50}},
		{Box: Box{500, 0, 20, 20}},                // too small: not looked for
		{Box: Box{600, 0, 80, 80}, Invalid: true}, // found, neither hit nor false
	}
	found := []Found{
		{Box: Box{2, 2, 100, 100}, Score: 0.9},
		{Box: Box{0, 0, 100, 100}, Score: 0.8}, // the same face again: false
		{Box: Box{600, 0, 80, 80}, Score: 0.7},
		{Box: Box{800, 0, 30, 30}, Score: 0.7}, // too small to count as false
		{Box: Box{900, 0, 60, 60}, Score: 0.6}, // false
	}
	tl.Add(truths, found)
	if tl.False != 2 || tl.Truths[1] != 1 || tl.Hits[1] != 1 || tl.Truths[0] != 1 || tl.Hits[0] != 0 {
		t.Fatalf("tally %+v", tl)
	}
	if r := tl.Recall(); r != 0.5 {
		t.Fatalf("recall %v", r)
	}
	if s := tl.String(); !strings.Contains(s, "all 50.0%") {
		t.Fatalf("line %q", s)
	}
}

func FuzzReadWider(f *testing.F) {
	f.Add(sample)
	f.Fuzz(func(t *testing.T, s string) {
		_, _ = ReadWider(strings.NewReader(s))
	})
}
