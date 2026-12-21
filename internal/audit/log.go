// Package audit records what the app does to the owner's files (ADR 0050):
// a decorator over contracts.Files (Wrap) writes a line to the file log
// before and after every change, and reads as the settings say. It knows no
// system; it calls the files it wraps and writes records.
//
// The log is logs/files.jsonl, rotated at 10 MB with ten kept; a change it
// cannot record is refused. The shell wraps Files once
// (internal/shell/gateway.go).
package audit

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"reflib/internal/applog"
	c "reflib/internal/contracts"
	"reflib/internal/datafiles"
)

var logger = applog.For("audit")

// The operations of the records that are not a change of a file: the
// root a record's paths are relative to, a step of the app, and the reads
// counted together.
const (
	opRoot  = "root"
	opStep  = "step"
	opReads = "reads"
)

const (
	// FileName is the file log, in the data folder's logs folder.
	FileName = "files.jsonl"
	// Limit is the size past which the log becomes files.1.jsonl.
	Limit = 10 << 20
	// Keep is how many log files are kept, the newest included.
	Keep = 10
	// syncEvery is how often a change that is not a trash or restore has
	// the log flushed to disk at its end, at most.
	syncEvery = time.Second
)

// Log is the file log: JSON Lines appended to FileName, one write call per
// line, rotated at Limit with Keep files kept. The file is opened at the
// first line, and again after a failure, so a data folder that comes back
// is written to again. Safe for concurrent use.
type Log struct {
	dir   string
	limit int64
	now   func() time.Time

	mu       sync.Mutex
	f        *os.File
	size     int64
	seq      int64
	seqRead  bool
	roots    map[int64]bool // the roots this file has a root line for
	lastSync time.Time
	counts   *counter
	// stuck says the last line could not be written; onState is told when
	// that changes (OnState).
	stuck   bool
	onState func(writable bool)

	// files is held by a reader while it reads one log file and by rotate
	// while it renames them: Windows does not rename a file that is open.
	// rotations counts the rotations, so a reader that read files.<i>.jsonl
	// before one reads files.<i+2>.jsonl next. Both under files.
	files     sync.RWMutex
	rotations int

	// own are the paths the app changed lately, so a change seen outside
	// it that is its own is not recorded again (outside.go).
	own ownPaths
}

// NewLog is the log in dir, the logs folder. Nothing is opened yet.
func NewLog(dir string) *Log {
	return &Log{dir: dir, limit: Limit, now: time.Now, counts: newCounter()}
}

// Close writes the reads still counted and closes the file.
func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.flushCounts(true)
	if l.f == nil {
		return nil
	}
	err := l.f.Sync()
	if cerr := l.f.Close(); err == nil {
		err = cerr
	}
	l.f = nil
	return err
}

// write adds one record; the lock is held. Its t and seq are filled here.
// sync flushes the file to disk now; otherwise it is flushed at most every
// syncEvery.
func (l *Log) write(r *record, sync bool) error {
	err := l.writeOnce(r, sync)
	l.noteState(err == nil)
	return err
}

// writeOnce is write without the note of the log's state.
func (l *Log) writeOnce(r *record, sync bool) error {
	if err := l.ready(); err != nil {
		return err
	}
	if err := l.writeRoot(r); err != nil {
		return err
	}
	if err := l.writeLine(r); err != nil {
		return err
	}
	if sync || l.now().Sub(l.lastSync) >= syncEvery {
		l.lastSync = l.now()
		if err := l.f.Sync(); err != nil {
			l.drop()
			return err
		}
	}
	return nil
}

// writeLine writes r as one line, in one write call, rotating first when
// the line would take the file past the limit.
func (l *Log) writeLine(r *record) error {
	line, err := l.encode(r)
	if err != nil {
		return err
	}
	if l.size > 0 && l.size+int64(len(line)) > l.limit {
		if err := l.rotate(); err != nil {
			return err
		}
		if err := l.writeRoot(r); err != nil {
			return err
		}
		if line, err = l.encode(r); err != nil {
			return err
		}
	}
	n, err := l.f.Write(line)
	l.size += int64(n)
	if err != nil {
		l.drop()
		return err
	}
	l.seq = r.Seq
	return nil
}

// encode stamps r with the time and the next seq and makes its line.
func (l *Log) encode(r *record) ([]byte, error) {
	r.T, r.Seq = l.now().UnixMilli(), l.seq+1
	line, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	return append(line, '\n'), nil
}

// writeRoot writes the root line of r's root, once per file, before the
// first line that uses it.
func (l *Log) writeRoot(r *record) error {
	if r.Root == 0 || l.roots[r.Root] || r.rootPath == "" {
		return nil
	}
	l.roots[r.Root] = true
	if err := l.writeLine(&record{Op: opRoot, Root: r.Root, Path: r.rootPath}); err != nil {
		delete(l.roots, r.Root)
		return err
	}
	return nil
}

// ready opens the file when it is not open, reading the last seq first.
func (l *Log) ready() error {
	if l.f != nil {
		return nil
	}
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		return err
	}
	if !l.seqRead {
		// A rotation a run before this one did not end is ended first: the
		// last line may be in the file it left aside.
		if err := filesIn(l.dir).Settle(); err != nil {
			return err
		}
		seq, err := lastSeq(l.dir)
		if err != nil {
			return err
		}
		l.seq, l.seqRead = seq, true
	}
	return l.open()
}

// open opens FileName to append.
func (l *Log) open() error {
	f, err := os.OpenFile(filepath.Join(l.dir, FileName), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	l.f, l.size, l.roots = f, st.Size(), map[int64]bool{}
	return nil
}

// drop closes a file that failed, to be opened again by the next line.
func (l *Log) drop() {
	if l.f != nil {
		_ = l.f.Close()
		l.f = nil
	}
}

// lastSeq is the seq of the last line of the newest log file that has one;
// 0 for none.
func lastSeq(dir string) (int64, error) {
	for i := 0; i < Keep; i++ {
		seq, found, err := lastSeqOf(filepath.Join(dir, nameOf(i)))
		if err != nil || found {
			return seq, err
		}
	}
	return 0, nil
}

// tailSize is how much of a file's end is read for its last line.
const tailSize = 64 << 10

// lastSeqOf reads the highest seq in the end of one file.
func lastSeqOf(path string) (seq int64, found bool, err error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0, false, err
	}
	if _, err := f.Seek(max(0, st.Size()-tailSize), io.SeekStart); err != nil {
		return 0, false, err
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, tailSize), tailSize)
	for sc.Scan() {
		var r struct {
			Seq int64 `json:"seq"`
		}
		if json.Unmarshal(bytes.TrimSpace(sc.Bytes()), &r) == nil && r.Seq > seq {
			seq, found = r.Seq, true
		}
	}
	if err := sc.Err(); err != nil {
		return 0, false, fmt.Errorf("read the end of %s: %w", path, err)
	}
	return seq, found, nil
}

// filesIn are the log's files in its folder.
func filesIn(dir string) datafiles.Rotated {
	return datafiles.Rotated{Dir: dir, Name: FileName, Keep: Keep}
}

// nameOf is the name of the i-th log file: FileName for 0, files.<i>.jsonl
// for the older ones.
func nameOf(i int) string { return filepath.Base(filesIn("").Path(i)) }

// Step writes the line that closes the action ctx names with the undo step
// it was stored as (ADR 0050 §3), so the step's ID and the action's lines
// meet. It ends the action, so the log is flushed to disk.
func (l *Log) Step(ctx context.Context, step int64) error {
	a, _ := c.ActorOf(ctx)
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.write(&record{Op: opStep, Area: AreaOwner, Step: step, By: a.By, Action: a.Action, Job: a.Job}, true)
}
