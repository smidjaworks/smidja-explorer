package classify

import (
	"cmp"
	"context"
	"iter"
	"maps"
	"math"
	"slices"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// Views are the vectors of files, a file at a time with all its views. A
// yielded slice is valid only until the next.
type Views = iter.Seq2[c.FileID, [][]float32]

// Held is the views of every file of vectors held in memory, by file ID,
// each widened from halves as it is read; only the current ones, as the
// held vectors follow the writes.
func Held(l *vectors.Loaded) Views {
	return func(yield func(c.FileID, [][]float32) bool) {
		order := make([]int, 0, l.Len())
		for i := range l.Len() {
			if l.Alive(i) { // a vector replaced or deleted since the load is passed over
				order = append(order, i)
			}
		}
		slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(l.Files[a], l.Files[b]) })
		var bufs [][]float32
		for start := 0; start < len(order); {
			file := l.Files[order[start]]
			end := start
			for end < len(order) && l.Files[order[end]] == file {
				end++
			}
			for len(bufs) < end-start {
				bufs = append(bufs, make([]float32, l.Dim))
			}
			for j := start; j < end; j++ {
				i := order[j]
				vectors.WidenInto(bufs[j-start], l.Halves[i*l.Dim:(i+1)*l.Dim])
			}
			if !yield(file, bufs[:end-start]) {
				return
			}
			start = end
		}
	}
}

// Given is the views of a store's answer (VectorStore.GetVectors), by file
// ID.
func Given(m map[c.FileID][]c.ViewVector) Views {
	return func(yield func(c.FileID, [][]float32) bool) {
		for _, file := range slices.Sorted(maps.Keys(m)) {
			vecs := make([][]float32, len(m[file]))
			for i, vv := range m[file] {
				vecs[i] = vv.Vec
			}
			if !yield(file, vecs) {
				return
			}
		}
	}
}

// Result is what a scan found: each file's hits, for the files with any,
// and each watched tag's probability for every file scanned.
type Result struct {
	Hits    map[c.FileID][]Hit
	Watched map[c.TagID]map[c.FileID]float32
}

// checkEvery is how many files a scan or a ranking scores between two
// looks at its context.
const checkEvery = 1024

// Scan scores every file's views with the set. A file's probability for a
// rule is the best of its views'. It stops with ctx's error when ctx ends.
func Scan(ctx context.Context, views Views, s Set, watch []c.TagID) (Result, error) {
	res := Result{Hits: map[c.FileID][]Hit{}, Watched: map[c.TagID]map[c.FileID]float32{}}
	watched := map[int]c.TagID{}
	for _, tag := range watch {
		if i := s.Index(tag); i >= 0 {
			watched[i] = tag
			res.Watched[tag] = map[c.FileID]float32{}
		}
	}
	p, view := newScores(len(s.Rules)), newScores(len(s.Rules))
	n := 0
	for file, vecs := range views {
		if err := looked(ctx, &n); err != nil {
			return Result{}, err
		}
		best(s, vecs, p, view)
		if hits := s.hits(p.p, p.least, nil); len(hits) > 0 {
			res.Hits[file] = hits
		}
		for i, tag := range watched {
			res.Watched[tag][file] = float32(p.p[i])
		}
	}
	return res, nil
}

// looked counts a file scored and, every checkEvery files from the first,
// is ctx's error.
func looked(ctx context.Context, n *int) error {
	*n++
	if (*n-1)%checkEvery != 0 {
		return nil
	}
	return ctx.Err()
}

// scores are the rules' probabilities, and the trained ones' lesser.
type scores struct{ p, least []float64 }

func newScores(n int) scores { return scores{p: make([]float64, n), least: make([]float64, n)} }

// best writes into p each rule's best probability over the views, with the
// lesser one of that view; view is room for one view's.
func best(s Set, vecs [][]float32, p, view scores) {
	for j, v := range vecs {
		if j == 0 {
			s.score(v, p.p, p.least)
			continue
		}
		s.score(v, view.p, view.least)
		for i := range p.p {
			if view.p[i] > p.p[i] {
				p.p[i], p.least[i] = view.p[i], view.least[i]
			}
		}
	}
}

// Changed lists, by ID, the files whose hits differ between two scans: a
// tag gained or lost, or a probability moved by Moved or more.
func Changed(before, after map[c.FileID][]Hit) []c.FileID {
	var out []c.FileID
	for file, hits := range after {
		if !sameHits(before[file], hits) {
			out = append(out, file)
		}
	}
	for file := range before {
		if _, ok := after[file]; !ok {
			out = append(out, file)
		}
	}
	slices.Sort(out)
	return out
}

// Moved is the least change of a probability that is written again.
const Moved = 0.02

// sameHits says whether two files' hits name the same tags, by the same
// kinds, at nearly the same probabilities.
func sameHits(a, b []Hit) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		i := slices.IndexFunc(b, func(y Hit) bool { return y.Tag == x.Tag })
		if i < 0 || b[i].Kind != x.Kind || math.Abs(b[i].P-x.P) >= Moved || math.Abs(b[i].Least-x.Least) >= Moved {
			return false
		}
	}
	return true
}
