package contracts

import "context"

// LayoutStore keeps each picture's layout (ADR 0077, board 221): where its
// lines and edges are, 256 bytes of internal/layout, of one definition
// (version). It is a part of VectorStore, in vectors.db; a file's layout
// goes with its other rows there (DeleteFileVectors, the sweep).
type LayoutStore interface {
	// PutLayout stores a file's layout in place of the one it had, of any
	// version.
	PutLayout(ctx context.Context, file FileID, version int, cells []byte) error
	// Layouts returns the layouts of the version of the given files; a file
	// without one, or with one of another version, is left out.
	Layouts(ctx context.Context, version int, files []FileID) (map[FileID][]byte, error)
	// EachLayout streams every layout of the version, by file ID: find
	// similar by layout's scan. Each cells is a new slice, the caller's to
	// keep.
	EachLayout(ctx context.Context, version int, fn func(file FileID, cells []byte) error) error
}
