package vectors

import "slices"

// TopN keeps the n best of the items pushed into it, in the order cmp
// gives: cmp(a, b) < 0 when a comes before b. With an order that leaves no
// ties (nearest first, then by file ID), the items kept and their order do
// not depend on the order they were pushed in. It is used by find similar,
// the classifier's rankings and the look-alike neighbours.
type TopN[T any] struct {
	n    int
	cmp  func(a, b T) int
	heap []T // the worst kept on top
}

// NewTopN keeps the n best by cmp; n of zero or less keeps none.
func NewTopN[T any](n int, cmp func(a, b T) int) *TopN[T] {
	return &TopN[T]{n: n, cmp: cmp, heap: make([]T, 0, max(0, min(n, 1024)))}
}

// Keeps reports whether x would be kept if pushed now.
func (t *TopN[T]) Keeps(x T) bool {
	if t.n <= 0 {
		return false
	}
	return len(t.heap) < t.n || t.cmp(x, t.heap[0]) < 0
}

// Push offers x: it is kept when fewer than n are, or it comes before the
// worst kept, which then leaves.
func (t *TopN[T]) Push(x T) {
	switch {
	case !t.Keeps(x):
	case len(t.heap) < t.n:
		t.heap = append(t.heap, x)
		t.up(len(t.heap) - 1)
	default:
		t.heap[0] = x
		t.down(0)
	}
}

// Sorted returns what was kept, best first, never nil; the TopN is empty
// after.
func (t *TopN[T]) Sorted() []T {
	out := t.heap
	t.heap = make([]T, 0, cap(out))
	slices.SortFunc(out, t.cmp)
	return out
}

// worse says whether the item at i comes after the one at j.
func (t *TopN[T]) worse(i, j int) bool { return t.cmp(t.heap[i], t.heap[j]) > 0 }

func (t *TopN[T]) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if !t.worse(i, parent) {
			return
		}
		t.heap[i], t.heap[parent] = t.heap[parent], t.heap[i]
		i = parent
	}
}

func (t *TopN[T]) down(i int) {
	for {
		top := i
		for _, child := range [2]int{2*i + 1, 2*i + 2} {
			if child < len(t.heap) && t.worse(child, top) {
				top = child
			}
		}
		if top == i {
			return
		}
		t.heap[i], t.heap[top] = t.heap[top], t.heap[i]
		i = top
	}
}
