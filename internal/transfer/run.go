package transfer

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	c "reflib/internal/contracts"
)

// run does one transfer from its plan to its end.
func (e *Engine) run(ctx context.Context, j *job) {
	p := makePlan(j.Request)
	j.clashes = p.clashes
	e.update(j, func(s *State) {
		s.Phase, s.Files, s.Bytes, s.Failed = Running, p.files, p.bytes, p.failed
	})
	for _, st := range p.steps {
		if j.stopped() || ctx.Err() != nil {
			break
		}
		e.step(ctx, j, st)
	}
	end := Finished
	if j.stopped() || ctx.Err() != nil {
		end = Cancelled
	}
	e.lib.Landed(ctx, j.Dest, j.below)
	e.update(j, func(s *State) { s.Phase, s.Clash = end, nil })
	log.Printf("%s: %d done, %d skipped, %d failed into %s (%s)", j.Op, j.Done, j.Skipped, len(j.Failed), j.Dest, end)
}

func (e *Engine) step(ctx context.Context, j *job, st step) {
	switch st.kind {
	case stepFile:
		e.file(ctx, j, st)
	case stepMkdir:
		if err := os.Mkdir(st.to, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			e.fail(j, st.from, err)
			return
		}
		j.wrote(st.to)
	case stepWhole:
		e.whole(ctx, j, st)
	case stepTidy:
		e.tidy(ctx, st.emptied)
	}
}

// tidy removes the folders a move emptied, and tells the library which went.
func (e *Engine) tidy(ctx context.Context, emptied []string) {
	removed := make([]string, 0, len(emptied))
	for _, d := range emptied {
		err := e.disk.RemoveEmptyDir(d)
		if err == nil {
			removed = append(removed, d)
		} else if !errors.Is(err, c.ErrNotEmpty) {
			log.Printf("move: %s stays: %v", d, err)
		}
	}
	if len(removed) > 0 {
		e.lib.Tidied(ctx, removed)
	}
}

// file copies or moves one file, settling a clash first.
func (e *Engine) file(ctx context.Context, j *job, st step) {
	to, ok := e.settle(ctx, j, st)
	if !ok {
		return
	}
	var base int64
	e.update(j, func(s *State) { base = s.BytesDone })
	progress := func(done int64) bool {
		e.update(j, func(s *State) { s.BytesDone = base + done })
		return !j.stopped()
	}
	op := e.disk.CopyFile
	if j.Op == Move {
		op = e.disk.MoveFile
	}
	if err := op(st.from, to, progress); err != nil {
		if errors.Is(err, c.ErrCancelled) {
			return
		}
		e.fail(j, st.from, err)
		return
	}
	j.wrote(filepath.Dir(to))
	if j.Op == Move {
		if err := e.lib.FileMoved(ctx, st.from, to); err != nil {
			log.Printf("move: the library did not follow %s: %v", to, err)
		}
	}
	e.update(j, func(s *State) { s.Done++; s.FilesDone++; s.BytesDone = base + st.size })
}

// whole moves a folder by one rename. On another drive the rename cannot
// be done, and the folder is walked file by file instead.
func (e *Engine) whole(ctx context.Context, j *job, st step) {
	resume := e.lib.Hold(st.from)
	err := e.disk.Rename(st.from, st.to)
	if errors.Is(err, c.ErrOtherDrive) {
		resume(st.from)
		var p plan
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
		e.fail(j, st.from, err)
		return
	}
	if err := e.lib.DirMoved(ctx, st.from, st.to); err != nil {
		log.Printf("move: the library did not follow %s: %v", st.to, err)
	}
	resume(st.to)
	e.update(j, func(s *State) {
		s.Done += st.files
		s.FilesDone += st.files
		s.BytesDone += st.size
	})
}

// settle says where a file goes when its name is taken there, asking the
// owner unless an answer for all was given. false: it does not go.
func (e *Engine) settle(ctx context.Context, j *job, st step) (string, bool) {
	if st.auto {
		return freeName(st.to), true
	}
	here, err := os.Lstat(st.to)
	if errors.Is(err, fs.ErrNotExist) {
		return st.to, true
	}
	if err != nil {
		e.fail(j, st.from, err)
		return "", false
	}
	if !here.Mode().IsRegular() {
		return freeName(st.to), true
	}
	switch e.choose(ctx, j, st, here) {
	case KeepBoth:
		return freeName(st.to), true
	case Replace:
		if sameFile(st.from, here) {
			log.Printf("%s: %s is %s itself; not replaced", j.Op, st.to, st.from)
			e.failCode(j, st.from, CodeSameFile, st.size)
			return "", false
		}
		if err := e.lib.Replace(ctx, st.to); err != nil {
			log.Printf("%s: %s was not replaced: %v", j.Op, st.to, err)
			e.failCode(j, st.from, CodeNotRecycled, st.size)
			return "", false
		}
		return st.to, true
	case Skip:
		e.update(j, func(s *State) { s.Skipped++; s.FilesDone++; s.BytesDone += st.size })
	}
	return "", false
}

// sameFile says whether the file at from is the one already there: the
// destination names the source by another spelling, or through a junction.
// Replacing it would send the source itself to the recycle bin.
func sameFile(from string, here os.FileInfo) bool {
	src, err := os.Stat(from)
	return err == nil && os.SameFile(src, here)
}

// choose asks the owner what to do with a clash, and waits for the answer.
// "" means the transfer was stopped.
func (e *Engine) choose(ctx context.Context, j *job, st step, here os.FileInfo) Choice {
	e.mu.Lock()
	all := j.all
	e.mu.Unlock()
	if all == Replace && !e.lib.MayReplace(ctx) {
		all = ""
	}
	if all != "" {
		return all
	}
	j.asked++
	clash := &Clash{
		Name:     filepath.Base(st.to),
		Here:     Stat{Size: here.Size(), Mod: here.ModTime()},
		Arriving: Stat{Size: st.size, Mod: st.mod},
		KeepName: filepath.Base(freeName(st.to)),
	}
	e.update(j, func(s *State) { s.Phase, s.Clash, s.ClashesLeft = Asking, clash, max(j.clashes-j.asked, 0) })
	defer e.update(j, func(s *State) { s.Phase, s.Clash = Running, nil })
	select {
	case choice := <-j.answers:
		return choice
	case <-j.cancel:
	case <-ctx.Done():
	}
	return ""
}

func (e *Engine) fail(j *job, path string, err error) {
	log.Printf("%s: %s: %v", j.Op, path, err)
	size := int64(0)
	if info, serr := os.Lstat(path); serr == nil && info.Mode().IsRegular() {
		size = info.Size()
	}
	e.failCode(j, path, codeOf(err), size)
}

func (e *Engine) failCode(j *job, path, code string, size int64) {
	e.update(j, func(s *State) {
		s.Failed = append(s.Failed, Failure{Path: path, Code: code})
		s.FilesDone++
		s.BytesDone += size
	})
}

// codeOf names an error for the list of what failed (board 23).
func codeOf(err error) string {
	switch {
	case errors.Is(err, c.ErrInUse):
		return CodeInUse
	case errors.Is(err, c.ErrDenied), errors.Is(err, fs.ErrPermission):
		return CodeDenied
	case errors.Is(err, c.ErrDiskFull):
		return CodeDiskFull
	case errors.Is(err, c.ErrTooLong):
		return CodeTooLong
	case errors.Is(err, c.ErrNameTaken):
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
