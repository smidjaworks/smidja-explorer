package vectors_test

import (
	"cmp"
	"context"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// unitVector is a seeded random vector of length one.
func unitVector(r *rand.Rand, dim int) []float32 {
	v := make([]float32, dim)
	for j := range v {
		v[j] = float32(r.NormFloat64())
	}
	unit, _ := vectors.Normalised(v)
	return unit
}

// generated is n files of dim numbers, the first few with a second view
// (a later frame), all held as the Loader holds them.
func generated(t *testing.T, n, dim int, seed uint64) *vectors.Loaded {
	t.Helper()
	r := rand.New(rand.NewPCG(seed, 1))
	l := &vectors.Loaded{Model: "m"}
	for f := 1; f <= n; f++ {
		if err := l.Add(c.FileID(f), c.ViewRef{Kind: c.ViewImage}, unitVector(r, dim)); err != nil {
			t.Fatal(err)
		}
	}
	for f := 1; f <= n/20; f++ {
		if err := l.Add(c.FileID(f*7%n+1), c.ViewRef{Kind: c.ViewImage, Index: 1}, unitVector(r, dim)); err != nil {
			t.Fatal(err)
		}
	}
	return l
}

// reference is the scan in float64 over the same stored halves: every
// file's best view, best first, ties by ID.
func reference(l *vectors.Loaded, query []float32, n int, keep func(c.FileID) bool) []c.FileID {
	best := map[c.FileID]float64{}
	for i := range l.Len() {
		var dot float64
		for j, f := range l.Vector(i) {
			dot += float64(f) * float64(query[j])
		}
		if was, ok := best[l.Files[i]]; !ok || dot > was {
			best[l.Files[i]] = dot
		}
	}
	files := []c.FileID{}
	for f := range best {
		if keep == nil || keep(f) {
			files = append(files, f)
		}
	}
	slices.SortFunc(files, func(a, b c.FileID) int { return cmp.Or(cmp.Compare(best[b], best[a]), cmp.Compare(a, b)) })
	return files[:min(n, len(files))]
}

func hitFiles(hits []vectors.Hit) []c.FileID {
	out := make([]c.FileID, len(hits))
	for i, h := range hits {
		out[i] = h.File
	}
	return out
}

func TestTheScanGivesTheSameTop200AsAFloat64Reference(t *testing.T) {
	l := generated(t, 4000, 1152, 7)
	r := rand.New(rand.NewPCG(99, 2))
	for q := range 5 {
		query := unitVector(r, 1152)
		if q == 0 { // a query close to a stored vector, as find similar's usually is
			query, _ = vectors.Normalised(l.Vector(123))
		}
		hits, err := l.Similar(context.Background(), query, 200, nil)
		if err != nil {
			t.Fatal(err)
		}
		if want := reference(l, query, 200, nil); !slices.Equal(hitFiles(hits), want) {
			t.Fatalf("query %d: the scan's top 200 differ from the float64 reference", q)
		}
		for i, h := range hits {
			if i > 0 && h.Similarity > hits[i-1].Similarity {
				t.Fatalf("query %d: hit %d is better than the one before it", q, i)
			}
		}
	}
}

func TestEachFileIsFoundOnceByItsBestView(t *testing.T) {
	l := &vectors.Loaded{Model: "m"}
	add := func(f c.FileID, index int, vec []float32) {
		if err := l.Add(f, c.ViewRef{Kind: c.ViewImage, Index: index}, vec); err != nil {
			t.Fatal(err)
		}
	}
	add(1, 0, []float32{0, 1})
	add(2, 0, []float32{0.6, 0.8})
	add(1, 1, []float32{1, 0}) // file 1's later frame is the query itself
	hits, err := l.Similar(context.Background(), []float32{1, 0}, 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := hitFiles(hits); !slices.Equal(got, []c.FileID{1, 2}) || hits[0].Similarity != 1 {
		t.Errorf("hits: %+v; want file 1 at 1, then file 2", hits)
	}
}

func TestTheScopeKeepsOnlyItsFiles(t *testing.T) {
	l := generated(t, 500, 64, 3)
	query, _ := vectors.Normalised(l.Vector(10))
	even := func(f c.FileID) bool { return f%2 == 0 }
	hits, err := l.Similar(context.Background(), query, 50, even)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 50 {
		t.Fatalf("%d hits; want 50", len(hits))
	}
	if want := reference(l, query, 50, even); !slices.Equal(hitFiles(hits), want) {
		t.Errorf("hits in scope: %v; want %v", hitFiles(hits), want)
	}
	few, _ := l.Similar(context.Background(), query, 50, func(f c.FileID) bool { return f <= 3 })
	if !slices.Equal(slices.Sorted(slices.Values(hitFiles(few))), []c.FileID{1, 2, 3}) {
		t.Errorf("a scope of three files found %v", hitFiles(few))
	}
}

func TestAQueryOfTheWrongLengthIsRefused(t *testing.T) {
	l := generated(t, 10, 8, 1)
	if _, err := l.Similar(context.Background(), []float32{1, 0}, 5, nil); err == nil {
		t.Error("a query of 2 numbers among vectors of 8 was scanned")
	}
	if hits, err := (&vectors.Loaded{}).Similar(context.Background(), []float32{1}, 5, nil); err != nil || len(hits) != 0 {
		t.Errorf("an empty set: %v, %v", hits, err)
	}
}

func TestTheMeanOfTheSelectionIsOfLengthOne(t *testing.T) {
	mean, ok := vectors.Mean([][]float32{{2, 0}, {0, 5}})
	want := float32(1 / math.Sqrt2)
	if !ok || math.Abs(float64(mean[0]-want)) > 1e-6 || math.Abs(float64(mean[1]-want)) > 1e-6 {
		t.Errorf("mean of two axes: %v, %v; want both %v", mean, ok, want)
	}
	if _, ok := vectors.Mean([][]float32{{1, 0}, {-1, 0}}); ok {
		t.Error("two opposite vectors gave a mean")
	}
	if _, ok := vectors.Mean(nil); ok {
		t.Error("no vectors gave a mean")
	}
}

func TestPerFilePrefersTheWholeFileView(t *testing.T) {
	l := &vectors.Loaded{Model: "m"}
	_ = l.Add(5, c.ViewRef{Kind: c.ViewImage, Index: 2}, []float32{1})
	_ = l.Add(3, c.ViewRef{Kind: c.ViewImage}, []float32{1})
	_ = l.Add(5, c.ViewRef{Kind: c.ViewImage}, []float32{1})
	files, at := l.PerFile()
	if !slices.Equal(files, []c.FileID{3, 5}) || !slices.Equal(at, []int{1, 2}) {
		t.Errorf("per file: %v at %v; want 3, 5 at 1, 2", files, at)
	}
}

// A file's view written again and again replaces its one vector each time,
// before and after a delete makes the held positions again, and another
// view of the same file is a vector of its own.
func TestAViewWrittenAgainReplacesItsOneVector(t *testing.T) {
	ctx := context.Background()
	mem := vectors.NewMemory()
	loader := vectors.NewLoader(mem)
	store := loader.Watch(mem)
	whole, frame := c.ViewRef{Kind: c.ViewImage}, c.ViewRef{Kind: c.ViewImage, Index: 1}
	put := func(f c.FileID, view c.ViewRef, vec []float32) {
		t.Helper()
		if err := store.PutVector(ctx, "m", f, view, vec); err != nil {
			t.Fatal(err)
		}
	}
	put(1, whole, []float32{1, 0})
	put(2, whole, []float32{0, 1})
	if _, err := loader.Get(ctx, "m"); err != nil {
		t.Fatal(err)
	}
	put(1, whole, []float32{0.6, 0.8})
	put(1, whole, []float32{0, 1})
	put(1, frame, []float32{1, 0})
	if err := store.DeleteFileVectors(ctx, []c.FileID{2}); err != nil {
		t.Fatal(err)
	}
	put(1, whole, []float32{0.8, 0.6})
	held, _ := loader.Get(ctx, "m")
	alive := 0
	for i := range held.Len() {
		if held.Alive(i) {
			alive++
		}
	}
	if alive != 2 {
		t.Errorf("%d vectors current; want 2: file 1's whole view and its frame", alive)
	}
	hits, err := held.Similar(ctx, []float32{0.8, 0.6}, 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].File != 1 || hits[0].Similarity < 0.99 {
		t.Errorf("hits %v; want file 1 alone, by its last whole-file vector", hits)
	}
}

// A vector written after the load is found by the next scan; one replaced
// or deleted is not, and what an earlier Get returned does not change.
func TestTheHeldVectorsFollowTheWrites(t *testing.T) {
	ctx := context.Background()
	mem := vectors.NewMemory()
	loader := vectors.NewLoader(mem)
	store := loader.Watch(mem)
	view := c.ViewRef{Kind: c.ViewImage}
	for f, vec := range map[c.FileID][]float32{1: {1, 0}, 2: {0, 1}} {
		if err := store.PutVector(ctx, "m", f, view, vec); err != nil {
			t.Fatal(err)
		}
	}
	before, err := loader.Get(ctx, "m")
	if err != nil {
		t.Fatal(err)
	}
	found := func(l *vectors.Loaded) []c.FileID {
		hits, err := l.Similar(ctx, []float32{1, 0}, 10, nil)
		if err != nil {
			t.Fatal(err)
		}
		return hitFiles(hits)
	}
	if err := store.PutVector(ctx, "m", 3, view, []float32{0.8, 0.6}); err != nil { // a new file
		t.Fatal(err)
	}
	if err := store.PutVector(ctx, "m", 2, view, []float32{0.6, 0.8}); err != nil { // replaced
		t.Fatal(err)
	}
	if err := store.PutVector(ctx, "other", 9, view, []float32{1, 0}); err != nil { // another model
		t.Fatal(err)
	}
	after, _ := loader.Get(ctx, "m")
	if got := found(after); !slices.Equal(got, []c.FileID{1, 3, 2}) {
		t.Errorf("after the writes: %v; want 1, 3, 2", got)
	}
	if hits, _ := after.Similar(ctx, []float32{1, 0}, 10, nil); hits[2].Similarity < 0.59 {
		t.Errorf("file 2 is found by its old vector: %v", hits[2].Similarity)
	}
	if got := found(before); !slices.Equal(got, []c.FileID{1, 2}) {
		t.Errorf("what the first Get returned changed: %v", got)
	}
	if err := store.DeleteFileVectors(ctx, []c.FileID{1}); err != nil {
		t.Fatal(err)
	}
	gone, _ := loader.Get(ctx, "m")
	if got := found(gone); !slices.Equal(got, []c.FileID{3, 2}) {
		t.Errorf("after file 1 was deleted: %v; want 3, 2", got)
	}
	if files, _ := gone.PerFile(); !slices.Equal(files, []c.FileID{2, 3}) {
		t.Errorf("per file after the delete: %v", files)
	}
	if err := store.DeleteModelData(ctx, "m"); err != nil || loader.Holds("m") {
		t.Errorf("the model's data went and its vectors are still held: %v", err)
	}
}

// A picture's faces put again take its face vectors out of the store; the
// held ones go with them, and the picture's other vectors stay. A
// detector's data going lets a recogniser's held vectors go.
func TestTheHeldFaceVectorsFollowTheFaces(t *testing.T) {
	ctx := context.Background()
	memory := vectors.NewMemory()
	loader := vectors.NewLoader(memory)
	store := loader.Watch(memory)
	face := c.ViewRef{Kind: c.ViewFace, Index: 1}
	whole := c.ViewRef{Kind: c.ViewImage}
	look := c.FileFaces{Width: 10, Height: 10}
	for f := c.FileID(1); f <= 2; f++ {
		if err := store.PutFaces(ctx, "det", f, look); err != nil {
			t.Fatal(err)
		}
		if err := store.PutVector(ctx, "rec", f, face, []float32{1, 0}); err != nil {
			t.Fatal(err)
		}
		if err := store.PutVector(ctx, "rec", f, whole, []float32{0, 1}); err != nil {
			t.Fatal(err)
		}
	}
	alive := func() (n int) {
		held, err := loader.Get(ctx, "rec")
		if err != nil {
			t.Fatal(err)
		}
		for i := range held.Len() {
			if held.Alive(i) {
				n++
			}
		}
		return n
	}
	if n := alive(); n != 4 {
		t.Fatalf("%d vectors held, want 4", n)
	}
	if err := store.PutFaces(ctx, "det", 1, look); err != nil {
		t.Fatal(err)
	}
	if n := alive(); n != 3 || !loader.Holds("rec") {
		t.Errorf("%d vectors held after file 1's faces were put again, want 3, still held", n)
	}
	if err := store.DeleteModelData(ctx, "det"); err != nil {
		t.Fatal(err)
	}
	if loader.Holds("rec") {
		t.Errorf("the recogniser's vectors are still held after the detector's data went")
	}
	if n := alive(); n != 2 {
		t.Errorf("%d vectors read again, want the 2 that are not faces", n)
	}
}
