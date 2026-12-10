package extensions

import "encoding/json"

// The command scopes of profile 1 (smidja-extensions, profiles/explorer.md
// §5.2): a selection, a folder in batches, the app.
const (
	ScopeFiles  = "files"
	ScopeFolder = "folder"
	ScopeApp    = "app"
)

// BatchDefault is how many files a call of a folder command gives when
// the command names no max; also the most a selection may have then.
const BatchDefault = 500

// MaxOf is how many files one call of cmd gives: its max, else
// BatchDefault.
func MaxOf(cmd Command) int {
	if cmd.Max > 0 {
		return min(cmd.Max, BatchDefault)
	}
	return BatchDefault
}

// FilesCommandRequest is files.command's data: the command, its scope, the
// files of this call, and for a folder the folder and this batch.
type FilesCommandRequest struct {
	Command string          `json:"command"`
	Scope   string          `json:"scope"`
	Files   []GivenFile     `json:"files,omitzero"` // nil for app; never nil for folder
	Folder  *Folder         `json:"folder,omitempty"`
	Batch   *Batch          `json:"batch,omitempty"`
	Search  string          `json:"search,omitempty"`
	Values  json.RawMessage `json:"values,omitempty"`
}

// Batch is which part of a folder's files a call gives: Index from 1 to
// Count, Run the same UUID for every batch of one run.
type Batch struct {
	Run   string `json:"run"`
	Index int    `json:"index"`
	Count int    `json:"count"`
}

// FilesCommandReply is files.command's ok: any of a toast, tag writes, a
// search or a file to open, a view for a dialog, claims.
type FilesCommandReply struct {
	Toast  *Toast          `json:"toast,omitempty"`
	Tags   *TagWrite       `json:"tags,omitempty"`
	Open   *Open           `json:"open,omitempty"`
	View   json.RawMessage `json:"view,omitempty"`
	Claims []RefClaims     `json:"claims,omitempty"`
}

// Toast is a reply's words for the owner, shown "From <extension>".
type Toast struct {
	Text string `json:"text"`
}

// TagWrite is a reply's tags by name (profile §5.4): those to add and those
// to take off, each a list of files and names.
type TagWrite struct {
	Add    []TagPairs `json:"add,omitempty"`
	Remove []TagPairs `json:"remove,omitempty"`
}

// TagPairs are names put on, or taken off, files by their refs.
type TagPairs struct {
	Refs  []int64  `json:"refs"`
	Names []string `json:"names"`
}

// Open is what a reply opens: a search, or one file by its ref.
type Open struct {
	Search string `json:"search,omitempty"`
	File   int64  `json:"file,omitzero"`
}

// RefClaims are the claims a reply makes about one file.
type RefClaims struct {
	Ref    int64   `json:"ref"`
	Claims []Claim `json:"claims"`
}
