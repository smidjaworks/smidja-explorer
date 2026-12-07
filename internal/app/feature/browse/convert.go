package browse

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
