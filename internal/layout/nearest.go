package layout

import (
	"cmp"

	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// Nearest keeps the files whose layout is most like a query's, as the
// stored maps stream past: Find similar by layout, every map compared in
// Go (board 221). It counts the files it was offered, the ones that could
// be found.
type Nearest struct {
	query Map
	keep  func(c.FileID) bool
	top   *vectors.TopN[vectors.Hit]
	read  int
}

// NewNearest looks for the n files most like query among those keep lets
// be found.
func NewNearest(query Map, n int, keep func(c.FileID) bool) *Nearest {
	return &Nearest{query: query, keep: keep, top: vectors.NewTopN(n, mostAlike)}
}

// mostAlike orders hits most alike first, then by file ID.
func mostAlike(a, b vectors.Hit) int {
	return cmp.Or(cmp.Compare(b.Similarity, a.Similarity), cmp.Compare(a.File, b.File))
}

// Offer compares one file's map with the query; a file keep leaves out is
// passed over and not counted. Bytes of another length are passed over.
func (n *Nearest) Offer(file c.FileID, cells []byte) error {
	m, ok := FromBytes(cells)
	if !ok || !n.keep(file) {
		return nil
	}
	n.read++
	n.top.Push(vectors.Hit{File: file, Similarity: float32(Score(n.query, m))})
	return nil
}

// Found is the files kept, most alike first, and how many were offered
// that keep let be found.
func (n *Nearest) Found() (hits []vectors.Hit, read int) { return n.top.Sorted(), n.read }
