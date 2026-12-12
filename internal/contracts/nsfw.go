package contracts

import (
	"context"
	"errors"
)

// Files and folders marked NSFW (ADR 0079). A file counts as NSFW when the
// owner's tag for it, which comes with the app (TagNsfw), is confirmed on
// it, or when it lies in a folder marked NSFW, at any depth. A folder's
// mark is one value on that folder: what is in it is worked out, never
// written to the files. Every store answers the question in one place.

// NsfwChoice says which files a read takes, by whether they count as NSFW.
type NsfwChoice string

const (
	NsfwAll  NsfwChoice = ""     // every file
	NsfwHide NsfwChoice = "hide" // those that do not count
	NsfwOnly NsfwChoice = "only" // those that count alone
)

// TagNsfw is Tag.Builtin of the tag NSFW, which comes with the app.
const TagNsfw = "nsfw"

// NsfwName is the tag's name; its key, NsfwKey, is no other tag's name.
const (
	NsfwName = "NSFW"
	NsfwKey  = "nsfw"
)

// ErrBuiltinTag is a rename, a change of kind, a merge into another tag or
// a delete of a tag that comes with the app.
var ErrBuiltinTag = errors.New("a tag the app uses is not renamed, merged or deleted")

// FileNsfw says why a file counts as NSFW: its own mark, the folder it
// lies in, or both. The zero value is a file that does not count.
type FileNsfw struct {
	Own bool  // the tag NSFW is confirmed on it
	By  DirID // the nearest marked folder at or above its own; 0 for none
}

// Counts reports whether the file counts as NSFW.
func (n FileNsfw) Counts() bool { return n.Own || n.By != 0 }

// BelowAny says whether the path is at or below one of the folders.
func BelowAny(path string, dirs []Dir) bool {
	for _, d := range dirs {
		if Within(path, d.Path) {
			return true
		}
	}
	return false
}

// NsfwTwin is a folder that counts as NSFW and holds files a listing names:
// the same name, size and modified time.
type NsfwTwin struct {
	Dir   Dir
	Files int
}

// NsfwStore keeps the marks. Two writes carry them over a move outside the
// app, so nothing marked shows until it is recognised by its content:
// UpsertScan gives a new file the tag when it has the size and modified
// time of a missing one that had it, or that lay in a marked folder now
// missing; MarkGone gives it to a new file not read yet when it finds the
// old one gone. A file that counts by its place takes none.
type NsfwStore interface {
	// NsfwTag is the tag NSFW (Tag.Builtin TagNsfw); every library has it.
	NsfwTag(ctx context.Context) (TagID, error)
	// SetDirsNsfw marks the folders, or takes their own marks off, in one
	// step. A folder it does not know is ErrNoRow and nothing is written.
	SetDirsNsfw(ctx context.Context, step StepID, ids []DirID, on bool) error
	// NsfwDirs lists the folders with a mark of their own, by path.
	NsfwDirs(ctx context.Context) ([]Dir, error)
	// NsfwOf says why each of the files counts as NSFW, whatever its state;
	// one that does not count, or is not known, is left out.
	NsfwOf(ctx context.Context, files []FileID) (map[FileID]FileNsfw, error)
	// NsfwAt says which of the paths are of something that counts: at or
	// below a marked folder, or a file with the tag, deleted and missing
	// ones too. The keys are the paths as given; one that is not is left out.
	NsfwAt(ctx context.Context, paths []string) (map[string]bool, error)
	// NsfwTwins lists the folders that count as NSFW and hold files of the
	// listing, by ID: where a folder renamed outside the app may have been.
	NsfwTwins(ctx context.Context, entries []ScanEntry) ([]NsfwTwin, error)
}
