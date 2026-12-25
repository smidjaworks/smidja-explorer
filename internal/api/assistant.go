package api

// Assistants (MCP) and the never-send rules (ADR 0028; boards 105, 106).
// An assistant such as Claude reaches the library through the MCP server
// inside the app, only as far as Settings › Assistants allows, and never
// sees what Settings › Privacy marks never to send.

// EvAssistantChanged says the assistants' state changed: access or a
// tool's switch, a program connected or left, or a call was made.
// Payload: AssistantState.
const EvAssistantChanged = "assistant.changed"

// The access levels (AssistantState.Access); off until the owner chooses.
const (
	AssistantOff  = "off"
	AssistantRead = "read" // the reads only
	AssistantTag  = "tag"  // the reads and the writes
)

// The reasons of the assistants' calls.
const (
	ReasonAssistantAccess = "assistant_access" // values: access; not one of off, read, tag
	ReasonAssistantTool   = "assistant_tool"   // values: tool; no tool of that name
)

// AssistantTool is one MCP tool as Tools lists it: its name, and whether
// it writes (a tag tool, off while Read only).
type AssistantTool struct {
	Name  string `json:"name"`
	Write bool   `json:"write"`
}

// AssistantClient is a program with a session open now.
type AssistantClient struct {
	Name    string `json:"name"`
	SinceMs int64  `json:"sinceMs"`
}

// AssistantAttempt is a program that tried to connect while access was
// off: the last one, until access is set or the banner closed. Client is
// empty for none.
type AssistantAttempt struct {
	Client string `json:"client"`
	AtMs   int64  `json:"atMs"`
}

// AssistantState is the section's state: access, the tools switched off,
// every tool, who is connected, and the last refused attempt.
type AssistantState struct {
	Rev
	Access    string            `json:"access"`
	Off       []string          `json:"off"`
	Tools     []AssistantTool   `json:"tools"`
	Connected []AssistantClient `json:"connected"`
	Refused   AssistantAttempt  `json:"refused"`
}

// AssistantCall is one call of the latest calls: when, which program,
// which tool, how many files, and how it went: "ok", or the code of a
// refusal or failure (mcp_off, read_only, tool_off, not_found,
// unknown_tag, invalid, unavailable, internal). Values are the numbers
// and names its line is worded with: total (a search), count, tags,
// parts (get_file), name (a refusal's file or tag).
type AssistantCall struct {
	AtMs   int64             `json:"atMs"`
	Client string            `json:"client"`
	Tool   string            `json:"tool"`
	Files  int               `json:"files"`
	Result string            `json:"result"`
	Values map[string]string `json:"values"`
}

// AssistantConnect is what the snippets are written from: the smidja program
// beside the running app, the server's name, and its argument. Found is
// false when smidja.exe is not there (a build without it).
type AssistantConnect struct {
	Program string `json:"program"`
	Name    string `json:"name"`
	Arg     string `json:"arg"`
	Found   bool   `json:"found"`
}

// AssistantAPI is Settings › Assistants (MCP), board 105. Every change
// counts at the next call of a connected program; none needs a restart.
type AssistantAPI interface {
	State() (AssistantState, error)
	// SetAccess sets the level: AssistantOff, AssistantRead or AssistantTag.
	SetAccess(access string) error
	// SetTool switches one tool on or off; each keeps its own switch
	// whatever the level.
	SetTool(tool string, on bool) error
	// Calls are the latest 20 calls, newest first, from logs/mcp.jsonl.
	Calls() ([]AssistantCall, error)
	Connect() (AssistantConnect, error)
	// RevealCalls shows logs/mcp.jsonl in the file manager, or the logs
	// folder before the first call.
	RevealCalls() error
	// DismissRefused closes the banner of the last refused attempt.
	DismissRefused() error
	// CopyText puts a snippet's text on the system's clipboard.
	CopyText(text string) error
}

// NeverSendFolder is one folder never sent: its path, as the owner picked
// it, shown from its library folder down (Refs\family), and how many
// files are under it.
type NeverSendFolder struct {
	Path  string `json:"path"`
	Shown string `json:"shown"`
	Files int    `json:"files"`
	// Missing says no folder is there: it was renamed, moved or removed
	// outside the app, which the rule does not follow.
	Missing bool `json:"missing"`
}

// NeverSendTag is one tag never sent, and how many files carry it.
type NeverSendTag struct {
	Tag   int64  `json:"tag"`
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Files int    `json:"files"`
}

// NeverSend is Settings › Privacy's never-send rules, and how many
// library files they keep from an assistant.
type NeverSend struct {
	Folders []NeverSendFolder `json:"folders"`
	Tags    []NeverSendTag    `json:"tags"`
	Files   int               `json:"files"`
}

// SentHost is how many files went to one program: an assistant, or with
// Extension set an extension, Host its ID, the files given to it.
type SentHost struct {
	Host      string `json:"host"`
	Files     int    `json:"files"`
	Extension bool   `json:"extension"`
}

// SentSummary is the files sent to each assistant and given to each
// extension in the last Days days, the assistants first.
type SentSummary struct {
	Days  int        `json:"days"`
	Hosts []SentHost `json:"hosts"`
	// Most is how many requests are kept at most (SentRequestsMost).
	Most int `json:"most"`
	// Requests are the update checks and downloads of the last Days days,
	// newest first (board 120, D14): they send nothing of the library.
	Requests []SentRequest `json:"requests"`
}

// SentLine is one row of a file's sent list (the viewer's "Sent to
// assistants"): which program, when, and what (facts, tags, suggestions,
// description, palette, metadata, sources, note, thumbnail). A line of
// an extension (step 2.3) is "given to" it: Extension set, Host its ID,
// What the parts given (also md5, location, preview, fullPath, and refs
// alone for a file held back).
type SentLine struct {
	Host      string   `json:"host"`
	AtMs      int64    `json:"atMs"`
	What      []string `json:"what"`
	Extension bool     `json:"extension"`
}

// SentDays is how long the sent list keeps a row (ADR 0028).
const SentDays = 90

// SentRequestsMost is how many requests to the internet the list of them
// keeps at most, the newest, within SentDays.
const SentRequestsMost = 2000

// PrivacyAPI is Settings › Privacy's never-send rules and the sent list,
// board 106.
type PrivacyAPI interface {
	NeverSend() (NeverSend, error)
	// AddNeverSendFolder adds a library folder, or one inside one, picked
	// with the system's dialog; ReasonNotInLibrary for any other.
	AddNeverSendFolder(path string) error
	RemoveNeverSendFolder(path string) error
	AddNeverSendTag(tag int64) error
	RemoveNeverSendTag(tag int64) error
	SentSummary() (SentSummary, error)
}
