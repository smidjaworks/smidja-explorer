package shell

import (
	"sync"
	"testing"
	"time"
)

// fakeWindows are windows that go some time after Close, or never.
type fakeWindows struct {
	mu    sync.Mutex
	open  []*fakeWindow
	after time.Duration // how long a closed window takes to go; 0 never
}

type fakeWindow struct {
	of     *fakeWindows
	closed int
}

func (w *fakeWindow) Close() {
	w.closed++
	if w.of.after > 0 {
		time.AfterFunc(w.of.after, func() { w.of.remove(w) })
	}
}

func (f *fakeWindows) remove(w *fakeWindow) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, o := range f.open {
		if o == w {
			f.open = append(f.open[:i], f.open[i+1:]...)
			return
		}
	}
}

func (f *fakeWindows) all() []*fakeWindow {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*fakeWindow(nil), f.open...)
}

func newFakeWindows(n int, after time.Duration) *fakeWindows {
	f := &fakeWindows{after: after}
	for range n {
		f.open = append(f.open, &fakeWindow{of: f})
	}
	return f
}

func TestCloseAllWaitsForTheWindowsToGo(t *testing.T) {
	t.Parallel()
	f := newFakeWindows(2, 30*time.Millisecond)
	ws := f.all()
	if !closeAll(f.all, time.Second) {
		t.Fatal("closeAll gave up while the windows went")
	}
	if len(f.all()) != 0 {
		t.Fatal("closeAll returned with a window open")
	}
	for _, w := range ws {
		if w.closed != 1 {
			t.Fatalf("a window was closed %d times, want once", w.closed)
		}
	}
}

func TestCloseAllGivesUpAfterTheLimit(t *testing.T) {
	t.Parallel()
	f := newFakeWindows(1, 0)
	start := time.Now()
	if closeAll(f.all, 50*time.Millisecond) {
		t.Fatal("closeAll reported a window that stayed as gone")
	}
	if took := time.Since(start); took > time.Second {
		t.Fatalf("closeAll took %s past a limit of 50ms", took)
	}
}

func TestCloseAllWithNoWindows(t *testing.T) {
	t.Parallel()
	f := newFakeWindows(0, 0)
	if !closeAll(f.all, time.Millisecond) {
		t.Fatal("closeAll failed with nothing open")
	}
}
