package scans

import (
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/index"

	c "reflib/internal/contracts"
)

// The tests of this package cannot use the app's shared test helpers
// (ADR 0069 §3): this recorder is their own.

// recorder keeps the events it is sent, by name; add is its Emit.
type recorder struct {
	mu  sync.Mutex
	got map[string][]any
}

func (r *recorder) add(name string, data any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.got == nil {
		r.got = map[string][]any{}
	}
	r.got[name] = append(r.got[name], data)
}

func (r *recorder) count(name string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.got[name])
}

// revs are the revisions of the scans' events sent under name, in order.
func (r *recorder) revs(name string) []int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []int64
	for _, e := range r.got[name] {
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
	s := NewScans(nil, nil, c.NewRun(time.Now()))
	ev := &recorder{}
	s.Emit = ev.add
	s.stopped = true // queue, walk nothing
	s.Queue(`C:\a`, `C:\b`, `C:\a`)
	s.progress(`C:\b`, api.ScanScanning, index.Progress{})
	inOrder(t, ev.revs(api.EvLibraryScan))
	if n := ev.count(api.EvLibraryScan); n != 3 {
		t.Errorf("%d events, want 3: a folder already waiting is not queued twice", n)
	}
	if st := s.Status(`C:\b`); st.Rev.Rev != 3 || st.State != api.ScanScanning {
		t.Errorf("Status = %+v", st)
	}
}
