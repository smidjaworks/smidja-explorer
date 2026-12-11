package lookalikes

import (
	"errors"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/layout"

	c "reflib/internal/contracts"
)

// layoutOfLevel is a layout whose cells are v on the left half and 255-v on
// the right: two levels far apart give layouts far apart.
func layoutOfLevel(v byte) []byte {
	cells := make([]byte, layout.Cells)
	for i := range cells {
		cells[i] = v
		if i%layout.Side >= layout.Side/2 {
			cells[i] = 255 - v
		}
	}
	return cells
}

// putLayouts gives the files layouts of the level.
func putLayouts(t *testing.T, l *lookalikeLib, level byte, files ...c.FileID) {
	t.Helper()
	for _, f := range files {
		must(t, l.Vectors.PutLayout(tctx, f, layout.Version, layoutOfLevel(level)))
	}
}

// Find similar by layout finds the files of the same layout first, in its
// scope, counting the files whose layout is not read; it needs no model.
func TestFindSimilarByLayoutFindsTheSameLayoutFirst(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	all := idsIn(t, l.Lib, l.Root)
	asked, same, near, far := all[0], all[1], all[2], all[3]
	putLayouts(t, l, 200, asked, same)
	putLayouts(t, l, 180, near)
	putLayouts(t, l, 20, far)
	must(t, l.Lib.SetActive(tctx, c.RoleEmbedderImage, "")) // no model in use
	res, err := svc.FindSimilarByLayout(tctx, api.SimilarQuery{Files: []int64{int64(asked)}, ScopeQuery: api.ScopeQuery{Scope: api.ScopeFolder, Dir: int64(l.Root)}})
	must(t, err)
	if got := rowIDs(res.Files); !slices.Equal(got, []c.FileID{same, near, far}) {
		t.Errorf("found %v; want %d, %d, %d", got, same, near, far)
	}
	if res.Similarity[0] != 1 || res.Similarity[1] <= res.Similarity[2] || res.InScope != 27 || res.Read != 3 {
		t.Errorf("likeness %v, %d read of %d; want 1 first, 3 of 27", res.Similarity, res.Read, res.InScope)
	}
}

// Without a layout of the files asked about nothing is looked for.
func TestFindSimilarByLayoutWithoutALayoutSaysSo(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	_, err := svc.FindSimilarByLayout(tctx, api.SimilarQuery{Files: []int64{int64(l.Clusters[0][0])}})
	var apiErr *api.APIError
	if !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonLayoutNotRead {
		t.Errorf("no layout read: %v", err)
	}
}

// Why it is here: the two layouts, the score and the cells apart most.
func TestLayoutWhyShowsTheTwoLayouts(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	a, b := l.Clusters[0][0], l.Clusters[0][1]
	putLayouts(t, l, 200, a)
	other := layoutOfLevel(200)
	other[37] = 0
	must(t, l.Vectors.PutLayout(tctx, b, layout.Version, other))
	why, err := svc.LayoutWhy([]int64{int64(a)}, int64(b))
	must(t, err)
	if len(why.Asked) != layout.Cells || len(why.File) != layout.Cells || why.File[37] != 0 || why.Asked[37] != 200.0/255 {
		t.Errorf("the maps: %d and %d cells", len(why.Asked), len(why.File))
	}
	if len(why.Marked) != layout.Marked || why.Marked[0] != 37 || why.Score >= 1 || why.Score < 0.9 {
		t.Errorf("marked %v, score %v; want 37 first, close to 1", why.Marked, why.Score)
	}
}

// A look-alike group's files say their layout likeness to the medoid when
// both are read; -1 otherwise and for the medoid.
func TestAGroupsFilesSayTheirLayout(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	must(t, l.look.Refresh(tctx))
	g := groupsOf(t, svc).Groups[0]
	files, err := svc.LookalikeGroupFiles(g.ID)
	must(t, err)
	var other c.FileID
	for _, m := range files {
		if m.File.ID != g.ID {
			other = c.FileID(m.File.ID)
			break
		}
	}
	putLayouts(t, l, 200, c.FileID(g.ID), other)
	files, err = svc.LookalikeGroupFiles(g.ID)
	must(t, err)
	for _, m := range files {
		want := -1.0
		if c.FileID(m.File.ID) == other {
			want = 1
		}
		if m.Layout != want {
			t.Errorf("file %d: layout %v; want %v", m.File.ID, m.Layout, want)
		}
	}
}
