package audit

import (
	"os"
	"path/filepath"
)

// Info is where the file log is and how large, for its row in the settings
// (board 56).
type Info struct {
	Dir    string // the logs folder
	Path   string // the newest file, FileName
	Exists bool   // the newest file is there: a line was written
	Size   int64  // of the newest file
	Older  int    // the older files kept, files.1.jsonl and on
	// Writable is false while the last line could not be written: every
	// change to the owner's files is refused until one is.
	Writable bool
}

// OnState has fn told when the log stops being writable, and when a line
// is written again after that (ADR 0050 §3, board 56). fn is called with
// the log's lock held, so it must not call the log.
func (l *Log) OnState(fn func(writable bool)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.onState = fn
}

// noteState records whether the last line was written; the lock is held.
func (l *Log) noteState(written bool) {
	if l.stuck == !written {
		return
	}
	l.stuck = !written
	if l.onState != nil {
		l.onState(written)
	}
}

// Info reads where the log is, the size of its newest file and how many
// older files there are.
func (l *Log) Info() Info {
	l.mu.Lock()
	dir, stuck := l.dir, l.stuck
	l.mu.Unlock()
	in := Info{Dir: dir, Path: filepath.Join(dir, FileName), Writable: !stuck}
	if st, err := os.Stat(in.Path); err == nil {
		in.Exists, in.Size = true, st.Size()
	}
	for i := 1; i < Keep; i++ {
		if _, err := os.Stat(filepath.Join(dir, nameOf(i))); err == nil {
			in.Older++
		}
	}
	return in
}
