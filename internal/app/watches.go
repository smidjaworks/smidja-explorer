package app

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"reflib/internal/api"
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
	watcher index.Watcher, path string, tree bool, settle time.Duration,
	refresh func(context.Context, index.Refresh),
) (w watching, ok bool) {
	ctx, cancel := context.WithCancel(context.Background())
	watch, err := index.StartWatch(watcher, path, tree, settle, func(r index.Refresh) { refresh(ctx, r) })
	if err != nil {
		cancel()
		if !errors.Is(err, c.ErrWatchNotSupported) {
			log.Printf("watch of %s: %v", path, err)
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
		w, ok := startWatch(s.watcher, path, true, s.Settle, func(ctx context.Context, r index.Refresh) { s.refresh(ctx, path, r) })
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
	listed, err := s.scan.Refresh(ctx, r)
	s.work.Unlock()
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Printf("refresh of %s: %v", path, err)
	}
	s.changed(listed, r.All)
	if r.All || len(r.Trees) > 0 {
		s.found(ctx, path, nil)
	}
	if len(listed) > 0 {
		s.found(ctx, path, listed)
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
	s.mu.Unlock()
	if on {
		stopEnded(&s.done, w, func() { s.Queue(path) })
	}
}

// stopEnded stops a watch that ended by itself, then calls then when it is
// not nil. It does so on a goroutine of its own, since it is told from the
// watch's own goroutine, which stop waits for; wg tracks that goroutine.
func stopEnded(wg *sync.WaitGroup, w watching, then func()) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		w.stop()
		if then != nil {
			then()
		}
	}()
}

// changed tells the UI which folders were listed again; all says that too
// much changed to name them.
func (s *Scans) changed(listed []c.DirID, all bool) {
	if s.Emit == nil || (len(listed) == 0 && !all) {
		return
	}
	s.mu.Lock()
	var dirs *api.IDsChanged
	var files *api.FilesChanged
	if len(listed) > 0 {
		s.dirsRev++
		dirs = &api.IDsChanged{Rev: api.Rev{Rev: s.dirsRev}, IDs: plain(listed)}
	}
	if all {
		s.filesRev++
		files = &api.FilesChanged{Rev: api.Rev{Rev: s.filesRev}, Added: []int64{}, Removed: []int64{}, Changed: []int64{}, Reset: true}
	}
	s.mu.Unlock()
	if dirs != nil {
		s.Emit(api.EvDirsChanged, *dirs)
	}
	if files != nil {
		s.Emit(api.EvFilesChanged, *files)
	}
}
