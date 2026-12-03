package sqlitedb

import "slices"

// Chunk is how many rows one INSERT carries, or how many IDs one IN list
// holds. Bun writes the values into the SQL text and binds none, so the
// limit is the statement's length, not SQLite's count of bound values.
const Chunk = 500

// EachChunk calls fn with the items in parts of Chunk, in order, and stops
// at the first error.
func EachChunk[T any](items []T, fn func(part []T) error) error {
	for part := range slices.Chunk(items, Chunk) {
		if err := fn(part); err != nil {
			return err
		}
	}
	return nil
}
