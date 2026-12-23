package extensions

import (
	"cmp"
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/extensions"
)

// Watched is the library as the events see it (step 3.3): every call
// passes to the library, and the writes the six events tell of are told
// to the extensions after they commit, with the context they were made in
// (who made them; the loop guard). A write nobody listens to costs no
// read. The assembly wraps the library before anything takes it, and
// hands the extensions to Use once made.
type Watched struct {
	c.Library
	x atomic.Pointer[Extensions]

	mu sync.Mutex
	// fresh are files listed new while files.added was listened to, until
	// their MD5 tells they are new and not a file moved.
	fresh map[c.FileID]bool
}

// freshKept is the most files waiting for their MD5; past it a new file
// is told as a reset of files.added.
const freshKept = 100_000

// Watch is lib watched for the events.
func Watch(lib c.Library) *Watched { return &Watched{Library: lib, fresh: map[c.FileID]bool{}} }

// Use has the changes told to x.
func (w *Watched) Use(x *Extensions) { w.x.Store(x) }

// listens says whether an extension listens to any of the events.
func (w *Watched) listens(ctx context.Context, events ...string) bool {
	x := w.x.Load()
	return x != nil && x.Listening(ctx, events...)
}

// resets tells each event as a reset.
func (w *Watched) resets(ctx context.Context, events ...string) {
	out := make([]Change, 0, len(events))
	for _, ev := range events {
		out = append(out, Change{Event: ev, Reset: true})
	}
	w.tell(ctx, out...)
}

// path is a file's path, "" when it cannot be read.
func (w *Watched) path(ctx context.Context, id c.FileID) string {
	p, err := w.Path(ctx, id)
	if err != nil {
		return ""
	}
	return p
}

// paths is the files' paths, by ID: their rows read at once, each folder
// once; a file not read is left out.
func (w *Watched) paths(ctx context.Context, ids []c.FileID) map[c.FileID]string {
	out := make(map[c.FileID]string, len(ids))
	files, err := w.Files(ctx, ids)
	if err != nil {
		return out
	}
	dirs := map[c.DirID]string{}
	for _, f := range files {
		dir, ok := dirs[f.Dir]
		if !ok {
			if d, err := w.Dir(ctx, f.Dir); err == nil {
				dir = d.Path
			}
			dirs[f.Dir] = dir
		}
		if dir != "" {
			out[f.ID] = filepath.Join(dir, f.Name)
		}
	}
	return out
}

// The files' events.

// UpsertScan tells a file back at its path as added, one whose size or
// time changed as changed, and keeps a new one for its MD5 (ClaimNew). A
// listing that cannot be compared is a reset of both.
func (w *Watched) UpsertScan(ctx context.Context, dir string, entries []c.ScanEntry) error {
	if !w.listens(ctx, extensions.EventFilesAdded, extensions.EventFilesChanged) {
		return w.Library.UpsertScan(ctx, dir, entries)
	}
	before, unread := w.scanState(ctx, dir)
	if err := w.Library.UpsertScan(ctx, dir, entries); err != nil {
		return err
	}
	if before == nil && unread == nil {
		return nil
	}
	after, err := w.scanState(ctx, dir)
	if err = cmp.Or(unread, err); err != nil {
		logger.Error("events: read a folder's files; told as resets", "err", err)
		w.resets(ctx, extensions.EventFilesAdded, extensions.EventFilesChanged)
		return nil
	}
	w.tell(ctx, w.scanned(dir, entries, before, after)...)
	return nil
}

// scanState is a library folder's files by name before or after a
// listing; nil for a folder outside the library or not known, an error
// when that cannot be read.
func (w *Watched) scanState(ctx context.Context, dir string) (map[string]c.ScanKnown, error) {
	d, err := w.DirByPath(ctx, dir)
	if err != nil || !d.Library {
		return nil, noRowIsNone(err)
	}
	state, err := w.ScanState(ctx, d.ID)
	if err != nil {
		return nil, err
	}
	out := make(map[string]c.ScanKnown, len(state))
	for _, k := range state {
		out[c.NameKey(k.Name)] = k
	}
	return out, nil
}

// noRowIsNone is err, none for a row that is not there.
func noRowIsNone(err error) error {
	if errors.Is(err, c.ErrNoRow) {
		return nil
	}
	return err
}

// scanned is what a listing changed, the new files kept for ClaimNew.
func (w *Watched) scanned(dir string, entries []c.ScanEntry, before, after map[string]c.ScanKnown) []Change {
	var out []Change
	for _, e := range entries {
		key := c.NameKey(e.Name)
		was, now := before[key], after[key]
		path := filepath.Join(dir, e.Name)
		switch {
		case now.ID == 0:
		case was.ID == 0:
			out = append(out, w.keepFresh(now.ID)...)
		case was.Missing || was.Deleted:
			out = append(out, Change{Event: extensions.EventFilesAdded, Ref: now.ID, Path: path})
		case was.Size != e.Size || !was.ModifiedAt.Equal(e.ModifiedAt):
			out = append(out, Change{Event: extensions.EventFilesChanged, Ref: now.ID, Path: path})
		}
	}
	return out
}

// keepFresh keeps a new file until its MD5 is read; past freshKept it is
// a reset of files.added now.
func (w *Watched) keepFresh(id c.FileID) []Change {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.fresh) >= freshKept {
		return []Change{{Event: extensions.EventFilesAdded, Reset: true}}
	}
	w.fresh[id] = true
	return nil
}

// takeFresh keeps a new file no longer; false when it was not kept.
func (w *Watched) takeFresh(id c.FileID) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	kept := w.fresh[id]
	delete(w.fresh, id)
	return kept
}

// dropFresh keeps the files no longer for their MD5.
func (w *Watched) dropFresh(ids []c.FileID) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, id := range ids {
		delete(w.fresh, id)
	}
}

// ClaimNew tells a new file as added once its MD5 is known and it is no
// file that went (none it may be), at the path it has then: it, or a
// folder above it, may have moved since it was listed. One that may be is
// no longer kept: the owner's choice (ResolveIdentityChoice) or AttachFile
// tells it.
func (w *Watched) ClaimNew(ctx context.Context, id c.FileID) ([]c.File, error) {
	twins, err := w.Library.ClaimNew(ctx, id)
	if err != nil {
		return twins, err
	}
	if w.takeFresh(id) && len(twins) == 0 {
		path := w.path(ctx, id)
		w.tell(ctx, Change{Event: extensions.EventFilesAdded, Ref: id, Path: path, Reset: path == ""})
	}
	return twins, nil
}

// The library's bounds.

// SetLibrary tells a folder that entered or left the library.
func (w *Watched) SetLibrary(ctx context.Context, id c.DirID, on bool) error {
	return w.bounding(ctx, id, func() error { return w.Library.SetLibrary(ctx, id, on) })
}

// SetExcluded tells a folder left out of the library, or taken in again.
func (w *Watched) SetExcluded(ctx context.Context, id c.DirID, why string) error {
	return w.bounding(ctx, id, func() error { return w.Library.SetExcluded(ctx, id, why) })
}

// bounds are a folder's place in the library: whether it is in it, marked
// itself, and holds a file of it.
type bounds struct {
	path                   string
	library, marked, holds bool
}

// bounding runs write and tells what it changed of the folder's place in
// the library: its files added or removed, as a reset, to those whose
// folders it touches. A folder of no files, as one just made, tells
// nothing: what a scan lists in it is told one by one.
func (w *Watched) bounding(ctx context.Context, id c.DirID, write func() error) error {
	if !w.listens(ctx, extensions.EventFilesAdded, extensions.EventFilesRemoved) {
		return write()
	}
	before, unread := w.boundsOf(ctx, id)
	if err := write(); err != nil {
		return err
	}
	after, err := w.boundsOf(ctx, id)
	if err = cmp.Or(unread, err); err != nil {
		logger.Error("events: read a folder's place in the library; told as resets", "err", err)
		w.resets(ctx, extensions.EventFilesRemoved, extensions.EventFilesAdded)
		return nil
	}
	if ch, ok := before.changed(after); ok {
		ch.Dir, ch.Path, ch.Reset = id, after.path, true
		w.tell(ctx, ch)
	}
	return nil
}

// boundsOf reads a folder's place in the library.
func (w *Watched) boundsOf(ctx context.Context, id c.DirID) (bounds, error) {
	d, err := w.Dir(ctx, id)
	if err != nil {
		return bounds{}, err
	}
	out := bounds{path: d.Path, library: d.Library}
	if !d.Library {
		return out, nil
	}
	roots, err := w.LibraryDirs(ctx)
	if err != nil {
		return bounds{}, err
	}
	out.marked = slices.ContainsFunc(roots, func(r c.Dir) bool { return r.ID == id })
	n, err := w.CountQuery(ctx, c.Query{Dirs: []c.DirID{id}, Recursive: true, InLibrary: true, ShowHidden: true})
	out.holds = n > 0
	return out, err
}

// changed is what a folder's bounds, b before and after now, tell: its
// files gone or new for all, or, while the folder above it keeps it in the
// library, for those alone whose scope names it.
func (b bounds) changed(after bounds) (Change, bool) {
	was, is := b.library && b.holds, after.library && after.holds
	stays := b.library && after.library
	switch {
	case was && (!after.library || stays && b.marked && !after.marked):
		return Change{Event: extensions.EventFilesRemoved, Named: stays}, true
	case is && (!b.library || stays && !b.marked && after.marked):
		return Change{Event: extensions.EventFilesAdded, Named: stays}, true
	}
	return Change{}, false
}

// moves are the events a move may be told as: one out of an extension's
// folders is a removal, one into them an addition.
var moves = []string{extensions.EventFilesMoved, extensions.EventFilesAdded, extensions.EventFilesRemoved}

// AttachFile tells a file moved outside the app: the row of the one that
// went, now where the new one is.
func (w *Watched) AttachFile(ctx context.Context, found, missing c.FileID) error {
	if !w.listens(ctx, moves...) {
		return w.Library.AttachFile(ctx, found, missing)
	}
	from, to, held := w.path(ctx, missing), w.path(ctx, found), w.heldNow(ctx, []c.FileID{missing})
	if err := w.Library.AttachFile(ctx, found, missing); err != nil {
		return err
	}
	w.takeFresh(found)
	w.tell(ctx, Change{Event: extensions.EventFilesMoved, Ref: missing, From: from, Path: to, WasHeld: held[missing]})
	return nil
}

// ResolveIdentityChoice tells the owner's choice: a move, or a new file.
func (w *Watched) ResolveIdentityChoice(ctx context.Context, found, chosen c.FileID) error {
	if !w.listens(ctx, moves...) {
		return w.Library.ResolveIdentityChoice(ctx, found, chosen)
	}
	from, to, held := w.path(ctx, chosen), w.path(ctx, found), w.heldNow(ctx, []c.FileID{chosen})
	if err := w.Library.ResolveIdentityChoice(ctx, found, chosen); err != nil {
		return err
	}
	w.takeFresh(found)
	if chosen == 0 {
		w.tell(ctx, Change{Event: extensions.EventFilesAdded, Ref: found, Path: to})
		return nil
	}
	w.tell(ctx, Change{Event: extensions.EventFilesMoved, Ref: chosen, From: from, Path: to, WasHeld: held[chosen]})
	return nil
}

// MoveFile tells a file moved or renamed.
func (w *Watched) MoveFile(ctx context.Context, id c.FileID, dir c.DirID, name string, kind c.MediaKind) error {
	if !w.listens(ctx, moves...) {
		return w.Library.MoveFile(ctx, id, dir, name, kind)
	}
	from, held := w.path(ctx, id), w.heldNow(ctx, []c.FileID{id})
	if err := w.Library.MoveFile(ctx, id, dir, name, kind); err != nil {
		return err
	}
	w.tell(ctx, Change{Event: extensions.EventFilesMoved, Ref: id, From: from, Path: w.path(ctx, id), WasHeld: held[id]})
	return nil
}

// MoveDir tells a folder moved: every file below it, as a reset, of
// files.removed or files.added where it left or entered an extension's
// folders. One moved under or out of a never-send folder is told as any
// other: a reset names nothing.
func (w *Watched) MoveDir(ctx context.Context, id, parent c.DirID, name string) error {
	if !w.listens(ctx, moves...) {
		return w.Library.MoveDir(ctx, id, parent, name)
	}
	from := w.dirPath(ctx, id)
	if err := w.Library.MoveDir(ctx, id, parent, name); err != nil {
		return err
	}
	w.tell(ctx, Change{Event: extensions.EventFilesMoved, Reset: true, From: from, Path: w.dirPath(ctx, id)})
	return nil
}

// dirPath is a folder's path, "" when it cannot be read.
func (w *Watched) dirPath(ctx context.Context, id c.DirID) string {
	d, err := w.Dir(ctx, id)
	if err != nil {
		return ""
	}
	return d.Path
}

// MarkDeleted tells files gone to the recycle bin.
func (w *Watched) MarkDeleted(ctx context.Context, ids []c.FileID, when time.Time) error {
	return w.removing(ctx, ids, nil, true, func() error { return w.Library.MarkDeleted(ctx, ids, when) })
}

// MarkGone tells files and folders gone by themselves.
func (w *Watched) MarkGone(ctx context.Context, dirs []c.DirID, files []c.FileID) error {
	return w.removing(ctx, files, dirs, false, func() error { return w.Library.MarkGone(ctx, dirs, files) })
}

// MarkMissing tells files gone by themselves.
func (w *Watched) MarkMissing(ctx context.Context, ids []c.FileID) error {
	return w.removing(ctx, ids, nil, false, func() error { return w.Library.MarkMissing(ctx, ids) })
}

// MarkDirsMissing tells folders gone by themselves, as a reset.
func (w *Watched) MarkDirsMissing(ctx context.Context, ids []c.DirID) error {
	return w.removing(ctx, nil, ids, false, func() error { return w.Library.MarkDirsMissing(ctx, ids) })
}

// removing runs write and tells the files removed, their paths read
// before; folders, or more files than a batch names, as a reset. A file
// removed is no longer kept for its MD5.
func (w *Watched) removing(ctx context.Context, files []c.FileID, dirs []c.DirID, trashed bool, write func() error) error {
	defer w.dropFresh(files)
	if !w.listens(ctx, extensions.EventFilesRemoved) {
		return write()
	}
	wide := len(dirs) > 0 || len(files) > eventCap
	var paths map[c.FileID]string
	var held map[c.FileID]bool
	if !wide {
		paths, held = w.paths(ctx, files), w.heldNow(ctx, files)
	}
	if err := write(); err != nil {
		return err
	}
	if wide {
		w.resets(ctx, extensions.EventFilesRemoved)
		return nil
	}
	out := make([]Change, 0, len(files))
	for _, id := range files {
		out = append(out, Change{Event: extensions.EventFilesRemoved, Ref: id, Path: paths[id], Trashed: trashed, Held: held[id]})
	}
	w.tell(ctx, out...)
	return nil
}
