package scans

import (
	"reflib/internal/api"
	"reflib/internal/index"
)

// What the scans tell their line of the Queue (board 6).

// lineStarts starts the scans' line on a walk of path, one of the library
// folders known in this run.
func (s *Scans) lineStarts(path string) {
	s.mu.Lock()
	folders := len(s.status)
	s.added = 0
	s.mu.Unlock()
	s.Line.Start(0)
	s.Line.Doing(api.NowListing, path, folders)
}

// lineFound says the files a walk found so far, with those the watches
// added since it began.
func (s *Scans) lineFound(p index.Progress) {
	s.mu.Lock()
	added := s.added
	s.mu.Unlock()
	s.Line.Progress(p.Files+added, 0)
}

// watchAdded counts on the scans' line the files a watch added: its
// "files found" goes on after the walk.
func (s *Scans) watchAdded(n int) {
	if n <= 0 {
		return
	}
	s.mu.Lock()
	s.added += n
	s.mu.Unlock()
	s.Line.Add(n)
}

// watchingLocked says the scans watch the library folders once no walk is
// left. The caller holds s.mu.
func (s *Scans) watchingLocked() {
	if len(s.watches) == 0 {
		return
	}
	s.Line.Wait(api.JobWaitWatching)
	s.Line.Doing("", "", len(s.watches))
}
