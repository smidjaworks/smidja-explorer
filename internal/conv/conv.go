// Package conv holds the small generic helpers over slices and sets that
// the standard library lacks, shared by the stores and the app: a slice
// mapped, IDs as plain numbers and back, a set of a slice, and a page of a
// set. It imports nothing from this module.
package conv

import (
	"cmp"
	"slices"
)

// Map applies f to every element. It never returns nil.
func Map[A, B any](in []A, f func(A) B) []B {
	out := make([]B, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}

// Plain turns IDs of a named type into plain numbers, for a query or the UI.
// It never returns nil.
func Plain[T ~int64](in []T) []int64 {
	out := make([]int64, len(in))
	for i, v := range in {
		out[i] = int64(v)
	}
	return out
}

// Typed turns plain numbers into IDs of a named type. It never returns nil.
func Typed[T ~int64](in []int64) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = T(v)
	}
	return out
}

// Set is the set of the elements given.
func Set[K comparable](in []K) map[K]bool {
	out := make(map[K]bool, len(in))
	for _, k := range in {
		out[k] = true
	}
	return out
}

// PageOf is the members of a set after the given one, in order, at most
// limit of them; a negative limit takes them all. It never returns nil.
func PageOf[K cmp.Ordered](set map[K]bool, after K, limit int) []K {
	out := []K{}
	for k, in := range set {
		if in && k > after {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	if limit >= 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}
