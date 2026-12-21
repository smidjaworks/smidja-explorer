package contracts

import (
	"context"
	"time"
)

// The export and the import (ADR 0046 §4, §5): the owner's work on each
// file read in chunks for the export, and written to the files an import
// matched, in chunks, each chunk part of the import's one step of undo.

// FileTag is a tag the owner set on a file: confirmed or rejected.
type FileTag struct {
	Tag   TagID
	State TagState
}

// ExportFile is what the export writes of one file: where it is, what it
// is, and what the owner gave it. Collections and duplicate answers are
// read with their own methods.
type ExportFile struct {
	ID       FileID
	Path     string // the full path on this machine
	Size     int64
	MD5      string // empty when never read
	Created  time.Time
	Modified time.Time
	Note     string
	Turn     int
	Tags     []FileTag // confirmed and rejected, by tag ID
	Batch    BatchID   // 0 when in none
	Sources  []Source  // in the order they were linked
	Origin   *Origin   // nil when none was recorded
	// NotAlike are the anchors of the look-alike groups the owner took
	// the file out of (ADR 0047 §10), by ID.
	NotAlike []FileID
	// Own is the owner's own description (EvidenceOwnCaption), never a
	// model's; its zero value when they wrote none.
	Own OwnCaption
}

// OwnCaption is a description in the owner's own words and when they wrote
// it.
type OwnCaption struct {
	Text string
	At   time.Time
}

// ContentKey is a file's content as matching knows it: its size and MD5.
type ContentKey struct {
	Size int64
	MD5  string
}

// FileAt is a file an import may match: on disk, not deleted.
type FileAt struct {
	ID       FileID
	Path     string
	Size     int64
	MD5      string
	Modified time.Time
}

// ImportFile is what an import writes to one file it matched.
type ImportFile struct {
	File    FileID
	Note    string
	Turn    int
	Tags    []FileTag
	Batch   BatchID
	Sources []Source
	Origin  *Origin
	// NotAlike are the anchors, found here, the file was taken out of a
	// look-alike group with.
	NotAlike []FileID
	// Own is the owner's own description; an empty text writes none.
	Own OwnCaption
}

// ImportCounts is what a chunk of an import did.
type ImportCounts struct {
	Files     int // files that took something
	NotesKept int // files whose note here differed from the export's, and stayed
	// DescriptionsKept are the files whose own description here differed
	// from the export's, and stayed.
	DescriptionsKept int
}

// HashCount is how far the MD5s of the files below some folders are read:
// the files on disk and not deleted, and of them those with an MD5 or too
// large to be read for one.
type HashCount struct {
	Files  int
	Hashed int
}

// ExchangeStore reads what the export writes and writes what an import
// matched. It never removes or overrides what the library holds.
type ExchangeStore interface {
	// ExportIDs lists, by ID, the files not deleted that hold something of
	// the owner's: a tag confirmed or rejected, a note, their own
	// description, a turn, a place in a
	// collection, a source, a batch with a label, a recorded origin, a
	// duplicate answer, a look-alike answer; and the anchors the look-alike
	// answers of those files name, so the import finds each anchor by its
	// line. An answer about a face is not in the export and does not count
	// (ADR 0081). With in, only the files of that collection, and the
	// anchors of their answers, in it or not.
	ExportIDs(ctx context.Context, in CollectionID) ([]FileID, error)
	// ExportFiles reads the files in one read, in the order of ids; an
	// unknown one is left out.
	ExportFiles(ctx context.Context, ids []FileID) ([]ExportFile, error)
	// FilesByContent lists the files on disk, not deleted, that have one of
	// the sizes and MD5s, by ID.
	FilesByContent(ctx context.Context, keys []ContentKey) ([]FileAt, error)
	// FilesAt lists the files on disk, not deleted, at the paths, as
	// PathKey compares them, by ID.
	FilesAt(ctx context.Context, paths []string) ([]FileAt, error)
	// HashCounts says how far the MD5s are read of the files below the
	// folders, the folders' own files included; a file larger than maxSize
	// counts as read, maxSize 0 counting none so.
	HashCounts(ctx context.Context, dirs []DirID, maxSize int64) (HashCount, error)
	// ImportFiles writes, in one transaction that is part of step, what an
	// import matched to each file: a tag confirmed or rejected here keeps
	// its state, and any other row of the tag (a suggestion) takes the
	// export's state, as a confirm by hand does; a note is written where
	// the file has none, and a different one is kept and counted; the
	// owner's own description the same way, whichever is newer, with the
	// time it was written; a turn
	// where the file has none; a batch where the file is in none; each
	// source is linked, a post stored already as it is here, never written
	// over; an origin where none was recorded; each look-alike answer, an unknown anchor left out. The files are marked due for the merge. An unknown file
	// or tag, or a batch that is not stored, is left out.
	ImportFiles(ctx context.Context, step StepID, files []ImportFile) (ImportCounts, error)
}
