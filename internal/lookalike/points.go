// Package lookalike finds the look-alike groups (ADR 0047 §7): files alike
// in content by the active embedding model, against duplicates
// (internal/dupes), which are the same picture. Pure and deterministic:
// the same vectors and the same seed give the same cells, neighbours and
// groups.
//
// The method: cells by k-means on the vectors, about √n of them; for each
// file its 10 nearest among the files of the 3 cells nearest to it; two
// files joined when each is among the other's 10 nearest and their cosine
// is at least τ; a group is a connected set of joined files, of 3 or more,
// split by raising τ inside it when it is too large or too loose; the
// owner's "Not alike" answers heeded; named by its medoid.
//
// State is incremental; the Grouping that Tighter and the answers redo only
// their part of. The job and its service are
// internal/app/feature/lookalikes, which groups the descriptions' vectors by
// the text model the same way (ADR 0080).
package lookalike

import (
	"slices"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// Points are the files a build looks at, one vector each, at half
// precision as they are held in memory.
type Points struct {
	files []c.FileID
	vecs  [][]uint16
	at    map[c.FileID]int
}

// PointsOf takes one vector of each file of the loaded vectors (its
// whole-file view), by file ID, leaving out the files skip names: the
// copies of a duplicates group but the one kept, so the same picture twice
// does not make a group by itself. skip may be nil.
func PointsOf(l *vectors.Loaded, skip func(c.FileID) bool) *Points {
	files, at := l.PerFile()
	p := &Points{at: make(map[c.FileID]int, len(files))}
	for k, f := range files {
		if skip != nil && skip(f) {
			continue
		}
		p.add(f, l.HalvesOf(at[k]))
	}
	return p
}

// Put adds a file's vector, or replaces it: a file embedded after the
// vectors were loaded.
func (p *Points) Put(file c.FileID, vec []float32) {
	h := make([]uint16, len(vec))
	for j, f := range vec {
		h[j] = vectors.ToHalf(f)
	}
	if k, ok := p.at[file]; ok {
		p.vecs[k] = h
		return
	}
	p.add(file, h)
}

func (p *Points) add(file c.FileID, h []uint16) {
	if p.at == nil {
		p.at = map[c.FileID]int{}
	}
	p.at[file] = len(p.files)
	p.files = append(p.files, file)
	p.vecs = append(p.vecs, h)
}

// Len is how many files there are.
func (p *Points) Len() int { return len(p.files) }

// Files are the files, in the order they were added.
func (p *Points) Files() []c.FileID { return slices.Clone(p.files) }

// Has reports whether the file is among them.
func (p *Points) Has(file c.FileID) bool { _, ok := p.at[file]; return ok }

// Differs reports whether both have the file with another vector: it was
// embedded again between the two.
func (p *Points) Differs(now *Points, file c.FileID) bool {
	a, was := p.at[file]
	b, is := now.at[file]
	return was && is && !slices.Equal(p.vecs[a], now.vecs[b])
}

// wide is point k's vector as float32 numbers, in a new slice.
func (p *Points) wide(k int) []float32 { return vectors.WidenAll(p.vecs[k]) }

// Similarity is the cosine of two files' vectors; ok is false when one of
// them is not among the points.
func (p *Points) Similarity(a, b c.FileID) (float32, bool) {
	ka, okA := p.at[a]
	kb, okB := p.at[b]
	if !okA || !okB {
		return 0, false
	}
	return vectors.Dot(p.vecs[kb], p.wide(ka)), true
}
