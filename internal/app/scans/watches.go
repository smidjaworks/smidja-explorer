package scans

import (
	"context"
	"errors"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// The watches of the library folders (ADR 0037). A folder is watched once
// it has been walked; a change lists the changed folders again, and the UI
// is told which ones.

// watching is one armed watch, with the context its refreshes run under.
// The zero value is no watch.
type watching struct {
	watch  *index.Watch
	cancel context.CancelFunc
}

// startWatch arms a watch of path whose batches go to refresh, under a
// context that stop cancels. ok is false when it could not be armed; a
// system without watching is not worth a line in the log.
func startWatch(
	run *c.Run, watcher index.Watcher, path string, tree bool, settle time.Duration,
	refresh func(context.Context, index.Refresh),
) (w watching, ok bool) {
	ctx, cancel := context.WithCancel(run.Acting(context.Background(), c.ByWatch, api.JobScan))
	watch, err := index.StartWatch(ctx, watcher, path, tree, settle, func(r index.Refresh) {
		refresh(run.Acting(ctx, c.ByWatch, api.JobScan), r) // each batch of changes is an action of its own
	})
	if err != nil {
		cancel()
		if !errors.Is(err, c.ErrWatchNotSupported) {
			logger.Error("watch failed", "path", path, "err", err)
		}
		return watching{}, false
	}
	return watching{watch: watch, cancel: cancel}, true
}

// stop cancels the refresh under way and ends the watch. It must not be
// called from the watch's own refresh, which it waits for.
func (w watching) stop() {
	if w.watch != nil {
		w.cancel()
		w.watch.Stop()
	}
}

// arm starts the watch of a folder that was just walked. A system without
// watching leaves the folder "ready": the scans at start find its changes.
func (s *Scans) arm(path string, p index.Progress) {
	key := c.PathKey(path)
	s.mu.Lock()
	_, on := s.watches[key]
	s.mu.Unlock()
	if !on {
		w, ok := startWatch(s.appRun, s.watcher, path, true, s.Settle, func(ctx context.Context, r index.Refresh) { s.refresh(ctx, path, r) })
		if !ok || !s.keep(key, w) {
			return
		}
	}
	s.progress(path, api.ScanWatching, p)
}

// keep records a new watch, or stops it when the folder was dropped or the
// scans stopped meanwhile.
func (s *Scans) keep(key string, w watching) bool {
	s.mu.Lock()
	_, known := s.status[key]
	ok := known && !s.stopped
	if ok {
		s.watches[key] = w
	}
	s.mu.Unlock()
	if !ok {
		w.stop()
	}
	return ok
}

// refresh lists again what a watch gathered.
func (s *Scans) refresh(ctx context.Context, path string, r index.Refresh) {
	if r.Ended {
		s.ended(path)
		return
	}
	s.work.Lock()
	out, err := s.scan.Refresh(ctx, r)
	s.work.Unlock()
	if err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("refresh failed", "path", path, "err", err)
	}
	s.watchAdded(out.Added)
	s.Changed(out.Dirs, r.All)
	if r.All || len(r.Trees) > 0 {
		s.found(ctx, path, nil)
	}
	if len(out.Due) > 0 { // a folder where only metadata files beside the pictures changed is not due (D29)
		s.found(ctx, path, out.Due)
	}
}

// ended answers a watch that stopped by itself, as when the folder was
// moved away: the folder is walked again, which says whether it is there,
// and watched again if it is.
func (s *Scans) ended(path string) {
	key := c.PathKey(path)
	s.mu.Lock()
	w, on := s.watches[key]
	delete(s.watches, key)
	if on {
		s.done.Add(1) // under the lock that took the watch: a Stop after it waits for it
	}
	s.mu.Unlock()
	if on {
		stopEnded(&s.done, w, func() { s.Queue(path) })
	}
}

// stopEnded stops a watch that ended by itself, then calls then when it is
// not nil. It does so on a goroutine of its own, since it is told from the
// watch's own goroutine, which stop waits for. The caller has added the
// goroutine to wg, under the lock it took the watch with: the Stop that
// takes the other watches under that lock then waits for this one too.
func stopEnded(wg *sync.WaitGroup, w watching, then func()) {
	go func() {
		defer wg.Done()
		w.stop()
		if then != nil {
			then()
		}
	}()
}

// Changed tells the UI which folders were listed again; all says that too
// much Changed to name them.
func (s *Scans) Changed(listed []c.DirID, all bool) {
	if len(listed) > 0 {
		s.dirRevs.Send(s.Emit, api.EvDirsChanged, func(rev api.Rev) (any, bool) {
			return api.IDsChanged{Rev: rev, IDs: conv.Plain(listed)}, true
		})
	}
	if all {
		s.fileRevs.Send(s.Emit, api.EvFilesChanged, func(rev api.Rev) (any, bool) {
			return api.FilesChanged{Rev: rev, Added: []int64{}, Removed: []int64{}, Changed: []int64{}, Reset: true}, true
		})
	}
}
