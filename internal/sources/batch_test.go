package sources

import (
	"reflect"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

var t0 = time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

// at is a file of folder 1 saved min minutes after t0, from site.
func at(file c.FileID, min int, site string) c.BatchItem {
	return c.BatchItem{File: file, Dir: 1, Created: t0.Add(time.Duration(min) * time.Minute), Site: site}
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
		{"a folder change splits", []c.BatchItem{at(1, 0, "pixiv"), inDir(at(2, 1, "pixiv"), 2), at(3, 2, "pixiv")}, [][]c.FileID{{1}, {2}, {3}}, []string{"pixiv", "pixiv", "pixiv"}},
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
