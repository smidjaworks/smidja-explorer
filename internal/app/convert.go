package app

// The UI speaks in plain int64 and string; the core uses named types
// (FileID, TagID, MediaKind, ...). These helpers do every such conversion,
// so no service carries its own loop for it.

// ids turns the UI's numbers into one of the core's ID types.
func ids[T ~int64](in []int64) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = T(v)
	}
	return out
}

// names turns the UI's strings into one of the core's string types.
func names[T ~string](in []string) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = T(v)
	}
	return out
}

// plain turns the core's IDs into what the UI gets. It never returns nil: a
// nil slice would reach the UI as null.
func plain[T ~int64](in []T) []int64 {
	out := make([]int64, len(in))
	for i, v := range in {
		out[i] = int64(v)
	}
	return out
}

// keyed is a map of the elements by key(element); a later one with the
// same key wins.
func keyed[K comparable, V any](in []V, key func(V) K) map[K]V {
	out := make(map[K]V, len(in))
	for _, v := range in {
		out[key(v)] = v
	}
	return out
}

// mapSlice applies f to every element. It never returns nil.
func mapSlice[A, B any](in []A, f func(A) B) []B {
	out := make([]B, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}
