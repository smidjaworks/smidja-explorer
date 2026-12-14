package app

import (
	"path/filepath"
	"testing"

	"reflib/internal/app/apptest"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/sqlitedb/dbtest"

	c "reflib/internal/contracts"
)

// The export's rig, which the metadata files' tests build on until they
// move to their feature (ADR 0069 step 22); the export's own tests have
// one of theirs, on the base, in internal/app/feature/exchanges.

var writeFiles = apptest.WriteFiles

// exportRig is a library on SQLite in a data folder of its own, over one
// library folder of generated files, listed and hashed.
type exportRig struct {
	core *Core
	root string
}

func newExportRig(t *testing.T, root string) *exportRig {
	t.Helper()
	ctx := tctx
	path := dbtest.Template(t, sqlitelib.Open, sqlitelib.FileName)
	data := filepath.Dir(path)
	lib := dbtest.Opened(t, sqlitelib.Open, path)
	r := &exportRig{core: NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun()), root: root}
	r.core.DataDir, r.core.Version = data, "0.3.0"
	r.core.Scans = nil // the folders are listed here, not in the background
	d, err := lib.EnsureDir(ctx, root)
	must(t, err)
	must(t, lib.SetLibrary(ctx, d.ID, true))
	_, err = r.core.Scan.ScanTree(ctx, root, nil)
	must(t, err)
	hashAll(t, r.core)
	return r
}

// hashAll has the hasher read every file of the library, as it does in
// the background, and waits until it has.
func hashAll(t *testing.T, k *Core) {
	t.Helper()
	h := thumbwork.NewHasher(k.Lib, k.Files, aRun())
	k.Runner.Add(h)
	h.Start()
	t.Cleanup(h.Stop)
	eventually(t, "every file is hashed", func() bool {
		left, err := k.Lib.CountUnhashed(tctx, nil, thumbwork.PreHashLimit)
		return err == nil && left == 0
	})
	h.Stop()
}

// ids is the file of each path below the root.
func (r *exportRig) ids(t *testing.T) map[string]c.FileID {
	t.Helper()
	ctx := tctx
	all, err := r.core.Lib.QueryIDs(ctx, c.Query{WholeLibrary: true, ShowHidden: true})
	must(t, err)
	out := map[string]c.FileID{}
	for _, id := range all {
		p, err := r.core.Lib.Path(ctx, id)
		must(t, err)
		rel, err := filepath.Rel(r.root, p)
		must(t, err)
		out[filepath.ToSlash(rel)] = id
	}
	return out
}

// work gives the library the owner's work (apptest.PutWork).
func (r *exportRig) work(t *testing.T, rels []string) {
	t.Helper()
	apptest.PutWork(t, r.core.Lib, r.ids(t), r.root, rels)
}
