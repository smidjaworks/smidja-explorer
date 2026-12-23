package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/instance"
	"reflib/internal/library/memlib"
	"reflib/internal/mcp"
	"reflib/internal/shape"
	"reflib/internal/sqlitedb/dbcopy"
)

// restoreRig is the command line over a library.db with two scheduled
// copies made within a minute and one made before an update.
type restoreRig struct {
	cl                      *CommandLine
	dir                     string
	update, earlier, latest string // the copies' files
	evs                     *events
}

func newRestoreRig(t *testing.T) *restoreRig {
	t.Helper()
	k := newBareCore(t)
	r := &restoreRig{cl: NewCommandLine(k), dir: t.TempDir(), evs: &events{}}
	path := filepath.Join(r.dir, "library.db")
	at := time.Date(2026, 12, 3, 9, 12, 10, 0, time.Local)
	r.update = dbcopy.Name(path, dbcopy.Update, at.AddDate(0, 0, -2))
	r.earlier = dbcopy.Name(path, dbcopy.Scheduled, at)
	r.latest = dbcopy.Name(path, dbcopy.Scheduled, at.Add(30*time.Second))
	for _, p := range []string{path, r.update, r.earlier, r.latest} {
		must(t, os.WriteFile(p, []byte("db"), 0o644))
	}
	noCopy := func(context.Context, int) (string, error) { return "", nil }
	k.Copies = datafolder.NewCopies(memlib.New(), path, noCopy, func(context.Context) error { return nil }, nil)
	k.Copies.Emit = r.evs.Add
	return r
}

// waits fails unless the restore of the copy waits for the next start: in
// the record the start reads, and in what the settings show; "" for none.
func (r *restoreRig) waits(t *testing.T, what, want string) {
	t.Helper()
	p, err := dbcopy.ReadPending(r.dir)
	must(t, err)
	st, err := r.cl.a.k.Copies.Status(tctx)
	must(t, err)
	if p.Path != want || st.Pending.Path != want {
		t.Errorf("%s: %q waits, the settings show %q, want %q", what, p.Path, st.Pending.Path, want)
	}
}

// smidja restore with the app running lists the copies newest first, sets
// the one named by its time or its file for the next start, or cancels
// that, and the window is told each time (board 122). The library itself
// is not touched.
func TestSmidjaRestoreSetsAndCancelsTheRestoreInTheApp(t *testing.T) {
	t.Parallel()
	r := newRestoreRig(t)
	got := runCmd[shape.Copies](t, r.cl, instance.Request{Command: instance.CmdRestore})
	if len(got.Copies) != 3 || got.Copies[0].FullPath != r.latest || got.Copies[2].Kind != dbcopy.Update || got.Pending != nil {
		t.Fatalf("listed %+v", got)
	}
	r.waits(t, "listed only", "")
	if n := r.evs.Count(api.EvLibraryCopies); n != 0 {
		t.Errorf("a list told the window %d times", n)
	}
	for i, tc := range []struct {
		what string
		req  instance.Request
		want string
	}{
		{"by its time to the second", instance.Request{Query: "2026-12-03T09:12:10"}, r.earlier},
		{"by its file", instance.Request{Query: filepath.Base(r.latest)}, r.latest},
		{"by its time to the minute", instance.Request{Query: "2026-12-01 09:12"}, r.update},
		{"cancelled", instance.Request{Cancel: true}, ""},
	} {
		tc.req.Command = instance.CmdRestore
		got := runCmd[shape.Copies](t, r.cl, tc.req)
		if named := got.Pending != nil; named != (tc.want != "") || named && got.Pending.FullPath != tc.want {
			t.Errorf("%s: answered %+v", tc.what, got.Pending)
		}
		r.waits(t, tc.what, tc.want)
		if n := r.evs.Count(api.EvLibraryCopies); n != i+1 {
			t.Errorf("%s: the window was told %d times, want %d", tc.what, n, i+1)
		}
	}
	if body, err := os.ReadFile(filepath.Join(r.dir, "library.db")); err != nil || string(body) != "db" {
		t.Errorf("the library holds %q, %v", body, err)
	}
}

// A name that is no copy, or that several copies answer to, is refused
// with the name asked for, and the restore that waits stays.
func TestSmidjaRestoreRefusesWhatNamesNoOneCopy(t *testing.T) {
	t.Parallel()
	r := newRestoreRig(t)
	runCmd[shape.Copies](t, r.cl, instance.Request{Command: instance.CmdRestore, Query: filepath.Base(r.update)})
	for _, named := range []string{"2026-11-01T00:00", "library.db", "2026-12-03T09:12"} {
		_, err := r.cl.Run(tctx, instance.Request{Command: instance.CmdRestore, Query: named})
		if e := mcp.ErrorOf(err); e.Code != mcp.CodeNotFound || e.Name != named {
			t.Errorf("%s: %v", named, err)
		}
		r.waits(t, named, r.update)
	}
}

// Before the app has its copies, as in a start that is not done, the
// command is refused.
func TestSmidjaRestoreNeedsTheCopies(t *testing.T) {
	t.Parallel()
	if _, err := NewCommandLine(newBareCore(t)).Run(tctx, instance.Request{Command: instance.CmdRestore}); code(err) != api.APIUnavailable {
		t.Errorf("without the copies: %v", err)
	}
}
