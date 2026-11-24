package app

import (
	"context"
	"errors"
	"log"

	"reflib/internal/api"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// The watches of the library folders (ADR 0037). A folder is watched once
// it has been walked; a change lists the changed folders again, and the UI
// is told which ones.

// arm starts the watch of a folder that was just walked. A system without
// watching leaves the folder "ready": the scans at start find its changes.
func (s *Scans) arm(path string, p index.Progress) {
	key := pathKey(path)
	s.mu.Lock()
	_, on := s.watches[key]
	s.mu.Unlock()
	if !on {
		ctx, cancel := context.WithCancel(context.Background())
		w, err := index.StartWatch(s.watcher, path, true, s.Settle, func(r index.Refresh) { s.refresh(ctx, path, r) })
		if err != nil {
			cancel()
			if !errors.Is(err, c.ErrWatchNotSupported) {
				log.Printf("watch of %s: %v", path, err)
			}
			return
		}
		if !s.keep(key, watching{watch: w, cancel: cancel}) {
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
		w.cancel()
		w.watch.Stop()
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
}

// ended answers a watch that stopped by itself, as when the folder was
// moved away: the folder is walked again, which says whether it is there,
// and watched again if it is.
func (s *Scans) ended(path string) {
	key := pathKey(path)
	s.mu.Lock()
	w, on := s.watches[key]
	delete(s.watches, key)
	s.mu.Unlock()
	if !on {
		return
	}
	s.done.Add(1)
	go func() { // not from the watch's own goroutine, which Stop waits for
		defer s.done.Done()
		w.cancel()
		w.watch.Stop()
		s.Queue(path)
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
