package app

import (
	"context"
	"errors"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// errDisk is a failure of the store the UI must never read the text of.
var errDisk = errors.New("disk I/O error at page 7")

// brokenLib is a library whose calls named in broken fail with errDisk;
// every other call is the library's own. "Setting" fails every setting's
// read, "Setting <key>" that one's.
type brokenLib struct {
	c.Library
	broken map[string]bool
}

// newBrokenLib is lib with the calls named failing.
func newBrokenLib(lib c.Library, broken ...string) *brokenLib {
	l := &brokenLib{Library: lib, broken: map[string]bool{}}
	for _, name := range broken {
		l.broken[name] = true
	}
	return l
}

// orFail is errDisk when the call named is broken, and call's answer
// otherwise.
func orFail[T any](l *brokenLib, name string, call func() (T, error)) (T, error) {
	if l.broken[name] {
		var zero T
		return zero, errDisk
	}
	return call()
}

// done is orFail of a call that answers only an error.
func (l *brokenLib) done(name string, call func() error) error {
	_, err := orFail(l, name, func() (struct{}, error) { return struct{}{}, call() })
	return err
}

func (l *brokenLib) Files(ctx context.Context, ids []c.FileID) ([]c.File, error) {
	return orFail(l, "Files", func() ([]c.File, error) { return l.Library.Files(ctx, ids) })
}

func (l *brokenLib) EnsureDir(ctx context.Context, path string) (c.Dir, error) {
	return orFail(l, "EnsureDir", func() (c.Dir, error) { return l.Library.EnsureDir(ctx, path) })
}

func (l *brokenLib) Dir(ctx context.Context, id c.DirID) (c.Dir, error) {
	return orFail(l, "Dir", func() (c.Dir, error) { return l.Library.Dir(ctx, id) })
}

func (l *brokenLib) Setting(ctx context.Context, key string) (string, bool, error) {
	if l.broken["Setting"] || l.broken["Setting "+key] {
		return "", false, errDisk
	}
	return l.Library.Setting(ctx, key)
}

func (l *brokenLib) LibraryDirs(ctx context.Context) ([]c.Dir, error) {
	return orFail(l, "LibraryDirs", func() ([]c.Dir, error) { return l.Library.LibraryDirs(ctx) })
}

func (l *brokenLib) PutSetting(ctx context.Context, key, value string) error {
	return l.done("PutSetting", func() error { return l.Library.PutSetting(ctx, key, value) })
}

func (l *brokenLib) Roles(ctx context.Context) ([]c.RoleSlot, error) {
	return orFail(l, "Roles", func() ([]c.RoleSlot, error) { return l.Library.Roles(ctx) })
}

func (l *brokenLib) EvidenceFiles(ctx context.Context, producer, model string, limit int) ([]c.FileID, error) {
	return orFail(l, "EvidenceFiles", func() ([]c.FileID, error) {
		return l.Library.EvidenceFiles(ctx, producer, model, limit)
	})
}

func (l *brokenLib) DeleteEvidenceOf(ctx context.Context, files []c.FileID, producer, model string) error {
	return l.done("DeleteEvidenceOf", func() error { return l.Library.DeleteEvidenceOf(ctx, files, producer, model) })
}

func (l *brokenLib) ClassifierRules(ctx context.Context, model string) ([]c.ClassifierRule, error) {
	return orFail(l, "ClassifierRules", func() ([]c.ClassifierRule, error) { return l.Library.ClassifierRules(ctx, model) })
}

func (l *brokenLib) DeleteClassifierRule(ctx context.Context, tag c.TagID, model string) error {
	return l.done("DeleteClassifierRule", func() error { return l.Library.DeleteClassifierRule(ctx, tag, model) })
}

// A store that fails reaches the UI as an internal error, never as the
// store's own text, whichever call met it.
func TestAFailingStoreReachesTheUIAsAnInternalError(t *testing.T) {
	t.Parallel()
	ctx := tctx
	lib := newBrokenLib(memlib.New())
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
		{"NewFolder", "EnsureDir", func() error {
			_, err := browse.NewFileOpsService(core.Browser).NewFolder(int64(root.ID), "new")
			return err
		}},
		{"Children", "Dir", func() error { _, err := browse.NewNavService(core.Browser).Children(ctx, int64(root.ID)); return err }},
		{"Walk", "Dir", func() error { return browse.NewNavService(core.Browser).Walk(int64(root.ID)) }},
		{"Copy", "Dir", func() error {
			_, err := browse.NewFileOpsService(core.Browser).Copy(nil, nil, int64(root.ID))
			return err
		}},
	}
	for _, tc := range cases {
		lib.broken = map[string]bool{tc.broken: true}
		err := tc.call()
		if code(err) != api.APIInternal {
			t.Errorf("%s with %s failing: %v (code %q), want an internal error", tc.name, tc.broken, err, code(err))
		}
	}
}

// A walk of the library not queued says so, whichever read failed: the
// exclusions, the switches, or the library folders.
func TestScanLibraryFailsOnWhatItCannotRead(t *testing.T) {
	t.Parallel()
	lib := newBrokenLib(memlib.New())
	plat := platformtest.NewFake()
	core := NewCore(lib, plat, plat, aRun())
	for _, broken := range []string{
		"Setting excludedDirs", "Setting excludePatterns", "Setting " + keyShowHidden,
		"Setting " + keyShowAppFiles, "Setting " + keyFoldSeq, "LibraryDirs",
	} {
		lib.broken = map[string]bool{broken: true}
		if err := core.ScanLibrary(tctx); !errors.Is(err, errDisk) {
			t.Errorf("%s failing: %v", broken, err)
		}
	}
	lib.broken = map[string]bool{}
	must(t, core.ScanLibrary(tctx))
}
