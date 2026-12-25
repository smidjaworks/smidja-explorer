package transfer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/platform/platformtest"
)

// Every file lands under a part name and takes its own only once whole, so
// the app stopped midway leaves no file cut short under the name it goes
// to (phase 4c, failure paths).

// errKilled stands for the app stopped at that point: nothing after it runs.
var errKilled = errors.New("the app was stopped here")

// hooked is the fake disk with a hook after each copy and before each
// rename, recording the copies, moves and renames in order.
type hooked struct {
	*platformtest.Fake
	cut    bool                        // a copy stops halfway, its half written, as when the app is stopped
	copied func(to string) error       // after a copy landed at to
	rename func(from, to string) error // before a rename; an error refuses it
	during func(from string)           // inside a copy or a move, before its progress is told
	listed func(dir string)            // before a folder is listed
	stays  error                       // a move copies the file whole and leaves the source, for this reason
	calls  []string                    // "copy", "move", "rename" with the names, in order
}

// heard is progress with during told first.
func (h *hooked) heard(from string, progress func(int64) bool) func(int64) bool {
	if h.during == nil {
		return progress
	}
	return func(done int64) bool {
		h.during(from)
		return progress == nil || progress(done)
	}
}

func (h *hooked) CopyFile(ctx context.Context, from, to string, progress func(int64) bool) error {
	h.record("copy", from, to)
	if h.cut {
		body, err := os.ReadFile(from)
		if err == nil {
			err = os.WriteFile(to, body[:len(body)/2], 0o600)
		}
		return errors.Join(errKilled, err)
	}
	if err := h.Fake.CopyFile(ctx, from, to, h.heard(from, progress)); err != nil || h.copied == nil {
		return err
	}
	return h.copied(to)
}

func (h *hooked) MoveFile(ctx context.Context, from, to string, progress func(int64) bool) error {
	h.record("move", from, to)
	if h.stays != nil {
		return errors.Join(h.Fake.CopyFile(ctx, from, to, progress), c.ErrSourceStayed, h.stays)
	}
	if told := h.heard(from, progress); h.during != nil && !told(1) {
		return c.ErrCancelled
	}
	return h.Fake.MoveFile(ctx, from, to, progress)
}

func (h *hooked) List(ctx context.Context, dir string) ([]c.Entry, error) {
	if h.listed != nil {
		h.listed(dir)
	}
	return h.Fake.List(ctx, dir)
}

func (h *hooked) record(op, from, to string) {
	h.calls = append(h.calls, op+" "+filepath.Base(from)+" "+filepath.Base(to))
}

func (h *hooked) Rename(ctx context.Context, from, to string) error {
	h.record("rename", from, to)
	if h.rename != nil {
		if err := h.rename(from, to); err != nil {
			return err
		}
	}
	return h.Fake.Rename(ctx, from, to)
}

// over makes the rig's engine one on its disk with the hooks of h.
func (r *rig) over(h *hooked) *Engine {
	h.Fake = r.disk
	r.e = New(h, c.NewRun(time.Now()), r.lib, func(State) {})
	r.t.Cleanup(r.e.Close)
	return r.e
}

// A copy stopped while it writes, or once written and before its rename,
// leaves nothing under the name it goes to.
func TestACopyStoppedMidwayLeavesNoFileUnderItsName(t *testing.T) {
	t.Parallel()
	for _, at := range []string{"writing", "before the rename"} {
		t.Run(at, func(t *testing.T) {
			r := newRig(t)
			a := r.put(filepath.Join(r.src, "a.png"), "a whole picture")
			h := &hooked{cut: at == "writing"}
			if !h.cut {
				h.rename = func(string, string) error { return errKilled }
			}
			e := r.over(h)
			r.wait(e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest}), ended)
			if _, err := os.Stat(filepath.Join(r.dest, "a.png")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("a file under its own name: %v; %s", err, names(t, r.dest))
			}
			if got := names(t, r.dest); got != "a.png"+partSuffix {
				t.Errorf("the destination holds %q, want only the part", got)
			}
		})
	}
}

// A copy writes to its part name and renames it at the end; the file log
// has the two changes.
func TestACopyLandsUnderAPartNameFirst(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	h := &hooked{}
	e := r.over(h)
	s := r.wait(e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest}), ended)
	want := "copy a.png a.png" + partSuffix + "|rename a.png" + partSuffix + " a.png"
	if got := strings.Join(h.calls, "|"); got != want || s.Done != 1 {
		t.Fatalf("calls %q, want %q; %+v", got, want, s)
	}
	if r.read(filepath.Join(r.dest, "a.png")) != "a" || r.read(a) != "a" {
		t.Errorf("after the copy: %s", names(t, r.dest))
	}
}

// A move on one drive is one rename; to another drive it moves to the part
// name and renames it, and the row follows to the final name.
func TestAMoveToAnotherDriveLandsUnderAPartNameFirst(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	b := r.put(filepath.Join(r.src, "b.png"), "b")
	h := &hooked{rename: func(from, _ string) error {
		if filepath.Base(from) == "b.png" {
			return c.ErrOtherDrive
		}
		return nil
	}}
	e := r.over(h)
	s := r.wait(e.Start(Request{Op: Move, Sources: []string{a, b}, Dest: r.dest}), ended)
	want := "rename a.png a.png|rename b.png b.png|move b.png b.png" + partSuffix + "|rename b.png" + partSuffix + " b.png"
	if got := strings.Join(h.calls, "|"); got != want || s.Done != 2 {
		t.Fatalf("calls %q, want %q; %+v", got, want, s)
	}
	if names(t, r.dest) != "a.png b.png" || names(t, r.src) != "" {
		t.Errorf("after the move: %q, left %q", names(t, r.dest), names(t, r.src))
	}
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	if len(r.lib.moved) != 2 || r.lib.moved[1] != [2]string{b, filepath.Join(r.dest, "b.png")} {
		t.Errorf("the rows followed %v", r.lib.moved)
	}
}

// A part a stopped transfer left is never removed: the next copy of the
// same name arrives beside it.
func TestAPartLeftBeforeIsKept(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	left := r.put(filepath.Join(r.dest, "a.png"+partSuffix), "a cut")
	id := r.e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest})
	if s := r.wait(id, ended); s.Done != 1 {
		t.Fatalf("after the copy: %+v", s)
	}
	if r.read(left) != "a cut" || r.read(filepath.Join(r.dest, "a.png")) != "a" {
		t.Errorf("the part left %q, the copy %q", r.read(left), r.read(filepath.Join(r.dest, "a.png")))
	}
	if got := names(t, r.dest); got != "a.png a.png"+partSuffix {
		t.Errorf("the destination holds %q", got)
	}
}

// A name taken while the file was written is not replaced: the file takes
// a free name beside it.
func TestANameTakenMeanwhileIsKept(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	there := filepath.Join(r.dest, "a.png")
	h := &hooked{copied: func(string) error { return os.WriteFile(there, []byte("someone's"), 0o600) }}
	e := r.over(h)
	s := r.wait(e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest}), ended)
	if s.Done != 1 || s.Renamed != 1 || r.read(there) != "someone's" || r.read(filepath.Join(r.dest, "a (2).png")) != "a" {
		t.Fatalf("after the copy: %+v; %s", s, names(t, r.dest))
	}
}
