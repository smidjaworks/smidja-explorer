package app

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"sync"

	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// OpenWatch follows the open folder while it is open, when it is not in the
// library (ADR 0020, 0037). It watches the folder's own entries only: the
// folders below an open folder are listed when they are opened. A library
// folder needs none of this; the scans watch it whole.
type OpenWatch struct {
	watcher index.Watcher
	scan    *index.Scanner
	scans   *Scans // sends the events, so that their numbers stay one sequence

	follow sync.Mutex // one Follow or Stop at a time

	mu      sync.Mutex
	key     string // path key of the folder watched; empty when none
	watch   *index.Watch
	cancel  context.CancelFunc
	stopped bool
}

func newOpenWatch(watcher index.Watcher, scan *index.Scanner, scans *Scans) *OpenWatch {
	return &OpenWatch{watcher: watcher, scan: scan, scans: scans}
}

// Follow is told the folder that was just opened. The watch of the folder
// before ends; this one is watched unless it is in the library.
func (o *OpenWatch) Follow(d c.Dir) {
	o.follow.Lock()
	defer o.follow.Unlock()
	key := pathKey(d.Path)
	o.mu.Lock()
	if o.stopped || (key == o.key && !d.Library) {
		o.mu.Unlock()
		return
	}
	o.mu.Unlock()
	o.end()
	if d.Library {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	w, err := index.StartWatch(o.watcher, d.Path, false, o.scans.Settle, func(r index.Refresh) { o.refresh(ctx, d.Path, r) })
	if err != nil {
		cancel()
		if !errors.Is(err, c.ErrWatchNotSupported) {
			log.Printf("watch of the open folder %s: %v", d.Path, err)
		}
		return
	}
	o.mu.Lock()
	o.key, o.watch, o.cancel = key, w, cancel
	o.mu.Unlock()
}

// Stop ends the watch and follows nothing more.
func (o *OpenWatch) Stop() {
	o.follow.Lock()
	defer o.follow.Unlock()
	o.mu.Lock()
	o.stopped = true
	o.mu.Unlock()
	o.end()
}

// end stops the watch there is. The caller holds follow.
func (o *OpenWatch) end() {
	o.mu.Lock()
	w, cancel := o.watch, o.cancel
	o.key, o.watch, o.cancel = "", nil, nil
	o.mu.Unlock()
	if w != nil {
		cancel()
		w.Stop()
	}
}

// refresh lists the open folder again and tells the UI. A watch that ended
// is let go: the folder went away, and opening it again says so.
func (o *OpenWatch) refresh(ctx context.Context, path string, r index.Refresh) {
	if r.Ended {
		o.mu.Lock()
		var w *index.Watch
		if o.key == pathKey(path) { // a folder opened since has a watch of its own
			w = o.watch
			o.key, o.watch, o.cancel = "", nil, nil
		}
		o.mu.Unlock()
		if w != nil {
			go w.Stop() // not from the watch's own goroutine, which Stop waits for
		}
		return
	}
	d, err := o.scan.ScanDir(ctx, path)
	if err != nil {
		if !errors.Is(err, context.Canceled) && !errors.As(err, new(*fs.PathError)) {
			log.Printf("refresh of the open folder %s: %v", path, err)
		}
		return
	}
	o.scans.changed([]c.DirID{d.ID}, false)
}
