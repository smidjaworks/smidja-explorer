package app

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/app/feature/browse"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// listCount is the owner's files, counting the folders listed.
type listCount struct {
	c.Files
	lists atomic.Int32
}

func (f *listCount) List(ctx context.Context, dir string) ([]c.Entry, error) {
	f.lists.Add(1)
	return f.Files.List(ctx, dir)
}

// busyLib is a library whose writes of folders wait until it is let go, as
// library.db waits behind the worker's writes.
type busyLib struct {
	c.Library
	free chan struct{}
}

func (l *busyLib) EnsureDir(ctx context.Context, path string) (c.Dir, error) {
	<-l.free
	return l.Library.EnsureDir(ctx, path)
}

func (l *busyLib) VisitDir(ctx context.Context, id c.DirID, below bool) error {
	<-l.free
	return l.Library.VisitDir(ctx, id, below)
}

// busied puts a counting gateway and a busy library under the core.
func busied(core *Core) (*listCount, *busyLib) {
	files := &listCount{Files: core.Scan.Files}
	lib := &busyLib{Library: core.Lib, free: make(chan struct{})}
	core.Scan.Files, core.Scan.Store, core.Lib = files, lib, lib
	return files, lib
}

// openWithin opens a folder by its path, failing when it takes longer than a
// second: the busy library would hold a write in the request for ever.
func openWithin(t *testing.T, nav *browse.NavService, path string) int64 {
	t.Helper()
	type opened struct {
		dir int64
		err error
	}
	done := make(chan opened, 1)
	go func() {
		loc, err := nav.Open(tctx, path)
		done <- opened{loc.Dir.ID, err}
	}()
	select {
	case o := <-done:
		if o.err != nil {
			t.Fatal(o.err)
		}
		return o.dir
	case <-time.After(testkit.Patience):
		t.Fatal("opening by path waited for a write")
	}
	return 0
}

func TestALibraryFolderOpensByPathFromItsRows(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	nav := browse.NewNavService(core.Browser)
	mem, ok := core.Lib.(*memlib.Library)
	if !ok {
		t.Fatal("the test core has no memlib")
	}
	earlier := time.Now().Add(-time.Hour)             // longer ago than the browse checks a folder after (a minute)
	mem.SetClock(func() time.Time { return earlier }) // listed a while ago: opening checks it in the background
	if _, err := nav.Open(tctx, root); err != nil {
		t.Fatal(err)
	}
	if err := NewSettingsService(core).AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	mem.SetClock(time.Now)
	files, lib := busied(core)
	if dir := openWithin(t, nav, root); dir == 0 {
		t.Error("no folder opened")
	}
	if n := files.lists.Load(); n != 0 {
		t.Errorf("the request listed %d folders, want none", n)
	}
	close(lib.free) // the visit and the check go on
	core.Life.Wait()
	if n := files.lists.Load(); n != 1 {
		t.Errorf("the background listed %d folders, want the one opened as a check", n)
	}
}

func TestAFolderNotStoredIsListedOnOpeningByPath(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	nav := browse.NewNavService(core.Browser)
	files, lib := busied(core)
	close(lib.free)
	if err := os.WriteFile(filepath.Join(root, "new.png"), []byte("n"), 0o644); err != nil {
		t.Fatal(err)
	}
	openWithin(t, nav, root)
	if n := files.lists.Load(); n != 1 {
		t.Errorf("the request listed %d folders, want the one opened", n)
	}
}

// A subfolder's tile says when the folder changed on disk; a folder no
// listing has seen since the date is kept says nothing, never 1970.
func TestAFoldersDateIsItsOwn(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	when := time.Date(2020, 5, 6, 7, 8, 9, 0, time.UTC)
	must(t, os.Chtimes(filepath.Join(root, "sub"), when, when))
	o := openRoot(t, core, root)
	if len(o.loc.Dirs) != 1 || o.loc.Dirs[0].ModifiedMs != when.UnixMilli() {
		t.Fatalf("the subfolders: %+v", o.loc.Dirs)
	}
	must(t, core.Lib.SetDirsModified(tctx, map[c.DirID]time.Time{c.DirID(o.loc.Dirs[0].ID): {}}))
	loc, err := o.nav.Stored(tctx, o.loc.Dir.ID)
	must(t, err)
	if loc.Dirs[0].ModifiedMs != 0 {
		t.Errorf("a date not known is %d", loc.Dirs[0].ModifiedMs)
	}
}
