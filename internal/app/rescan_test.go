package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/index"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// The "done when" of phase 1b: each file operation of the app leaves the
// library matching the disk, checked by a rescan that finds nothing to
// change. The library is the SQLite file the app opens, the scanner and the
// file operations are the app's own; the recycle bin is the fake's folder.

// changeSpy is the library as a rescan sees it: it passes every call on and
// writes down each one that would change what is stored.
type changeSpy struct {
	c.FileStore
	mu      sync.Mutex
	changes []string
}

func (s *changeSpy) note(format string, args ...any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.changes = append(s.changes, fmt.Sprintf(format, args...))
}

func (s *changeSpy) EnsureDir(ctx context.Context, path string) (c.Dir, error) {
	d, err := s.DirByPath(ctx, path)
	switch {
	case errors.Is(err, c.ErrNoRow):
		s.note("new folder %s", path)
	case err != nil:
		return c.Dir{}, err
	case d.Missing:
		s.note("folder back %s", path)
	}
	return s.FileStore.EnsureDir(ctx, path)
}

// EnsureDirs writes down each folder as EnsureDir does.
func (s *changeSpy) EnsureDirs(ctx context.Context, paths []string) ([]c.Dir, error) {
	out := make([]c.Dir, 0, len(paths))
	for _, path := range paths {
		d, err := s.EnsureDir(ctx, path)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func (s *changeSpy) UpsertScan(ctx context.Context, dir string, entries []c.ScanEntry) error {
	stored, err := s.storedIn(ctx, dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		f, ok := stored[strings.ToLower(e.Name)]
		switch {
		case !ok:
			s.note("new file %s in %s", e.Name, dir)
		case f.Missing:
			s.note("file back %s in %s", e.Name, dir)
		case f.Name != e.Name || f.Kind != e.Kind || f.Hidden != e.Hidden:
			s.note("file %s in %s: stored as %q %s hidden %v", e.Name, dir, f.Name, f.Kind, f.Hidden)
		case f.Size != e.Size || !f.ModifiedAt.Equal(e.ModifiedAt):
			s.note("file %s in %s: content changed", e.Name, dir)
		}
	}
	return s.FileStore.UpsertScan(ctx, dir, entries)
}

// storedIn are the rows of a folder, missing ones too, by lower-case name.
func (s *changeSpy) storedIn(ctx context.Context, dir string) (map[string]c.File, error) {
	d, err := s.DirByPath(ctx, dir)
	if errors.Is(err, c.ErrNoRow) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	out := map[string]c.File{}
	for _, missing := range []bool{false, true} {
		ids, err := s.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, ShowHidden: true, Missing: missing})
		if err != nil {
			return nil, err
		}
		files, err := s.Files(ctx, ids)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			out[strings.ToLower(f.Name)] = f
		}
	}
	return out, nil
}

func (s *changeSpy) MarkMissing(ctx context.Context, ids []c.FileID) error {
	if len(ids) > 0 {
		s.note("files gone %v", ids)
	}
	return s.FileStore.MarkMissing(ctx, ids)
}

func (s *changeSpy) MarkDirsMissing(ctx context.Context, ids []c.DirID) error {
	for _, id := range ids {
		d, err := s.Dir(ctx, id)
		if err != nil {
			return err
		}
		s.note("folder gone %s", d.Path)
	}
	return s.FileStore.MarkDirsMissing(ctx, ids)
}

func (s *changeSpy) SetDirHidden(ctx context.Context, id c.DirID, hidden bool) error {
	s.note("folder %d hidden %v", id, hidden)
	return s.FileStore.SetDirHidden(ctx, id, hidden)
}

func (s *changeSpy) SetExcluded(ctx context.Context, id c.DirID, why string) error {
	s.note("folder %d excluded %q", id, why)
	return s.FileStore.SetExcluded(ctx, id, why)
}

// rescanFindsNothing walks root again with a scanner like the app's and
// fails with what it would have changed, then compares the files stored
// below root with the disk.
func rescanFindsNothing(t *testing.T, core *Core, root, after string) {
	t.Helper()
	spy := &changeSpy{FileStore: core.Lib}
	scan := &index.Scanner{Store: spy, Files: core.Files}
	scan.SetRules(core.Scan.Rules())
	scan.SetShowHidden(core.Scan.ShowsHidden())
	if _, err := scan.ScanTree(tctx, root, nil); err != nil {
		t.Fatalf("after %s: the rescan: %v", after, err)
	}
	if len(spy.changes) > 0 {
		t.Errorf("after %s the rescan changed %d things: %s", after, len(spy.changes), strings.Join(spy.changes, "; "))
	}
	if !same(t, core, root) {
		t.Errorf("after %s the library does not match the disk", after)
		matches(t, core, root)
	}
}

// opsRig is the app over a SQLite library and two library folders, A and
// B, with a folder outside the library beside them.
type opsRig struct {
	core *Core
	plat *platformtest.Fake
	ops  *browse.FileOpsService
	lib  *LibraryService
	root string
}

func newOpsRig(t *testing.T) *opsRig {
	t.Helper()
	ctx := tctx
	lib, err := sqlitelib.Open(ctx, filepath.Join(t.TempDir(), sqlitelib.FileName))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lib.Close() })
	plat := platformtest.NewFake()
	plat.BinDir = t.TempDir()
	core := NewCore(lib, plat, plat, aRun())
	core.UseTransfers(nil)
	t.Cleanup(core.Transfers.Close)
	r := &opsRig{core: core, plat: plat, ops: browse.NewFileOpsService(core.Browser), lib: NewLibraryService(core), root: t.TempDir()}
	for _, name := range []string{
		"A/a.png", "A/b.png", "A/c.jpg", "A/notes.txt", "A/sub/s1.png", "A/sub/s2.png",
		"A/tree/t1.png", "A/tree/deep/t2.png", "A/tree/deep/deeper/t3.png",
		"B/x.png", "B/y.png", "B/keep/k.png", "outside/o.png",
	} {
		write(t, r.path(name))
	}
	for _, name := range []string{"A", "B"} {
		d, err := lib.EnsureDir(ctx, r.path(name))
		if err != nil {
			t.Fatal(err)
		}
		if err := lib.SetLibrary(ctx, d.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := core.Scan.ScanTree(ctx, r.root, nil); err != nil {
		t.Fatal(err)
	}
	rescanFindsNothing(t, core, r.root, "the first walk")
	return r
}

func (r *opsRig) path(rel string) string { return filepath.Join(r.root, filepath.FromSlash(rel)) }

// file is the row of the file at rel.
func (r *opsRig) file(t *testing.T, rel string) int64 {
	t.Helper()
	rows, err := r.core.RowsIn(tctx, filepath.Dir(r.path(rel)))
	id := rows[strings.ToLower(filepath.Base(rel))]
	if err != nil || id == 0 {
		t.Fatalf("no row for %s: %v", rel, err)
	}
	return int64(id)
}

// dir is the row of the folder at rel.
func (r *opsRig) dir(t *testing.T, rel string) int64 {
	t.Helper()
	d, err := r.core.Lib.DirByPath(tctx, r.path(rel))
	if err != nil {
		t.Fatalf("no row for the folder %s: %v", rel, err)
	}
	return int64(d.ID)
}

// transfer starts a copy or a move, answers its clash with choice when one
// is given, and waits for its end.
func (r *opsRig) transfer(t *testing.T, move bool, files, dirs []int64, dest int64, choice string) api.Transfer {
	t.Helper()
	start := r.ops.Copy
	if move {
		start = r.ops.Move
	}
	id, err := start(files, dirs, dest)
	if err != nil {
		t.Fatal(err)
	}
	if choice != "" {
		asked := r.waitFor(t, id, "asking")
		if err := r.ops.AnswerClash(id, asked.Clash.Seq, choice, false); err != nil {
			t.Fatal(err)
		}
	}
	tr := r.waitFor(t, id, "done")
	if len(tr.Failed) > 0 || tr.Skipped > 0 {
		t.Fatalf("the transfer: %+v", tr)
	}
	return tr
}

func (r *opsRig) waitFor(t *testing.T, id int64, phase string) api.Transfer {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {
		all, err := r.ops.Transfers()
		if err != nil {
			t.Fatal(err)
		}
		for _, tr := range all {
			if tr.ID == id && tr.Phase == phase {
				return tr
			}
		}
	}
	t.Fatalf("transfer %d never was %s", id, phase)
	return api.Transfer{}
}

// on fails when a path the operation should have made is not on disk.
func (r *opsRig) on(t *testing.T, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		if !exists(r.path(rel)) {
			t.Fatalf("%s is not on disk", rel)
		}
	}
}

func TestEachFileOperationLeavesNothingForARescan(t *testing.T) {
	t.Parallel()
	r := newOpsRig(t)
	steps := []struct {
		name string
		do   func(t *testing.T)
	}{
		{"a new folder", func(t *testing.T) {
			if _, err := r.ops.NewFolder(r.dir(t, "A"), "New folder"); err != nil {
				t.Fatal(err)
			}
			r.on(t, "A/New folder")
		}},
		{"a file renamed", func(t *testing.T) {
			if _, err := r.ops.Rename(r.file(t, "A/a.png"), "pose.png"); err != nil {
				t.Fatal(err)
			}
			r.on(t, "A/pose.png")
		}},
		{"a file renamed to another kind", func(t *testing.T) {
			if _, err := r.ops.Rename(r.file(t, "A/notes.txt"), "notes.png"); err != nil {
				t.Fatal(err)
			}
		}},
		{"a folder renamed", func(t *testing.T) {
			if _, err := r.ops.RenameDir(r.dir(t, "A/sub"), "Sketches"); err != nil {
				t.Fatal(err)
			}
			r.on(t, "A/Sketches/s1.png")
		}},
		{"a file copied in its library folder", func(t *testing.T) {
			r.transfer(t, false, []int64{r.file(t, "A/b.png")}, nil, r.dir(t, "A/New folder"), "")
			r.on(t, "A/New folder/b.png")
		}},
		{"a folder tree copied to another library folder", func(t *testing.T) {
			r.transfer(t, false, nil, []int64{r.dir(t, "A/tree")}, r.dir(t, "B"), "")
			r.on(t, "B/tree/deep/deeper/t3.png")
		}},
		{"files moved in their library folder", func(t *testing.T) {
			r.transfer(t, true, []int64{r.file(t, "A/c.jpg"), r.file(t, "A/pose.png")}, nil, r.dir(t, "A/Sketches"), "")
			r.on(t, "A/Sketches/c.jpg", "A/Sketches/pose.png")
		}},
		{"a file moved to another library folder", func(t *testing.T) {
			r.transfer(t, true, []int64{r.file(t, "B/x.png")}, nil, r.dir(t, "A"), "")
			r.on(t, "A/x.png")
		}},
		{"a folder tree moved to another library folder", func(t *testing.T) {
			r.transfer(t, true, nil, []int64{r.dir(t, "A/Sketches")}, r.dir(t, "B/keep"), "")
			r.on(t, "B/keep/Sketches/c.jpg")
		}},
		{"a folder tree moved out of the library", func(t *testing.T) {
			r.transfer(t, true, nil, []int64{r.dir(t, "B/tree")}, r.dir(t, "outside"), "")
			r.on(t, "outside/tree/deep/t2.png")
		}},
		{"a folder moved into an empty one of the same name, file by file", func(t *testing.T) {
			if _, err := r.ops.NewFolder(r.dir(t, "B"), "tree"); err != nil {
				t.Fatal(err)
			}
			r.transfer(t, true, nil, []int64{r.dir(t, "outside/tree")}, r.dir(t, "B"), "")
			r.on(t, "B/tree/deep/deeper/t3.png")
		}},
		{"a copy whose clash is answered keep both", func(t *testing.T) {
			tr := r.transfer(t, false, []int64{r.file(t, "A/b.png")}, nil, r.dir(t, "A/New folder"), "keep_both")
			if tr.Done != 1 {
				t.Fatalf("the transfer: %+v", tr)
			}
			r.on(t, "A/New folder/b.png", "A/New folder/b (2).png")
		}},
		{"a move whose clash is answered keep both", func(t *testing.T) {
			r.transfer(t, true, []int64{r.file(t, "A/b.png")}, nil, r.dir(t, "A/New folder"), "keep_both")
			r.on(t, "A/New folder/b (3).png")
		}},
		{"files deleted to the recycle bin", func(t *testing.T) {
			allowDelete(t, r.core, true)
			res, err := r.lib.Delete([]int64{r.file(t, "A/x.png"), r.file(t, "B/keep/Sketches/s2.png")})
			if err != nil || len(res.Recycled) != 2 {
				t.Fatalf("delete: %+v, %v", res, err)
			}
			if exists(r.path("A/x.png")) || len(r.plat.Trashed) != 2 {
				t.Fatalf("the recycle bin got %v", r.plat.Trashed)
			}
		}},
	}
	for _, step := range steps {
		t.Run(step.name, func(t *testing.T) {
			start := time.Now()
			step.do(t)
			rescanFindsNothing(t, r.core, r.root, step.name)
			t.Logf("%-50s %v", step.name, time.Since(start).Round(time.Millisecond))
		})
	}
}

// The list of transfers names each one's folder; a finished one stays in
// it after its folder has moved, and reading the list must not bring the
// folder back as a row.
func TestTheListOfTransfersDoesNotBringBackAFolder(t *testing.T) {
	t.Parallel()
	r := newOpsRig(t)
	r.transfer(t, true, []int64{r.file(t, "A/a.png")}, nil, r.dir(t, "A/sub"), "")
	r.transfer(t, true, nil, []int64{r.dir(t, "A/sub")}, r.dir(t, "B"), "")
	if _, err := r.ops.Transfers(); err != nil {
		t.Fatal(err)
	}
	if d, err := r.core.Lib.DirByPath(tctx, r.path("A/sub")); err == nil {
		t.Errorf("the folder the first move went to has a row again: %+v", d)
	}
	rescanFindsNothing(t, r.core, r.root, "the list of transfers")
}
