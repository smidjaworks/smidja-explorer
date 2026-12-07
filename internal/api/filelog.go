package api

// The file log (ADR 0050, board 56): where it is, how large, and whether
// it can be written. Its read level is a setting (Settings.FileLog).

// EvFileLog says the file log stopped being writable, or can be written
// again: FileLogState.
const EvFileLog = "filelog.state"

// ReasonEntryGone refuses an entry the file log no longer keeps: its
// file was rotated out.
const ReasonEntryGone = "entry_gone"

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

// FileLogQuery picks the entries of the file log Entries reads (ADR 0050
// §5). A zero field picks every entry.
type FileLogQuery struct {
	// Before reads the entries older than this seq: the Next of the page
	// before; 0 from the newest.
	Before int64 `json:"before"`
	// Limit is how many entries at most: 0 is 200, 1000 at most.
	Limit int `json:"limit"`
	// Kind picks the changes (FileLogChange), the reads (FileLogRead) or
	// the changes seen made outside the app (FileLogOutside).
	Kind string `json:"kind"`
	// Op, Result and By pick the entries with any of the values given.
	Op     []string `json:"op"`     // mkdir, rename, copy, move, trash, ... (ADR 0050 §3)
	Result []string `json:"result"` // ok, refused, failed, stopped or unfinished
	By     []string `json:"by"`     // the actor's caller, as written
	Job    string   `json:"job"`
	Step   int64    `json:"step"` // the undo step of the entry's action
	// From and To are the times the entries began in, Unix milliseconds:
	// from From, before To; 0 leaves that end open. A day range is from
	// the first day's midnight to the midnight after the last.
	From int64  `json:"from"`
	To   int64  `json:"to"`
	Path string `json:"path"` // a part of one of its paths, in any case
}

// The kinds and results of an entry that the log does not write itself.
const (
	FileLogChange     = "change"     // a change: its begin line with its end line
	FileLogRead       = "read"       // a read, or the counted reads of a minute
	FileLogOutside    = "outside"    // a change made outside the app that it saw (ADR 0050 §12)
	FileLogUnfinished = "unfinished" // a change with no end line: it runs, or the app stopped during it
)

// FileLogEntry is one change or read of the file log, its paths full.
type FileLogEntry struct {
	Seq     int64          `json:"seq"`     // of its begin line, or its one line
	Kind    string         `json:"kind"`    // FileLogChange, FileLogRead or FileLogOutside
	StartMs int64          `json:"startMs"` // Unix milliseconds it began
	EndMs   int64          `json:"endMs"`   // Unix milliseconds it ended; 0 when unfinished or a read
	Op      string         `json:"op"`
	Root    int64          `json:"root"` // the library folder's ID; 0 outside every one
	Path    string         `json:"path"`
	Paths   []string       `json:"paths"` // a trash of several
	From    string         `json:"from"`
	To      string         `json:"to"`
	Size    int64          `json:"size"`
	By      string         `json:"by"`
	Action  string         `json:"action"`
	Job     string         `json:"job"`
	Step    int64          `json:"step"`   // the undo step of its action; 0 for none
	Counts  map[string]int `json:"counts"` // counted reads: how many of each op; a move seen outside: what its row kept (tags, notes, sources)
	Bytes   int64          `json:"bytes"`  // counted reads: the bytes of the files opened
	Result  string         `json:"result"` // ok, refused, failed, stopped, unfinished; empty for counted reads
	Err     string         `json:"err"`    // the error's code (ADR 0050 §3)
	TookMs  int64          `json:"tookMs"` // how long it took; -1 when not known
	// Running is true for an unfinished change of this run of the app: it
	// still runs. Unfinished and false, the app stopped during it.
	Running bool `json:"running"`
	// Was is, for a change seen outside the app of a file's size, the
	// size before; Seen how the app saw it: watch, start, again, listed
	// or content. Both empty for the app's own entries.
	Was  int64  `json:"was"`
	Seen string `json:"seen"`
}

// EvFileLogReading tells how far the reading of the file log has gone
// while Entries or Summary reads it: FileLogReading, after each file.
const EvFileLogReading = "filelog.reading"

// FileLogReading is the filelog.reading event.
type FileLogReading struct {
	Read int `json:"read"` // the files read so far
	Of   int `json:"of"`   // the files the log keeps now
}

// FileLogPage is a page of entries, newest first.
type FileLogPage struct {
	Entries []FileLogEntry `json:"entries"`
	// Next is the Before of the page after this one; 0 when there is none.
	Next int64 `json:"next"`
}

// FileLogSummary counts the entries of a day or of a range of days.
type FileLogSummary struct {
	// From is the first day's midnight, Unix milliseconds; To the midnight
	// after the last day. 0 for an end left open.
	From int64          `json:"from"`
	To   int64          `json:"to"`
	Ops  map[string]int `json:"ops"` // per op, each counted read included
	// Results is per result; counted reads have none.
	Results map[string]int `json:"results"`
	// Outside is per op of the changes seen made outside the app, which
	// Ops and Results leave out.
	Outside map[string]int `json:"outside"`
}

// FileLogAPI is the file log: its row in the settings, and its entries.
type FileLogAPI interface {
	// Entries reads the entries q picks, newest first, from files.jsonl
	// and the older files.
	Entries(q FileLogQuery) (FileLogPage, error)
	// Summary counts the entries of the days from the one that holds from
	// to the one that holds to, both included, in the machine's time zone:
	// one day when both are in it. Times in Unix milliseconds; 0 leaves
	// that end open, from the oldest entry kept or to the newest. Ends in
	// the wrong order are taken the other way round.
	Summary(from, to int64) (FileLogSummary, error)
	// Info reads where the log is, its size and the older files.
	Info() (FileLogInfo, error)
	// Reveal shows files.jsonl selected in Explorer, or the logs folder
	// before the first line (board 56, Q20).
	Reveal() error
	// RevealEntry shows the file of the entry with this seq selected in
	// Explorer (board 62): where a copy, move or rename put it when it was
	// done, else where it was; for a file sent to the recycle bin, the
	// folder it was in; the folder when the file is no longer there.
	RevealEntry(seq int64) error
	// FileOf is the library's file at the path RevealEntry would show,
	// for Show in the browser (board 155); 0 when there is none on disk.
	FileOf(seq int64) (int64, error)
}
