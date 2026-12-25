//go:build windows

package windows

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/contracts"
)

// TestMain shortens how often a quiet watch checks its root, once, before
// any test runs: the tests that wait for that check wait less.
func TestMain(m *testing.M) {
	watchCheck = 200
	os.Exit(m.Run())
}

// heard collects what a watch reports, safe to read while it runs.
type heard struct {
	mu  sync.Mutex
	got []contracts.FolderChange
}

func (h *heard) add(ch contracts.FolderChange) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.got = append(h.got, ch)
}

// waitFor returns the first change that matches, or fails after a while.
func (h *heard) waitFor(t *testing.T, what string, match func(contracts.FolderChange) bool) contracts.FolderChange {
	t.Helper()
	for end := time.Now().Add(testkit.Patience); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		h.mu.Lock()
		for _, ch := range h.got {
			if match(ch) {
				h.mu.Unlock()
				return ch
			}
		}
		h.mu.Unlock()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	t.Fatalf("no change for %s; got %+v", what, h.got)
	return contracts.FolderChange{}
}

func same(a, b string) bool { return contracts.Within(a, b) && contracts.Within(b, a) }

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWatchReportsTheFolderThatChanged(t *testing.T) {
	root := t.TempDir()
	deep := filepath.Join(root, "a", "b")
	writeFile(t, filepath.Join(deep, "old.png"))
	var h heard
	stop, err := NewFiles().Watch(context.Background(), root, true, h.add)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()

	writeFile(t, filepath.Join(deep, "new.png"))
	h.waitFor(t, "a new file deep down", func(ch contracts.FolderChange) bool { return same(ch.Dir, deep) && !ch.New })

	moved := filepath.Join(root, "moved")
	if err := os.Rename(filepath.Join(root, "a"), moved); err != nil {
		t.Fatal(err)
	}
	h.waitFor(t, "a folder moved", func(ch contracts.FolderChange) bool { return same(ch.Dir, moved) && ch.New })
	h.waitFor(t, "its parent", func(ch contracts.FolderChange) bool { return same(ch.Dir, root) && !ch.New })
}

func TestWatchStopsAtOnce(t *testing.T) {
	var h heard
	stop, err := NewFiles().Watch(context.Background(), t.TempDir(), true, h.add)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	stop()
	stop() // twice is harmless
	if took := time.Since(start); took > time.Second {
		t.Errorf("stop took %v", took)
	}
}

// The thread a watch was asked for on may end, as the ones of the shell's
// calls do (onShellThread): the watch goes on.
func TestWatchOutlivesTheThreadThatAskedForIt(t *testing.T) {
	root := t.TempDir()
	var h heard
	var stop func()
	var err error
	asked := make(chan struct{})
	go func() {
		defer close(asked)
		runtime.LockOSThread() // never unlocked: the thread ends with the goroutine
		stop, err = NewFiles().Watch(context.Background(), root, true, h.add)
	}()
	<-asked
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	time.Sleep(200 * time.Millisecond) // the thread is gone
	writeFile(t, filepath.Join(root, "new.png"))
	h.waitFor(t, "a new file", func(ch contracts.FolderChange) bool { return same(ch.Dir, root) && !ch.Ended })
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.got {
		if ch.Ended {
			t.Errorf("the watch ended with the thread: %+v", h.got)
		}
	}
}

func TestWatchOfAFolderThatIsNotThere(t *testing.T) {
	_, err := NewFiles().Watch(context.Background(), filepath.Join(t.TempDir(), "gone"), true, func(contracts.FolderChange) {})
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("error %v, want one that says the folder does not exist", err)
	}
}

// When the changes come faster than they are taken, the watch says that it
// lost some, instead of reporting part of them.
func TestWatchReportsLostChanges(t *testing.T) {
	was := watchBuffer
	watchBuffer = 4 << 10 // a few dozen changes fill it, not thousands
	t.Cleanup(func() { watchBuffer = was })
	root := t.TempDir()
	var h heard
	hold := make(chan struct{})
	first := true
	stop, err := NewFiles().Watch(context.Background(), root, true, func(ch contracts.FolderChange) {
		if first {
			first = false
			<-hold // the buffer fills while the first change is being handled
		}
		h.add(ch)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	writeFile(t, filepath.Join(root, "first.txt"))
	time.Sleep(200 * time.Millisecond)
	for i := range 300 {
		writeFile(t, filepath.Join(root, "file-with-a-long-name-"+strconv.Itoa(i)+".txt"))
	}
	close(hold)
	h.waitFor(t, "lost changes", func(ch contracts.FolderChange) bool { return ch.Lost && same(ch.Dir, root) })
}

func TestWatchEndsWhenTheRootGoes(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "lib")
	writeFile(t, filepath.Join(root, "a.png"))
	var h heard
	stop, err := NewFiles().Watch(context.Background(), root, true, h.add)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if err := os.Rename(root, root+"-away"); err != nil {
		t.Fatalf("the watch must not hold the folder in place: %v", err)
	}
	h.waitFor(t, "the end", func(ch contracts.FolderChange) bool { return ch.Ended })
}

func TestAWatchOfOneFolderLeavesTheFoldersBelowOut(t *testing.T) {
	root := t.TempDir()
	below := filepath.Join(root, "below")
	writeFile(t, filepath.Join(below, "old.png"))
	var h heard
	stop, err := NewFiles().Watch(context.Background(), root, false, h.add)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	writeFile(t, filepath.Join(below, "deep.png"))
	writeFile(t, filepath.Join(root, "top.png"))
	h.waitFor(t, "a file in the folder", func(ch contracts.FolderChange) bool { return same(ch.Dir, root) })
	time.Sleep(200 * time.Millisecond)
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.got {
		if same(ch.Dir, below) && !ch.New {
			t.Errorf("a change below the folder was reported: %+v", ch)
		}
	}
}
