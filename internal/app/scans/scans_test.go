package scans

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/index"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The tests of this package take the shared helpers of internal/testkit:
// depguard (app-job) keeps them from importing apptest (ADR 0069 §3).

// revs are the revisions of the scans' events sent under name, in order.
func revs(ev *testkit.Events, name string) []int64 {
	var out []int64
	for _, e := range ev.All(name) {
		if st, ok := e.(api.ScanStatus); ok {
			out = append(out, st.Rev.Rev)
		}
	}
	return out
}

// inOrder fails unless the revisions are 1, 2, 3, ... (ADR 0019).
func inOrder(t *testing.T, revs []int64) {
	t.Helper()
	for i, r := range revs {
		if r != int64(i+1) {
			t.Fatalf("left with revisions %v", revs)
		}
	}
}

// What Queue says of the folders it queues takes the scans' sequence.
func TestQueuedFoldersTakeTheScansSequence(t *testing.T) {
	t.Parallel()
	s := NewScans(nil, nil, c.NewRun(time.Now()))
	ev := &testkit.Events{}
	s.Emit = ev.Add
	s.stopped = true // queue, walk nothing
	s.Queue(`C:\a`, `C:\b`, `C:\a`)
	s.progress(`C:\b`, api.ScanScanning, index.Progress{})
	inOrder(t, revs(ev, api.EvLibraryScan))
	if n := ev.Count(api.EvLibraryScan); n != 3 {
		t.Errorf("%d events, want 3: a folder already waiting is not queued twice", n)
	}
	if st := s.Status(`C:\b`); st.Rev.Rev != 3 || st.State != api.ScanScanning {
		t.Errorf("Status = %+v", st)
	}
}

// A folder asked for while it is being walked is walked once more after
// it: what the scans leave out may have changed behind the walk.
func TestAFolderAskedForDuringItsWalkIsWalkedOnceMore(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	put(t, filepath.Join(root, "a.png"), "1")
	plat := platformtest.NewFake()
	s := NewScans(&index.Scanner{Files: plat, Store: memlib.New()}, plat, c.NewRun(time.Now()))
	defer s.Stop()
	walks := 0 // told on the one goroutine that walks, read after Wait
	s.OnFound(func(context.Context, string, []c.DirID) { walks++ })
	asked := false
	s.Hides = func(path string) bool { // asked at each step of a walk, under no lock
		if !asked && s.Status(path).State == api.ScanScanning {
			asked = true
			s.Queue(path)
			s.Queue(path) // twice is still once more
		}
		return false
	}
	s.Queue(root)
	s.Wait()
	if !asked || walks != 2 {
		t.Errorf("asked during the walk: %v; walked %d times, want 2", asked, walks)
	}
}
