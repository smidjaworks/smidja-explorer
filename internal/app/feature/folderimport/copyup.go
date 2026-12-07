package folderimport

import (
	"context"
	"path/filepath"
	"strconv"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/event"
	"reflib/internal/transfer"

	c "reflib/internal/contracts"
)

// Copy files from subfolders (board 55, ADR 0050 §9): every file in every
// subfolder of a folder copied into the folder, through the transfer
// engine, as one copy and one step of undo. The subfolders stay as they
// were. The plan is read first: a file the same as one in the folder, or
// as one earlier in the pass, is skipped (Q15); a taken name is board 23's
// question, or answered ahead (Q14).

// looks runs one look through a folder at a time, and keeps the last plan.
type looks struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	next   int64
	revs   event.Sequence
	emit   event.Emit
	copyUp copyUpPlan // the last plan made
}

// copyUpPlan is a plan with the files it copies.
type copyUpPlan struct {
	api.CopyUpPlan
	path    string
	sources []string
}

// begin starts a look under ctx, unless one runs; stop ends it too.
func (l *looks) begin(ctx context.Context) (context.Context, func(), error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cancel != nil {
		return nil, nil, apierr.New(api.APIBusy, api.ReasonLookBusy, "A look through a folder runs already", nil)
	}
	ctx, cancel := context.WithCancel(ctx)
	l.cancel = cancel
	end := func() {
		l.mu.Lock()
		l.cancel = nil
		l.mu.Unlock()
		cancel()
	}
	return ctx, end, nil
}

// stop ends the look that runs.
func (l *looks) stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cancel != nil {
		l.cancel()
	}
}

// progress sends how far a look reads.
func (l *looks) progress(name string, done, total int) {
	l.revs.Send(l.emit, name, func(rev api.Rev) (any, bool) {
		return api.LookProgress{Rev: rev, Done: done, Total: total}, true
	})
}

func errLookStopped() error {
	return apierr.New(api.APIInvalid, api.ReasonLookStopped, "The look through the folder was stopped", nil)
}

func errPlanGone() error {
	return apierr.New(api.APIInvalid, api.ReasonPlanGone, "The plan is no longer there; look through the folder again", nil)
}

// CopyUpPlan looks through a folder's subfolders (board 55, panel 2). The
// look ends when the call is cancelled or StopLook is called.
func (k *Importing) CopyUpPlan(ctx context.Context, folder int64) (api.CopyUpPlan, error) {
	ctx, end, err := k.look.begin(ctx)
	if err != nil {
		return api.CopyUpPlan{}, err
	}
	defer end()
	ctx = k.Run.Acting(ctx, c.ByTransfer, api.JobTransfer)
	d, err := k.Dir(ctx, folder)
	if err != nil {
		return api.CopyUpPlan{}, err
	}
	p, err := k.planCopyUp(ctx, d)
	if ctx.Err() != nil {
		return api.CopyUpPlan{}, errLookStopped()
	}
	if err != nil {
		return api.CopyUpPlan{}, apierr.Disk(d.Path, err)
	}
	k.look.mu.Lock()
	k.look.next++
	p.ID = k.look.next
	k.look.copyUp = p
	k.look.mu.Unlock()
	return p.CopyUpPlan, nil
}

// StopLook stops the look that runs.
func (k *Importing) StopLook() {
	k.look.stop()
}

// planCopyUp reads the subfolders, the folder's own files, and the MD5s
// the comparison needs.
func (k *Importing) planCopyUp(ctx context.Context, d c.Dir) (copyUpPlan, error) {
	below, err := k.walkBelow(ctx, d.Path, false)
	if err != nil {
		return copyUpPlan{}, err
	}
	here, err := k.ownFiles(ctx, d.Path)
	if err != nil {
		return copyUpPlan{}, err
	}
	which := sharedSizes(here, below.files)
	total := len(which.here) + len(which.below)
	k.look.progress(api.EvCopyUp, 0, total)
	tell := func(base int) func(int) { return func(n int) { k.look.progress(api.EvCopyUp, base+n, total) } }
	turn := func(ctx context.Context) bool { return ctx.Err() == nil }
	if err := k.readMD5s(ctx, here, which.here, turn, tell(0)); err != nil {
		return copyUpPlan{}, err
	}
	if err := k.readMD5s(ctx, below.files, which.below, turn, tell(len(which.here))); err != nil {
		return copyUpPlan{}, err
	}
	p := copyUpPlan{path: d.Path, CopyUpPlan: api.CopyUpPlan{
		Folder: int64(d.ID), Name: d.Name, Found: len(below.files), Subfolders: len(below.folders), LeftOut: below.leftOut,
	}}
	p.choose(here, below.files)
	return p, nil
}

// ownFiles are the files directly in a folder, as the look sees them.
func (k *Importing) ownFiles(ctx context.Context, dir string) ([]found, error) {
	entries, err := k.Files.List(ctx, dir)
	if err != nil {
		return nil, err
	}
	var out []found
	for _, e := range entries {
		if !e.Dir && !e.Link && (!e.Hidden || k.ShowsHidden()) {
			out = append(out, found{path: e.Path, rel: e.Name, size: e.Size})
		}
	}
	return out, nil
}

// shared are the files whose MD5 a plan reads, by index.
type shared struct{ here, below []int }

// sharedSizes picks the files that may be the same as another: a size
// that a file in the folder and one below it have, or two below it.
func sharedSizes(here, below []found) shared {
	counts := map[int64]int{}
	inHere := map[int64]bool{}
	for _, f := range here {
		inHere[f.size] = true
	}
	for _, f := range below {
		counts[f.size]++
	}
	var w shared
	for i, f := range here {
		if counts[f.size] > 0 {
			w.here = append(w.here, i)
		}
	}
	for i, f := range below {
		if inHere[f.size] || counts[f.size] > 1 {
			w.below = append(w.below, i)
		}
	}
	return w
}

// choose decides each file below the folder: skipped as the same as one
// there or one before it, or copied, under a taken name or not.
func (p *copyUpPlan) choose(here, below []found) {
	seen := map[string]bool{}
	names := map[string]bool{}
	for _, f := range here {
		if k := f.contentKey(); k != "" {
			seen[k] = true
		}
		names[c.NameKey(f.rel)] = true
	}
	for _, f := range below {
		if k := f.contentKey(); k != "" && seen[k] {
			p.Same++
			continue
		} else if k != "" {
			seen[k] = true
		}
		name := c.NameKey(filepath.Base(f.rel))
		if names[name] {
			p.Taken++
		}
		names[name] = true
		p.sources = append(p.sources, f.path)
		p.Copy++
		p.Bytes += f.size
	}
}

// CopyUp starts the copy of a plan (board 55, panel 3).
func (k *Importing) CopyUp(plan int64, taken string) (int64, error) {
	k.look.mu.Lock()
	p := k.look.copyUp
	k.look.mu.Unlock()
	if p.ID == 0 || p.ID != plan {
		return 0, errPlanGone()
	}
	ahead, err := aheadOf(taken)
	if err != nil {
		return 0, err
	}
	if len(p.sources) == 0 {
		return 0, nil
	}
	return k.Transfers.Start(transfer.Request{
		Op: transfer.Copy, Sources: p.sources, Dest: p.path, Kind: transfer.KindCopyUp, Ahead: ahead,
		Args: map[string]string{"subfolders": strconv.Itoa(p.Subfolders)},
	}), nil
}

// aheadOf is the answer given ahead for every taken name: none for "ask".
func aheadOf(taken string) (transfer.Choice, error) {
	switch taken {
	case "ask", "":
		return "", nil
	case string(transfer.Skip), string(transfer.KeepBoth):
		return transfer.Choice(taken), nil
	}
	return "", apierr.BadChoice(taken)
}
