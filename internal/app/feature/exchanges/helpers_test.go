package exchanges

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/app/job"
	"reflib/internal/index"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

var (
	tctx       = apptest.Ctx
	must       = apptest.Must
	aRun       = apptest.ARun
	writeFiles = apptest.WriteFiles
)

// hashLimit is the hasher's PreHashLimit, the largest file it reads ahead
// of a move, which the assembly hands the exchanges.
const hashLimit = 1 << 30

// exportRig is a library on SQLite in a data folder of its own, over one
// library folder of generated files, listed and hashed, with the export
// and the import over its base as the assembly makes them.
type exportRig struct {
	core *Exchanges
	root string
}

func newExportRig(t *testing.T, root string) *exportRig {
	t.Helper()
	ctx := tctx
	data := t.TempDir()
	lib, err := sqlitelib.Open(ctx, filepath.Join(data, sqlitelib.FileName))
	must(t, err)
	t.Cleanup(func() { _ = lib.Close() })
	files := platformtest.NewFake()
	b := &base.Base{
		Lib: lib, Plat: platformtest.NewFake(), Files: files, Run: aRun(),
		Scan: &index.Scanner{Store: lib, Files: files}, Jobs: job.NewJobBoard(lib),
		DataDir: data, Version: "0.3.0", // no Scans: the folders are listed here, not in the background
	}
	x := NewExchanges(b)
	x.HashLimit = hashLimit
	x.AddLibrary = func(ctx context.Context, path string) error { return markLibrary(ctx, lib, path) }
	r := &exportRig{core: x, root: root}
	must(t, markLibrary(ctx, lib, root))
	_, err = b.Scan.ScanTree(ctx, root, nil)
	must(t, err)
	hashAll(t, lib)
	return r
}

// markLibrary makes the folder a library folder, as browse's addLibrary
// does for a folder outside every library folder; one that is a library
// folder already changes nothing.
func markLibrary(ctx context.Context, lib c.Library, path string) error {
	marked, err := lib.LibraryDirs(ctx)
	if err != nil {
		return err
	}
	for _, m := range marked {
		if c.PathKey(m.Path) == c.PathKey(c.CleanDirPath(path)) {
			return nil
		}
	}
	d, err := lib.EnsureDir(ctx, path)
	if err != nil {
		return err
	}
	return lib.SetLibrary(ctx, d.ID, true)
}

// hashAll stores the MD5 of every file of the library, as the hasher does
// in the background: here at once, read from the disk.
func hashAll(t *testing.T, lib c.Library) {
	t.Helper()
	ids, err := lib.QueryIDs(tctx, c.Query{WholeLibrary: true, ShowHidden: true})
	must(t, err)
	files, err := lib.Files(tctx, ids)
	must(t, err)
	for _, f := range files {
		path, err := lib.Path(tctx, f.ID)
		must(t, err)
		body, err := os.ReadFile(path)
		must(t, err)
		sum := md5.Sum(body)
		_, err = lib.SetMD5(tctx, f, hex.EncodeToString(sum[:]))
		must(t, err)
	}
	left, err := lib.CountUnhashed(tctx, nil, hashLimit)
	must(t, err)
	if left != 0 {
		t.Fatalf("%d files are not hashed", left)
	}
}

// work gives the library the owner's work (apptest.PutWork).
func (r *exportRig) work(t *testing.T, rels []string) {
	t.Helper()
	apptest.PutWork(t, r.core.Lib, r.ids(t), r.root, rels)
}

// undoLast turns back the newest step that can be undone, in the library,
// as the undo's turn of a step of rows does (internal/app's UndoService),
// and returns it as it was.
func undoLast(t *testing.T, lib c.Library) c.Step {
	t.Helper()
	st, ok := undoNext(t, lib)
	if !ok {
		t.Fatal("no step to undo")
	}
	return st
}

// undoNext is undoLast, false when no step is left to undo (Undo's
// "nothing").
func undoNext(t *testing.T, lib c.Library) (c.Step, bool) {
	t.Helper()
	steps, err := lib.Steps(tctx, c.UndoKeep)
	must(t, err)
	for _, st := range steps {
		if !st.Undoable() {
			continue
		}
		res, err := lib.UndoStep(tctx, st.ID)
		must(t, err)
		if res.State != c.StepUndone {
			t.Fatalf("undo of %s: %+v", st.Action, res)
		}
		return st, true
	}
	return c.Step{}, false
}
