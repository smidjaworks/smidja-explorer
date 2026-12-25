package browse

import (
	"context"
	"errors"
	"io/fs"
	"maps"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/conv"
	"reflib/internal/formats"
	"reflib/internal/transfer"

	c "reflib/internal/contracts"
)

// Copying and moving (board 23). The engine in internal/transfer does the
// disk; the follower here keeps the library in step, so a moved file keeps
// its row, and Replace goes through the recycle bin (ADR 0033).

// UseTransfers starts the engine that copies and moves. emit sends
// transfer.progress; nil sends nothing.
func (k *Browser) UseTransfers(emit event.Emit) {
	var revs event.Sequence
	k.Transfers = transfer.New(k.Files, k.Run, &follower{k: k}, func(s transfer.State) {
		k.transferLine(s)
		revs.Send(emit, api.EvTransfer, func(rev api.Rev) (any, bool) {
			t := k.transferOut(context.Background(), s)
			t.Rev = rev
			return t, true
		})
	})
}

// transferOut is a transfer as the UI shows it.
func (k *Browser) transferOut(ctx context.Context, s transfer.State) api.Transfer {
	hides := k.transferHides(ctx, s)
	t := api.Transfer{
		Nsfw: k.placeOf(s.ID),
		ID:   s.ID, Op: string(s.Op), DestName: filepath.Base(s.Dest), Phase: string(s.Phase),
		Files: s.Files, FilesDone: s.FilesDone, Bytes: s.Bytes, BytesDone: s.BytesDone,
		Done: s.Done, Skipped: s.Skipped, ClashesLeft: s.ClashesLeft, StartedMs: base.Ms(s.Started),
		Undoing: s.Undoing, Failed: make([]api.TransferFailure, 0, len(s.Failed)),
		Kind: s.Kind, Renamed: s.Renamed, Held: s.Held,
	}
	// Only read: a finished transfer stays in the list, and its folder may
	// be gone or moved since; making a row for it would put back a folder
	// that is not on disk.
	if hides(s.Dest) {
		t.DestName = ""
	} else if d, err := k.Lib.DirByPath(ctx, s.Dest); err == nil {
		t.Dest, t.DestName = int64(d.ID), d.Name
	}
	for _, f := range s.Failed {
		at := f.Path
		if s.Kind == transfer.KindWeb && f.To != "" {
			at = f.To // a browser's picture is named where it was to go, not by its scratch file
		}
		failed := api.TransferFailure{Code: f.Code}
		if !hides(f.Path) && !hides(at) {
			failed.Name, failed.DirPath = filepath.Base(at), filepath.Dir(at)
		}
		t.Failed = append(t.Failed, failed)
	}
	if cl := s.Clash; cl != nil {
		t.Clash = &api.TransferClash{
			Seq: cl.Seq, Name: cl.Name, DirName: cl.Dir, HereSize: cl.Here.Size, HereMs: base.Ms(cl.Here.Mod),
			ArrivingSize: cl.Arriving.Size, ArrivingMs: base.Ms(cl.Arriving.Mod), KeepName: cl.KeepName,
		}
		if hides(cl.Path) {
			t.Clash.Hidden, t.Clash.HereSize, t.Clash.HereMs = true, 0, 0
		}
		t.MayReplace = k.DeleteAllowed(ctx)
	}
	return t
}

// follower is the library side of the transfers. The engine calls it from
// one goroutine; the lock only guards the cache.
type follower struct {
	k *Browser

	mu      sync.Mutex
	dirPath string              // the folder whose rows are cached
	rows    map[string]c.FileID // its files, by lower-case name

	// moving is what the transfer that runs has met; only the engine's
	// goroutine uses it.
	moving merging
}

// transferHides says which paths of a transfer are of something hidden now,
// asked about in one read.
func (k *Browser) transferHides(ctx context.Context, s transfer.State) func(string) bool {
	at := []string{s.Dest}
	for _, f := range s.Failed {
		at = append(at, f.Path, f.To)
	}
	if s.Clash != nil {
		at = append(at, s.Clash.Path)
	}
	hidden := k.HiddenPaths(ctx, at...)
	return func(path string) bool { return hidden[path] }
}

// placed keeps what a transfer did to the mark NSFW of its files.
func (f *follower) placed(id int64, p api.NsfwPlace) {
	if p == (api.NsfwPlace{}) {
		return
	}
	f.k.places.Store(id, p)
}

// placeOf is what placed kept of a transfer.
func (k *Browser) placeOf(id int64) api.NsfwPlace {
	p, _ := k.places.Load(id)
	out, _ := p.(api.NsfwPlace)
	return out
}

// nsfwPlace counts the files a transfer brought into a folder marked NSFW
// from one that is not, and those it took out of one: they cease to count,
// or stay NSFW by their own mark (ADR 0079). A folder that has a mark of its
// own takes it along, and nothing is said of it.
func (k *Browser) nsfwPlace(ctx context.Context, r transfer.Request, done []transfer.Done) api.NsfwPlace {
	var out api.NsfwPlace
	marked, err := k.Lib.NsfwDirs(ctx)
	if err != nil {
		logger.Error("the folders marked NSFW", "err", err)
	}
	if err != nil || len(marked) == 0 || len(done) == 0 {
		return out
	}
	to := c.BelowAny(r.Dest, marked)
	above := map[c.DirID]bool{} // the marked folders the files came under by going there
	for _, d := range marked {
		above[d.ID] = c.Within(r.Dest, d.Path)
	}
	for _, d := range done {
		if d.From == "" || c.BelowAny(filepath.Dir(d.From), marked) == to {
			continue
		}
		files, err := k.filesIn(ctx, d)
		if err != nil {
			logger.Error("the files moved, for their mark", "path", d.To, "err", err)
			return out
		}
		marks, err := k.Lib.NsfwOf(ctx, files)
		if err != nil {
			logger.Error("the mark of the files moved", "err", err)
			return out
		}
		countPlaced(&out, marks, above, to)
		if !to {
			out.Ceased += len(files) - len(marks)
		}
	}
	return out
}

// countPlaced adds the files of one thing moved that are still marked: in
// a marked folder those that came under it by going there, else those that
// stay NSFW by their own mark.
func countPlaced(out *api.NsfwPlace, marks map[c.FileID]c.FileNsfw, above map[c.DirID]bool, to bool) {
	for _, m := range marks {
		switch {
		case m.Own && !to:
			out.Stay++
		case !m.Own && to && above[m.By]:
			out.Began++
		}
	}
}

// filesIn are the files of one thing a transfer copied or moved; none of a
// folder the library has no row of.
func (k *Browser) filesIn(ctx context.Context, d transfer.Done) ([]c.FileID, error) {
	if !d.Dir {
		files, err := k.Lib.FilesAt(ctx, []string{d.To})
		return conv.Map(files, func(f c.FileAt) c.FileID { return f.ID }), err
	}
	dir, err := k.Lib.DirByPath(ctx, d.To)
	if errors.Is(err, c.ErrNoRow) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return k.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{dir.ID}, Recursive: true, ShowHidden: true})
}

var _ transfer.Library = (*follower)(nil)

func (f *follower) FileMoved(ctx context.Context, from, to string) error {
	id, err := f.rowAt(ctx, from)
	f.marksFile(ctx, id, from, to)
	if err != nil || id == 0 {
		return errors.Join(err, f.k.fileFollows(ctx, from, to, nil))
	}
	return f.k.fileFollows(ctx, from, to, func() error {
		dir, err := f.k.Lib.EnsureDir(ctx, filepath.Dir(to))
		if err != nil {
			return err
		}
		name := filepath.Base(to)
		return f.k.Lib.MoveFile(ctx, id, dir.ID, name, formats.App().KindOf(name))
	})
}

func (f *follower) DirMoved(ctx context.Context, from, to string) error {
	f.forget()
	return f.k.dirFollows(ctx, from, to, func() error {
		d, err := f.k.Lib.EnsureDir(ctx, from)
		if err != nil {
			return err
		}
		up, err := f.k.Lib.EnsureDir(ctx, filepath.Dir(to))
		if err != nil {
			return err
		}
		f.marksDir(ctx, d)
		return f.k.Lib.MoveDir(ctx, d.ID, up.ID, filepath.Base(to))
	})
}

func (f *follower) Parts(ctx context.Context, files []string) map[string][]string {
	return f.k.PartPaths(ctx, files)
}

func (f *follower) Hold(path string) func(now string) {
	return f.k.releaseWatches(context.Background(), path)
}

func (f *follower) MayReplace(ctx context.Context) bool { return f.k.DeleteAllowed(ctx) }

// Replace checks the switch here, in Go, and sends the file to the
// recycle bin; its row, when it has one, is hidden as a deleted file's is
// and set aside, so the arriving file gets a row of its own and none of the
// old one's tags, note or thumbnails.
func (f *follower) Replace(ctx context.Context, path string) error {
	if !f.MayReplace(ctx) {
		return base.ErrDeleteOff()
	}
	id, err := f.rowAt(ctx, path)
	if err != nil {
		return err
	}
	// The file replaced takes its travellers with it, its companions and
	// source files: they describe it, not the file arriving (ADR 0061
	// §5.4, ADR 0083 §3).
	if err := f.k.Files.Trash(ctx, append([]string{path}, f.k.TravellersOf(ctx, []string{path})...)); err != nil {
		return err
	}
	logger.Info("replaced file moved to the recycle bin", "path", path)
	f.forget()
	if id == 0 {
		return nil
	}
	return f.k.replaced(ctx, id)
}

// replaced hides the row of a file another took the place of.
func (k *Browser) replaced(ctx context.Context, id c.FileID) error {
	if err := k.Lib.MarkDeleted(ctx, []c.FileID{id}, time.Now()); err != nil {
		return err
	}
	if err := k.Lib.SetFileAside(ctx, id); err != nil {
		return err
	}
	k.ForgetStored(ctx, []c.FileID{id})
	return nil
}

// Landed lists the folder again, and the folders below it the transfer
// wrote into, so the files that arrived have rows, in a copied folder tree
// too.
func (f *follower) Landed(ctx context.Context, dest string, below []string) {
	f.forget()
	for _, dir := range append([]string{dest}, below...) {
		if _, err := f.k.Scan.ScanDir(ctx, dir); err != nil && ctx.Err() == nil {
			logger.Error("list the folder after a transfer", "folder", dir, "err", err)
		}
	}
	f.marksListed(ctx)
}

// Finished records what a transfer the owner started did as one step of
// undo; a transfer that undid one is not a step. A step that replaced a
// file cannot be undone: the file replaced is in the recycle bin.
func (f *follower) Finished(ctx context.Context, id int64, r transfer.Request, done []transfer.Done) {
	f.placed(id, f.k.nsfwPlace(ctx, r, done))
	var result *api.FolderImportResult
	if r.Kind == transfer.KindImport {
		result = f.k.ImportFinished(ctx, r.Of, done)
	}
	if r.Undoing || len(done) == 0 {
		return
	}
	at := time.Now()
	info := base.StepOf(stepAction(r), 0, "dest", filepath.Base(r.Dest), "count", strconv.Itoa(len(r.Sources)))
	if len(r.To) > 0 && r.To[0] != "" {
		info.Args["name"] = filepath.Base(r.To[0]) // a browser's picture: not its scratch file's name
	} else if len(r.Sources) > 0 {
		info.Args["name"] = filepath.Base(r.Sources[0])
	}
	maps.Copy(info.Args, r.Args)
	changes := make([]c.PathChange, 0, len(done))
	for _, d := range done {
		p := c.PathChange{Kind: c.PathFile, Before: d.From, After: d.To, At: at}
		if d.Dir {
			p.Kind, p.There = c.PathDir, d.There
		} else {
			info.Files++
			p.Size, p.Modified = f.k.statOf(ctx, d.To)
		}
		if d.Replaced {
			info.NotUndoable = c.UndoReplaced
		}
		changes = append(changes, p)
	}
	step := f.k.FileStep(ctx, info, changes)
	f.k.ImportKeep(ctx, r.Of, step, result)
}

// Ended has the step a transfer turned say what became of it, and removes
// the scratch file of a browser's picture, but not after a failure: "Try
// these again" copies from it.
func (f *follower) Ended(r transfer.Request, done int, failed bool) {
	f.moving = merging{}
	f.k.stepTurned(context.Background(), r, done)
	if r.Kind == transfer.KindWeb && !failed {
		f.k.WebEnded(r)
	}
}

// stepTurned puts the state of the step of undo a transfer turned right,
// now that it ended: one that moved nothing, stopped or failed, leaves the
// step as it was (ADR 0046 §3), and one that tried those again and moved
// some turns it after all. A step dropped since is left at that.
func (k *Browser) stepTurned(ctx context.Context, r transfer.Request, done int) {
	if r.Step == 0 || (done > 0) != r.Again {
		return
	}
	state := c.StepDone
	if r.Back == (done > 0) {
		state = c.StepUndone
	}
	if err := k.Lib.SetStepState(ctx, r.Step, state); err != nil && !errors.Is(err, c.ErrNoRow) {
		logger.Error("the step of a move undone", "step", r.Step, "err", err)
	}
	k.Undo.Send()
}

// stepAction is the action of a transfer's step of undo: a copy or a
// move, or the copy of files from subfolders or of an import.
func stepAction(r transfer.Request) string {
	if r.Kind != "" {
		return "file." + r.Kind
	}
	return "file." + string(r.Op)
}

// Arrived hands each file an import copied to the import, which tags it.
func (f *follower) Arrived(ctx context.Context, r transfer.Request, d transfer.Done) {
	if r.Kind == transfer.KindImport {
		f.k.ImportArrived(ctx, r.Of, d)
	}
}

// Held holds an import while the background work is held (board 54, rule
// 10); a copy or a move the owner started goes on.
func (f *follower) Held(r transfer.Request) string {
	if r.Kind != transfer.KindImport {
		return ""
	}
	return f.k.ImportHeld()
}

// Tidied marks missing the rows of the folders a move emptied and removed,
// as a listing of the folder above each would: the topmost ones, with
// everything below them. A folder without a row is left without one.
func (f *follower) Tidied(ctx context.Context, removed []string) {
	f.forget()
	gone := map[string]bool{}
	for _, d := range removed {
		gone[c.PathKey(d)] = true
		f.k.rulesFollow(ctx, Went{From: d, Merged: f.moving.merged[c.PathKey(d)]})
	}
	var ids []c.DirID
	for _, d := range removed {
		if gone[c.PathKey(filepath.Dir(d))] {
			continue // marked with the folder above it
		}
		if id := f.k.childRow(ctx, d); id != 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return
	}
	if err := f.k.Lib.MarkDirsMissing(ctx, ids); err != nil {
		logger.Error("library did not follow the removed folders", "err", err)
	}
}

// childRow is the row of the folder at path, found below its parent's row
// so no row is made for it; 0 when it has none or is marked missing.
func (k *Browser) childRow(ctx context.Context, path string) c.DirID {
	up, err := k.Lib.EnsureDir(ctx, filepath.Dir(path))
	if err != nil {
		return 0
	}
	subs, err := k.Lib.ChildDirs(ctx, up.ID)
	if err != nil {
		return 0
	}
	for _, d := range subs {
		if !d.Missing && c.SameName(d.Name, filepath.Base(path)) {
			return d.ID
		}
	}
	return 0
}

// rowAt is the row of the file at path; 0 when it has none.
func (f *follower) rowAt(ctx context.Context, path string) (c.FileID, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	dir := filepath.Dir(path)
	if c.PathKey(dir) != c.PathKey(f.dirPath) {
		rows, err := f.k.EnsureRowsIn(ctx, dir)
		if err != nil {
			return 0, err
		}
		f.dirPath, f.rows = dir, rows
	}
	name := c.NameKey(filepath.Base(path))
	id := f.rows[name]
	delete(f.rows, name) // it moves away, or is replaced
	return id, nil
}

func (f *follower) forget() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dirPath, f.rows = "", nil
}

// The service's calls.

func (s *FileOpsService) Copy(files, dirs []int64, dest int64) (int64, error) {
	return s.start(transfer.Copy, files, dirs, dest)
}

func (s *FileOpsService) Move(files, dirs []int64, dest int64) (int64, error) {
	return s.start(transfer.Move, files, dirs, dest)
}

func (s *FileOpsService) start(op transfer.Op, files, dirs []int64, dest int64) (int64, error) {
	ctx := context.Background()
	to, err := s.core.Dir(ctx, dest)
	if err != nil {
		return 0, err
	}
	sources, err := s.core.sourcePaths(ctx, files, dirs)
	if err != nil {
		return 0, err
	}
	return s.core.Transfers.Start(transfer.Request{Op: op, Sources: sources, Dest: to.Path}), nil
}

// sourcePaths are the paths of the files and folders the UI named, built
// from the library's rows: the UI sends no path. A drive is not moved.
func (k *Browser) sourcePaths(ctx context.Context, files, dirs []int64) ([]string, error) {
	out := make([]string, 0, len(files)+len(dirs))
	for _, id := range files {
		p, err := k.FilePath(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	for _, id := range dirs {
		d, err := k.Dir(ctx, id)
		if err != nil {
			return nil, err
		}
		if d.Parent == 0 {
			return nil, errNothingToMove()
		}
		out = append(out, d.Path)
	}
	if len(out) == 0 {
		return nil, errNothingToMove()
	}
	return out, nil
}

func (s *FileOpsService) Transfers() ([]api.Transfer, error) {
	ctx := context.Background()
	states := s.core.Transfers.States()
	return conv.Map(states, func(t transfer.State) api.Transfer { return s.core.transferOut(ctx, t) }), nil
}

func (s *FileOpsService) AnswerClash(id int64, clash int, choice string, all bool) error {
	err := s.core.Transfers.Answer(context.Background(), id, clash, transfer.Choice(choice), all)
	if errors.Is(err, transfer.ErrBadChoice) {
		return apierr.BadChoice(choice)
	}
	return TransferError(err)
}

func (s *FileOpsService) CancelTransfer(id int64) error {
	return TransferError(s.core.Transfers.Cancel(id))
}

func (s *FileOpsService) RetryTransfer(id int64) (int64, error) {
	n, err := s.core.Transfers.Retry(id)
	return n, TransferError(err)
}

// TransferError turns the engine's refusals into what the UI shows.
func TransferError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, transfer.ErrReplaceOff):
		return base.ErrDeleteOff()
	case errors.Is(err, transfer.ErrUnknown):
		return apierr.New(api.APINotFound, api.ReasonTransferUnknown, "This copy or move is no longer known", nil)
	case errors.Is(err, transfer.ErrNotAsking):
		return apierr.New(api.APIInvalid, api.ReasonNotAsking, "That question was answered already", nil)
	}
	return errNothingToMove()
}

func errNothingToMove() error {
	return apierr.New(api.APIInvalid, api.ReasonNothingToMove, "There is nothing to copy or move", nil)
}

// DropTarget is where files dragged in from Explorer were dropped, as the
// window reports it: the folder's ID, or for a tab its path; Move when the
// owner held Shift (board 23); or a place among the pins.
type DropTarget struct {
	Dir  string
	Path string
	Move bool
	// Pin is the position in the sidebar's pins where they were dropped:
	// they are pinned there, not copied (ADR 0041). Empty for a folder.
	Pin string
}

// Dropped copies, or moves, files and folders dragged in from Explorer;
// a folder from outside the library dropped alone on a library folder
// opens the import with tags instead (board 90). The paths come from the
// window's drop event, not from a call of the UI.
func (k *Browser) Dropped(ctx context.Context, paths []string, at DropTarget) (int64, error) {
	ctx = k.Run.Acting(ctx, c.ByDrop, "")
	if pos, err := strconv.Atoi(at.Pin); err == nil {
		return 0, k.pinDropped(ctx, paths, pos)
	}
	dest, err := k.DropDest(ctx, at)
	if err != nil {
		return 0, err
	}
	sources := absolute(paths)
	if len(sources) == 0 {
		return 0, errNothingToMove()
	}
	if !at.Move && k.ImportsDrop(ctx, sources, dest) {
		return 0, nil
	}
	op := transfer.Copy
	if at.Move {
		op = transfer.Move
	}
	logger.Info("drop from Explorer", "n", len(sources), "to", dest, "op", op)
	return k.Transfers.Start(transfer.Request{Op: op, Sources: sources, Dest: dest}), nil
}

// DropDest is the folder a drop goes into: by ID, else an existing folder's path.
func (k *Browser) DropDest(ctx context.Context, at DropTarget) (string, error) {
	if id, err := strconv.ParseInt(at.Dir, 10, 64); err == nil {
		d, err := k.Dir(ctx, id)
		return d.Path, err
	}
	if at.Path == "" || !filepath.IsAbs(at.Path) {
		return "", apierr.FolderUnknown()
	}
	if e, err := k.Files.Stat(ctx, at.Path); err != nil || (!e.Dir && !e.Link) {
		return "", apierr.Disk(at.Path, fs.ErrNotExist)
	}
	return c.CleanDirPath(at.Path), nil
}

// transferLine follows a copy or a move: it works while it runs or asks,
// and ends when it is done or cancelled.
func (k *Browser) transferLine(s transfer.State) {
	l := k.Jobs.Line(api.JobTransfer, "")
	switch s.Phase {
	case transfer.Running, transfer.Asking:
		l.Start(s.Files)
		l.Progress(s.FilesDone, s.Files)
		code := api.NowCopying
		if s.Op == transfer.Move {
			code = api.NowMoving
		}
		l.Doing(code, s.Dest, s.Files)
		if s.Phase == transfer.Asking {
			l.Set(func(st *api.JobStatus) { st.Reason = api.JobAsking }) // it waits on the owner (board 137)
		}
	case transfer.Finished:
		l.Failed(len(s.Failed))
		l.Progress(s.Done, s.Files)
		l.End(nil)
	case transfer.Cancelled:
		l.End(context.Canceled)
	}
}
