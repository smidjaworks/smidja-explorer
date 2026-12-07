package audit

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// The reader of the file log (ADR 0050 §5): the log files read newest
// first, each change's begin line joined with its end line, each action's
// lines with the undo step its step line names. It never takes the
// writer's lock while it reads: only a rotation waits, for the one file a
// reader has open at that moment.

// Query picks the entries Entries reads. A zero field picks every entry.
type Query struct {
	Before int64  // only entries with a smaller seq: the Next of the page before
	Limit  int    // how many at most: 0 is DefaultLimit, MaxLimit at most
	Kind   string // KindChange or KindRead
	// Op, Result and By pick the entries with any of the values given.
	Op     []string
	Result []string // ok, refused, failed, stopped or Unfinished
	By     []string
	Job    string
	Step   int64     // the undo step the entry's action was stored as
	From   time.Time // entries begun at or after it
	To     time.Time // entries begun before it
	Path   string    // a part of one of its paths, in any case
	// Progress, when given, is told how many log files were read so far,
	// after each one.
	Progress func(read int)
}

// The page size of Entries.
const (
	DefaultLimit = 200
	MaxLimit     = 1000
)

// Unfinished is the result of a change whose end line is not in the log:
// it still runs, or the app stopped during it.
const Unfinished = "unfinished"

// The kinds of an entry.
const (
	KindChange = "change" // a begin line with its end line
	KindRead   = "read"   // a read line, or a reads line of counts
	// KindOutside is a change made outside the app that the app saw
	// (ADR 0050 §12): one line, never refused, with how it was seen.
	KindOutside = "outside"
)

// Entry is one change or one read of the file log.
type Entry struct {
	Seq  int64 // of its begin line, or of its one line
	Kind string
	T    int64 // Unix milliseconds of its begin line, or of its one line
	EndT int64 // Unix milliseconds of its end line; 0 without one
	Op   string
	Area string
	Root int64
	// The paths, full when the root's line was read; as written otherwise.
	Path   string
	Paths  []string
	From   string
	To     string
	Size   int64
	By     string
	Action string
	Job    string
	Step   int64 // the undo step of its action; 0 for none
	Counts map[string]int
	Bytes  int64
	Result string
	Err    string
	Ms     *int64
	Was    int64  // an outside change of a file's size: the size before
	Seen   string // an outside change: how the app saw it
}

// Page is a page of entries, newest first. Next is the Before of the page
// after it; 0 when there is none.
type Page struct {
	Entries []Entry
	Next    int64
}

// Summary counts the entries of a time: per op, the reads counted
// included, and per result, the counted reads left out (they have none).
// The changes seen outside the app are counted apart, per op, in Outside:
// they are in neither of the others.
type Summary struct {
	Ops     map[string]int
	Results map[string]int
	Outside map[string]int
}

// Entries reads the entries q picks, newest first.
func (l *Log) Entries(q Query) (Page, error) {
	limit := q.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}
	limit = min(limit, MaxLimit)
	var page Page
	err := l.walk(q.From, q.Progress, func(e *Entry) bool {
		if !q.picks(e) {
			return true
		}
		if len(page.Entries) == limit {
			page.Next = page.Entries[limit-1].Seq
			return false
		}
		page.Entries = append(page.Entries, *e)
		return true
	})
	return page, err
}

// Summary counts the entries begun from from to before to. progress, when
// given, is told how many log files were read so far, after each one.
func (l *Log) Summary(from, to time.Time, progress func(read int)) (Summary, error) {
	s := Summary{Ops: map[string]int{}, Results: map[string]int{}, Outside: map[string]int{}}
	err := l.walk(from, progress, func(e *Entry) bool {
		if within(e.T, from, to) {
			s.add(e)
		}
		return true
	})
	return s, err
}

// add counts e.
func (s *Summary) add(e *Entry) {
	if e.Kind == KindOutside {
		s.Outside[e.Op]++
		return
	}
	if e.Op == opReads {
		for op, n := range e.Counts {
			s.Ops[op] += n
		}
		return
	}
	s.Ops[e.Op]++
	if e.Result != "" {
		s.Results[e.Result]++
	}
}

// picks says whether q picks e.
func (q *Query) picks(e *Entry) bool {
	switch {
	case q.Before > 0 && e.Seq >= q.Before,
		q.Kind != "" && e.Kind != q.Kind,
		!anyOf(q.Op, e.Op),
		!anyOf(q.Result, e.Result),
		!anyOf(q.By, e.By),
		q.Job != "" && e.Job != q.Job,
		q.Step != 0 && e.Step != q.Step,
		!within(e.T, q.From, q.To):
		return false
	}
	return q.Path == "" || e.hasPath(strings.ToLower(q.Path))
}

// anyOf says whether v is one of values; every v when there are none.
func anyOf(values []string, v string) bool {
	return len(values) == 0 || slices.Contains(values, v)
}

// within says whether the time ms is in [from, to); a zero end is open.
func within(ms int64, from, to time.Time) bool {
	return (from.IsZero() || ms >= from.UnixMilli()) && (to.IsZero() || ms < to.UnixMilli())
}

// hasPath says whether one of e's paths holds part, which is lower case.
func (e *Entry) hasPath(part string) bool {
	for _, p := range append([]string{e.Path, e.From, e.To}, e.Paths...) {
		if p != "" && strings.Contains(strings.ToLower(p), part) {
			return true
		}
	}
	return false
}

// walk hands visit every entry, newest first, until it says false. It
// stops at a file whose newest line is older than from, when from is set.
// progress, when given, is told how many files were read, after each one.
func (l *Log) walk(from time.Time, progress func(read int), visit func(*Entry) bool) error {
	j := newJoin()
	cur := l.cursor()
	for {
		data, more, err := cur.next()
		if err != nil || !more {
			return err
		}
		if progress != nil {
			progress(cur.i)
		}
		recs := parse(data)
		if len(recs) > 0 && !from.IsZero() && recs[len(recs)-1].T < from.UnixMilli() {
			return nil
		}
		if !j.file(recs, visit) {
			return nil
		}
	}
}

// cursor reads the log files one at a time, newest first, following the
// rotations made meanwhile.
type cursor struct {
	log     *Log
	dir     string
	i       int // how many files were read
	base    int // the log's rotations when the first was read
	started bool
}

func (l *Log) cursor() *cursor {
	l.mu.Lock()
	defer l.mu.Unlock()
	return &cursor{log: l, dir: l.dir}
}

// next reads the next older file whole; a file not there is empty. false
// past the oldest kept.
func (k *cursor) next() ([]byte, bool, error) {
	k.log.files.RLock()
	defer k.log.files.RUnlock()
	if !k.started {
		k.base, k.started = k.log.rotations, true
	}
	i := k.i + k.log.rotations - k.base
	k.i++
	if i >= Keep {
		return nil, false, nil
	}
	data, err := os.ReadFile(filepath.Join(k.dir, nameOf(i)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, true, nil
	}
	return data, err == nil, err
}

// parse is the lines of a file, oldest first. A last line without its
// line end is being written, and is left out; a line that is not a
// record (a crash cut it short) is skipped.
func parse(data []byte) []*record {
	if end := bytes.LastIndexByte(data, '\n'); end >= 0 {
		data = data[:end]
	} else {
		data = nil
	}
	var out []*record
	for line := range bytes.SplitSeq(data, []byte{'\n'}) {
		r := &record{}
		if json.Unmarshal(bytes.TrimSpace(line), r) == nil && r.Seq > 0 {
			out = append(out, r)
		}
	}
	return out
}
