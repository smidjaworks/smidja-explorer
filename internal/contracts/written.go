package contracts

import (
	"context"
	"strings"
	"time"
)

// The metadata files the app writes beside the pictures (ADR 0061 §5): a
// sidecar per picture and a file per sequence, each in the app's own JSON.
// The app records each one it wrote, so it knows a file of its own that
// nobody changed since, the only kind it writes over in place (§5.4).

// AppMetaSuffix ends the name of every metadata file the app writes:
// "picture.png.reflib.json", "knight.sequence.reflib.json".
const AppMetaSuffix = ".reflib.json"

// SequenceFileSuffix ends the name of a sequence's file.
const SequenceFileSuffix = ".sequence" + AppMetaSuffix

// IsAppMetaFile says whether a name is one of the app's own metadata
// files, which the grid hides unless asked and no reader takes as a
// sidecar (ADR 0061 §5.2).
func IsAppMetaFile(name string) bool {
	return strings.HasSuffix(NameKey(name), AppMetaSuffix)
}

// WrittenFile is a metadata file the app wrote, as it wrote it.
type WrittenFile struct {
	Path      string
	MD5       string // hex, of the bytes written
	Size      int64
	Modified  time.Time // the file's changed time right after the write
	WrittenAt time.Time
	// Step is the step of undo that wrote it last; Before is what it held
	// before that write when the write replaced an earlier one of the
	// app's, nil for a new file.
	Step   StepID
	Before []byte
}

// WrittenStore keeps the app's record of the metadata files it wrote, in
// library.db. It is no step of undo itself: the app keeps it in step with
// the files.
type WrittenStore interface {
	// RecordWritten records the files, each replacing what was recorded at
	// its path (PathKey).
	RecordWritten(ctx context.Context, files []WrittenFile) error
	// WrittenFiles reads what is recorded at the paths, by their PathKey;
	// a path with nothing recorded is left out.
	WrittenFiles(ctx context.Context, paths []string) (map[string]WrittenFile, error)
	// ForgetWritten drops what is recorded at the paths.
	ForgetWritten(ctx context.Context, paths []string) error
}
