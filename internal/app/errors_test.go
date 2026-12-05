package app

import (
	"context"
	"errors"
	"testing"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// errDisk is a failure of the store the UI must never read the text of.
var errDisk = errors.New("disk I/O error at page 7")

// brokenLib fails the reads and writes named in broken.
type brokenLib struct {
	*memlib.Library
	broken map[string]bool
}

func (l *brokenLib) Files(ctx context.Context, ids []c.FileID) ([]c.File, error) {
	if l.broken["Files"] {
		return nil, errDisk
	}
	return l.Library.Files(ctx, ids)
}

func (l *brokenLib) EnsureDir(ctx context.Context, path string) (c.Dir, error) {
	if l.broken["EnsureDir"] {
		return c.Dir{}, errDisk
	}
	return l.Library.EnsureDir(ctx, path)
}

func (l *brokenLib) Dir(ctx context.Context, id c.DirID) (c.Dir, error) {
	if l.broken["Dir"] {
		return c.Dir{}, errDisk
	}
	return l.Library.Dir(ctx, id)
}

// A store that fails reaches the UI as an internal error, never as the
// store's own text, whichever call met it.
func TestAFailingStoreReachesTheUIAsAnInternalError(t *testing.T) {
	ctx := tctx
	lib := &brokenLib{Library: memlib.New(), broken: map[string]bool{}}
	core := NewCore(lib, platformtest.NewFake(), platformtest.NewFake(), aRun())
	root, err := lib.EnsureDir(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		broken string
		call   func() error
	}{
		{"Rows", "Files", func() error { _, err := NewLibraryService(core).Rows([]int64{1}); return err }},
		{"Detail", "Files", func() error { _, err := NewLibraryService(core).Detail(1); return err }},
		{"NewFolder", "EnsureDir", func() error { _, err := NewFileOpsService(core).NewFolder(int64(root.ID), "new"); return err }},
		{"Children", "Dir", func() error { _, err := NewNavService(core).Children(ctx, int64(root.ID)); return err }},
		{"Walk", "Dir", func() error { return NewNavService(core).Walk(int64(root.ID)) }},
		{"Copy", "Dir", func() error { _, err := NewFileOpsService(core).Copy(nil, nil, int64(root.ID)); return err }},
	}
	for _, tc := range cases {
		lib.broken = map[string]bool{tc.broken: true}
		err := tc.call()
		if code(err) != api.APIInternal {
			t.Errorf("%s with %s failing: %v (code %q), want an internal error", tc.name, tc.broken, err, code(err))
		}
	}
}

// A nil error stays nil: a call that worked is not turned into a failure.
func TestStoreErrorOfNoErrorIsNone(t *testing.T) {
	if err := storeError(nil, errFileUnknown()); err != nil {
		t.Errorf("storeError(nil) = %v", err)
	}
}
