package job

import (
	"context"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/event"
	"reflib/internal/conv"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The files in hand and the files processed (board 95): each process
// that reads files, the thumbnails and each model, is a lane. A job tells
// the log what it hands its process (Took) and what came of each file
// (Gave); the log keeps what is in hand now and a ring of the last
// api.WorkKept files each lane finished, in memory, for this run only.
// work.now goes at most once a second, only while the Queue is shown.

// workEvery is the shortest time between two work.now events.
const workEvery = time.Second

// thumbsShown is how many of the thumbnails in hand Now shows: a sample,
// never each file (board 95, rule 5).
const thumbsShown = 8

// WorkLog is every lane. The zero value is not usable; call NewWorkLog.
// Its methods may be called on nil, which does nothing.
type WorkLog struct {
	lib c.FileLookup // where the files' names and folders are read
	// Roles are the models in their roles now; nil has none.
	Roles func() []models.Role
	// Hidden says which files are hidden now: neither in hand nor among
	// those processed is one named. nil hides none.
	Hidden func(files []int64) map[int64]bool

	revs event.Sequence // of work.now

	mu      sync.Mutex
	lanes   map[string]*workLane
	seq     int64      // the last row's ID
	ended   int        // rows since the last work.now
	emit    event.Emit // nil sends nothing
	watched bool       // the Queue is shown
	timer   *time.Timer
	sentAt  time.Time
	now     func() time.Time // the clock; tests replace it
}

// WorkTask is what a lane was handed files for: the lane (LaneThumbnail
// or the model's ID), the kind of work, the model's role and the model,
// and what asked for it (empty for the backlog).
type WorkTask struct {
	Lane, Kind, Role, Model string
	Asked                   api.JobNow
}

// workLane is one process as the log keeps it.
type workLane struct {
	task WorkTask
	hand []inHand // in hand, in the order handed
	last api.LaneFile
	lost []api.LaneFile
	ring []api.WorkDone // oldest first, api.WorkKept at most
}

// inHand is a file in hand: the file, the batch it went in, and when its
// own answer came, zero until then.
type inHand struct {
	f        api.LaneFile
	batch    int
	answered time.Time
	took     time.Duration
}

// NewWorkLog makes the log; lib names the files handed by ID.
func NewWorkLog(lib c.FileLookup) *WorkLog {
	return &WorkLog{lib: lib, lanes: map[string]*workLane{}, now: time.Now}
}

// UseEmit has the log send work.now through emit while watched.
func (w *WorkLog) UseEmit(emit event.Emit) {
	if w != nil {
		w.mu.Lock()
		w.emit = emit
		w.mu.Unlock()
	}
}

// laneLocked is the lane of key, made the first time. The caller holds
// the lock.
func (w *WorkLog) laneLocked(key string) *workLane {
	l, ok := w.lanes[key]
	if !ok {
		l = &workLane{}
		w.lanes[key] = l
	}
	return l
}

// Took says the lane's process was handed files for the task, in a batch
// of their number (one at a time for the thumbnails).
func (w *WorkLog) Took(t WorkTask, files []api.LaneFile) {
	if w == nil || len(files) == 0 {
		return
	}
	w.mu.Lock()
	l := w.laneLocked(t.Lane)
	sent := w.now().UnixMilli()
	l.task, l.lost = t, nil
	for _, f := range files {
		f.SentMs = sent
		l.hand = append(l.hand, inHand{f: f, batch: len(files)})
	}
	w.mu.Unlock()
	w.changed()
}

// TookIDs is Took for files known by ID: their names and folders are read
// from the library. A file it cannot read is handed with its ID alone.
func (w *WorkLog) TookIDs(ctx context.Context, t WorkTask, ids []c.FileID) {
	if w == nil || len(ids) == 0 {
		return
	}
	w.Took(t, w.filesOf(ctx, ids))
}

// filesOf are the files by ID as a lane names them; what cannot be read is
// logged and left out of them.
func (w *WorkLog) filesOf(ctx context.Context, ids []c.FileID) []api.LaneFile {
	rows, err := w.lib.Files(ctx, ids)
	byID := map[c.FileID]c.File{}
	if err != nil {
		logger.Error("the work's files", "err", err)
	} else {
		byID = conv.Keyed(rows, func(f c.File) c.FileID { return f.ID })
	}
	out := make([]api.LaneFile, 0, len(ids))
	for _, id := range ids {
		f, ok := byID[id]
		if !ok {
			out = append(out, api.LaneFile{File: int64(id)})
			continue
		}
		path, err := w.lib.Path(ctx, id)
		if err != nil {
			logger.Error("the path of a file of the work", "file", int64(id), "err", err)
		}
		out = append(out, LaneFile(f, path))
	}
	return out
}

// LaneFile is a file of the library at its path.
func LaneFile(f c.File, path string) api.LaneFile {
	out := api.LaneFile{File: int64(f.ID), Name: f.Name, Dir: int64(f.Dir)}
	if path != "" {
		out.DirPath = filepath.Dir(path)
	}
	return out
}

// Answered says the file's own answer came after took: its time is its
// own, not the batch's shared out.
func (w *WorkLog) Answered(key string, file c.FileID, took time.Duration) {
	if w == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if l, ok := w.lanes[key]; ok {
		if at := l.find(file); at >= 0 {
			l.hand[at].answered, l.hand[at].took = w.now(), took
		}
	}
}

// find is where the file is in hand, -1 when it is not.
func (l *workLane) find(file c.FileID) int {
	return slices.IndexFunc(l.hand, func(h inHand) bool { return h.f.File == int64(file) })
}

// WorkOut is what came of a file: an api.WorkDone result, the failure's
// code, and the counts of the kinds that count.
type WorkOut struct {
	result, code string
	count, of    int
}

// Finished is a file done, with what it counted.
func Finished(count, of int) WorkOut { return WorkOut{result: api.WorkDoneOK, count: count, of: of} }

// FailedFor is a file that failed with the code.
func FailedFor(code string) WorkOut { return WorkOut{result: api.WorkFailed, code: code} }

// Gave says what came of a file in hand: it leaves the hand and goes to
// the lane's ring. A file not in hand is not kept.
func (w *WorkLog) Gave(key string, file c.FileID, out WorkOut) {
	if w == nil {
		return
	}
	w.mu.Lock()
	kept := w.gaveLocked(key, file, out)
	w.mu.Unlock()
	if kept {
		w.changed()
	}
}

// gaveLocked moves the file from the hand to the ring; false when it was
// not in hand. The caller holds the lock.
func (w *WorkLog) gaveLocked(key string, file c.FileID, out WorkOut) bool {
	l, ok := w.lanes[key]
	if !ok {
		return false
	}
	at := l.find(file)
	if at < 0 {
		return false
	}
	h := l.hand[at]
	l.hand = slices.Delete(l.hand, at, at+1)
	w.keepLocked(l, h, out)
	return true
}

// keepLocked puts what came of a file in the lane's ring. The caller holds
// the lock.
func (w *WorkLog) keepLocked(l *workLane, h inHand, out WorkOut) {
	w.seq++
	row := w.row(l.task, h, out)
	l.last = h.f
	l.last.EndMs = row.EndMs
	l.ring = append(l.ring, row)
	if len(l.ring) > api.WorkKept {
		l.ring = slices.Delete(l.ring, 0, len(l.ring)-api.WorkKept)
	}
	w.ended++
}

// Did keeps a file the lane finished that was never said to be in hand: a
// thumbnail the screen asked for, at sent.
func (w *WorkLog) Did(t WorkTask, f api.LaneFile, sent time.Time, out WorkOut) {
	if w == nil {
		return
	}
	f.SentMs = sent.UnixMilli()
	w.mu.Lock()
	l := w.laneLocked(t.Lane)
	l.task = t
	w.keepLocked(l, inHand{f: f, batch: 1}, out)
	w.mu.Unlock()
	w.changed()
}

// row is a file finished as Processed files lists it: its own time when
// its answer came alone, else the batch's time shared out.
func (w *WorkLog) row(t WorkTask, h inHand, out WorkOut) api.WorkDone {
	end := w.now()
	took, batch := end.UnixMilli()-h.f.SentMs, 0
	switch {
	case !h.answered.IsZero():
		end, took = h.answered, h.took.Milliseconds()
	case h.batch > 1:
		took, batch = took/int64(h.batch), h.batch
	}
	return api.WorkDone{
		ID: w.seq, File: h.f.File, Name: h.f.Name, Dir: h.f.Dir, DirPath: h.f.DirPath,
		Lane: t.Lane, Kind: t.Kind, Role: t.Role, Model: t.Model, SentMs: h.f.SentMs, EndMs: end.UnixMilli(), TookMs: max(took, 0), Batch: batch,
		Result: out.result, Code: out.code, Count: out.count, Of: out.of,
	}
}

// Dropped takes files out of the hand with no row: their work went back
// to the line (a hold, the app's end).
func (w *WorkLog) Dropped(key string, files []c.FileID) {
	if w == nil {
		return
	}
	w.mu.Lock()
	if l, ok := w.lanes[key]; ok {
		l.hand = slices.DeleteFunc(l.hand, func(h inHand) bool {
			return slices.Contains(files, c.FileID(h.f.File))
		})
	}
	w.mu.Unlock()
	w.changed()
}

// Lost says the worker went away with the files in hand: they are the
// lane's Lost until it takes work again.
func (w *WorkLog) Lost(key string, files []c.FileID) {
	if w == nil {
		return
	}
	w.mu.Lock()
	if l, ok := w.lanes[key]; ok {
		l.lost = nil
		for _, h := range l.hand {
			if slices.Contains(files, c.FileID(h.f.File)) {
				l.lost = append(l.lost, h.f)
			}
		}
	}
	w.mu.Unlock()
}
