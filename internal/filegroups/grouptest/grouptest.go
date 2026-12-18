// Package grouptest is the tests every contracts.FileGrouper passes.
package grouptest

import (
	"math/rand/v2"
	"reflect"
	"regexp"
	"slices"
	"testing"

	"reflib/internal/formats"

	c "reflib/internal/contracts"
)

// names are a folder with something for every grouper, and what they must
// leave alone.
var names = []string{
	"film.mp4", "film.srt", "film.en.srt", "Film.CS.SRT", "film.en.forced.ass", "filming.srt", "film", ".srt", "twice.mp4", "twice.mkv", "twice.srt",
	"part.mp4", "part.two.mp4", "part.two.en.vtt", "a.png", "a.png.xmp", "a.png.reflib.json", "a.png.json", "a.json", "data.csv.json", "b.png.xmp", "knight.sequence.reflib.json",
	"DSC_1.jpg", "DSC_1.NEF", "DSC_1.NEF.xmp", "DSC_2.nef", "DSC_3.jpg", "DSC_3.jpeg", "DSC_3.cr2", "ž.mp4", "Ž.cs.srt", "notes.txt",
}

// Run tests a grouper.
func Run(t *testing.T, g c.FileGrouper) {
	t.Helper()
	if !regexp.MustCompile(`^[a-z0-9]+$`).MatchString(g.Name()) || g.Version() < 1 {
		t.Errorf("name %q, version %d", g.Name(), g.Version())
	}
	if got := g.Group(nil); len(got) != 0 {
		t.Errorf("of no files: %+v", got)
	}
	want := g.Group(inputs(names))
	if len(want) == 0 {
		t.Error("it finds nothing in a folder with something for every grouper")
	}
	checkGroups(t, want)
	for range 5 {
		mixed := slices.Clone(names)
		rand.Shuffle(len(mixed), func(i, j int) { mixed[i], mixed[j] = mixed[j], mixed[i] })
		if got := g.Group(inputs(mixed)); !reflect.DeepEqual(got, want) {
			t.Fatalf("in another order: %+v, want %+v", got, want)
		}
	}
}

func inputs(of []string) []c.GroupInput {
	out := make([]c.GroupInput, len(of))
	for i, n := range of {
		out[i] = c.GroupInput{Name: n, Kind: formats.App().KindOf(n)}
	}
	return out
}

// checkGroups checks each file is given, in one group at most, and the
// order.
func checkGroups(t *testing.T, groups []c.FoundGroup) {
	t.Helper()
	seen := map[string]bool{}
	take := func(name string) {
		if !slices.Contains(names, name) || seen[name] {
			t.Errorf("%q is not given, or in two groups", name)
		}
		seen[name] = true
	}
	for i, g := range groups {
		take(g.Lead)
		if len(g.Parts) == 0 || i > 0 && groups[i-1].Lead >= g.Lead {
			t.Errorf("%q has no part, or is out of order", g.Lead)
		}
		for j, p := range g.Parts {
			take(p.Name)
			if p.Role == "" || j > 0 && g.Parts[j-1].Name >= p.Name {
				t.Errorf("%q has no role, or is out of order", p.Name)
			}
		}
	}
}
