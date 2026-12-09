package scans

import (
	"context"
	"errors"
	"path/filepath"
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
	scans   *Scans // sends the events, so that their numbers stay one event.Sequence

	follow sync.Mutex     // one Follow or Stop at a time
	ended  sync.WaitGroup // watches that ended by themselves, being stopped

	mu      sync.Mutex
	key     string   // path key of the folder watched; empty when none
	on      watching // its watch
	stopped bool
}

func NewOpenWatch(watcher index.Watcher, scan *index.Scanner, scans *Scans) *OpenWatch {
	return &OpenWatch{watcher: watcher, scan: scan, scans: scans}
}

// Follow is told the folder that was just opened. The watch of the folder
// before ends; this one is watched unless it is in the library.
func (o *OpenWatch) Follow(d c.Dir) {
	o.follow.Lock()
	defer o.follow.Unlock()
	key := c.PathKey(d.Path)
	o.mu.Lock()
	same := o.stopped || (key == o.key && !d.Library)
	o.mu.Unlock()
	if same {
		return
	}
	o.take("").stop()
	if d.Library {
		return
	}
	w, ok := startWatch(o.scans.appRun, o.watcher, d.Path, false, o.scans.Settle, func(ctx context.Context, r index.Refresh) { o.refresh(ctx, d.Path, r) })
	if !ok {
		return
	}
	o.mu.Lock()
	o.key, o.on = key, w
	o.mu.Unlock()
}

// Stop ends the watch and follows nothing more.
func (o *OpenWatch) Stop() {
	o.follow.Lock()
	defer o.follow.Unlock()
	o.mu.Lock()
	o.stopped = true
	o.mu.Unlock()
	o.take("").stop()
	o.ended.Wait()
}

// Release ends the watch when the folder watched is path or lies below it,
// so that path can be renamed. Opening the folder again watches it anew.
func (o *OpenWatch) Release(path string) {
	o.follow.Lock()
	defer o.follow.Unlock()
	o.mu.Lock()
	key := o.key
	o.mu.Unlock()
	if key != "" && c.Within(key, path) {
		o.take(key).stop()
	}
}

// take hands over the watch there is and forgets it; with a key, only when
// it is the watch of that folder.
func (o *OpenWatch) take(key string) watching {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.takeLocked(key)
}

// takeEnded takes the watch of key, which ended by itself, when it is still
// the one watched, and counts its stopping in ended under the same lock, so
// that Stop waits for it.
func (o *OpenWatch) takeEnded(key string) (watching, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	w := o.takeLocked(key)
	if w.watch == nil {
		return w, false
	}
	o.ended.Add(1)
	return w, true
}

// takeLocked is take; the caller holds mu.
func (o *OpenWatch) takeLocked(key string) watching {
	if key != "" && key != o.key {
		return watching{}
	}
	w := o.on
	o.key, o.on = "", watching{}
	return w
}

// refresh lists the open folder again and tells the UI. A watch that ended
// is let go: the folder went away, and opening it again says so. The folder
// above it is listed again, so the tree shows the folder's new name when it
// was renamed outside the app.
func (o *OpenWatch) refresh(ctx context.Context, path string, r index.Refresh) {
	if r.Ended {
		// A folder opened since has a watch of its own.
		o.listAbove(ctx, path)
		if w, ok := o.takeEnded(c.PathKey(path)); ok {
			stopEnded(&o.ended, w, nil)
		}
		return
	}
	d, err := o.scan.ScanDir(ctx, path)
	if err != nil {
		if !errors.Is(err, context.Canceled) && !index.IsPathError(err) {
			logger.Error("refresh of the open folder", "path", path, "err", err)
		}
		return
	}
	o.scans.Changed([]c.DirID{d.ID}, false)
}

// listAbove lists the folder above path again and tells the UI.
func (o *OpenWatch) listAbove(ctx context.Context, path string) {
	up := filepath.Dir(path)
	if c.PathKey(up) == c.PathKey(path) {
		return // a drive
	}
	d, err := o.scan.ScanDir(ctx, up)
	if err != nil {
		return
	}
	o.scans.Changed([]c.DirID{d.ID}, false)
}
