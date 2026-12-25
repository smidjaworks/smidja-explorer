package undo

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/platform/platformtest"
	"reflib/internal/transfer"

	c "reflib/internal/contracts"
)

// reasonRig is one file as a step left it, with deleting allowed and a bin.
type reasonRig struct {
	u    *Undoing
	plat *platformtest.Fake
	path string
	p    c.PathChange // the file at path, Before and After to be set
}

func newReasonRig(t *testing.T) *reasonRig {
	t.Helper()
	u, plat, root := newUndoing(t)
	plat.BinDir = t.TempDir()
	must(t, u.Put(tctx, base.KeyAllowDelete, true))
	_, err := u.Scan.ScanDir(tctx, root)
	must(t, err)
	path := filepath.Join(root, "a.png")
	rows, err := u.Lib.FilesAt(tctx, []string{path})
	must(t, err)
	if len(rows) != 1 {
		t.Fatalf("a.png has %d rows", len(rows))
	}
	info, err := os.Stat(path)
	must(t, err)
	u.RenameAt = func(ctx context.Context, _ c.PathChange, from, name string) error {
		return u.Files.Rename(ctx, from, filepath.Join(filepath.Dir(from), name))
	}
	return &reasonRig{u: u, plat: plat, path: path, p: c.PathChange{
		Kind: c.PathFile, ID: int64(rows[0].ID), Size: info.Size(), Modified: info.ModTime(), At: time.Now().Add(-time.Minute),
	}}
}

// fileSteps turn one file step of each kind, the file at the rig's path.
var fileSteps = map[string]func(t *testing.T, r *reasonRig) (api.UndoResult, error){
	"copy": func(_ *testing.T, r *reasonRig) (api.UndoResult, error) {
		p := r.p
		p.Before, p.After = filepath.Join(filepath.Dir(r.path), "from", "a.png"), r.path
		return turnCopy(r.u, tctx, c.Step{}, []c.PathChange{p}, true)
	},
	"rename": func(_ *testing.T, r *reasonRig) (api.UndoResult, error) {
		p := r.p
		p.Before, p.After = filepath.Join(filepath.Dir(r.path), "was.png"), r.path
		return turnRenames(r.u, tctx, c.Step{}, []c.PathChange{p}, true)
	},
	"move": func(t *testing.T, r *reasonRig) (api.UndoResult, error) {
		t.Helper()
		r.u.Transfers = transfer.New(r.plat, r.u.Run, nil, func(transfer.State) {}) // starts nothing when the file is left
		t.Cleanup(r.u.Transfers.Close)
		p := r.p
		p.Before, p.After = filepath.Join(filepath.Dir(r.path), "from", "a.png"), r.path
		return turnMove(r.u, tctx, c.Step{}, []c.PathChange{p}, true)
	},
	"delete again": func(_ *testing.T, r *reasonRig) (api.UndoResult, error) {
		p := r.p
		p.Before = r.path
		return turnDeletes(r.u, tctx, c.Step{}, []c.PathChange{p}, false)
	},
}

// A file the owner changed since is left where it is by every turn, with the
// reason; a copy edited since never goes to the bin.
func TestAFileChangedSinceIsLeft(t *testing.T) {
	t.Parallel()
	changes := map[string]func(t *testing.T, r *reasonRig){
		"another size": func(t *testing.T, r *reasonRig) {
			t.Helper()
			must(t, os.WriteFile(r.path, []byte("edited by the owner"), 0o600))
			must(t, os.Chtimes(r.path, r.p.Modified, r.p.Modified))
		},
		"another time": func(t *testing.T, r *reasonRig) {
			t.Helper()
			later := r.p.Modified.Add(time.Hour)
			must(t, os.Chtimes(r.path, later, later))
		},
	}
	for step, turn := range fileSteps {
		for what, change := range changes {
			t.Run(step+", "+what, func(t *testing.T) {
				t.Parallel()
				r := newReasonRig(t)
				change(t, r)
				res, err := turn(t, r)
				must(t, err)
				if res.Done != 0 || len(res.Left) != 1 || res.Left[0].Reason != api.UndoFileChanged || res.Left[0].Path != r.path {
					t.Errorf("the result: %+v", res)
				}
				if _, err := os.Stat(r.path); err != nil || len(r.plat.Trashed) != 0 {
					t.Errorf("the file: %v, the bin %v", err, r.plat.Trashed)
				}
			})
		}
	}
}

// Unchanged, the copy goes to the bin, the rename is turned and the file is
// deleted again: the reasons above come from the change alone.
func TestAFileAsLeftIsTurned(t *testing.T) {
	t.Parallel()
	for _, step := range []string{"copy", "rename", "delete again"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()
			r := newReasonRig(t)
			res, err := fileSteps[step](t, r)
			must(t, err)
			if _, serr := os.Stat(r.path); res.Done != 1 || len(res.Left) != 0 || !errors.Is(serr, os.ErrNotExist) {
				t.Errorf("the result: %+v, the file: %v", res, serr)
			}
		})
	}
}

// Why a file stays in the bin, or keeps its name: each of its own reason, and
// the others of the step are turned all the same.
func TestWhyAFileIsNotPutBack(t *testing.T) {
	t.Parallel()
	r := newReasonRig(t)
	dir := filepath.Dir(r.path)
	change := func(name string) c.PathChange {
		p := r.p
		p.Before = filepath.Join(dir, name)
		return p
	}
	must(t, os.WriteFile(filepath.Join(dir, "taken.png"), []byte("old"), 0o600))
	must(t, r.u.Files.Trash(tctx, []string{r.path, filepath.Join(dir, "taken.png")}))
	must(t, os.WriteFile(filepath.Join(dir, "taken.png"), []byte("new"), 0o600))
	res, err := turnDeletes(r.u, tctx, c.Step{}, []c.PathChange{change("never.png"), change("taken.png"), change("a.png")}, true)
	must(t, err)
	if res.Done != 1 || len(res.Left) != 2 || res.Left[0].Reason != api.UndoFileNotInBin || res.Left[1].Reason != api.UndoFileTaken {
		t.Errorf("the result: %+v", res)
	}
	if _, err := os.Stat(r.path); err != nil {
		t.Errorf("a.png is not back: %v", err)
	}
	for err, want := range map[error]string{errors.New("the shell says no"): api.UndoFileFailed, c.ErrNotRestored: api.UndoFileFailed, c.ErrNotInBin: api.UndoFileNotInBin} {
		if got := restoreError(err); got != want {
			t.Errorf("%v is %q, want %q", err, got, want)
		}
	}
}

// A rename the system refuses is said to have failed, and the file keeps its
// name.
func TestARenameRefusedIsFailed(t *testing.T) {
	t.Parallel()
	r := newReasonRig(t)
	r.plat.RenameErr = c.ErrInUse
	res, err := fileSteps["rename"](t, r)
	must(t, err)
	if res.Done != 0 || len(res.Left) != 1 || res.Left[0].Reason != api.UndoFileFailed {
		t.Errorf("the result: %+v", res)
	}
}
