package contracts

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// File groups (ADR 0083): several files of one folder shown and handled as
// one. One of them is the lead, the file shown; the others are its parts. A
// file is in one group at most. Groupers find them by the names alone, or
// the owner makes one by hand.

// PartRole is what a part is to its lead.
type PartRole string

const (
	PartSubtitle PartRole = "subtitle" // words of a video
	PartSidecar  PartRole = "sidecar"  // a file that describes the lead
	PartRaw      PartRole = "raw"      // the camera raw of a JPEG
	PartOther    PartRole = "part"     // one the owner grouped
)

// GroupedByOwner is FoundBy of a part the owner grouped by hand.
const GroupedByOwner = "owner"

// MaxGroupFiles is the most files one group holds that the owner makes.
const MaxGroupFiles = 100

// ErrBadGroup is a group by hand of fewer than two files, more than
// MaxGroupFiles, or of files that are not all in one folder.
var ErrBadGroup = errors.New("a group is 2 to 100 different files of one folder")

// GroupInput is what a grouper reads of one file of a folder.
type GroupInput struct {
	Name string
	Kind MediaKind
}

// FoundPart is one part a grouper found, by its name in the folder.
type FoundPart struct {
	Name string
	Role PartRole
	// Label tells parts of one role apart, as the name spells it: "en" of
	// film.en.srt. Empty for none.
	Label string
	// FoundBy is the grouper, as GrouperRef gives it.
	FoundBy string
}

// FoundGroup is a lead with the parts found for it.
type FoundGroup struct {
	Lead  string
	Parts []FoundPart
}

// FileGrouper finds the groups among the files of one folder (ADR 0083
// §2). Every grouper passes internal/filegroups/grouptest: what it finds is
// the same for the same files whatever their order; each group has a lead
// and one part or more, all of the files given; a file is in one group at
// most; they are listed by their lead's name, the parts by theirs.
type FileGrouper interface {
	// Name names the grouper in what it found: lower-case letters and
	// digits, never changed.
	Name() string
	// Version is raised whenever it would group differently; 1 or more.
	Version() int
	// Group finds the groups among one folder's files, by name and kind.
	Group(files []GroupInput) []FoundGroup
}

// GrouperRef is a grouper's name and version as stored: "subtitles@1".
func GrouperRef(g FileGrouper) string { return g.Name() + "@" + strconv.Itoa(g.Version()) }

// GroupPart is one part of a stored group.
type GroupPart struct {
	File    FileID
	Name    string
	Size    int64
	Role    PartRole
	Label   string
	FoundBy string // a grouper at its version, or GroupedByOwner
}

// FileGroup is a group as it stands on disk: its parts in the lead's
// folder, none of them missing or deleted, by name.
type FileGroup struct {
	Lead  FileID
	Parts []GroupPart
}

// GroupOf is a group's files as GroupFiles takes them: the lead first,
// each once.
func GroupOf(lead FileID, files []FileID) []FileID {
	out := []FileID{lead}
	for _, f := range files {
		if !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	return out
}

// FileGroupStore keeps the groups in library.db.
type FileGroupStore interface {
	// SetFoundGroups makes the groups the groupers found the folder's only
	// found ones. A part the owner grouped by hand or took out of its
	// lead's group stays as the owner left it, and a name with no row is
	// passed over. A lead that is itself a part takes its parts to its own
	// lead, so a group is never in another, unless the owner took it apart
	// (PlaceParts). It is no step of undo.
	SetFoundGroups(ctx context.Context, dir DirID, found []FoundGroup) error
	// GroupFiles makes the files one group by hand, lead the one shown,
	// with the parts any of them was the lead of. ErrBadGroup when they are
	// not 2 to MaxGroupFiles files of one folder, ErrNoRow for a file it
	// does not know.
	GroupFiles(ctx context.Context, step StepID, lead FileID, files []FileID) error
	// Ungroup takes the parts out of their groups; one found by a grouper
	// is remembered, so it is not found for that lead again. The companions
	// of a part go with it (TakenOut). A lead among the files ends its whole
	// group. A file in no group is passed over.
	Ungroup(ctx context.Context, step StepID, files []FileID) error
	// FileGroups reads the groups the files are in, as lead or as part, by
	// the file asked for. A file in none, one whose lead is missing,
	// deleted or in another folder, and a lead with no part left are left
	// out.
	FileGroups(ctx context.Context, files []FileID) (map[FileID]FileGroup, error)
}

// PartName is the name a part takes when its lead lead becomes to: one that
// starts with the lead's whole name or with its stem, ended by a dot, gets
// the new one there and keeps its ending ("film.en.srt" of "film.mp4"
// becomes "trip.en.srt" with "trip.mp4"). One under another name keeps it.
func PartName(lead, to, part string) string {
	stem := strings.TrimSuffix(lead, filepath.Ext(lead))
	toStem := strings.TrimSuffix(to, filepath.Ext(to))
	for _, was := range [][2]string{{lead, to}, {stem, toStem}} {
		if rest, ok := after(part, was[0]); ok {
			return was[1] + rest
		}
	}
	return part
}

// after is what follows prefix in name, in any case of its letters, when a
// dot does.
func after(name, prefix string) (string, bool) {
	if prefix == "" || len(name) <= len(prefix) || name[len(prefix)] != '.' || !SameName(name[:len(prefix)], prefix) {
		return "", false
	}
	return name[len(prefix):], true
}
