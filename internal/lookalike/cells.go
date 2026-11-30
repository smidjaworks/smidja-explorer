package lookalike

import (
	"context"
	"math"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"

	"reflib/internal/vectors"
)

// Rounds is how many rounds of k-means make the cells, at most; they stop
// sooner when no file changes cell.
const Rounds = 20

// CellCount is how many cells n files get: about √n, 400 at 150,000.
func CellCount(n int) int {
	return max(1, min(n, int(math.Round(math.Sqrt(float64(n))))))
}

// MakeCells is k-means on the points' vectors, on the sphere: each centre
// is the mean of its files made of length one. The first centres are files
// picked by the seed, so the same points and seed give the same cells. A
// cell left empty keeps its centre.
func MakeCells(ctx context.Context, p *Points, seed uint64) ([][]float32, error) {
	if p.Len() == 0 {
		return [][]float32{}, nil
	}
	centres := firstCentres(p, CellCount(p.Len()), seed)
	var cells []int
	for range Rounds {
		next, err := assign(ctx, p, centres)
		if err != nil {
			return nil, err
		}
		if slices.Equal(next, cells) {
			break
		}
		cells = next
		centres = means(p, cells, centres)
	}
	return centres, nil
}

// firstCentres are k files picked by the seed.
func firstCentres(p *Points, k int, seed uint64) [][]float32 {
	order := rand.New(rand.NewPCG(seed, 0x6c6f6f6b)).Perm(p.Len())
	out := make([][]float32, k)
	for i := range out {
		out[i] = unitOr(p.wide(order[i]))
	}
	return out
}

// unitOr is vec of length one, or vec as it is when it has no length.
func unitOr(vec []float32) []float32 {
	if unit, ok := vectors.Normalised(vec); ok {
		return unit
	}
	return vec
}

// assign is the nearest cell of each point.
func assign(ctx context.Context, p *Points, centres [][]float32) ([]int, error) {
	out := make([]int, p.Len())
	err := each(ctx, p.Len(), func(k int) { out[k] = nearestCells(p.vecs[k], centres, 1)[0] })
	return out, err
}

// means are the new centres: each cell's mean made of length one, summed
// in the points' order so the result does not depend on the goroutines.
func means(p *Points, cells []int, old [][]float32) [][]float32 {
	dim := len(old[0])
	sums := make([][]float64, len(old))
	for k, cell := range cells {
		if sums[cell] == nil {
			sums[cell] = make([]float64, dim)
		}
		for j, h := range p.vecs[k] {
			sums[cell][j] += float64(vectors.Widen(h))
		}
	}
	out := make([][]float32, len(old))
	for i, sum := range sums {
		out[i] = old[i]
		if sum == nil {
			continue
		}
		mean := make([]float32, dim)
		for j, f := range sum {
			mean[j] = float32(f)
		}
		if unit, ok := vectors.Normalised(mean); ok {
			out[i] = unit
		}
	}
	return out
}

// nearestCells are the m cells whose centres are nearest the vector,
// nearest first, ties by cell number.
func nearestCells(vec []uint16, centres [][]float32, m int) []int {
	m = min(m, len(centres))
	best := make([]int, 0, m)
	sims := make([]float32, 0, m)
	for i, centre := range centres {
		s := vectors.Dot(vec, centre)
		at := len(best)
		for at > 0 && s > sims[at-1] {
			at--
		}
		if at >= m {
			continue
		}
		if len(best) < m {
			best, sims = append(best, 0), append(sims, 0)
		}
		copy(best[at+1:], best[at:])
		copy(sims[at+1:], sims[at:])
		best[at], sims[at] = i, s
	}
	return best
}

// each runs fn for 0 to n-1 across a few goroutines, each over a slice of
// its own; it stops early when ctx ends.
func each(ctx context.Context, n int, fn func(i int)) error {
	parts := max(1, min(8, runtime.GOMAXPROCS(0)))
	size := max(1, (n+parts-1)/parts)
	var wg sync.WaitGroup
	for start := 0; start < n; start += size {
		end := min(start+size, n)
		wg.Go(func() {
			for i := start; i < end; i++ {
				if i%1024 == 0 && ctx.Err() != nil {
					return
				}
				fn(i)
			}
		})
	}
	wg.Wait()
	return ctx.Err()
}
