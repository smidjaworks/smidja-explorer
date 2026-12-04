package instance

// The command line's mode (ADR 0028): after the hello and the app's
// answer, rl sends one Request line and the app answers with one line,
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
	// CmdRestore lists the copies of library.db, with Query names the one
	// to restore at the next start, with Cancel clears that restore (board
	// 122).
	CmdRestore = "restore"
)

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
	// Tag is the tag of tags and of the writes.
	Tag string `json:"tag,omitempty"`
	// By is similar's way, look or palette; Limit how many it finds.
	By    string `json:"by,omitempty"`
	Limit int    `json:"limit,omitempty"`
	// Files are the files of the writes.
	Files []string `json:"files,omitempty"`
	// Cancel clears the restore that waits (restore --cancel).
	Cancel bool `json:"cancel,omitempty"`
}

// RequestMax is the longest request line the app reads.
const RequestMax = 16 << 20
