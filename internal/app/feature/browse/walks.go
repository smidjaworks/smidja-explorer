package browse

import (
	"context"
	"errors"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/event"
	"reflib/internal/app/scans"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// Walks are the walks behind the expanded view of a folder outside the
// library (ADR 0020, phase 1b): asked for when the view is shown, they list
// everything below the folder into the library, say how far they are with
// walk.progress, and stop when asked. What a walk wrote stays when it stops.
// A library folder needs none: its own walk and watch keep it stored. The
// zero value is not usable; call newWalks.
type Walks struct {
	scan *index.Scanner
	// appRun names the action of each walk in the file log.
	appRun *c.Run
	skip   func(context.Context, c.Dir) bool // the folders a walk does not go into
	// Emit sends walk.progress. nil sends nothing.
	Emit event.Emit
	// Every is the shortest time between two progress events of one walk.
	Every time.Duration

	revs    event.Sequence // of walk.progress
	mu      sync.Mutex
	running map[c.DirID]walking
	stopped bool
	done    sync.WaitGroup
}

// walking is one walk under way.
type walking struct {
	path     string
	cancel   context.CancelFunc
	stopping bool // Stop was asked
	again    bool // Start was asked while stopping: walk once more
}

func newWalks(scan *index.Scanner, skip func(context.Context, c.Dir) bool, run *c.Run) *Walks {
	return &Walks{scan: scan, skip: skip, appRun: run, Every: scans.ScanEvery, running: map[c.DirID]walking{}}
}

// Start walks a folder in the background. A folder already being walked
// is not walked twice; one whose walk is stopping is walked once more
// after it, as the same walk.
func (w *Walks) Start(d c.Dir) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stopped {
		return
	}
	if r, on := w.running[d.ID]; on {
		r.again = r.stopping
		w.running[d.ID] = r
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.running[d.ID] = walking{path: d.Path, cancel: cancel}
	w.done.Add(1)
	go w.run(ctx, d)
}

// Stop ends the walk of a folder; what it found so far stays stored.
func (w *Walks) Stop(id c.DirID) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if r, on := w.running[id]; on {
		r.cancel()
		r.stopping, r.again = true, false
		w.running[id] = r
	}
}

// Close ends every walk and waits for them; none starts after it.
func (w *Walks) Close() {
	w.mu.Lock()
	w.stopped = true
	for _, r := range w.running {
		r.cancel()
	}
	w.mu.Unlock()
	w.done.Wait()
}

// Paths are the folders being walked.
func (w *Walks) Paths() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]string, 0, len(w.running))
	for _, r := range w.running {
		out = append(out, r.path)
	}
	return out
}

// Running reports whether a folder is being walked.
func (w *Walks) Running(id c.DirID) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	_, on := w.running[id]
	return on
}

// run walks one folder, once more each time it was asked to while it was
// stopping, then says it is done, whether it ended, was stopped or failed.
func (w *Walks) run(ctx context.Context, d c.Dir) {
	defer w.done.Done()
	for {
		p := w.walkOnce(ctx, d)
		next, again := w.restart(d.ID)
		if !again {
			w.send(d.ID, p, true)
			return
		}
		ctx = next
	}
}

// restart ends a walk's turn: a walk asked for again gets a new context,
// any other leaves the running ones.
func (w *Walks) restart(id c.DirID) (context.Context, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	r := w.running[id]
	r.cancel()
	if !r.again || w.stopped {
		delete(w.running, id)
		return nil, false
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.running[id] = walking{path: r.path, cancel: cancel}
	return ctx, true
}

// walkOnce walks one folder and logs how it ended. What it reads is read for
// the screen that shows the folder.
func (w *Walks) walkOnce(ctx context.Context, d c.Dir) index.Progress {
	ctx = w.appRun.Acting(ctx, c.ByBrowse, "")
	skip := func(d c.Dir) bool { return w.skip(ctx, d) }
	sent := event.Throttle{Every: w.Every}
	report := func(p index.Progress) {
		if sent.Due(false) {
			w.send(d.ID, p, false)
		}
	}
	p, err := w.scan.WalkOut(ctx, d.Path, index.Walk{Skip: skip, Report: report})
	switch {
	case errors.Is(err, context.Canceled):
		logger.Info("walk stopped", "path", d.Path, "files", p.Files, "folders", p.Folders)
	case err != nil:
		logger.Error("walk failed", "path", d.Path, "err", err)
	default:
		logger.Info("walk done", "path", d.Path, "files", p.Files, "folders", p.Folders, "skipped", p.Skipped)
	}
	return p
}

// send emits walk.progress.
func (w *Walks) send(dir c.DirID, p index.Progress, done bool) {
	w.revs.Send(w.Emit, api.EvWalkProgress, func(rev api.Rev) (any, bool) {
		return api.WalkStatus{Rev: rev, Dir: int64(dir), Folders: p.Folders, Files: p.Files, Done: done}, true
	})
}

// walkSkips names the folders an on-demand walk does not go into: a
// library folder, whose own walk and watch keep it stored; the data
// folder; and a folder the exclusions name (ADR 0025).
func (k *Browser) walkSkips(ctx context.Context, d c.Dir) bool {
	if d.Library {
		return true
	}
	if k.DataDir != "" && c.Within(d.Path, k.DataDir) {
		return true
	}
	return k.Scan.Rules().Folder(ctx, k.Files, d.Path) != ""
}

// EmitWalks sends the walks' progress with emit.
func (k *Browser) EmitWalks(emit event.Emit) { k.Walks.Emit = emit }

// Walk starts the walk behind the expanded view of a folder outside the
// library. A library folder needs none, and is left alone.
func (s *NavService) Walk(dir int64) error {
	d, err := s.core.Dir(context.Background(), dir)
	if err != nil {
		return err
	}
	if !d.Library {
		s.core.Walks.Start(d)
	}
	return nil
}

// StopWalk ends the walk behind an expanded view; what it found stays.
func (s *NavService) StopWalk(dir int64) error {
	s.core.Walks.Stop(c.DirID(dir))
	return nil
}
