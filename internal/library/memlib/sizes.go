package memlib

import (
	"cmp"

	c "reflib/internal/contracts"
)

// sizes says a file fits the size terms of a query (board 114) as SQLite
// tests them: its size as shown known and in each range, outside it for a
// negated one; with Unsized, its size not known.
func sizes(f *c.File, q c.Query) bool {
	w, h, known := c.ShownSize(*f)
	if q.Unsized && known {
		return false
	}
	for _, t := range q.Sizes {
		if !known || t.Holds(w, h) == t.Negated {
			return false
		}
	}
	return true
}

// comparePixels orders by width times height in the direction asked, a
// file whose size is not known after every other either way: negative
// when a comes first.
func comparePixels(a, b *c.File, ascending bool) int {
	pa, ka := c.Pixels(*a)
	pb, kb := c.Pixels(*b)
	switch {
	case ka && !kb:
		return -1
	case kb && !ka:
		return 1
	case ascending:
		return cmp.Compare(pa, pb)
	}
	return cmp.Compare(pb, pa)
}
