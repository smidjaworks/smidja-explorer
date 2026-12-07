package app

import (
	"cmp"
	"encoding/json"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/library/memlib"
	"reflib/internal/lookalike"
	"reflib/internal/platform/platformtest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// lookalikeLib is a library folder with three clusters of four files alike
// and twenty files alike to nothing; the first cluster is in the folder
// "sub". Every file has a vector of the active embedder "m".
type lookalikeLib struct {
	core     *Core
	root     c.DirID
	sub      c.DirID
	clusters [][]c.FileID
	centres  [][]float32
	r        *rand.Rand
}

const lookDim = 16

func near(r *rand.Rand, centre []float32, sigma float64) []float32 {
	v := make([]float32, len(centre))
	for j := range v {
		v[j] = centre[j] + float32(sigma*r.NormFloat64()/4)
	}
	unit, _ := vectors.Normalised(v)
	return unit
}

func newLookalikeLib(t *testing.T) *lookalikeLib {
	t.Helper()
	ctx := tctx
	lib := memlib.New()
	rootPath := filepath.Join(t.TempDir(), "lib")
	subPath := filepath.Join(rootPath, "sub")
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	entries := func(prefix string, n int) []c.ScanEntry {
		out := []c.ScanEntry{}
		for i := range n {
			out = append(out, c.ScanEntry{Name: prefix + string(rune('a'+i)) + ".png", Size: int64(i + 1), ModifiedAt: at})
		}
		return out
	}
	must(t, lib.UpsertScan(ctx, subPath, entries("s", 4)))
	must(t, lib.UpsertScan(ctx, rootPath, entries("r", 28)))
	root, err := lib.EnsureDir(ctx, rootPath)
	must(t, err)
	sub, err := lib.EnsureDir(ctx, subPath)
	must(t, err)
	must(t, lib.SetLibrary(ctx, root.ID, true))
	must(t, lib.PutModel(ctx, c.InstalledModel{ID: "m", Role: c.RoleEmbedderImage, Manifest: json.RawMessage(`{}`)}))
	must(t, lib.SetActive(ctx, c.RoleEmbedderImage, "m"))
	core := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	store := vectors.NewMemory()
	core.Held = vectors.NewLoader(store)
	core.Vectors = core.Held.Watch(store)
	core.UseLookalikes(NewLookalikes(core.Base))
	l := &lookalikeLib{core: core, root: root.ID, sub: sub.ID, r: rand.New(rand.NewPCG(3, 4))}
	l.fill(t, idsIn(t, core, sub.ID), idsIn(t, core, root.ID))
	return l
}

func idsIn(t *testing.T, k *Core, dir c.DirID) []c.FileID {
	t.Helper()
	out, err := k.Lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{dir}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	must(t, err)
	return out
}

// fill gives the files of sub the first cluster, the first eight of the
// root's the other two, and the rest vectors of their own.
func (l *lookalikeLib) fill(t *testing.T, sub, root []c.FileID) {
	t.Helper()
	l.clusters = [][]c.FileID{sub, root[:4], root[4:8]}
	zero := make([]float32, lookDim)
	for _, members := range l.clusters {
		centre := near(l.r, zero, 1)
		l.centres = append(l.centres, centre)
		for _, f := range members {
			l.put(t, f, near(l.r, centre, 0.2))
		}
	}
	for _, f := range root[8:] {
		l.put(t, f, near(l.r, zero, 1))
	}
}

func (l *lookalikeLib) put(t *testing.T, f c.FileID, vec []float32) {
	t.Helper()
	must(t, l.core.Vectors.PutVector(tctx, "m", f, c.ViewRef{Kind: c.ViewImage}, vec))
}

func rowIDs(rows []api.FileRow) []c.FileID {
	return conv.Map(rows, func(r api.FileRow) c.FileID { return c.FileID(r.ID) })
}

func memberIDs(members []api.LookalikeMember) []c.FileID {
	return conv.Map(members, func(m api.LookalikeMember) c.FileID { return c.FileID(m.File.ID) })
}

func TestWithoutAnEmbedderNothingIsFound(t *testing.T) {
	core := NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	svc := NewLookalikeService(NewLookalikes(core.Base))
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
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	in := idsIn(t, l.core, l.sub)
	must(t, l.core.Vectors.DeleteFileVectors(tctx, []c.FileID{in[1]}))
	ready, err := svc.SimilarReady([]int64{int64(in[0]), int64(in[1]), int64(in[2])})
	must(t, err)
	if !ready.InUse || !slices.Equal(ready.Read, []int64{int64(in[0]), int64(in[2])}) {
		t.Errorf("ready %+v; want in use, %d and %d read", ready, in[0], in[2])
	}
	folder, err := svc.SimilarFolder(int64(in[0]))
	must(t, err)
	if folder.Dir != int64(l.sub) || folder.Name != "sub" {
		t.Errorf("folder %+v; want sub, %d", folder, l.sub)
	}
	if _, err := svc.SimilarFolder(999999); err == nil {
		t.Error("the folder of no file: no failure")
	}
}

func TestFindSimilarFindsTheMatesFirstInItsScope(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	asked := l.clusters[1][0]
	res, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{int64(asked)}, Limit: 5})
	must(t, err)
	got := rowIDs(res.Files)
	if len(got) != 5 || slices.Contains(got, asked) {
		t.Fatalf("found %v; want 5 files without the one asked about", got)
	}
	if mates := got[:3]; !slices.Equal(slices.Sorted(slices.Values(mates)), l.clusters[1][1:]) {
		t.Errorf("the first three found are %v; want its mates %v", mates, l.clusters[1][1:])
	}
	if !slices.IsSortedFunc(res.Similarity, func(a, b float64) int { return int(b*1e6 - a*1e6) }) || res.Similarity[0] < 0.8 {
		t.Errorf("similarities %v; want best first, the mates close", res.Similarity)
	}
	inSub, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{int64(asked)}, Scope: api.ScopeFolder, Dir: int64(l.sub)})
	must(t, err)
	if got := slices.Sorted(slices.Values(rowIDs(inSub.Files))); !slices.Equal(got, l.clusters[0]) {
		t.Errorf("in sub: %v; want its four files", got)
	}
	inRoot, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{int64(asked)}, Scope: api.ScopeFolder, Dir: int64(l.root)})
	must(t, err)
	below, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{int64(asked)}, Scope: api.ScopeBelow, Dir: int64(l.root)})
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
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	gone := idsIn(t, l.core, l.root)[27]
	must(t, l.core.Vectors.DeleteFileVectors(tctx, []c.FileID{gone}))
	res, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{int64(l.clusters[1][0])}, Scope: api.ScopeBelow, Dir: int64(l.root)})
	must(t, err)
	if res.InScope != 31 || res.Read != 30 || len(res.Files) != 30 {
		t.Errorf("%d read of %d, %d found; want 30 of 31, 30 found", res.Read, res.InScope, len(res.Files))
	}
}

// Take out on the bar (board 112, D4): the files picked leave together,
// one step of undo bringing them all back.
func TestTakeOutOfSeveralIsOneStep(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	must(t, l.core.Lookalikes.Refresh(tctx))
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
	if _, err := NewUndoService(l.core).Undo(); err != nil {
		t.Fatal(err)
	}
	l.core.Life.Wait()
	sizes = conv.Map(groupsOf(t, svc).Groups, func(g api.LookalikeGroup) int { return g.Size })
	if !slices.Equal(sizes, []int{4, 4, 4}) {
		t.Errorf("sizes after one undo: %v; want 4, 4, 4", sizes)
	}
}

// A file embedded after the vectors were loaded is found by the next find
// similar, by its new vector.
func TestAFileEmbeddedAfterTheLoadIsFound(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	asked := []int64{int64(l.clusters[1][0])}
	first, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: asked, Limit: 3})
	must(t, err)
	loner := idsIn(t, l.core, l.root)[20]
	if slices.Contains(rowIDs(first.Files), loner) {
		t.Fatalf("the loner %d is among the first found", loner)
	}
	l.put(t, loner, l.centres[1]) // embedded again: now the cluster's centre
	again, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: asked, Limit: 3})
	must(t, err)
	if !slices.Contains(rowIDs(again.Files), loner) {
		t.Errorf("found %v after the new vector; want %d among them", rowIDs(again.Files), loner)
	}
}

func TestImagesLikeTheseUseTheMeanOfTheSelection(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	two := []int64{int64(l.clusters[2][0]), int64(l.clusters[2][1])}
	res, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: two, Limit: 2})
	must(t, err)
	if got := slices.Sorted(slices.Values(rowIDs(res.Files))); !slices.Equal(got, l.clusters[2][2:]) {
		t.Errorf("like these: %v; want the other two of the cluster %v", got, l.clusters[2][2:])
	}
	if _, err := svc.FindSimilar(tctx, api.SimilarQuery{Files: []int64{9999}}); reason(err) != api.ReasonNotEmbedded {
		t.Errorf("a file without a vector: %v", err)
	}
}

func groupsOf(t *testing.T, svc *LookalikeService) api.LookalikePage {
	t.Helper()
	page, err := svc.LookalikeGroups(tctx, api.LookalikesLargest, 0, 100)
	must(t, err)
	return page
}

func TestTheJobMakesTheGroupsAndTauMovesThem(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	if page := groupsOf(t, svc); page.Total != 0 || page.Tau != float64(lookalike.DefaultTau) {
		t.Fatalf("before the job: %+v", page)
	}
	must(t, l.core.Lookalikes.Refresh(tctx))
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
		if g.Size != 4 || g.Show.ID != g.ID || !slices.ContainsFunc(l.clusters, func(cl []c.FileID) bool { return slices.Equal(cl, memberIDs(files)) }) {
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

func TestNotAlikeHidesAGroupAndUndoBringsItBack(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	must(t, l.core.Lookalikes.Refresh(tctx))
	first := groupsOf(t, svc).Groups[0]
	must(t, svc.NotAlike(first.ID))
	if page := groupsOf(t, svc); page.Total != 2 {
		t.Fatalf("after not alike: %d groups; want 2", page.Total)
	}
	if _, err := NewUndoService(l.core).Undo(); err != nil {
		t.Fatal(err)
	}
	l.core.Life.Wait()
	if page := groupsOf(t, svc); page.Total != 3 {
		t.Errorf("after undo: %d groups; want 3", page.Total)
	}
}

func TestTakeOutLeavesTheRestOfTheGroup(t *testing.T) {
	l := newLookalikeLib(t)
	svc := NewLookalikeService(l.core.Lookalikes)
	must(t, l.core.Lookalikes.Refresh(tctx))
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
	ctx := tctx
	l := newLookalikeLib(t)
	k := l.core
	must(t, k.Lookalikes.Refresh(ctx))
	cells, err := k.Vectors.Cells(ctx, "m")
	must(t, err)
	fresh := c.FileID(9001)
	l.put(t, fresh, near(l.r, l.centres[2], 0.2)) // the vectors held do not have it
	must(t, k.Lookalikes.Refresh(ctx))
	after, err := k.Vectors.Cells(ctx, "m")
	must(t, err)
	if !slices.EqualFunc(cells, after, slices.Equal[[]float32]) {
		t.Error("the cells were made again for one file")
	}
	g, ok, err := k.Vectors.GroupOf(ctx, "m", fresh)
	must(t, err)
	if !ok || g.Size != 5 || !slices.Contains(g.Members, l.clusters[2][0]) {
		t.Errorf("the new file is in %+v; want the group of cluster 2, of 5", g)
	}
}

// The job runs after the embedder wrote vectors, beside the classifier,
// and waits while heavy work is held.
func TestTheJobRunsAfterTheEmbedderAndWaitsWhileHeld(t *testing.T) {
	ctx := tctx
	r := newModelRig(t, 6)
	r.core.Held = vectors.NewLoader(r.vecs)
	r.core.Vectors = r.vecs
	r.core.UseClassifier(NewClassifier(r.lib, r.vecs, r.core.Held))
	look := NewLookalikes(r.core.Base)
	look.Settle = 0
	var held atomic.Bool
	held.Store(true)
	look.Held = held.Load
	r.core.UseLookalikes(look)
	look.Start()
	t.Cleanup(look.Stop)
	r.install(t, embedderInfo(siglipID), c.RoleEmbedderImage)
	r.drain(t)
	cells := func() int {
		got, err := r.vecs.Cells(ctx, siglipID)
		must(t, err)
		return len(got)
	}
	time.Sleep(100 * time.Millisecond) // a chance to run, were it not held
	if n := cells(); n != 0 {
		t.Fatalf("%d cells made while heavy work was held", n)
	}
	held.Store(false)
	deadline := time.Now().Add(10 * time.Second)
	for cells() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the job did not run after the embedder wrote vectors")
		}
		time.Sleep(20 * time.Millisecond)
	}
	var lists int
	for {
		lists = 0
		must(t, r.vecs.EachNeighbours(ctx, siglipID, func(c.Neighbours) error { lists++; return nil }))
		if lists == len(r.files) || time.Now().After(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if lists != len(r.files) {
		t.Errorf("%d neighbour lists; want one for each of the %d files embedded", lists, len(r.files))
	}
}
