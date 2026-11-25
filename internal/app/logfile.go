package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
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

// LogDir is the folder of the log in the data folder.
func LogDir(dataDir string) string { return filepath.Join(dataDir, "logs") }
