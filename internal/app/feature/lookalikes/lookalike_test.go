package lookalikes

import (
	"cmp"
	"context"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/library/memlib"
	"reflib/internal/lookalike"

	c "reflib/internal/contracts"
)

// lookalikeLib is a library folder with three clusters of four files alike

// and twenty files alike to nothing; the first cluster is in the folder

// "sub". Every file has a vector of the active embedder "m".

// fill gives the files of sub the first cluster, the first eight of the

// root's the other two, and the rest vectors of their own.

func TestWithoutAnEmbedderNothingIsFound(t *testing.T) {
	t.Parallel()
	svc := NewLookalikeService(NewLookalikes(newBase(memlib.New())))
	if _, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{1}}); reason(err) != api.ReasonNoEmbedder {
		t.Errorf("find similar without vectors: %v", err)
	}
	if _, err := svc.LookalikeGroups(tctx, "", 0, 10); reason(err) != api.ReasonNoEmbedder {
		t.Errorf("groups without vectors: %v", err)
	}
	ready, err := svc.SimilarReady([]int64{1})
	if err != nil || ready.InUse || len(ready.Read) != 0 {
		t.Errorf("ready without vectors: %+v, %v; want not in use", ready, err)
	}
}

// SimilarReady names the files the model has read; SimilarFolder the

// folder a file is in (board 71).

func TestSimilarReadyNamesTheFilesRead(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	in := idsIn(t, l.Lib, l.Sub)
	must(t, l.Vectors.DeleteFileVectors(tctx, []c.FileID{in[1]}))
	ready, err := svc.SimilarReady([]int64{int64(in[0]), int64(in[1]), int64(in[2])})
	must(t, err)
	if !ready.InUse || !slices.Equal(ready.Read, []int64{int64(in[0]), int64(in[2])}) {
		t.Errorf("ready %+v; want in use, %d and %d read", ready, in[0], in[2])
	}
	folder, err := svc.SimilarFolder(int64(in[0]))
	must(t, err)
	if folder.Dir != int64(l.Sub) || folder.Name != "sub" {
		t.Errorf("folder %+v; want sub, %d", folder, l.Sub)
	}
	if _, err := svc.SimilarFolder(999999); err == nil {
		t.Error("the folder of no file: no failure")
	}
}

func TestFindSimilarFindsTheMatesFirstInItsScope(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	asked := l.Clusters[1][0]
	res, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{int64(asked)}, Limit: 5})
	must(t, err)
	got := rowIDs(res.Files)
	if len(got) != 5 || slices.Contains(got, asked) {
		t.Fatalf("found %v; want 5 files without the one asked about", got)
	}
	if mates := got[:3]; !slices.Equal(slices.Sorted(slices.Values(mates)), l.Clusters[1][1:]) {
		t.Errorf("the first three found are %v; want its mates %v", mates, l.Clusters[1][1:])
	}
	if !slices.IsSortedFunc(res.Similarity, func(a, b float64) int { return int(b*1e6 - a*1e6) }) || res.Similarity[0] < 0.8 {
		t.Errorf("similarities %v; want best first, the mates close", res.Similarity)
	}
	inSub, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{int64(asked)}, Scope: api.ScopeFolder, Dir: int64(l.Sub)})
	must(t, err)
	if got := slices.Sorted(slices.Values(rowIDs(inSub.Files))); !slices.Equal(got, l.Clusters[0]) {
		t.Errorf("in sub: %v; want its four files", got)
	}
	inRoot, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{int64(asked)}, Scope: api.ScopeFolder, Dir: int64(l.Root)})
	must(t, err)
	below, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{int64(asked)}, Scope: api.ScopeBelow, Dir: int64(l.Root)})
	must(t, err)
	if len(inRoot.Files) != 27 || len(below.Files) != 31 {
		t.Errorf("%d in the folder and %d below it; want 27 and 31", len(inRoot.Files), len(below.Files))
	}
	if inSub.InScope != 4 || inSub.Read != 4 || below.InScope != 31 || below.Read != 31 {
		t.Errorf("counts in sub %d of %d, below %d of %d; want all read", inSub.Read, inSub.InScope, below.Read, below.InScope)
	}
}

// A file the model has not read counts in the scope, not among those read.

func TestFindSimilarCountsTheFilesNotRead(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	gone := idsIn(t, l.Lib, l.Root)[27]
	must(t, l.Vectors.DeleteFileVectors(tctx, []c.FileID{gone}))
	res, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{int64(l.Clusters[1][0])}, Scope: api.ScopeBelow, Dir: int64(l.Root)})
	must(t, err)
	if res.InScope != 31 || res.Read != 30 || len(res.Files) != 30 {
		t.Errorf("%d read of %d, %d found; want 30 of 31, 30 found", res.Read, res.InScope, len(res.Files))
	}
}

// Take out on the bar (board 112, D4): the files picked leave together,

// one step of undo bringing them all back.

func TestTakeOutOfSeveralIsOneStep(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	must(t, l.look.Refresh(tctx))
	g := groupsOf(t, svc).Groups[0]
	files, err := svc.LookalikeGroupFiles(g.ID)
	must(t, err)
	var others []int64
	for _, m := range files {
		if m.File.ID != g.ID {
			others = append(others, m.File.ID)
		}
	}
	must(t, svc.TakeOutOfGroup(g.ID, others[:2]))
	sizes := conv.Map(groupsOf(t, svc).Groups, func(g api.LookalikeGroup) int { return g.Size })
	if !slices.Equal(sizes, []int{4, 4}) {
		t.Errorf("sizes after taking out two: %v; want 4, 4", sizes)
	}
	must(t, l.undoLast())
	sizes = conv.Map(groupsOf(t, svc).Groups, func(g api.LookalikeGroup) int { return g.Size })
	if !slices.Equal(sizes, []int{4, 4, 4}) {
		t.Errorf("sizes after one undo: %v; want 4, 4, 4", sizes)
	}
}

// A file embedded after the vectors were loaded is found by the next find

// similar, by its new vector.

func TestAFileEmbeddedAfterTheLoadIsFound(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	asked := []int64{int64(l.Clusters[1][0])}
	first, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: asked, Limit: 3})
	must(t, err)
	loner := idsIn(t, l.Lib, l.Root)[20]
	if slices.Contains(rowIDs(first.Files), loner) {
		t.Fatalf("the loner %d is among the first found", loner)
	}
	l.Put(t, loner, l.Centres[1]) // embedded again: now the cluster's centre
	again, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: asked, Limit: 3})
	must(t, err)
	if !slices.Contains(rowIDs(again.Files), loner) {
		t.Errorf("found %v after the new vector; want %d among them", rowIDs(again.Files), loner)
	}
}

func TestImagesLikeTheseUseTheMeanOfTheSelection(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	two := []int64{int64(l.Clusters[2][0]), int64(l.Clusters[2][1])}
	res, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: two, Limit: 2})
	must(t, err)
	if got := slices.Sorted(slices.Values(rowIDs(res.Files))); !slices.Equal(got, l.Clusters[2][2:]) {
		t.Errorf("like these: %v; want the other two of the cluster %v", got, l.Clusters[2][2:])
	}
	if _, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{9999}}); reason(err) != api.ReasonNotEmbedded {
		t.Errorf("a file without a vector: %v", err)
	}
}

func TestTheJobMakesTheGroupsAndTauMovesThem(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	if page := groupsOf(t, svc); page.Total != 0 || page.Tau != float64(lookalike.DefaultTau) {
		t.Fatalf("before the job: %+v", page)
	}
	must(t, l.look.Refresh(tctx))
	page := groupsOf(t, svc)
	if page.Total != 3 || len(page.Groups) != 3 || page.Files != 12 {
		t.Fatalf("groups: %+v; want the three clusters", page)
	}
	for _, g := range page.Groups {
		files, err := svc.LookalikeGroupFiles(g.ID)
		must(t, err)
		if len(g.Others) != 2 || g.Others[0].ID == g.ID || !slices.Contains(memberIDs(files), c.FileID(g.Others[1].ID)) {
			t.Errorf("group %d shows %+v beside its medoid; want two more of its files", g.ID, g.Others)
		}
		if g.Size != 4 || g.Show.ID != g.ID || !slices.ContainsFunc(l.Clusters, func(cl []c.FileID) bool { return slices.Equal(cl, memberIDs(files)) }) {
			t.Errorf("group %d: %d files %v, not a cluster", g.ID, g.Size, memberIDs(files))
		}
	}
	alike, err := svc.LookalikeGroups(tctx, api.LookalikesAlike, 0, 100)
	must(t, err)
	if !slices.IsSortedFunc(alike.Groups, func(a, b api.LookalikeGroup) int { return cmp.Compare(b.Alike, a.Alike) }) ||
		alike.Groups[2].Alike < float64(lookalike.DefaultTau) || alike.Groups[0].Alike > 1 {
		t.Errorf("most alike first: %+v", alike.Groups)
	}
	tau, err := svc.LookalikesTighter()
	must(t, err)
	if want := float64(lookalike.Tighter(lookalike.DefaultTau)); tau != want || groupsOf(t, svc).Tau != want {
		t.Errorf("tighter: %v; want %v", tau, want)
	}
	for range 3 {
		_, err = svc.LookalikesLooser()
		must(t, err)
	}
	if got := groupsOf(t, svc).Tau; float32(got) != lookalike.Looser(lookalike.Looser(lookalike.DefaultTau)) {
		t.Errorf("looser: %v", got)
	}
	if _, err := svc.LookalikeGroupFiles(424242); reason(err) != api.ReasonLookalikeGroup {
		t.Errorf("an unknown group: %v", err)
	}
}

// A picture embedded again after its content changed leaves the group of
// what it was and joins the one it is like now, without a full build.
func TestAPictureEmbeddedAgainMovesToItsNewGroup(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	must(t, l.look.Refresh(tctx))
	moved := l.Clusters[1][0]
	l.Put(t, moved, l.Centres[2])
	must(t, l.look.Refresh(tctx))
	groupOf := func(f c.FileID) []c.FileID {
		g, _, err := l.Vectors.GroupOf(tctx, "m", f)
		must(t, err)
		return g.Members
	}
	if got := groupOf(l.Clusters[1][1]); slices.Contains(got, moved) || !slices.Contains(got, l.Clusters[1][2]) {
		t.Errorf("its old group: %v; want its mates without %d", got, moved)
	}
	if got := groupOf(moved); !slices.Contains(got, l.Clusters[2][0]) {
		t.Errorf("its group: %v; want the cluster %v with it", got, l.Clusters[2])
	}
}

// midway calls a func once when a refresh, which has read the vectors by
// then, reads the cells.
type midway struct {
	c.VectorStore
	then func()
}

func (m *midway) Cells(ctx context.Context, model string) ([][]float32, error) {
	if f := m.then; f != nil {
		m.then = nil
		f()
	}
	return m.VectorStore.Cells(ctx, model)
}

// A picture embedded again while a refresh runs keeps no list of the vector
// before: the next refresh places it by its new one.
func TestAPictureEmbeddedAgainDuringARefreshIsPlacedByTheNext(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	store := &midway{VectorStore: l.Vectors}
	b := newBase(l.Lib)
	b.Held, b.Vectors = l.Held, store
	look := NewLookalikes(b)
	must(t, look.Refresh(tctx))
	moved := l.Clusters[1][0]
	l.Put(t, moved, l.Centres[1]) // its list goes: the refresh makes it
	store.then = func() { l.Put(t, moved, l.Centres[2]) }
	must(t, look.Refresh(tctx))
	must(t, look.Refresh(tctx))
	g, _, err := l.Vectors.GroupOf(tctx, "m", moved)
	must(t, err)
	if !slices.Contains(g.Members, l.Clusters[2][0]) || slices.Contains(g.Members, l.Clusters[1][1]) {
		t.Errorf("its group: %v; want the cluster %v with it", g.Members, l.Clusters[2])
	}
}

func TestTakeOutLeavesTheRestOfTheGroup(t *testing.T) {
	t.Parallel()
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.look)
	must(t, l.look.Refresh(tctx))
	g := groupsOf(t, svc).Groups[0]
	files, err := svc.LookalikeGroupFiles(g.ID)
	must(t, err)
	var others []int64
	for _, m := range files {
		if m.File.ID != g.ID {
			others = append(others, m.File.ID)
		}
	}
	if err := svc.TakeOutOfGroup(g.ID, []int64{others[0], g.ID}); reason(err) != api.ReasonLookalikeGroup {
		t.Errorf("taking out the medoid with another: %v", err)
	}
	if err := svc.TakeOutOfGroup(g.ID, nil); reason(err) != api.ReasonLookalikeGroup {
		t.Errorf("taking out nothing: %v", err)
	}
	must(t, svc.TakeOutOfGroup(g.ID, others[:1]))
	page := groupsOf(t, svc)
	sizes := conv.Map(page.Groups, func(g api.LookalikeGroup) int { return g.Size })
	if !slices.Equal(sizes, []int{4, 4, 3}) {
		t.Errorf("sizes after take out: %v; want 4, 4, 3", sizes)
	}
}

// A file embedded after the vectors were loaded and the cells made finds

// its neighbours and joins its group; the cells stay.

func TestANewFileIsAddedWithoutANewBuild(t *testing.T) {
	t.Parallel()
	ctx := tctx
	l := newLookalikeLib(t)
	k := l
	must(t, k.look.Refresh(ctx))
	cells, err := k.Vectors.Cells(ctx, "m")
	must(t, err)
	fresh := c.FileID(9001)
	l.Put(t, fresh, near(l.R, l.Centres[2], 0.2)) // the vectors held do not have it
	must(t, k.look.Refresh(ctx))
	after, err := k.Vectors.Cells(ctx, "m")
	must(t, err)
	if !slices.EqualFunc(cells, after, slices.Equal[[]float32]) {
		t.Error("the cells were made again for one file")
	}
	g, ok, err := k.Vectors.GroupOf(ctx, "m", fresh)
	must(t, err)
	if !ok || g.Size != 5 || !slices.Contains(g.Members, l.Clusters[2][0]) {
		t.Errorf("the new file is in %+v; want the group of cluster 2, of 5", g)
	}
}

// The job runs after the embedder wrote vectors, beside the classifier,

// and waits while heavy work is held.
