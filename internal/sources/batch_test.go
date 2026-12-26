package sources

import (
	"reflect"
	"slices"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

var t0 = time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

// at is a file of folder 1 saved so many minutes after t0, from site.
func at(file c.FileID, minutes int, site string) c.BatchItem {
	return c.BatchItem{File: file, Dir: 1, Created: t0.Add(time.Duration(minutes) * time.Minute), Site: site}
}

func inDir(it c.BatchItem, d c.DirID) c.BatchItem { it.Dir = d; return it }

func inBatch(it c.BatchItem, b c.BatchID, labelled bool) c.BatchItem {
	it.Batch, it.Labelled = b, labelled
	return it
}

// files is the files of each group, for comparing.
func files(groups []c.BatchGroup) [][]c.FileID {
	out := [][]c.FileID{}
	for _, g := range groups {
		out = append(out, g.Files)
	}
	return out
}

func TestSplit(t *testing.T) {
	tests := []struct {
		name  string
		items []c.BatchItem
		want  [][]c.FileID
		sites []string
	}{
		{"nothing", nil, [][]c.FileID{}, nil},
		{"one run", []c.BatchItem{at(1, 0, "pixiv"), at(2, 4, "pixiv"), at(3, 14, "pixiv")}, [][]c.FileID{{1, 2, 3}}, []string{"pixiv"}},
		{"a gap of exactly ten minutes joins", []c.BatchItem{at(1, 0, ""), at(2, 10, "")}, [][]c.FileID{{1, 2}}, []string{""}},
		{"a gap over ten minutes splits", []c.BatchItem{at(1, 0, "pixiv"), at(2, 11, "pixiv")}, [][]c.FileID{{1}, {2}}, []string{"pixiv", "pixiv"}},
		{"a site change splits", []c.BatchItem{at(1, 0, "pixiv"), at(2, 1, "twitter")}, [][]c.FileID{{1}, {2}}, []string{"pixiv", "twitter"}},
		{"a folder change splits", []c.BatchItem{at(1, 0, "pixiv"), inDir(at(2, 1, "pixiv"), 2)}, [][]c.FileID{{1}, {2}}, []string{"pixiv", "pixiv"}},
		{
			"another folder's files in between do not split",
			[]c.BatchItem{at(1, 0, "pixiv"), inDir(at(2, 1, "pixiv"), 2), at(3, 2, "pixiv"), inDir(at(4, 3, ""), 2)},
			[][]c.FileID{{1, 3}, {2, 4}},
			[]string{"pixiv", "pixiv"},
		},
		{
			"equal times in two folders",
			[]c.BatchItem{at(1, 0, ""), inDir(at(2, 0, ""), 2), at(3, 0, "")},
			[][]c.FileID{{1, 3}, {2}},
			[]string{"", ""},
		},
		{
			"sites taking turns in one folder split at each change",
			[]c.BatchItem{at(1, 0, "pixiv"), at(2, 1, "twitter"), at(3, 2, "pixiv")},
			[][]c.FileID{{1}, {2}, {3}},
			[]string{"pixiv", "twitter", "pixiv"},
		},
		{
			"a labelled batch in another folder does not end the run",
			[]c.BatchItem{at(1, 0, "pixiv"), inBatch(inDir(at(2, 1, "pixiv"), 2), 7, true), at(3, 2, "pixiv")},
			[][]c.FileID{{1, 3}},
			[]string{"pixiv"},
		},
		{
			"a file with no site joins the batch around it",
			[]c.BatchItem{at(1, 0, "pixiv"), at(2, 3, ""), at(3, 6, "pixiv"), at(4, 7, ""), at(5, 8, "twitter")},
			[][]c.FileID{{1, 2, 3, 4}, {5}},
			[]string{"pixiv", "twitter"},
		},
		{"no site first, then one", []c.BatchItem{at(1, 0, ""), at(2, 1, "danbooru")}, [][]c.FileID{{1, 2}}, []string{"danbooru"}},
		{"no site joins only within the gap", []c.BatchItem{at(1, 0, "pixiv"), at(2, 20, "")}, [][]c.FileID{{1}, {2}}, []string{"pixiv", ""}},
		{
			"a labelled batch is kept and ends the run",
			[]c.BatchItem{at(1, 0, "pixiv"), inBatch(at(2, 1, "pixiv"), 7, true), inBatch(at(3, 2, "pixiv"), 7, true), at(4, 3, "pixiv")},
			[][]c.FileID{{1}, {4}},
			[]string{"pixiv", "pixiv"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			groups := Split(tt.items, Gap)
			if got := files(groups); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
			for i, g := range groups {
				if g.Site != tt.sites[i] {
					t.Errorf("group %d: site %q, want %q", i, g.Site, tt.sites[i])
				}
			}
		})
	}
}

func TestSplitSpanAndFolder(t *testing.T) {
	g := Split([]c.BatchItem{inDir(at(1, 0, ""), 5), inDir(at(2, 9, ""), 5)}, Gap)
	if len(g) != 1 || !g[0].StartedAt.Equal(t0) || !g[0].EndedAt.Equal(t0.Add(9*time.Minute)) || g[0].Dir != 5 {
		t.Errorf("got %+v", g)
	}
}

func TestAssignKeepsBatches(t *testing.T) {
	items := []c.BatchItem{
		inBatch(at(1, 0, "pixiv"), 3, false), inBatch(at(2, 1, "pixiv"), 3, false), at(3, 2, "pixiv"),
		inBatch(at(4, 30, "pixiv"), 3, false), inBatch(at(5, 31, "pixiv"), 4, false),
		inBatch(at(6, 60, "pixiv"), 9, true),
		at(7, 90, "pixiv"),
	}
	groups := Split(items, Gap)
	scope := Assign(groups, items)
	got := []c.BatchID{}
	for _, g := range groups {
		got = append(got, g.ID)
	}
	// {1,2,3} keeps 3; {4,5} ties between 3 (taken) and 4; {7} is new.
	if want := []c.BatchID{3, 4, 0}; !reflect.DeepEqual(got, want) {
		t.Errorf("IDs %v, want %v", got, want)
	}
	if want := []c.BatchID{3, 4}; !reflect.DeepEqual(scope, want) {
		t.Errorf("scope %v, want %v", scope, want)
	}
}

// windowOf is what BatchItems gives for the time from to: the items
// created in it, and every file of a batch one of them is in.
func windowOf(items []c.BatchItem, from, to time.Time) []c.BatchItem {
	touched := map[c.BatchID]bool{}
	in := func(it c.BatchItem) bool { return !it.Created.Before(from) && !it.Created.After(to) }
	for _, it := range items {
		if in(it) && it.Batch != 0 {
			touched[it.Batch] = true
		}
	}
	out := []c.BatchItem{}
	for _, it := range items {
		if in(it) || touched[it.Batch] {
			out = append(out, it)
		}
	}
	return out
}

// grouped stores the groups' IDs in the items, as SaveBatches would.
func grouped(items []c.BatchItem, groups []c.BatchGroup, next *c.BatchID) []c.BatchItem {
	of := map[c.FileID]c.BatchID{}
	for _, g := range groups {
		id := g.ID
		if id == 0 {
			*next++
			id = *next
		}
		for _, f := range g.Files {
			of[f] = id
		}
	}
	out := slices.Clone(items)
	for i := range out {
		if b, ok := of[out[i].File]; ok {
			out[i].Batch = b
		}
	}
	return out
}

// The grouping of the time around new files gives the batches a whole
// pass gives, whatever other folders saved in between.
func TestSplitWindowMatchesWholePass(t *testing.T) {
	all := []c.BatchItem{
		at(1, 0, ""), inDir(at(2, 0, ""), 2), at(3, 0, ""), inDir(at(4, 2, "pixiv"), 2),
		at(5, 4, "pixiv"), inDir(at(6, 5, ""), 3), at(7, 9, ""), inDir(at(8, 30, ""), 2), at(9, 31, ""),
	}
	whole := files(Split(all, Gap))
	// First only the files of folder 1 were read; then the others came.
	var next c.BatchID
	first := slices.DeleteFunc(slices.Clone(all), func(it c.BatchItem) bool { return it.Dir != 1 })
	groups := Split(first, Gap)
	Assign(groups, first)
	stored := grouped(all, groups, &next)
	first = grouped(first, groups, &next)
	before := batchesOf(first)
	window := windowOf(stored, t0.Add(-Gap), t0.Add(30*time.Minute+Gap))
	groups = Split(window, Gap)
	Assign(groups, window)
	stored = grouped(stored, groups, &next)
	if got := batchesOf(stored); !reflect.DeepEqual(got, whole) {
		t.Errorf("window gave %v, a whole pass %v", got, whole)
	}
	after := batchesOf(slices.DeleteFunc(slices.Clone(stored), func(it c.BatchItem) bool { return it.Dir != 1 }))
	if !reflect.DeepEqual(after, before) {
		t.Errorf("folder 1 went from %v to %v when other folders were read", before, after)
	}
}

// batchesOf is the files of each stored batch, in order of the first.
func batchesOf(items []c.BatchItem) [][]c.FileID {
	index := map[c.BatchID]int{}
	out := [][]c.FileID{}
	for _, it := range items {
		i, ok := index[it.Batch]
		if !ok {
			i = len(out)
			index[it.Batch] = i
			out = append(out, nil)
		}
		out[i] = append(out[i], it.File)
	}
	return out
}
