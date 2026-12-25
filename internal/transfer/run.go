package transfer

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
	"unicode/utf8"

	c "reflib/internal/contracts"
)

// finalListing is how long the listing after a transfer may take once the
// engine is closing: the files that arrived get their rows before the app
// ends, and a long listing does not hold the end up.
const finalListing = 5 * time.Second

// run does one transfer from its plan to its end. One cancelled while it
// waited, or while its folders were listed, ends there: nothing landed.
func (e *Engine) run(ctx context.Context, j *job) {
	defer close(j.ended)
	if j.stopped() {
		e.neverStarted(j)
		return
	}
	ctx = c.WithActor(ctx, j.actor(e.appRun))
	p := makePlan(e.lookFor(ctx, j), j.Request, func(files []string) map[string][]string { return e.lib.Parts(ctx, files) })
	if p.over() {
		e.neverStarted(j)
		return
	}
	j.clashes = p.clashes
	e.update(j, func(s *State) {
		s.Phase, s.Files, s.Bytes, s.Failed = Running, p.files, p.bytes, p.failed
	})
	e.tellTaken(ctx, j)
	for _, st := range p.steps {
		if j.stopped() || ctx.Err() != nil || !e.hold(ctx, j) {
			break
		}
		e.step(ctx, j, st)
	}
	end := Finished
	if j.stopped() || ctx.Err() != nil {
		end = Cancelled
	}
	e.landed(ctx, j)
	e.lib.Finished(context.WithoutCancel(ctx), j.ID, j.Request, j.done)
	e.lib.Ended(j.Request, j.went(), len(j.Failed) > 0)
	e.update(j, func(s *State) { s.Phase, s.Clash = end, nil })
	logger.Info("ended", "op", j.Op, "done", j.Done, "skipped", j.Skipped, "failed", len(j.Failed), "dest", j.Dest, "end", end)
}

// neverStarted ends a transfer cancelled before it took a first step.
func (e *Engine) neverStarted(j *job) {
	e.lib.Ended(j.Request, 0, false)
	e.update(j, func(s *State) { s.Phase = Cancelled })
	logger.Info("cancelled before it started", "op", j.Op, "dest", j.Dest)
}

// tellTaken tells the library again of the folders that what is tried again
// lies in: the files take along what they would have taken the first time.
func (e *Engine) tellTaken(ctx context.Context, j *job) {
	for _, d := range j.Taken {
		if e.look(ctx).isDir(d.To) {
			e.lib.DirMade(context.WithoutCancel(ctx), d.From, d.To, false)
		}
	}
}

// landed tells the library the transfer ended. When the engine is closing,
// ctx is done already; the listing then runs on its own, for a short time.
func (e *Engine) landed(ctx context.Context, j *job) {
	if ctx.Err() != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.WithoutCancel(ctx), finalListing)
		defer cancel()
	}
	e.lib.Landed(ctx, j.Dest, j.below)
}

func (e *Engine) step(ctx context.Context, j *job, st step) {
	switch st.kind {
	case stepFile:
		e.file(ctx, j, st)
	case stepMkdir:
		e.mkdir(ctx, j, st)
	case stepWhole:
		e.whole(ctx, j, st)
	case stepTidy:
		e.tidy(ctx, j, st.emptied)
	}
}

// mkdir makes the folder the files below a source folder go into; one of
// that name already there is merged with. Only a source folder whose
// folder here is made may be removed after the move.
func (e *Engine) mkdir(ctx context.Context, j *job, st step) {
	err := e.disk.MakeDir(ctx, st.to)
	made := err == nil
	if errors.Is(err, c.ErrNameTaken) && e.look(ctx).isDir(st.to) {
		err = nil
	}
	if err != nil {
		e.fail(ctx, j, st, err)
		return
	}
	j.wrote(st.to)
	j.done = append(j.done, Done{To: st.to, Dir: true, There: !made})
	if j.Op == Move && st.from != "" {
		e.mu.Lock()
		j.taken = append(j.taken, Taken{From: st.from, To: st.to})
		e.mu.Unlock()
		e.lib.DirMade(context.WithoutCancel(ctx), st.from, st.to, made)
	}
	if j.made == nil {
		j.made = map[string]bool{}
	}
	j.made[c.PathKey(st.from)] = true
}

// tidy removes the folders a move emptied, of those whose folder at the
// destination was made, and tells the library which went.
func (e *Engine) tidy(ctx context.Context, j *job, emptied []string) {
	removed := make([]string, 0, len(emptied))
	for _, d := range emptied {
		if !j.made[c.PathKey(d)] {
			logger.Warn("stays: its folder at the destination was not made", "op", "move", "path", d)
			continue
		}
		err := e.disk.RemoveEmptyDir(ctx, d)
		if err == nil {
			removed = append(removed, d)
		} else if !errors.Is(err, c.ErrNotEmpty) {
			logger.Warn("stays", "op", "move", "path", d, "err", err)
		}
	}
	if len(removed) > 0 {
		e.lib.Tidied(context.WithoutCancel(ctx), removed)
	}
}

// file copies or moves one file, settling a clash first. It is written
// under a part name and takes its own only once whole (land), so the app
// stopped midway never leaves a file cut short under the name it goes to.
func (e *Engine) file(ctx context.Context, j *job, st step) {
	to, how := e.settle(ctx, j, st)
	switch how {
	case skips:
		e.skipped(ctx, j, st)
		return
	case fails:
		e.staysBehind(j, st)
		return
	}
	replace := how == replaces
	var base int64
	e.update(j, func(s *State) { base = s.BytesDone })
	progress := func(done int64) bool {
		e.update(j, func(s *State) { s.BytesDone = base + done })
		return !j.stopped()
	}
	to, ok := e.land(ctx, j, st, to, replace, progress)
	if !ok {
		e.staysBehind(j, st)
		return
	}
	ctx = context.WithoutCancel(ctx) // it is there: the library follows, though the app closes
	j.wrote(filepath.Dir(to))
	d := Done{From: st.from, To: to, Replaced: replace}
	j.done = append(j.done, d)
	if j.Op == Move {
		e.followMove(ctx, st.from, to)
	}
	e.lib.Arrived(ctx, j.Request, d)
	renamed := filepath.Base(to) != filepath.Base(st.to)
	e.update(j, func(s *State) {
		s.Done++
		s.FilesDone++
		s.BytesDone = base + st.size
		if renamed {
			s.Renamed++
		}
	})
	e.carry(ctx, j, st, to)
}

// land puts the file at to and says the name it took. A move on one drive
// is one rename, whole or not at all. Anything else, a copy or a move to
// another drive, is written under a part name beside to, and given to's
// name by a rename once whole: through swapIn for a file that replaces
// another, through takeName for any other. false: it did not land. A move
// whose source stayed gives the copy its name too, so a whole file never
// keeps a part's, and is listed as failed: trying again finds the name
// taken and asks.
func (e *Engine) land(ctx context.Context, j *job, st step, to string, replace bool,
	progress func(done int64) bool,
) (string, bool) {
	if j.Op == Move && !replace {
		err := e.disk.Rename(ctx, st.from, to)
		if err == nil {
			return to, true
		}
		if !errors.Is(err, c.ErrOtherDrive) {
			e.fail(ctx, j, st, err)
			return "", false
		}
	}
	part, stayed, err := e.writePart(ctx, j, st.from, to, progress)
	if err != nil {
		if !errors.Is(err, c.ErrCancelled) {
			progress(0) // fail counts the whole file
			e.fail(ctx, j, st, err)
		}
		return "", false
	}
	ctx = context.WithoutCancel(ctx) // it is written whole: it gets its name, though the app closes
	st.stayed = stayed != nil
	var ok bool
	if replace {
		ok = e.swapIn(ctx, j, st, part)
	} else {
		to, ok = e.takeName(ctx, j, st, part, to)
	}
	if ok && st.stayed {
		j.wrote(filepath.Dir(to))
		e.lib.CopyStayed(ctx, st.from, to)
		progress(0)
		e.fail(ctx, j, st, stayed)
		return "", false
	}
	return to, ok
}

// writePart writes the file at from, copied or moved from another drive,
// whole under a part name beside to, and says which. stayed says why a move
// left the source where it was: the part is then a copy, whole all the same
// (c.ErrSourceStayed).
func (e *Engine) writePart(ctx context.Context, j *job, from, to string, progress func(done int64) bool) (part string, stayed, err error) {
	if part, err = e.partName(ctx, to); err != nil {
		return "", nil, err
	}
	err = e.opOf(j)(ctx, from, part, progress)
	if errors.Is(err, c.ErrSourceStayed) {
		return part, err, nil
	}
	return part, nil, err
}

// takeName gives the whole file at part the name to. A name taken since
// the clash was settled is never replaced: the file takes the first free
// name instead, as Keep both does. When the rename fails the file stays at
// part, listed as failed, and a move's row follows it there.
func (e *Engine) takeName(ctx context.Context, j *job, st step, part, to string) (string, bool) {
	err := e.disk.Rename(ctx, part, to)
	if errors.Is(err, c.ErrNameTaken) {
		var free string
		if free, err = e.look(ctx).freeName(to); err == nil {
			to = free
			err = e.disk.Rename(ctx, part, to)
		}
	}
	if err == nil {
		return to, true
	}
	e.staysAtPart(ctx, j, st, part, to, err)
	e.failCode(j, st, codeOf(err), 0)
	return "", false
}

// holdEvery is how often a held transfer asks again whether it may go on.
const holdEvery = time.Second

// hold waits while the library holds the transfer, saying why; false when
// it was stopped meanwhile.
func (e *Engine) hold(ctx context.Context, j *job) bool {
	for {
		why := e.lib.Held(j.Request)
		e.update(j, func(s *State) { s.Held = why })
		if why == "" {
			return true
		}
		select {
		case <-j.cancel:
			return false
		case <-ctx.Done():
			return false
		case <-time.After(e.holdAgain):
		}
	}
}

// whole moves a folder by one rename. On another drive the rename cannot
// be done, and the folder is walked file by file instead.
func (e *Engine) whole(ctx context.Context, j *job, st step) {
	resume := e.lib.Hold(st.from)
	err := e.disk.Rename(ctx, st.from, st.to)
	if errors.Is(err, c.ErrOtherDrive) {
		resume(st.from)
		p := newPlan(e.lookFor(ctx, j))
		p.walk(Move, st.from, st.to)
		e.update(j, func(s *State) { s.Failed = append(s.Failed, p.failed...) })
		for _, sub := range p.steps {
			if j.stopped() || ctx.Err() != nil {
				return
			}
			e.step(ctx, j, sub)
		}
		return
	}
	if err != nil {
		resume(st.from)
		e.fail(ctx, j, st, err)
		return
	}
	if err := e.lib.DirMoved(context.WithoutCancel(ctx), st.from, st.to); err != nil {
		logger.Error("the library did not follow", "op", "move", "path", st.to, "err", err)
	}
	resume(st.to)
	j.done = append(j.done, Done{From: st.from, To: st.to, Dir: true})
	e.update(j, func(s *State) {
		s.Done += st.files
		s.FilesDone += st.files
		s.BytesDone += st.size
	})
}

// outcome is what becomes of a file once its name is settled.
type outcome int

const (
	fails    outcome = iota // it stays, listed as failed or the transfer stopped
	goes                    // to a free name
	replaces                // the file there
	skips                   // it stays, as the owner said
)

// settle says where a file goes when its name is taken there, asking the
// owner unless an answer for all was given: how says whether it goes to a
// free name, replaces the file there or stays.
func (e *Engine) settle(ctx context.Context, j *job, st step) (to string, how outcome) {
	lk := e.look(ctx)
	if st.auto {
		return e.freeOrFail(ctx, j, st, lk)
	}
	here, err := lk.stat(st.to)
	if errors.Is(err, fs.ErrNotExist) {
		return st.to, goes
	}
	if err != nil {
		e.fail(ctx, j, st, err)
		return "", fails
	}
	if here.Dir || here.Link {
		return e.freeOrFail(ctx, j, st, lk)
	}
	switch e.choose(ctx, j, st, here) {
	case KeepBoth:
		return e.freeOrFail(ctx, j, st, lk)
	case Replace:
		if lk.sameFile(st.from, st.to) {
			logger.Warn("the same file; not replaced", "op", j.Op, "path", st.to, "from", st.from)
			e.failCode(j, st, CodeSameFile, st.size)
			return "", fails
		}
		return st.to, replaces
	case Skip:
		e.update(j, func(s *State) { s.Skipped++; s.FilesDone++; s.BytesDone += st.size })
		return "", skips
	}
	return "", fails
}

// freeOrFail is the first free name for the step's file, or else the step
// failed.
func (e *Engine) freeOrFail(ctx context.Context, j *job, st step, lk look) (to string, how outcome) {
	to, err := lk.freeName(st.to)
	if err != nil {
		e.fail(ctx, j, st, err)
		return "", fails
	}
	return to, goes
}

// opOf is the disk's copy or move, as the transfer is.
func (e *Engine) opOf(j *job) func(ctx context.Context, from, to string, progress func(done int64) bool) error {
	if j.Op == Move {
		return e.disk.MoveFile
	}
	return e.disk.CopyFile
}

// partSuffix ends the name a file is written under before it takes its
// own (land).
const partSuffix = ".reflib-part"

// maxName is the longest name of a file, in bytes: 255 of them on Linux,
// and never more than the 255 UTF-16 units of NTFS.
const maxName = 255

// partBase is the name of the part of a file called name. A name too long
// for the suffix, and for the number freeName may add, is cut.
func partBase(name string) string {
	cut := maxName - len(partSuffix) - len(" (999)")
	if len(name) > cut {
		for !utf8.RuneStart(name[cut]) {
			cut--
		}
		name = name[:cut]
	}
	return name + partSuffix
}

// partName is the name a file arrives under, beside the name it goes to.
// A file there already is a part a stopped transfer left, or one not the
// app's: it is left as it is and logged, never removed (ADR 0033, 0050),
// and the file arrives under a free name beside it.
func (e *Engine) partName(ctx context.Context, to string) (string, error) {
	p := filepath.Join(filepath.Dir(to), partBase(filepath.Base(to)))
	if lk := e.look(ctx); lk.exists(p) {
		logger.Warn("left as it is: a part a stopped transfer left, or not the app's", "path", p)
		return lk.freeName(p)
	}
	return p, nil
}

// swapIn puts the file that arrived at part in the place of the one at
// st.to: that one goes to the recycle bin, then the new one takes its name.
// When the bin refuses it, the new file goes back: a move's to where it
// was, a copy's to the bin. false: it did not take the name.
func (e *Engine) swapIn(ctx context.Context, j *job, st step, part string) bool {
	if err := e.lib.Replace(ctx, st.to); err != nil {
		logger.Warn("not replaced", "op", j.Op, "path", st.to, "err", err)
		e.takeBack(ctx, j, st, part)
		e.failCode(j, st, CodeNotRecycled, 0)
		return false
	}
	if err := e.disk.Rename(ctx, part, st.to); err != nil {
		e.staysAtPart(ctx, j, st, part, st.to, err)
		e.failCode(j, st, codeOf(err), 0)
		return false
	}
	return true
}

// takeBack undoes a file's arrival at part when the file there stays. A
// source said to have stayed is looked for first: when it is not seen, part
// may be the only copy, and is left where it is.
func (e *Engine) takeBack(ctx context.Context, j *job, st step, part string) {
	if st.stayed && !e.look(ctx).exists(st.from) {
		st.stayed = false
		e.staysAtPart(ctx, j, st, part, st.from, fs.ErrNotExist)
		return
	}
	var err error
	if j.Op == Move && !st.stayed {
		err = e.disk.MoveFile(ctx, part, st.from, func(int64) bool { return true })
		if errors.Is(err, c.ErrSourceStayed) {
			st.stayed = true // it is back where it was, and a copy of it at part
		}
	} else {
		err = e.lib.Replace(ctx, part) // the copy this transfer made
	}
	if err != nil {
		e.staysAtPart(ctx, j, st, part, st.from, err)
	}
}

// staysAtPart notes a file that could not leave part for path: the folder
// is read again, and a move's row follows the file to where it is, unless
// the source stayed: part is a copy then, and told as one.
func (e *Engine) staysAtPart(ctx context.Context, j *job, st step, part, path string, err error) {
	logger.Warn("stays at its part", "op", j.Op, "path", path, "part", part, "err", err)
	j.wrote(filepath.Dir(part))
	switch {
	case j.Op != Move:
	case st.stayed:
		e.lib.CopyStayed(ctx, st.from, part)
	default:
		e.followMove(ctx, st.from, part)
	}
}

// followMove tells the library a file moved, so its row follows.
func (e *Engine) followMove(ctx context.Context, from, to string) {
	if err := e.lib.FileMoved(ctx, from, to); err != nil {
		logger.Error("the library did not follow", "op", "move", "path", to, "err", err)
	}
}

// sameFile says whether the file at from is the one already there: the
// destination names the source by another spelling, or through a junction.
// Replacing it would send the source itself to the recycle bin. Both are
// opened, and the identities the system gives the open files compared.
func (lk look) sameFile(from, to string) bool {
	src, err := lk.identity(from)
	if err != nil {
		return false
	}
	here, err := lk.identity(to)
	return err == nil && os.SameFile(src, here)
}

// identity is what the system says of the file at path once it is open.
func (lk look) identity(path string) (os.FileInfo, error) {
	f, err := lk.disk.Open(lk.ctx, path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return f.Stat()
}

// choose asks the owner what to do with a clash, and waits for the answer.
// "" means the transfer was stopped.
func (e *Engine) choose(ctx context.Context, j *job, st step, here c.Entry) Choice {
	if all := e.answeredAhead(ctx, j); all != "" {
		return all
	}
	j.asked++
	clash := e.clashOf(ctx, j, st, here)
	e.update(j, func(s *State) {
		s.Phase, s.Clash, s.ClashesLeft = Asking, clash, max(j.clashes-j.asked, 0)
		j.asking = clash.Seq
	})
	defer e.update(j, func(s *State) { s.Phase, s.Clash, j.asking = Running, nil, 0 })
	select {
	case choice := <-j.answers:
		return choice
	case <-j.cancel:
	case <-ctx.Done():
	}
	return ""
}

// answeredAhead is the answer for all the clashes, or the one given ahead
// (Skip or Keep both); "" when the owner is to be asked. Replace for all
// holds only while replacing is let.
func (e *Engine) answeredAhead(ctx context.Context, j *job) Choice {
	e.mu.Lock()
	all := j.all
	e.mu.Unlock()
	if all == Replace && !e.lib.MayReplace(ctx) {
		all = ""
	}
	if all == "" && (j.Ahead == Skip || j.Ahead == KeepBoth) {
		all = j.Ahead
	}
	return all
}

// clashOf is the question about a step whose name is taken by here.
func (e *Engine) clashOf(ctx context.Context, j *job, st step, here c.Entry) *Clash {
	keep, err := e.look(ctx).freeName(st.to)
	if err == nil {
		keep = filepath.Base(keep)
	}
	return &Clash{
		Seq:      j.asked,
		Name:     filepath.Base(st.to),
		Dir:      filepath.Base(filepath.Dir(st.to)),
		Path:     st.to,
		Here:     Stat{Size: here.Size, Mod: here.Changed},
		Arriving: Stat{Size: st.size, Mod: st.mod},
		KeepName: keep, // none when no name is free
	}
}

func (e *Engine) fail(ctx context.Context, j *job, st step, err error) {
	logger.Warn("failed", "op", j.Op, "path", st.from, "err", err)
	size := int64(0)
	if here, serr := e.look(ctx).stat(st.from); serr == nil && !here.Dir && !here.Link {
		size = here.Size
	}
	e.failCode(j, st, codeOf(err), size)
}

// failCode lists the step's file or folder as failed, with where it was to
// go, so Retry takes it there. A step from nowhere is a folder of
// Request.Dirs, which Retry makes.
func (e *Engine) failCode(j *job, st step, code string, size int64) {
	path, makes := st.from, st.from == ""
	if makes {
		path = st.to
	}
	e.update(j, func(s *State) {
		s.Failed = append(s.Failed, Failure{Path: path, To: st.to, Code: code, Make: makes})
		s.FilesDone++
		s.BytesDone += size
	})
}

// codeOf names an error for the list of what failed (board 23).
func codeOf(err error) string {
	switch {
	case errors.Is(err, c.ErrAuditUnwritten):
		return CodeUnlogged
	case errors.Is(err, c.ErrInUse):
		return CodeInUse
	case errors.Is(err, c.ErrDenied), errors.Is(err, fs.ErrPermission):
		return CodeDenied
	case errors.Is(err, c.ErrDiskFull):
		return CodeDiskFull
	case errors.Is(err, c.ErrTooLong):
		return CodeTooLong
	case errors.Is(err, c.ErrNameTaken), errors.Is(err, fs.ErrExist):
		return CodeTaken
	case errors.Is(err, fs.ErrNotExist):
		return CodeGone
	}
	return CodeFailed
}

// wrote records that the run made the folder dir or put a file in it.
// Only the run's goroutine calls it.
func (j *job) wrote(dir string) {
	key := c.PathKey(dir)
	if key == c.PathKey(j.Dest) || j.seen[key] {
		return
	}
	if j.seen == nil {
		j.seen = map[string]bool{}
	}
	j.seen[key] = true
	j.below = append(j.below, dir)
}

// look reads the disk under the actor ctx names.
func (e *Engine) look(ctx context.Context) look { return look{ctx: ctx, disk: e.disk} }

// lookFor is look for the plan of a transfer, whose listing ends once it is
// cancelled.
func (e *Engine) lookFor(ctx context.Context, j *job) look {
	return look{ctx: ctx, disk: e.disk, stopped: j.stopped}
}

// actor is who the run's changes are by: the actor the request names, or
// else a new action of the transfer job.
func (j *job) actor(run *c.Run) c.Actor {
	a := j.Actor
	if a.By == "" {
		a.By = c.ByTransfer
	}
	if a.Action == "" {
		a.Action = run.NewAction()
	}
	if a.Job == "" {
		a.Job = jobKind
	}
	return a
}

// jobKind is the transfers' kind in the Queue (api.JobTransfer).
const jobKind = "transfer"
