package instance

// The command line's mode (ADR 0028): after the hello and the app's
// answer, smidja sends one Request line and the app answers with one line,
// a shape.Reply, then closes the connection.

// ModeCLI is the command line's mode.
const ModeCLI = "cli"

// The commands the app answers.
const (
	CmdList    = "ls"
	CmdFind    = "find"
	CmdInfo    = "info"
	CmdTags    = "tags"
	CmdSimilar = "similar"
	CmdTagAdd  = "tag add"
	CmdTagRm   = "tag rm"
	CmdStatus  = "status"
	// CmdAnswer accepts a suggested tag on files, or with Reject rejects
	// it; CmdDescribe puts files first in the description model's line.
	CmdAnswer   = "answer"
	CmdDescribe = "describe"
	// CmdCollections lists the collections, or with Collection that
	// collection's files; CmdCollectionAdd puts Files in Collection.
	CmdCollections   = "collections"
	CmdCollectionAdd = "collection add"
	// CmdRestore lists the copies of library.db, with Query names the one
	// to restore at the next start, with Cancel clears that restore (board
	// 122).
	CmdRestore = "restore"
	// CmdExtensions lists the extensions and the switch for all;
	// CmdExtensionsOn and CmdExtensionsOff switch the one Extension names,
	// or with none the switch for all (ADR 0072).
	CmdExtensions    = "extensions list"
	CmdExtensionsOn  = "extensions on"
	CmdExtensionsOff = "extensions off"
)

// CallEnv is the variable a tool the app called sets for the smidja it runs
// during that call: the call's ID (X-Smidja-Call), which smidja hands on as
// Request.Call, so its writes are the extension's (ADR 0072).
const CallEnv = "SMIDJA_CALL"

// Request is one command with its arguments. Files and folders are named
// by their full paths.
type Request struct {
	Command string `json:"command"`
	// Path is the folder of ls and find, the file of info and similar.
	Path string `json:"path,omitempty"`
	// Below lists the files of every folder below (ls -r).
	Below bool `json:"below,omitempty"`
	// Sort is the order: added, modified, name, size, kind or ext; with a
	// search also match. Empty: the folder's own order, or the default.
	Sort string `json:"sort,omitempty"`
	// Query is the search line of find, the copy restore names.
	Query string `json:"query,omitempty"`
	// Tag is the tag of tags and of the writes; Tags more of them, for
	// tag add and tag rm.
	Tag  string   `json:"tag,omitempty"`
	Tags []string `json:"tags,omitempty"`
	// Kind keeps tags to one kind of tag.
	Kind string `json:"kind,omitempty"`
	// Offset and Limit are the page of find; no limit is every file.
	Offset int `json:"offset,omitempty"`
	// Collection is the collection of find, collections and collection add.
	Collection string `json:"collection,omitempty"`
	// Reject rejects the suggestion answer names, in place of accepting it.
	Reject bool `json:"reject,omitempty"`
	// By is similar's way, look, palette or layout; Limit how many it or
	// find gives.
	By    string `json:"by,omitempty"`
	Limit int    `json:"limit,omitempty"`
	// Files are the files of the writes.
	Files []string `json:"files,omitempty"`
	// Cancel clears the restore that waits (restore --cancel).
	Cancel bool `json:"cancel,omitempty"`
	// Extension is the extension of extensions on and off, by ID.
	Extension string `json:"extension,omitempty"`
	// Call is the ID of the extension's call smidja runs in (CallEnv); the app
	// refuses one that names no call under way.
	Call string `json:"call,omitempty"`
}

// RequestMax is the longest request line the app reads.
const RequestMax = 16 << 20
