package datafolder

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/setting"
	"reflib/internal/library/memlib"
	"reflib/internal/sqlitedb/dbcopy"
	"reflib/internal/testkit"
)

// fakeCopies is a Copies over memlib and a library.db in a folder of its
// own, with a copy and a check the test follows: each copy writes a file
// beside library.db and is sent on made with the count kept.
type fakeCopies struct {
	*Copies
	lib     *memlib.Library
	path    string
	made    chan int
	checked chan error
}

func newFakeCopies(t *testing.T, checkErr error, held func() bool) fakeCopies {
	t.Helper()
	path := filepath.Join(t.TempDir(), "library.db")
	dbOK(t, os.WriteFile(path, []byte("library"), 0o644))
	f := fakeCopies{lib: memlib.New(), path: path, made: make(chan int, 4), checked: make(chan error, 4)}
	copyOf := func(_ context.Context, keep int) (string, error) {
		name := dbcopy.Name(path, dbcopy.Scheduled, time.Now())
		if err := os.WriteFile(name, []byte("copy"), 0o644); err != nil {
			return "", err
		}
		f.made <- keep
		return name, nil
	}
	check := func(context.Context) error {
		f.checked <- checkErr
		return checkErr
	}
	f.Copies = NewCopies(f.lib, path, copyOf, check, held)
	t.Cleanup(f.Stop)
	return f
}

// received is the next value sent on ch, or a failed test.
func received[T any](t *testing.T, ch <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(testkit.Patience):
		t.Fatalf("%s did not happen", what)
	}
	var zero T
	return zero
}

// copiesSay waits for the status to say what ok wants.
func copiesSay(t *testing.T, svc *Data, ok func(api.LibraryCopies) bool) api.LibraryCopies {
	t.Helper()
	return testkit.WaitFor(t, testkit.Patience, "the status", func() (api.LibraryCopies, bool) {
		st, err := svc.LibraryCopies()
		return st, err == nil && ok(st)
	})
}

func TestTheCopySettingsAreCheckedInGo(t *testing.T) {
	t.Parallel()
	f := newFakeCopies(t, nil, nil)
	svc := &Data{Base: &base.Base{Lib: f.lib}, Copies: f.Copies}
	st, err := svc.LibraryCopies()
	if err != nil || st.Every != api.CleanupDay || st.Keep != api.CopiesKeepDefault || st.Last.Path != "" {
		t.Fatalf("defaults %+v, %v; want every day, %d kept", st, err, api.CopiesKeepDefault)
	}
	for _, bad := range []api.CopySettings{
		{Every: "fortnight", Keep: 7}, {Every: api.CleanupWeek, Keep: 0}, {Every: api.CleanupWeek, Keep: 5}, {},
	} {
		if err := svc.SetLibraryCopies(bad); reason(err) != api.ReasonCopySetting {
			t.Errorf("%+v was not refused: %v", bad, err)
		}
	}
	if st, _ := svc.LibraryCopies(); st.Every != api.CleanupDay || st.Keep != api.CopiesKeepDefault {
		t.Errorf("a refused call stored %+v", st)
	}
	dbOK(t, svc.SetLibraryCopies(api.CopySettings{Every: api.CopiesOff, Keep: 3}))
	if st, _ := svc.LibraryCopies(); st.Every != api.CopiesOff || st.Keep != 3 {
		t.Errorf("stored %+v; want off, 3", st)
	}
}

func TestACopyIsDueDailyUnlessTheSettingIsOff(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	f := newFakeCopies(t, nil, nil)
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	if due, err := f.due(ctx, now); err != nil || !due {
		t.Errorf("never copied: due %v, %v", due, err)
	}
	dbOK(t, setting.Write(ctx, f.store, keyCopyLast, CopyRun{At: now.Add(-23 * time.Hour)}))
	if due, _ := f.due(ctx, now); due {
		t.Error("due 23 hours after the last copy")
	}
	dbOK(t, setting.Write(ctx, f.store, keyCopyLast, CopyRun{At: now.Add(-25 * time.Hour)}))
	if due, _ := f.due(ctx, now); !due {
		t.Error("not due 25 hours after the last copy: a machine that was off catches up")
	}
	dbOK(t, setting.Write(ctx, f.store, keyCopyEvery, api.CopiesOff))
	if due, _ := f.due(ctx, now); due {
		t.Error("due with the setting off")
	}
}

func TestCopyNowChecksCopiesAndRecordsTheCopy(t *testing.T) {
	t.Parallel()
	f := newFakeCopies(t, nil, nil)
	dbOK(t, setting.Write(context.Background(), f.store, keyCopyKeep, 14))
	svc := &Data{Base: &base.Base{}, Copies: f.Copies}
	dbOK(t, svc.CopyLibraryNow())
	f.Start()
	received(t, f.checked, "the check")
	if keep := received(t, f.made, "the copy"); keep != 14 {
		t.Errorf("the copy keeps %d; want 14", keep)
	}
	st := copiesSay(t, svc, func(st api.LibraryCopies) bool { return st.Last.Path != "" && !st.Running })
	if st.Count != 1 || st.Bytes != 4 || st.Last.Kind != api.CopyScheduled || st.Failed != "" {
		t.Errorf("status %+v", st)
	}
}

func TestAFileThatFailsItsCheckIsNotCopied(t *testing.T) {
	t.Parallel()
	f := newFakeCopies(t, errors.New("database disk image is malformed"), nil)
	svc := &Data{Base: &base.Base{}, Copies: f.Copies}
	f.RunNow()
	f.Start()
	received(t, f.checked, "the check")
	st := copiesSay(t, svc, func(st api.LibraryCopies) bool { return st.Failed != "" })
	f.Stop()
	if len(f.made) != 0 {
		t.Error("a file that failed its check was copied")
	}
	if st.Failed != api.CopyFailedCheck || st.Problem == "" || st.Last.Path != "" {
		t.Errorf("status %+v", st)
	}
}

func TestACopyWaitsWhileBackgroundWorkIsPaused(t *testing.T) {
	t.Parallel()
	var held atomic.Bool
	held.Store(true)
	f := newFakeCopies(t, nil, held.Load)
	svc := &Data{Base: &base.Base{}, Copies: f.Copies}
	f.RunNow()
	f.Start()
	copiesSay(t, svc, func(st api.LibraryCopies) bool { return st.Paused })
	select {
	case <-f.checked:
		t.Fatal("the copy ran while paused")
	case <-time.After(200 * time.Millisecond):
	}
	held.Store(false)
	received(t, f.made, "the copy once let go")
}

// A restore is written for the next start only of a copy beside
// library.db; the list holds every kind, newest first; cancel clears it.
func TestARestoreIsWrittenForTheNextStart(t *testing.T) {
	t.Parallel()
	f := newFakeCopies(t, nil, nil)
	svc := &Data{Base: &base.Base{}, Copies: f.Copies}
	older := dbcopy.Name(f.path, dbcopy.Update, time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC))
	newer := dbcopy.Name(f.path, dbcopy.Scheduled, time.Date(2026, 12, 3, 9, 12, 0, 0, time.UTC))
	dbOK(t, os.WriteFile(older, []byte("u"), 0o644))
	dbOK(t, os.WriteFile(newer, []byte("s"), 0o644))
	all, err := svc.CopyList()
	if err != nil || len(all) != 2 || all[0].Path != newer || all[1].Kind != api.CopyBeforeUpdate {
		t.Fatalf("list %+v, %v", all, err)
	}
	for _, bad := range []string{f.path, filepath.Join(t.TempDir(), filepath.Base(newer))} {
		if err := svc.RestoreAtNextStart(bad, false); reason(err) != api.ReasonNoSuchCopy {
			t.Errorf("%s was taken: %v", bad, err)
		}
	}
	dbOK(t, svc.RestoreAtNextStart(older, false))
	if st, _ := svc.LibraryCopies(); st.Pending.Path != older || st.Pending.Kind != api.CopyBeforeUpdate {
		t.Errorf("pending %+v", st.Pending)
	}
	if p, _ := dbcopy.ReadPending(filepath.Dir(f.path)); p.Path != older {
		t.Errorf("the record holds %+v", p)
	}
	dbOK(t, svc.CancelRestore())
	if st, _ := svc.LibraryCopies(); st.Pending.Path != "" {
		t.Errorf("cancelled, still %+v", st.Pending)
	}
}

func dbOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// TestEveryCallsNothingOnceStopped: the progress of a copy or a check is
// never set after its stop has returned, so a late tick cannot write over
// the state the run left. The ticks run on the clock of a bubble
// (testing/synctest).
func TestEveryCallsNothingOnceStopped(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int64
		stop := every(time.Millisecond, func() {
			time.Sleep(2 * time.Millisecond)
			calls.Add(1)
		})
		for calls.Load() == 0 {
			time.Sleep(time.Millisecond)
		}
		stop()
		after := calls.Load()
		time.Sleep(20 * time.Millisecond)
		if got := calls.Load(); got != after {
			t.Errorf("%d calls after stop returned", got-after)
		}
	})
}
