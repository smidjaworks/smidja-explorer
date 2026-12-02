package app

// The UI speaks in plain int64 and string; the core uses named types
// (FileID, TagID, MediaKind, ...). These helpers, with internal/conv, do every
// such conversion, so no service carries its own loop for it.

// names turns the UI's strings into one of the core's string types.
func names[T ~string](in []string) []T {
	out := make([]T, len(in))
	for i, v := range in {
		out[i] = T(v)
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
