package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform"

	c "reflib/internal/contracts"
)

// The check of ADR 0037 on a library of 150,000 files, generated in a
// temporary folder: the walk, the watch, a burst of changes far larger than
// the watch's buffer, and at the end a store that matches the disk exactly.
// It runs with the system's own watcher, so only where there is one.
func TestWatchALargeLibrary(t *testing.T) {
	if testing.Short() {
		t.Skip("skipped with -short")
	}
	plat, files := platform.New(), platform.NewFiles()
	if stop, err := files.Watch(context.Background(), t.TempDir(), true, func(c.FolderChange) {}); errors.Is(err, c.ErrWatchNotSupported) {
		t.Skip("no watcher on this system")
	} else if err == nil {
		stop()
	}
	root := filepath.Join(t.TempDir(), "library")
	timed(t, "making 150,000 files", func() { makeTree(t, root, 300, 500) })

	ctx := context.Background()
	lib, err := sqlitelib.Open(ctx, filepath.Join(t.TempDir(), sqlitelib.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })
	core := NewCore(lib, plat, files)
	core.Scans.Settle = 500 * time.Millisecond
	ev := &events{}
	core.Scans.Emit = ev.add
	t.Cleanup(core.Scans.Stop)

	timed(t, "walk of the library", func() {
		if err := NewSettingsService(core).AddLibraryDir(root); err != nil {
			t.Fatal(err)
		}
		core.Scans.Wait()
	})
	if st := core.Scans.Status(root); st.State != api.ScanWatching || st.Files != 150_000 {
		t.Fatalf("after the walk: %+v", st)
	}
	matches(t, core, root)

	resets := ev.count(api.EvFilesChanged)
	timed(t, "a burst of 10,700 changes, until stored", func() {
		burst(t, root)
		eventually(t, "the store matches the disk", func() bool { return same(t, core, root) })
	})
	t.Logf("changes lost by the watch, so the root was walked again: %v", ev.count(api.EvFilesChanged) > resets)
	matches(t, core, root)

	timed(t, "one new file, until stored", func() {
		if err := os.WriteFile(filepath.Join(root, "d-0007", "late.png"), []byte("l"), 0o644); err != nil {
			t.Fatal(err)
		}
		eventually(t, "the late file is stored", func() bool { return same(t, core, root) })
	})
}

func timed(t *testing.T, what string, fn func()) {
	t.Helper()
	start := time.Now()
	fn()
	t.Logf("%-40s %v", what, time.Since(start).Round(time.Millisecond))
}

// makeTree writes folders × files small files, each folder with one level
// below it holding a tenth of them.
func makeTree(t *testing.T, root string, folders, files int) {
	t.Helper()
	for d := range folders {
		dir := filepath.Join(root, fmt.Sprintf("d-%04d", d))
		deep := filepath.Join(dir, "deep")
		if err := os.MkdirAll(deep, 0o755); err != nil {
			t.Fatal(err)
		}
		for f := range files {
			at := dir
			if f%10 == 0 {
				at = deep
			}
			if err := os.WriteFile(filepath.Join(at, fmt.Sprintf("pic-%05d.png", f)), []byte("p"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// burst changes the library the way a large copy and a tidy-up would: 5,000
// new files in 50 folders, 5,000 removed, a folder of 500 renamed, and a new
// folder of 200 moved in.
func burst(t *testing.T, root string) {
	t.Helper()
	for d := range 50 {
		for f := range 100 {
			path := filepath.Join(root, fmt.Sprintf("d-%04d", d), fmt.Sprintf("new-%05d.png", f))
			if err := os.WriteFile(path, []byte("n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	for d := 100; d < 110; d++ {
		dir := filepath.Join(root, fmt.Sprintf("d-%04d", d))
		for f := range 500 {
			_ = os.Remove(filepath.Join(dir, fmt.Sprintf("pic-%05d.png", f))) // some are in deep
		}
	}
	if err := os.Rename(filepath.Join(root, "d-0200"), filepath.Join(root, "renamed")); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(filepath.Dir(root), "incoming")
	makeTree(t, outside, 1, 200)
	if err := os.Rename(filepath.Join(outside, "d-0000"), filepath.Join(root, "moved-in")); err != nil {
		t.Fatal(err)
	}
}

// onDisk lists every file below root, by path relative to it, in lower case.
func onDisk(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(root, path)
			out = append(out, strings.ToLower(rel))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(out)
	return out
}

// stored lists every file the store holds below root, the same way.
func stored(t *testing.T, core *Core, root string) []string {
	t.Helper()
	ctx := context.Background()
	d, err := core.Lib.EnsureDir(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := core.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, Recursive: true})
	if err != nil {
		t.Fatal(err)
	}
	paths, err := core.paths(ctx, ids, nil)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, len(paths))
	for i, p := range paths {
		rel, _ := filepath.Rel(root, p)
		out[i] = strings.ToLower(rel)
	}
	sort.Strings(out)
	return out
}

func same(t *testing.T, core *Core, root string) bool {
	t.Helper()
	a, b := onDisk(t, root), stored(t, core, root)
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// matches fails with the first difference between the disk and the store.
func matches(t *testing.T, core *Core, root string) {
	t.Helper()
	disk, store := onDisk(t, root), stored(t, core, root)
	t.Logf("files on disk %d, stored %d", len(disk), len(store))
	have := map[string]bool{}
	for _, p := range store {
		have[p] = true
	}
	for _, p := range disk {
		if !have[p] {
			t.Fatalf("on disk, not stored: %s", p)
		}
		delete(have, p)
	}
	for p := range have {
		t.Fatalf("stored, not on disk: %s", p)
	}
}
