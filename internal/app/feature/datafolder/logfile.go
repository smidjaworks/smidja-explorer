package datafolder

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"reflib/internal/datafiles"
	"reflib/internal/mcp"
)

// The log files in the data folder's logs folder.
const (
	LogName    = "reflib.log"
	OldLogName = "reflib.old.log" // the one before, kept once
	CrashName  = "crash.log"      // what the Go runtime writes when the app dies
	logLimit   = 5 << 20
)

// LogFile is the app's log. When it passes logLimit it becomes the old log,
// replacing the one before, and a new one starts: two at most are kept.
type LogFile struct {
	dir   string
	limit int64

	mu   sync.Mutex
	f    *os.File
	size int64
}

// OpenLog opens the log in dir, creating dir if it is missing.
func OpenLog(dir string) (*LogFile, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("make the logs folder: %w", err)
	}
	l := &LogFile{dir: dir, limit: logLimit}
	if err := l.open(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *LogFile) open() error {
	f, err := os.OpenFile(filepath.Join(l.dir, LogName), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open the log: %w", err)
	}
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	l.f, l.size = f, st.Size()
	return nil
}

// Write adds p to the log, starting a new file first when p would take it
// past the limit.
func (l *LogFile) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return 0, os.ErrClosed
	}
	if l.size > 0 && l.size+int64(len(p)) > l.limit {
		if err := l.turn(); err != nil {
			return 0, err
		}
	}
	n, err := l.f.Write(p)
	l.size += int64(n)
	return n, err
}

// turn makes the log the old log and starts a new one. When the old log
// cannot be replaced, as while another program holds it, the log goes on in
// the file it has and tries again after another limit's worth.
func (l *LogFile) turn() error {
	_ = l.f.Close()
	l.f = nil
	moved := os.Rename(filepath.Join(l.dir, LogName), filepath.Join(l.dir, OldLogName))
	if err := l.open(); err != nil {
		return err
	}
	if moved != nil {
		l.size = 0
	}
	return nil
}

// Close closes the log; later writes fail.
func (l *LogFile) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return nil
	}
	err := l.f.Close()
	l.f = nil
	return err
}

// toolLogLimit is the most bytes a tool's own output file holds: past it
// the file starts again, empty.
const toolLogLimit = 2 << 20

// ToolLog is an extension's tool's own output, logs\extensions\<id>.log
// (datafiles.ToolLog; step 2.2): appended to while the tool runs, and
// started again, empty, when a write would take it past toolLogLimit, so
// one file of a capped size is all it ever takes. Safe for concurrent use.
type ToolLog struct {
	path string

	mu   sync.Mutex
	f    *os.File
	size int64
}

// OpenToolLog opens the output file of the tool id below the logs folder
// dir, making its folder when missing.
func OpenToolLog(dir, id string) (*ToolLog, error) {
	rel := datafiles.ToolLog(id)
	if !filepath.IsLocal(rel) || filepath.Base(rel) != id+".log" {
		return nil, fmt.Errorf("a tool's log of %q: %w", id, os.ErrInvalid)
	}
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("make the tools' logs folder: %w", err)
	}
	l := &ToolLog{path: path}
	return l, l.open(0)
}

// open opens the file to append, emptied first with flag os.O_TRUNC.
func (l *ToolLog) open(flag int) error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND|flag, 0o644)
	if err != nil {
		return fmt.Errorf("open a tool's log: %w", err)
	}
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	l.f, l.size = f, st.Size()
	return nil
}

// Write adds p, starting the file again first when p would take it past
// the limit; what is past the limit in one write is cut.
func (l *ToolLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return 0, os.ErrClosed
	}
	if l.size+int64(len(p)) > toolLogLimit {
		_ = l.f.Close()
		l.f = nil
		if err := l.open(os.O_TRUNC); err != nil {
			return 0, err
		}
	}
	n, err := l.f.Write(p[:min(len(p), toolLogLimit)])
	l.size += int64(n)
	if err == nil {
		n = len(p)
	}
	return n, err
}

// Close closes the file; later writes fail.
func (l *ToolLog) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return nil
	}
	err := l.f.Close()
	l.f = nil
	return err
}

// LogDir is the folder of the log in the data folder.
func LogDir(dataDir string) string { return filepath.Join(dataDir, "logs") }

// The call logs: one JSON line per call, a new file past callLimit,
// callsKept files in all (mcp.jsonl, mcp.1.jsonl, ...): the assistants'
// (ADR 0028) and the extensions' (extensions.jsonl, ADR 0072).
const (
	CallLogName = datafiles.CallLogName
	callLimit   = 10 << 20
	callsKept   = 10
	callsShown  = 20       // the latest calls Settings shows
	callTail    = 64 << 10 // what is read back of the log at the start, at least
	callLine    = 512      // what is read back for each call kept, past callTail
)

// CallFile is mcp.CallLog over the logs folder: the assistants' call log.
type CallFile = CallLog[mcp.Call]

// OpenCalls opens the assistants' call log in dir, creating dir when it is
// missing, and reads back its latest calls.
func OpenCalls(dir string) (*CallFile, error) {
	return OpenCallLog(dir, CallLogName, callsShown, func(c mcp.Call) bool { return !c.At.IsZero() })
}

// CallLog is a call log over the logs folder, of calls of type T; it keeps
// the latest calls in memory for Settings. Safe for concurrent use.
type CallLog[T any] struct {
	dir   string
	stem  string // the name without .jsonl: the rotations are <stem>.<n>.jsonl
	limit int64
	shown int
	whole func(T) bool // says a line read back is a call

	mu     sync.Mutex
	f      *os.File
	size   int64
	latest []T // oldest first, shown at most
}

// OpenCallLog opens the call log name (ending .jsonl) in dir, creating dir
// when it is missing, and reads back its latest shown calls: those whole
// says are calls.
func OpenCallLog[T any](dir, name string, shown int, whole func(T) bool) (*CallLog[T], error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("make the logs folder: %w", err)
	}
	l := &CallLog[T]{dir: dir, stem: strings.TrimSuffix(name, ".jsonl"), limit: callLimit, shown: shown, whole: whole}
	l.latest = l.lastCalls()
	return l, l.open()
}

func (l *CallLog[T]) open() error {
	f, err := os.OpenFile(l.nameOf(0), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open the call log: %w", err)
	}
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	l.f, l.size = f, st.Size()
	return nil
}

// Write adds a call, turning the files first when it would pass the limit.
func (l *CallLog[T]) Write(call T) error {
	line, err := json.Marshal(call)
	if err != nil {
		return err
	}
	line = append(line, '\n')
	l.mu.Lock()
	defer l.mu.Unlock()
	l.latest = append(l.latest, call)
	l.latest = l.latest[max(len(l.latest)-l.shown, 0):]
	if l.f == nil {
		return os.ErrClosed
	}
	if l.size > 0 && l.size+int64(len(line)) > l.limit {
		if err := l.turn(); err != nil {
			return err
		}
	}
	n, err := l.f.Write(line)
	l.size += int64(n)
	return err
}

// turn moves each file one place on, the oldest dropping off the end, and
// starts a new one. When the current file cannot be moved, the log goes on
// in it and tries again after another limit's worth.
func (l *CallLog[T]) turn() error {
	_ = l.f.Close()
	l.f = nil
	for i := callsKept - 1; i >= 1; i-- {
		_ = os.Rename(l.nameOf(i-1), l.nameOf(i)) // a missing one is fine
	}
	if err := l.open(); err != nil {
		return err
	}
	l.size = 0
	return nil
}

// nameOf is the i-th file: mcp.jsonl, then mcp.1.jsonl and on.
func (l *CallLog[T]) nameOf(i int) string {
	if i == 0 {
		return filepath.Join(l.dir, l.stem+".jsonl")
	}
	return filepath.Join(l.dir, fmt.Sprintf("%s.%d.jsonl", l.stem, i))
}

// Latest are the latest calls, newest first.
func (l *CallLog[T]) Latest() []T {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := slices.Clone(l.latest)
	slices.Reverse(out)
	return out
}

// Path is the current file of the log.
func (l *CallLog[T]) Path() string { return l.nameOf(0) }

// Close closes the log; later calls are kept in memory only.
func (l *CallLog[T]) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return nil
	}
	err := l.f.Close()
	l.f = nil
	return err
}

// lastCalls are the latest calls at the end of the log's file, oldest
// first; none when it cannot be read.
func (l *CallLog[T]) lastCalls() []T {
	f, err := os.Open(l.nameOf(0))
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()
	st, err := f.Stat()
	if err != nil {
		return nil
	}
	from := max(st.Size()-max(callTail, int64(l.shown)*callLine), 0)
	data := make([]byte, st.Size()-from)
	if _, err := f.ReadAt(data, from); err != nil {
		return nil
	}
	var out []T
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		var call T
		if json.Unmarshal(line, &call) == nil && l.whole(call) {
			out = append(out, call)
		}
	}
	return out[max(len(out)-l.shown, 0):]
}
