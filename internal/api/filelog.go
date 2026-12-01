package api

// The file log (ADR 0050, board 56): where it is, how large, and whether
// it can be written. Its read level is a setting (SettingsDTO.FileLog).

// EvFileLog says the file log stopped being writable, or can be written
// again: FileLogState.
const EvFileLog = "filelog.state"

// The read levels of the file log.
const (
	FileLogOff     = "off"
	FileLogCounted = "counted"
	FileLogEvery   = "every"
)

// FileLogInfo is the file log's row in Settings › Files.
type FileLogInfo struct {
	Path   string `json:"path"`   // the newest file, files.jsonl
	Exists bool   `json:"exists"` // a line was written; before, Show opens the folder
	Size   int64  `json:"size"`   // of the newest file
	Older  int    `json:"older"`  // the older files kept
	// MaxBytes is the most the files take together.
	MaxBytes int64 `json:"maxBytes"`
	// Writable is false while the log cannot be written: every change to
	// the owner's files is refused (ReasonAuditUnwritten).
	Writable bool `json:"writable"`
}

// FileLogState is the filelog.state event.
type FileLogState struct {
	Rev
	Writable bool `json:"writable"`
}

// FileLogAPI is the file log's row in the settings.
type FileLogAPI interface {
	// Info reads where the log is, its size and the older files.
	Info() (FileLogInfo, error)
	// Reveal shows files.jsonl selected in Explorer, or the logs folder
	// before the first line (board 56, Q20).
	Reveal() error
}
