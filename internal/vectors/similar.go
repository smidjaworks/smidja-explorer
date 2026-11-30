package vectors

import (
	"cmp"
	"container/heap"
	"context"
	"fmt"
	"math"
	"runtime"
	"slices"
	"sync"

	c "reflib/internal/contracts"
)

// Find similar (ADR 0047 §5): a plain scan over the vectors in memory, no
// index. Each stored half is widened by a table of every half, then
// multiplied into the query; the vectors are split across a few goroutines
// and the best of each file kept. The scan is exact: the same vectors give
// the same files in the same order every time.

// halves is every half as a float32, by its bits: 256 KB, kept in the
// CPU's cache while a scan runs.
var halves = func() *[1 << 16]float32 {
	var t [1 << 16]float32
	for h := range t {
		t[h] = FromHalf(uint16(h))
	}
	return &t
}()

// Widen is a half as a float32, by the table.
func Widen(h uint16) float32 { return halves[h] }

// Dot is the dot product of stored halves with q, which has as many
// numbers. Four sums run side by side, so the products do not wait on one
// another.
func Dot(h []uint16, q []float32) float32 {
	h = h[:len(q)]
	var s0, s1, s2, s3 float32
	n := len(q) &^ 3
	for j := 0; j < n; j += 4 {
		s0 += halves[h[j]] * q[j]
		s1 += halves[h[j+1]] * q[j+1]
		s2 += halves[h[j+2]] * q[j+2]
		s3 += halves[h[j+3]] * q[j+3]
	}
	for j := n; j < len(q); j++ {
		s0 += halves[h[j]] * q[j]
	}
	return (s0 + s1) + (s2 + s3)
}

// HalvesOf returns vector i as stored, without a copy: nobody changes it.
func (l *Loaded) HalvesOf(i int) []uint16 { return l.Halves[i*l.Dim : (i+1)*l.Dim] }

// Hit is a file found alike, and the cosine similarity of its best view.
type Hit struct {
	File       c.FileID
	Similarity float32
}

// Normalised returns vec at length one, in a new slice; ok is false for a
// vector of length zero or one that is not a number.
func Normalised(vec []float32) ([]float32, bool) {
	var sum float64
	for _, f := range vec {
		sum += float64(f) * float64(f)
	}
	norm := math.Sqrt(sum)
	if norm == 0 || math.IsNaN(norm) || math.IsInf(norm, 0) {
		return nil, false
	}
	out := make([]float32, len(vec))
	for i, f := range vec {
		out[i] = float32(float64(f) / norm)
	}
	return out, true
}

// Mean is "images like these" (ADR 0044, 0047 §5): the mean of the given
// vectors, each first made of length one, made of length one itself. ok is
// false when there is none, or they cancel out.
func Mean(vecs [][]float32) ([]float32, bool) {
	if len(vecs) == 0 {
		return nil, false
	}
	sum := make([]float64, len(vecs[0]))
	for _, v := range vecs {
		unit, ok := Normalised(v)
		if !ok || len(unit) != len(sum) {
			continue
		}
		for j, f := range unit {
			sum[j] += float64(f)
		}
	}
	mean := make([]float32, len(sum))
	for j, f := range sum {
		mean[j] = float32(f)
	}
	return Normalised(mean)
}

// Similar returns the n files most like query, best first, ties by file
// ID; a file with several views counts once, by its best. keep says which
// files may be found (the scope, the query's own files left out); nil
// keeps every one. query must have Dim numbers and be of length one, so a
// dot product is the cosine.
func (l *Loaded) Similar(ctx context.Context, query []float32, n int, keep func(c.FileID) bool) ([]Hit, error) {
	if l.Len() == 0 || n <= 0 {
		return []Hit{}, nil
	}
	if len(query) != l.Dim {
		return nil, fmt.Errorf("a query of %d numbers among vectors of %d (model %s)", len(query), l.Dim, l.Model)
	}
	scores, err := l.scoreAll(ctx, query)
	if err != nil {
		return nil, err
	}
	return l.best(scores, n, keep), nil
}

// scanParts is how many goroutines share a scan: one a core, eight at most.
func scanParts() int { return max(1, min(8, runtime.GOMAXPROCS(0))) }

// scoreAll is the similarity of every vector to query, by vector, split
// across goroutines over slices of the vectors. Each writes its own slice
// of the scores, so the result does not depend on how they ran.
func (l *Loaded) scoreAll(ctx context.Context, query []float32) ([]float32, error) {
	scores := make([]float32, l.Len())
	parts := scanParts()
	size := (l.Len() + parts - 1) / parts
	var wg sync.WaitGroup
	for start := 0; start < l.Len(); start += size {
		end := min(start+size, l.Len())
		wg.Go(func() {
			for i := start; i < end; i++ {
				if i%4096 == 0 && ctx.Err() != nil {
					return
				}
				scores[i] = Dot(l.HalvesOf(i), query)
			}
		})
	}
	wg.Wait()
	return scores, ctx.Err()
}

// best keeps the n best files of the scores: each file's best view, those
// keep refuses left out, through a heap of n.
func (l *Loaded) best(scores []float32, n int, keep func(c.FileID) bool) []Hit {
	idx := l.index()
	perFile := make([]float32, len(idx.files))
	for i := range perFile {
		perFile[i] = float32(math.Inf(-1))
	}
	for i, s := range scores {
		if p := idx.slot[i]; p >= 0 && s > perFile[p] {
			perFile[p] = s
		}
	}
	top := hitHeap{}
	for p, s := range perFile {
		f := idx.files[p]
		if keep != nil && !keep(f) {
			continue
		}
		h := Hit{File: f, Similarity: s}
		if len(top) < n {
			heap.Push(&top, h)
		} else if worse(top[0], h) {
			top[0] = h
			heap.Fix(&top, 0)
		}
	}
	slices.SortFunc(top, func(a, b Hit) int { return byBest(a, b) })
	return top
}

// byBest orders hits best first, then by file ID.
func byBest(a, b Hit) int {
	return cmp.Or(cmp.Compare(b.Similarity, a.Similarity), cmp.Compare(a.File, b.File))
}

// worse reports whether a comes after b in the order of byBest.
func worse(a, b Hit) bool { return byBest(a, b) > 0 }

// hitHeap is a heap with the worst hit on top.
type hitHeap []Hit

func (h hitHeap) Len() int           { return len(h) }
func (h hitHeap) Less(i, j int) bool { return worse(h[i], h[j]) }
func (h hitHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *hitHeap) Push(x any)        { *h = append(*h, x.(Hit)) }
func (h *hitHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

// fileIndex is where each file's vectors are: Files are the distinct
// current files by ID, slot the place in Files of each vector (-1 for one
// no longer current), and pick the vector
// that stands for each file where one is wanted (the look-alike groups):
// its whole-file view when it has one, else its first.
type fileIndex struct {
	files []c.FileID
	slot  []int32
	pick  []int32
}

// index is made once, on first use, after the Loaded is filled.
func (l *Loaded) index() *fileIndex {
	l.once.Do(func() { l.idx = l.makeIndex() })
	return &l.idx
}

func (l *Loaded) makeIndex() fileIndex {
	files := make([]c.FileID, 0, l.Len())
	for i, f := range l.Files {
		if l.Alive(i) {
			files = append(files, f)
		}
	}
	slices.Sort(files)
	files = slices.Compact(files)
	at := make(map[c.FileID]int32, len(files))
	for p, f := range files {
		at[f] = int32(p)
	}
	idx := fileIndex{files: files, slot: make([]int32, l.Len()), pick: make([]int32, len(files))}
	for p := range idx.pick {
		idx.pick[p] = -1
	}
	for i, f := range l.Files {
		if !l.Alive(i) {
			idx.slot[i] = -1
			continue
		}
		p := at[f]
		idx.slot[i] = p
		if idx.pick[p] < 0 || (l.Views[i].Index == 0 && l.Views[idx.pick[p]].Index != 0) {
			idx.pick[p] = int32(i)
		}
	}
	return idx
}

// PerFile is one vector for each file, by file ID: its whole-file view
// when it has one, else the first read. files[k] is held at vector at[k].
func (l *Loaded) PerFile() (files []c.FileID, at []int) {
	idx := l.index()
	at = make([]int, len(idx.pick))
	for k, i := range idx.pick {
		at[k] = int(i)
	}
	return slices.Clone(idx.files), at
}
