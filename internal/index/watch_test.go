package index

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/library/memlib"
	"reflib/internal/platform"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

const settle = 20 * time.Millisecond

// started arms a watch over the fake platform; its batches arrive on the channel.
func started(t *testing.T, root string) (*platformtest.Fake, chan Refresh, *Watch) {
	t.Helper()
	plat := platformtest.NewFake()
	got := make(chan Refresh, 10)
	w, err := StartWatch(bg, plat, root, true, settle, func(r Refresh) { got <- r })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(w.Stop)
	return plat, got, w
}

func next(t *testing.T, got chan Refresh) Refresh {
	t.Helper()
	select {
	case r := <-got:
		return r
	case <-time.After(testkit.Patience):
		t.Fatal("no batch")
		return Refresh{}
	}
}

// The watches over the fake platform run on the clock of a bubble\n(testing/synctest): the settle times take no wall time.
func TestWatchGathersChangesIntoOneBatch(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		root := filepath.FromSlash("/lib")
		plat, got, _ := started(t, root)
		play := func(ch c.FolderChange) { plat.Change(root, ch) }
		a, deep, fresh := filepath.Join(root, "a"), filepath.Join(root, "new", "deep"), filepath.Join(root, "new")

		play(c.FolderChange{Dir: a})
		play(c.FolderChange{Dir: filepath.Join(root, "A")}) // the same folder
		play(c.FolderChange{Dir: deep})                     // inside a folder that is walked
		play(c.FolderChange{Dir: deep, New: true})
		play(c.FolderChange{Dir: fresh, New: true})
		r := next(t, got)
		if r.All || r.Ended || !reflect.DeepEqual(r.Trees, []string{fresh}) || !reflect.DeepEqual(r.Dirs, []string{a}) {
			t.Errorf("batch: %+v", r)
		}

		play(c.FolderChange{Dir: a})
		play(c.FolderChange{Dir: root, Lost: true})
		if r := next(t, got); !r.All || r.Dirs != nil || r.Trees != nil {
			t.Errorf("after lost changes the whole root is walked: %+v", r)
		}
	})
}

func TestWatchHandsOnChangesThatKeepComing(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		root := filepath.FromSlash("/lib")
		plat, got, _ := started(t, root)
		start := time.Now()
		stop := time.After(maxWait * settle * 4)
		for {
			select {
			case r := <-got:
				if took := time.Since(start); took > maxWait*settle*3 || len(r.Dirs) != 1 {
					t.Errorf("first batch after %v: %+v", took, r)
				}
				return
			case <-stop:
				t.Fatal("changes that keep coming were held back")
			case <-time.After(settle / 4):
				plat.Change(root, c.FolderChange{Dir: root})
			}
		}
	})
}

func TestWatchEndsWithTheLastBatch(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		root := filepath.FromSlash("/lib")
		plat, got, w := started(t, root)
		plat.Change(root, c.FolderChange{Dir: root, Lost: true, Ended: true})
		if r := next(t, got); !r.Ended || !r.All {
			t.Errorf("last batch: %+v", r)
		}
		w.Stop()
		if on, _ := plat.Watching(root); on {
			t.Errorf("Stop must end the platform's watch")
		}
	})
}

func TestStartWatchWhereThereIsNone(t *testing.T) {
	t.Parallel()
	plat := platformtest.NewFake()
	plat.WatchErr = c.ErrWatchNotSupported
	if _, err := StartWatch(bg, plat, "/lib", true, settle, func(Refresh) {}); !errors.Is(err, c.ErrWatchNotSupported) {
		t.Errorf("error %v", err)
	}
}

func TestRefreshListsWhatChanged(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	ctx := bg
	root := t.TempDir()
	write(t, filepath.Join(root, "a", "one.png"), "1")
	lib := memlib.New()
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	if _, err := s.ScanTree(ctx, root, nil); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "a", "two.png"), "2")
	write(t, filepath.Join(root, "b", "deep", "three.png"), "3")
	hidden := filepath.Join(root, "secret")
	write(t, filepath.Join(hidden, "inside", "four.png"), "4")
	hide(t, hidden)

	listed, err := s.Refresh(ctx, Refresh{
		Root:  root,
		Dirs:  []string{filepath.Join(root, "a"), root, filepath.Join(root, "gone"), filepath.Join(hidden, "inside"), t.TempDir()},
		Trees: []string{filepath.Join(root, "b")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Dirs) != 2 {
		t.Errorf("listed %v, want the folder a and the root", listed.Dirs)
	}
	if listed.Added != 2 {
		t.Errorf("added %d, want two.png and three.png", listed.Added)
	}
	dir, _ := lib.EnsureDir(ctx, root)
	found := names(t, lib, c.Query{Dirs: []c.DirID{dir.ID}, Recursive: true})
	if !reflect.DeepEqual(found, []string{"one.png", "three.png", "two.png"}) {
		t.Errorf("files after the refresh: %v", found)
	}
}

// hide marks a folder hidden where the system has such a mark; elsewhere a
// dot in front of the name is what hides it, and the test renames nothing.
func hide(t *testing.T, path string) {
	t.Helper()
	if err := platform.MarkHidden(path); err != nil || !platform.Hidden(mustStat(t, path)) {
		t.Skipf("cannot hide %s here: %v", path, err)
	}
}

func mustStat(t *testing.T, path string) os.FileInfo {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

// A metadata file written beside a picture, the app's JSON sidecar, an XMP
// sidecar or a sequence's file, changes its folder's listing but makes it
// due for nothing and adds no file to the library (review 2026-12-04,
// D29); a picture beside it does both. The sidecar keeps its row, which
// the grid shows when asked.
func TestASidecarWrittenMakesNoFolderDue(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, filepath.Join(root, "a.png"), "1")
	lib := memlib.New()
	s := &Scanner{Files: platformtest.NewFake(), Store: lib}
	if _, err := s.ScanTree(bg, root, nil); err != nil {
		t.Fatal(err)
	}
	refresh := func() Refreshed {
		t.Helper()
		out, err := s.Refresh(bg, Refresh{Root: root, Dirs: []string{root}})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	write(t, filepath.Join(root, "a.png.reflib.json"), "{}")
	write(t, filepath.Join(root, "a.png.xmp"), "<x/>")
	write(t, filepath.Join(root, "knight.sequence.reflib.json"), "{}")
	got := refresh()
	if len(got.Dirs) != 1 || len(got.Due) != 0 || got.Added != 0 {
		t.Errorf("after the sidecars %+v, want the folder listed, none due, none added", got)
	}
	write(t, filepath.Join(root, "a.png.xmp"), "<x>more</x>")
	if got := refresh(); len(got.Due) != 0 {
		t.Errorf("after a sidecar rewritten %+v, want none due", got)
	}
	write(t, filepath.Join(root, "b.png"), "2")
	write(t, filepath.Join(root, "b.png.xmp"), "<x/>")
	if got := refresh(); len(got.Due) != 1 || got.Due[0] != got.Dirs[0] || got.Added != 1 {
		t.Errorf("after a picture %+v, want the folder due and one added", got)
	}
	if got := refresh(); len(got.Due) != 1 {
		t.Errorf("a listing that found nothing changed %+v: the folder stays due", got)
	}
	dir, _ := lib.EnsureDir(bg, root)
	found := names(t, lib, c.Query{Dirs: []c.DirID{dir.ID}, AppFiles: true})
	if !reflect.DeepEqual(found, []string{"a.png", "a.png.reflib.json", "a.png.xmp", "b.png", "b.png.xmp", "knight.sequence.reflib.json"}) {
		t.Errorf("rows %v", found)
	}
}
