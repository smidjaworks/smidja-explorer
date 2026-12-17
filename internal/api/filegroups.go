package api

import "context"

// File groups (ADR 0083, board 257): several files of one folder shown and
// handled as one.

// GroupMark says a file is in a group: its tile stands for all of them.
type GroupMark struct {
	// Lead is the file shown; the row's own ID when it is the lead.
	Lead int64 `json:"lead"`
	// Files is how many of the group's files the window shows, the lead
	// among them; 2 or more.
	Files int `json:"files"`
}

// What a file of a group is to the one shown: contracts.PartRole, as
// strings; GroupLead is the one shown.
const (
	GroupLead     = "lead"
	GroupSubtitle = "subtitle"
	GroupSidecar  = "sidecar"
	GroupRaw      = "raw"
	GroupPart     = "part"
)

// GroupFile is one file of a group.
type GroupFile struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind"`
	Size int64  `json:"size"`
	Role string `json:"role"`
	// Label is what tells parts of one role apart, as the name spells it:
	// "en" of film.en.srt; "" for none.
	Label string `json:"label"`
}

// FileGroup is a group with its files: the one shown first, the others by
// name.
type FileGroup struct {
	Lead  int64       `json:"lead"`
	Files []GroupFile `json:"files"`
}

// NewName is a file of a group that a rename of the one shown renames too.
type NewName struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// FileGroupAPI is the file groups as the UI calls them.
type FileGroupAPI interface {
	// Of is the group a file is in, as the one shown or as another; nil for
	// none.
	Of(file int64) (*FileGroup, error)
	// Make makes the files one group by hand, lead the one shown, with the
	// files grouped with any of them. ReasonGroupBad unless they are 2 to 100
	// files of one folder of the library; a step of undo.
	Make(ctx context.Context, lead int64, files []int64) error
	// Ungroup takes the files out of their groups, and ends the group of a
	// file shown for one; the app does not group them again by itself. A
	// step of undo.
	Ungroup(ctx context.Context, files []int64) error
	// Renamed says which files of its group take a new name when the file
	// takes name: those named after it.
	Renamed(file int64, name string) ([]NewName, error)
	// Count is how many files go when these do: they and the files of the
	// groups they lead, each once, of those the window lists.
	Count(files []int64) (int, error)
}

// RenamedFile is what a rename did: the file's row as it is now, and the
// names of the files grouped with it that should have been renamed too and
// were not, as another file has the name.
type RenamedFile struct {
	Row  FileRow  `json:"row"`
	Kept []string `json:"kept"`
}
