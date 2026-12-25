package transfer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// Moves to another drive, which go file by file and under a part name, and
// what the library is told while the app closes.

// otherDrive refuses each rename into another folder, as when every folder
// were a drive of its own.
func otherDrive(from, to string) error {
	if filepath.Dir(from) != filepath.Dir(to) {
		return c.ErrOtherDrive
	}
	return nil
}

// A whole folder goes to another drive file by file: each folder made there
// is told before its files, the sidecar goes too, and the emptied folders go.
func TestAWholeFolderToAnotherDrive(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set, there := filepath.Join(r.src, "set"), filepath.Join(r.dest, "set")
	r.put(filepath.Join(set, "a.png"), "aa")
	r.put(filepath.Join(set, "a.png.reflib.json"), "{}")
	r.put(filepath.Join(set, "deep", "b.png"), "b")
	e := r.over(&hooked{rename: otherDrive})
	s := r.wait(e.Start(Request{Op: Move, Sources: []string{set}, Dest: r.dest}), ended)
	if s.Phase != Finished || s.Done != 3 || s.FilesDone != s.Files || s.BytesDone != s.Bytes || len(s.Failed) != 0 {
		t.Fatalf("after the move: %+v", s)
	}
	if got := names(t, r.dest); got != "set set/a.png set/a.png.reflib.json set/deep set/deep/b.png" || names(t, r.src) != "" {
		t.Errorf("dest holds %s, the source %s", got, names(t, r.src))
	}
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	deep := filepath.Join(set, "deep")
	if want := []dirMade{{set, there, true}, {deep, filepath.Join(there, "deep"), true}}; !slices.Equal(r.lib.made, want) {
		t.Errorf("told of the folders %+v, want %+v", r.lib.made, want)
	}
	if !slices.Equal(r.lib.tidied, []string{deep, set}) || len(r.lib.moved) != 3 || len(r.lib.dirs) != 0 {
		t.Errorf("tidied %v, files followed %v, folders %v", r.lib.tidied, r.lib.moved, r.lib.dirs)
	}
}

// A folder merged into one that was there is told as not made.
func TestAMergedFolderIsToldAsThere(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set, there := filepath.Join(r.src, "set"), filepath.Join(r.dest, "set")
	r.put(filepath.Join(set, "a.png"), "a")
	r.put(filepath.Join(there, "b.png"), "b")
	r.wait(r.e.Start(Request{Op: Move, Sources: []string{set}, Dest: r.dest}), ended)
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	if !slices.Equal(r.lib.made, []dirMade{{set, there, false}}) {
		t.Errorf("told of the folders %+v", r.lib.made)
	}
}

// Trying again tells of the folders above what failed, parents first, as
// there, and so does trying that again; a folder with nothing left is not
// told of. The copy a move left is told of too.
func TestTryingAgainTellsOfTheFoldersAbove(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set, there := filepath.Join(r.src, "set"), filepath.Join(r.dest, "set")
	r.put(filepath.Join(set, "gone", "a.png"), "a")
	b := r.put(filepath.Join(set, "deep", "b.png"), "b")
	r.put(filepath.Join(there, "c.png"), "c")
	r.disk.FailCopy = map[string]error{"b.png": c.ErrInUse}
	id := r.e.Start(Request{Op: Move, Sources: []string{set}, Dest: r.dest})
	r.wait(id, ended)
	want := []dirMade{{set, there, false}, {filepath.Join(set, "deep"), filepath.Join(there, "deep"), false}}
	for n := range 2 {
		r.lib.mu.Lock()
		r.lib.made = nil
		r.lib.mu.Unlock()
		again, err := r.e.Retry(id)
		testkit.Must(t, err)
		r.wait(again, ended)
		r.lib.mu.Lock()
		if !slices.Equal(r.lib.made, want) {
			t.Errorf("try %d told of %+v, want %+v", n+1, r.lib.made, want)
		}
		r.lib.mu.Unlock()
		id = again
	}
	r.disk.FailCopy = nil
	r.disk.SourceStays = map[string]error{"b.png": c.ErrDenied}
	again, err := r.e.Retry(id)
	testkit.Must(t, err)
	r.wait(again, ended)
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	if !slices.Equal(r.lib.copies, [][2]string{{b, filepath.Join(there, "deep", "b.png")}}) {
		t.Errorf("told of the copies %v", r.lib.copies)
	}
}

// What goes with a file and could not be taken from where it was is told of
// as a copy too.
func TestAFollowerThatStaysIsToldAsACopy(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	film := r.put(filepath.Join(r.src, "film.mp4"), "film")
	en := r.put(filepath.Join(r.src, "film.en.srt"), "en")
	r.group(film, en)
	r.disk.SourceStays = map[string]error{"film.en.srt": c.ErrDenied}
	r.wait(r.e.Start(Request{Op: Move, Sources: []string{film}, Dest: r.dest}), ended)
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	if !slices.Equal(r.lib.copies, [][2]string{{en, filepath.Join(r.dest, "film.en.srt")}}) || len(r.lib.moved) != 1 {
		t.Errorf("told of the copies %v, the files followed %v", r.lib.copies, r.lib.moved)
	}
}

// Stopped from inside a file's progress, a copy and a move to another drive
// leave the file where it was, nothing at the destination, and list nothing
// as failed.
func TestStoppedInsideAFile(t *testing.T) {
	t.Parallel()
	for _, op := range []Op{Copy, Move} {
		t.Run(string(op), func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			a := r.put(filepath.Join(r.src, "a.png"), "a whole picture")
			h := &hooked{rename: otherDrive}
			h.during = func(string) { _ = r.e.Cancel(1) }
			e := r.over(h)
			s := r.wait(e.Start(Request{Op: op, Sources: []string{a}, Dest: r.dest}), ended)
			if s.Phase != Cancelled || len(s.Failed) != 0 || s.Done != 0 {
				t.Errorf("after the stop: %+v", s)
			}
			if names(t, r.dest) != "" || r.read(a) != "a whole picture" {
				t.Errorf("dest holds %s, the source %q", names(t, r.dest), r.read(a))
			}
			r.lib.mu.Lock()
			defer r.lib.mu.Unlock()
			if len(r.lib.moved) != 0 || len(r.lib.ended) != 1 || r.lib.ended[0].done != 0 {
				t.Errorf("the library was told of %v, ended %+v", r.lib.moved, r.lib.ended)
			}
		})
	}
}

// A move that could not take the source leaves a whole copy under its own
// name, not a part's, and lists the file; trying again asks instead of
// writing another.
func TestASourceThatStaysLeavesAWholeCopyOnce(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "aa")
	r.put(a+".reflib.json", "{}")
	e := r.over(&hooked{rename: otherDrive, stays: c.ErrDenied})
	id := e.Start(Request{Op: Move, Sources: []string{a}, Dest: r.dest})
	s := r.wait(id, ended)
	if s.Done != 0 || len(s.Failed) != 1 || s.Failed[0].Path != a || s.Failed[0].Code != CodeDenied || s.BytesDone != s.Bytes {
		t.Fatalf("after the move: %+v", s)
	}
	if names(t, r.dest) != "a.png" || names(t, r.src) != "a.png a.png.reflib.json" {
		t.Fatalf("dest holds %s, the source %s", names(t, r.dest), names(t, r.src))
	}
	r.lib.mu.Lock()
	if len(r.lib.moved) != 0 || len(r.lib.finished) != 0 {
		t.Errorf("the row followed %v, the step has %v", r.lib.moved, r.lib.finished)
	}
	r.lib.mu.Unlock()
	again, err := e.Retry(id)
	testkit.Must(t, err)
	r.wait(again, asking)
	testkit.Must(t, e.Answer(context.Background(), again, r.seq(again), Skip, false))
	r.wait(again, ended)
	if got := names(t, r.dest); got != "a.png" {
		t.Errorf("tried again, dest holds %s", got)
	}
}

// A move whose source was said to have stayed, and is not seen any more when
// the file there refuses to go: the copy may be the only one left, so it
// stays at its part and never goes to the recycle bin.
func TestACopyWhoseSourceIsGoneIsNotTakenBack(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "new")
	there := r.put(filepath.Join(r.dest, "a.png"), "old")
	r.lib.mu.Lock()
	r.lib.replace, r.lib.refuse = true, map[string]bool{"a.png": true}
	r.lib.refused = func() { testkit.Must(t, os.Rename(a, filepath.Join(t.TempDir(), "a.png"))) }
	r.lib.mu.Unlock()
	e := r.over(&hooked{rename: otherDrive, stays: c.ErrDenied})
	id := e.Start(Request{Op: Move, Sources: []string{a}, Dest: r.dest})
	r.wait(id, asking)
	testkit.Must(t, e.Answer(context.Background(), id, r.seq(id), Replace, false))
	s := r.wait(id, ended)
	if len(s.Failed) != 1 || s.Failed[0].Code != CodeNotRecycled {
		t.Errorf("after the move: %+v", s)
	}
	if r.read(there) != "old" || r.read(there+partSuffix) != "new" {
		t.Errorf("dest holds %s", names(t, r.dest))
	}
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	if len(r.lib.replaced) != 0 {
		t.Errorf("went to the recycle bin: %v", r.lib.replaced)
	}
}

// What goes with a file is written under a part name too, and its bytes
// count.
func TestAFollowerLandsUnderAPartNameFirst(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	r.put(a+".reflib.json", "{}")
	h := &hooked{}
	e := r.over(h)
	s := r.wait(e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest}), ended)
	want := "copy a.png a.png" + partSuffix + "|rename a.png" + partSuffix + " a.png" +
		"|copy a.png.reflib.json a.png.reflib.json" + partSuffix + "|rename a.png.reflib.json" + partSuffix + " a.png.reflib.json"
	if got := strings.Join(h.calls, "|"); got != want {
		t.Errorf("calls %q, want %q", got, want)
	}
	if s.Files != 1 || s.Bytes != 3 || s.BytesDone != 3 || len(s.Failed) != 0 {
		t.Errorf("after the copy: %+v", s)
	}
}

// Stopped while a part of a group is copied, nothing of it stays, and it is
// not listed as failed.
func TestAFollowerStopsWithItsTransfer(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	film := r.put(filepath.Join(r.src, "film.mp4"), "film")
	en := r.put(filepath.Join(r.src, "film.en.srt"), "en")
	r.group(film, en)
	h := &hooked{during: func(from string) {
		if from == en {
			_ = r.e.Cancel(1)
		}
	}}
	e := r.over(h)
	s := r.wait(e.Start(Request{Op: Copy, Sources: []string{film}, Dest: r.dest}), ended)
	if s.Phase != Cancelled || s.Done != 1 || len(s.Failed) != 0 || names(t, r.dest) != "film.mp4" {
		t.Errorf("after the stop: %+v; dest holds %s", s, names(t, r.dest))
	}
}

// A name of nearly the longest a file may have is copied: its part's name
// is cut to fit.
func TestALongNameIsCopied(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	name := strings.Repeat("a", 246) + ".png"
	a := r.put(filepath.Join(r.src, name), "a")
	s := r.wait(r.e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest}), ended)
	if s.Done != 1 || names(t, r.dest) != name {
		t.Errorf("after the copy: %+v; dest holds %s", s.Failed, names(t, r.dest))
	}
	long := strings.Repeat("\u0159", 125) + ".png"
	part := partBase(long)
	if len(part)+len(" (999)") > maxName || !utf8.ValidString(part) || !strings.HasSuffix(part, partSuffix) {
		t.Errorf("the part of a long name is %q, %d bytes", part, len(part))
	}
	if got := partBase("a.png"); got != "a.png"+partSuffix {
		t.Errorf("the part of a.png is %s", got)
	}
}

// The app closing right as the disk changed does not cancel what the library
// is told of it.
func TestTheLibraryFollowsThoughTheAppCloses(t *testing.T) {
	t.Parallel()
	for _, what := range []string{"a file", "a folder", "a file replaced"} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			a := r.put(filepath.Join(r.src, "set", "a.png"), "new")
			req := Request{Op: Move, Sources: []string{a}, Dest: r.dest}
			h := &hooked{}
			closes := func() { r.e.stop() }
			switch what {
			case "a folder":
				req.Sources = []string{filepath.Dir(a)}
				h.rename = func(string, string) error { closes(); return nil }
			case "a file":
				h.rename = func(string, string) error { closes(); return nil }
			default:
				req.Op = Copy
				r.put(filepath.Join(r.dest, "a.png"), "old")
				r.allowReplace()
				h.copied = func(string) error { closes(); return nil }
			}
			e := r.over(h)
			id := e.Start(req)
			if what == "a file replaced" {
				r.wait(id, asking)
				testkit.Must(t, e.Answer(context.Background(), id, r.seq(id), Replace, false))
			}
			<-e.done
			r.lib.mu.Lock()
			defer r.lib.mu.Unlock()
			if len(r.lib.followErrs) != 1 || errors.Join(r.lib.followErrs...) != nil {
				t.Errorf("the library was told under %v, want one call that is not cancelled", r.lib.followErrs)
			}
			if what == "a file replaced" && r.read(filepath.Join(r.dest, "a.png")) != "new" {
				t.Errorf("dest holds %s", names(t, r.dest))
			}
		})
	}
}

// Trying again keeps what the transfer was for: an undo stays the undo of
// its step, and the answer given ahead holds.
func TestRetryKeepsWhatTheTransferTurns(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	r.disk.FailCopy = map[string]error{"a.png": c.ErrInUse}
	id := r.e.Start(Request{Op: Move, Sources: []string{a}, Dest: r.dest, Undoing: true, Step: 7, Back: true, Ahead: Skip})
	r.wait(id, ended)
	r.disk.FailCopy = nil
	again, err := r.e.Retry(id)
	testkit.Must(t, err)
	r.wait(again, ended)
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	if len(r.lib.ended) != 2 || r.lib.ended[0].done != 0 || !r.lib.ended[0].failed || r.lib.ended[1].done != 1 {
		t.Fatalf("ended %+v", r.lib.ended)
	}
	if got := r.lib.ended[1].r; !got.Undoing || got.Step != 7 || !got.Back || !got.Again || got.Ahead != Skip {
		t.Errorf("tried again as %+v", got)
	}
}
