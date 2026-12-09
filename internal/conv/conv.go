// Package conv holds the small generic helpers over slices and sets that
// the standard library lacks, shared by the stores and the app: a slice
// mapped or keyed, IDs as plain numbers and back, a set of a slice, a page
// of a slice or a set, the runs of a sorted slice (Runs), and a caller's
// limit bounded (Limit). It imports
// nothing from this module.
//
// Map, Keyed, Plain and Typed, Set, First and Window, PageOf, Runs and Limit
// are the names.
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

// Keyed is a map of the elements by key(element); a later one with the
// same key wins.
func Keyed[K comparable, V any](in []V, key func(V) K) map[K]V {
	out := make(map[K]V, len(in))
	for _, v := range in {
		out[key(v)] = v
	}
	return out
}

// First is the first limit items of s, by the rule of every limit the
// stores take (contracts.Library): none for 0, all of them for a negative
// limit. It is s itself, cut.
func First[T any](s []T, limit int) []T {
	if limit >= 0 && len(s) > limit {
		return s[:limit]
	}
	return s
}

// Window is the items of s from offset on, at most limit of them by the
// rule of First; an offset outside s is taken as its nearest end.
func Window[T any](s []T, offset, limit int) []T {
	return First(s[min(max(offset, 0), len(s)):], limit)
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

// Runs hands fn each run of neighbouring items of s that share a key, in
// order: the rows of one file in rows sorted by file.
func Runs[T any, K comparable](s []T, key func(T) K, fn func(run []T)) {
	for start := 0; start < len(s); {
		end := start + 1
		for end < len(s) && key(s[end]) == key(s[start]) {
			end++
		}
		fn(s[start:end])
		start = end
	}
}
