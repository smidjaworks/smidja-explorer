package datafolder

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/platform/platformtest"
	"reflib/internal/sqlitedb/dbcopy"
)

// storageRig is Settings › Storage over the folder of f's library.db, and
// how often the window was told that the copies changed.
func storageRig(t *testing.T, f fakeCopies) (*StorageService, *apptest.Events) {
	t.Helper()
	plat := platformtest.NewFake()
	d := &Data{Base: apptest.NewBase(f.lib, plat, plat), Copies: f.Copies}
	d.DataDir = filepath.Dir(f.path)
	evs := &apptest.Events{}
	f.Emit = evs.Add
	return NewStorageService(d), evs
}

// putCopy writes a copy of f's library of the kind, made ago, with its journal.
func (f fakeCopies) putCopy(t *testing.T, kind string, ago time.Duration) string {
	t.Helper()
	name := dbcopy.Name(f.path, kind, time.Now().Add(-ago))
	dbOK(t, os.WriteFile(name, []byte("copy"), 0o644))
	dbOK(t, os.WriteFile(name+"-wal", []byte("wal"), 0o644))
	return filepath.Base(name)
}

// The owner's press removes the library as it was before each restore, with
// its journal, and nothing else: the library, its other copies and the copy
// a restore waits for stay (board 122). The size on the screen is measured
// again and the copies' tab is told.
func TestTheLibraryBeforeARestoreIsRemovedOnThePress(t *testing.T) {
	t.Parallel()
	f := newFakeCopies(t, nil, nil)
	svc, evs := storageRig(t, f)
	waits := f.putCopy(t, dbcopy.BeforeRestore, 3*time.Hour)
	f.putCopy(t, dbcopy.BeforeRestore, 2*time.Hour)
	f.putCopy(t, dbcopy.BeforeRestore, time.Hour)
	scheduled, update := f.putCopy(t, dbcopy.Scheduled, time.Hour), f.putCopy(t, dbcopy.Update, time.Hour)
	dir := filepath.Dir(f.path)
	dbOK(t, dbcopy.WritePending(dir, dbcopy.Pending{Path: filepath.Join(dir, waits)}))

	got, err := svc.RemoveBeforeRestore()
	dbOK(t, err)
	want := []string{
		"library.db", dbcopy.PendingFile, waits, waits + "-wal", scheduled, scheduled + "-wal", update, update + "-wal",
	}
	slices.Sort(want)
	if left := dirNames(t, dir); !slices.Equal(left, want) {
		t.Errorf("left %v\nwant %v", left, want)
	}
	i := slices.IndexFunc(got.Data, func(it api.StorageItem) bool { return it.Kind == api.StorageRestore })
	if i < 0 || got.Data[i].Files != 2 {
		t.Errorf("measured %+v, want the copy that waits and its journal", got.Data)
	}
	if n := evs.Count(api.EvLibraryCopies); n != 1 {
		t.Errorf("the copies were told %d times", n)
	}
}

// A copy that cannot be removed is an error of the files, not a
// measurement that hides it.
func TestALibraryBeforeARestoreThatStaysIsToldSo(t *testing.T) {
	t.Parallel()
	f := newFakeCopies(t, nil, nil)
	svc, _ := storageRig(t, f)
	name := dbcopy.Name(f.path, dbcopy.BeforeRestore, time.Now())
	dbOK(t, os.WriteFile(name, []byte("copy"), 0o644))
	dbOK(t, os.MkdirAll(filepath.Join(name+"-wal", "in the way"), 0o755)) // a folder with something in it is not removed
	if _, err := svc.RemoveBeforeRestore(); code(err) != api.APIFileSystem || reason(err) != api.ReasonRestoreNotRemoved {
		t.Errorf("a copy that stays: %v", err)
	}
	if body, err := os.ReadFile(f.path); err != nil || string(body) != "library" {
		t.Errorf("the library holds %q, %v", body, err)
	}
}

// dirNames is the names in the folder, sorted.
func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	dbOK(t, err)
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.Name()
	}
	slices.Sort(out)
	return out
}
