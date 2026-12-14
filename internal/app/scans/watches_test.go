package scans

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"reflib/internal/index"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// A watch's batch in which only metadata files beside the pictures changed
// tells no one the folder was found: the backlog, the sequences, the
// sources and the hasher are not woken for the app's own sidecar
// (review 2026-12-04, D29). A picture is told of.
func TestASidecarWrittenIsNotFound(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	put(t, filepath.Join(root, "a.png"), "1")
	lib := memlib.New()
	scan := &index.Scanner{Files: platformtest.NewFake(), Store: lib}
	if _, err := scan.ScanTree(bg, root, nil); err != nil {
		t.Fatal(err)
	}
	s := NewScans(scan, nil, c.NewRun(time.Now()))
	var mu sync.Mutex
	var found [][]c.DirID
	s.OnFound(func(_ context.Context, _ string, dirs []c.DirID) {
		mu.Lock()
		defer mu.Unlock()
		found = append(found, dirs)
	})
	batch := index.Refresh{Root: root, Dirs: []string{root}}
	put(t, filepath.Join(root, "a.png.reflib.json"), "{}")
	put(t, filepath.Join(root, "a.png.xmp"), "<x/>")
	s.refresh(bg, root, batch)
	if len(found) != 0 {
		t.Fatalf("a sidecar written found %v", found)
	}
	put(t, filepath.Join(root, "b.png"), "2")
	s.refresh(bg, root, batch)
	if len(found) != 1 || len(found[0]) != 1 {
		t.Errorf("a picture added found %v, want its folder", found)
	}
}

// bg is a context with an actor, as the fake files ask for.
var bg = c.WithActor(context.Background(), c.Actor{By: c.ByWatch, Action: "a1-1"})

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
