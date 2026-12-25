package transfer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

func (r *rig) allowReplace() {
	r.lib.mu.Lock()
	r.lib.replace = true
	r.lib.mu.Unlock()
}

// A second click on the question, or a retry of the call, must not answer
// the clash after it: that one would go unseen, and Replace would send a
// file the owner never saw to the recycle bin.
func TestAnAnswerAppliesOnlyToItsClash(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.allowReplace()
	a := r.put(filepath.Join(r.src, "a.png"), "new a")
	b := r.put(filepath.Join(r.src, "b.png"), "new b")
	r.put(filepath.Join(r.dest, "a.png"), "old a")
	r.put(filepath.Join(r.dest, "b.png"), "old b")
	id := r.e.Start(Request{Op: Copy, Sources: []string{a, b}, Dest: r.dest})
	first := r.wait(id, asking).Clash.Seq
	testkit.Must(t, r.e.Answer(context.Background(), id, first, Skip, false))
	if err := r.e.Answer(context.Background(), id, first, Replace, false); !errors.Is(err, ErrNotAsking) {
		t.Fatalf("the same answer again: %v", err)
	}
	s := r.wait(id, func(s State) bool { return asking(s) && s.Clash.Seq != first })
	if err := r.e.Answer(context.Background(), id, first, Replace, false); !errors.Is(err, ErrNotAsking) {
		t.Fatalf("the first clash's answer, given to the second: %v", err)
	}
	testkit.Must(t, r.e.Answer(context.Background(), id, s.Clash.Seq, Skip, false))
	s = r.wait(id, ended)
	if s.Skipped != 2 || len(r.lib.replaced) != 0 || r.read(filepath.Join(r.dest, "b.png")) != "old b" {
		t.Fatalf("after two skips: %+v, replaced %v", s, r.lib.replaced)
	}
}

// A file that failed deep in a copied folder goes back to where it was to
// go when tried again, not into the top of the destination.
func TestRetryKeepsTheFolderTree(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set := filepath.Join(r.src, "A")
	r.put(filepath.Join(set, "ok.jpg"), "ok")
	r.put(filepath.Join(set, "s", "t", "f.jpg"), "f")
	r.disk.FailCopy = map[string]error{"f.jpg": c.ErrInUse}
	id := r.e.Start(Request{Op: Copy, Sources: []string{set}, Dest: r.dest})
	if s := r.wait(id, ended); len(s.Failed) != 1 {
		t.Fatalf("after the copy: %+v", s)
	}
	r.disk.FailCopy = nil
	again, err := r.e.Retry(id)
	testkit.Must(t, err)
	if s := r.wait(again, ended); s.Done != 1 || len(s.Failed) != 0 {
		t.Fatalf("after trying again: %+v", s)
	}
	if got := names(t, r.dest); got != "A A/ok.jpg A/s A/s/t A/s/t/f.jpg" {
		t.Errorf("dest holds %s", got)
	}
}

// A folder that failed is tried again whole; the files below it that
// failed with it are not tried a second time on their own.
func TestRetryOfAFolderTakesWhatFailedBelowIt(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	failed := []Failure{
		{Path: `C:\a\set`, To: `D:\x\set`, Code: CodeDenied},
		{Path: `C:\a\set\f.jpg`, To: `D:\x\set\f.jpg`, Code: CodeGone},
		{Path: `C:\a\g.jpg`, To: `D:\x\g.jpg`, Code: CodeInUse},
		{Path: `C:\a`, Code: CodeIntoItself},
	}
	r := Request{Op: Copy, Dest: `D:\x`}
	planRetry(&r, failed)
	if !slices.Equal(r.Sources, []string{`C:\a\set`, `C:\a\g.jpg`}) || !slices.Equal(r.To, []string{`D:\x\set`, `D:\x\g.jpg`}) {
		t.Errorf("retry of %v: %+v", failed, r)
	}
}

// Thousands that failed at once, as on a drive pulled out, are planned by
// their paths, not each against every other.
func TestRetryPlansThousandsThatFailed(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	set := filepath.Join(root, "set")
	failed := []Failure{{Path: set, To: "set", Code: CodeGone}}
	taken := []Taken{{From: root}, {From: set}, {From: filepath.Join(root, "other")}, {From: root}}
	for i := range 20_000 {
		name := strconv.Itoa(i) + ".jpg"
		failed = append(failed, Failure{Path: filepath.Join(set, "deep", name), Code: CodeGone}, Failure{Path: filepath.Join(root, name), Code: CodeGone})
	}
	var r Request
	planRetry(&r, failed)
	if len(r.Sources) != 20_001 || r.Sources[0] != set || r.Sources[1] != filepath.Join(root, "0.jpg") {
		t.Errorf("%d sources, from %v", len(r.Sources), r.Sources[:min(2, len(r.Sources))])
	}
	if got := takenAbove(taken, r.Sources); !slices.Equal(got, taken[:2]) {
		t.Errorf("taken again: %+v", got)
	}
}

// Replace keeps the file there until the arriving one is whole: a copy
// that fails leaves the old file at its name, out of the recycle bin.
func TestReplaceKeepsTheOldFileWhenTheCopyFails(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.allowReplace()
	a := r.put(filepath.Join(r.src, "a.png"), "new")
	r.put(filepath.Join(r.dest, "a.png"), "old")
	r.disk.FailCopy = map[string]error{"a.png": c.ErrDiskFull}
	id := r.e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest})
	r.wait(id, asking)
	testkit.Must(t, r.e.Answer(context.Background(), id, r.seq(id), Replace, false))
	s := r.wait(id, ended)
	if len(s.Failed) != 1 || s.Failed[0].Code != CodeDiskFull || r.read(filepath.Join(r.dest, "a.png")) != "old" {
		t.Fatalf("after a failed replace: %+v", s)
	}
	if len(r.lib.replaced) != 0 || names(t, r.dest) != "a.png" {
		t.Errorf("replaced %v; dest holds %s", r.lib.replaced, names(t, r.dest))
	}
}

// When the recycle bin refuses the file there, the arriving file goes back:
// a moved one to where it was, a copy to the bin.
func TestReplaceTheBinRefusesUndoesTheArrival(t *testing.T) {
	t.Parallel()
	for _, op := range []Op{Move, Copy} {
		t.Run(string(op), func(t *testing.T) {
			r := newRig(t)
			r.allowReplace()
			r.lib.refuse = map[string]bool{"a.png": true}
			a := r.put(filepath.Join(r.src, "a.png"), "new")
			r.put(filepath.Join(r.dest, "a.png"), "old")
			id := r.e.Start(Request{Op: op, Sources: []string{a}, Dest: r.dest})
			r.wait(id, asking)
			testkit.Must(t, r.e.Answer(context.Background(), id, r.seq(id), Replace, false))
			s := r.wait(id, ended)
			if len(s.Failed) != 1 || s.Failed[0].Code != CodeNotRecycled || s.Done != 0 {
				t.Fatalf("after the refusal: %+v", s)
			}
			if names(t, r.dest) != "a.png" || r.read(filepath.Join(r.dest, "a.png")) != "old" || r.read(a) != "new" {
				t.Errorf("dest holds %s; the source %q", names(t, r.dest), r.read(a))
			}
			if len(r.lib.moved) != 0 {
				t.Errorf("the library was told of a move: %v", r.lib.moved)
			}
		})
	}
}

// A moved file that cannot go back when the recycle bin refuses the one
// there stays at its part, and the library follows it to where it is.
func TestAMoveThatCannotGoBackIsFollowedToItsPart(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.allowReplace()
	r.lib.refuse = map[string]bool{"a.png": true}
	a := r.put(filepath.Join(r.src, "a.png"), "new")
	r.put(filepath.Join(r.dest, "a.png"), "old")
	r.lib.refused = func() { r.put(a, "another file took its place") }
	id := r.e.Start(Request{Op: Move, Sources: []string{a}, Dest: r.dest})
	r.wait(id, asking)
	testkit.Must(t, r.e.Answer(context.Background(), id, r.seq(id), Replace, false))
	s := r.wait(id, ended)
	if len(s.Failed) != 1 || s.Failed[0].Code != CodeNotRecycled {
		t.Fatalf("after the refusal: %+v", s)
	}
	if len(r.lib.moved) != 1 || r.lib.moved[0][0] != a || r.read(r.lib.moved[0][1]) != "new" {
		t.Errorf("the library was told %v; want the file followed to its part", r.lib.moved)
	}
}

// A source folder whose folder at the destination could not be made, as a
// file took its name since the move was planned, keeps its place, empty or
// not.
func TestAMoveKeepsAFolderItCouldNotMake(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set := filepath.Join(r.src, "set")
	r.put(filepath.Join(set, "b.png"), "b")
	testkit.Must(t, os.MkdirAll(filepath.Join(set, "empty"), 0o755))
	testkit.Must(t, os.MkdirAll(filepath.Join(r.dest, "set"), 0o755))
	at := filepath.Join(r.dest, "set", "empty")
	r.e = New(&fileFirst{Files: r.disk, at: at}, c.NewRun(time.Now()), r.lib, func(State) {})
	t.Cleanup(r.e.Close)
	id := r.e.Start(Request{Op: Move, Sources: []string{set}, Dest: r.dest})
	s := r.wait(id, ended)
	if s.Done != 1 || len(s.Failed) != 1 || s.Failed[0].Code != CodeTaken {
		t.Fatalf("after the move: %+v", s)
	}
	if !exists(filepath.Join(set, "empty")) {
		t.Errorf("the folder that was not made was removed; the source holds %s", names(t, r.src))
	}
}

// fileFirst puts a file at at just before the app makes a folder there.
type fileFirst struct {
	c.Files
	at string
}

func (f *fileFirst) MakeDir(ctx context.Context, path string) error {
	if path == f.at {
		if err := os.WriteFile(path, []byte("a file where the folder goes"), 0o600); err != nil {
			return err
		}
	}
	return f.Files.MakeDir(ctx, path)
}

// A folder inside a moved one takes a free name beside a file that was
// there with its name, and the file is left as it was.
func TestAFolderInsideTakesAFreeNameBesideAFile(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set := filepath.Join(r.src, "set")
	r.put(filepath.Join(set, "x", "b.png"), "b")
	there := r.put(filepath.Join(r.dest, "set", "x"), "a file")
	s := r.wait(r.e.Start(Request{Op: Move, Sources: []string{set}, Dest: r.dest}), ended)
	if s.Done != 1 || len(s.Failed) != 0 || r.read(there) != "a file" || r.read(filepath.Join(r.dest, "set", "x (2)", "b.png")) != "b" {
		t.Errorf("dest holds %s: %+v", names(t, r.dest), s)
	}
	if got := names(t, r.src); got != "" {
		t.Errorf("the source holds %s", got)
	}
}

// A transfer cancelled while it waits plans nothing and lists nothing.
func TestACancelledWaitingTransferDoesNothing(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "new")
	r.put(filepath.Join(r.dest, "a.png"), "old")
	other := filepath.Join(r.root, "other")
	testkit.Must(t, os.MkdirAll(other, 0o755))
	first := r.e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest})
	r.wait(first, asking)
	second := r.e.Start(Request{Op: Copy, Sources: []string{a}, Dest: other})
	testkit.Must(t, r.e.Cancel(second))
	testkit.Must(t, r.e.Answer(context.Background(), first, r.seq(first), Skip, false))
	s := r.wait(second, ended)
	r.wait(first, ended)
	if s.Phase != Cancelled || s.Files != 0 || exists(filepath.Join(other, "a.png")) {
		t.Fatalf("the cancelled one: %+v", s)
	}
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	if slices.Contains(r.lib.landed, other) {
		t.Errorf("the cancelled one was listed: %v", r.lib.landed)
	}
}

// A transfer cancelled while it lists its folders ends there: the rest is
// not listed, nothing lands, and the library is told as of one that never
// started. One in the listing a move to another drive needs stops there too.
func TestCancelledWhileListingEndsTheListing(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		op   Op
		at   int // the listing of the folder Cancel comes in: a move to another drive lists it twice
	}{{"copy", Copy, 1}, {"move", Move, 1}, {"move to another drive", Move, 2}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			set := filepath.Join(r.src, "set")
			first, last := r.put(filepath.Join(set, "a", "a.png"), "a"), filepath.Join(set, "b")
			r.put(filepath.Join(last, "b.png"), "b")
			lists := map[string]int{}
			h := &hooked{rename: otherDrive}
			h.listed = func(dir string) {
				if lists[dir]++; dir == set && lists[dir] == tc.at {
					_ = r.e.Cancel(1)
				}
			}
			e := r.over(h)
			s := r.wait(e.Start(Request{Op: tc.op, Sources: []string{set}, Dest: r.dest}), ended)
			if s.Phase != Cancelled || s.Done != 0 || len(s.Failed) != 0 || names(t, r.dest) != "" || !exists(first) {
				t.Errorf("after the cancel: %+v; dest holds %s", s, names(t, r.dest))
			}
			if lists[last] != tc.at-1 {
				t.Errorf("the folder after the cancel was listed %d times, want %d", lists[last], tc.at-1)
			}
			r.lib.mu.Lock()
			defer r.lib.mu.Unlock()
			if len(r.lib.ended) != 1 || r.lib.ended[0].done != 0 || r.lib.ended[0].failed {
				t.Errorf("the library was told %+v", r.lib.ended)
			}
			if tc.at == 1 && len(r.lib.landed) != 0 {
				t.Errorf("one that never started was listed: %v", r.lib.landed)
			}
		})
	}
}

// Closing the engine stops the transfer, and what landed is still listed.
func TestCloseStillListsWhatLanded(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "new")
	r.put(filepath.Join(r.dest, "a.png"), "old")
	id := r.e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest})
	r.wait(id, asking)
	r.e.Close()
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	if len(r.lib.landErrs) != 1 || r.lib.landErrs[0] != nil {
		t.Errorf("Landed was called with %v, want one call that may list", r.lib.landErrs)
	}
}

// A folder reached through a link to a folder below it is the folder
// itself: copying into it is into itself.
func TestIntoItselfThroughALink(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set := filepath.Join(r.src, "set")
	r.put(filepath.Join(set, "b.png"), "b")
	link := filepath.Join(r.root, "link")
	if err := os.Symlink(set, link); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	id := r.e.Start(Request{Op: Copy, Sources: []string{r.src}, Dest: link})
	s := r.wait(id, ended)
	if len(s.Failed) != 1 || s.Failed[0].Code != CodeIntoItself || s.Done != 0 {
		t.Fatalf("into itself through a link: %+v", s)
	}
}

// A move the disk refuses leaves the library as it was.
func TestAFailedMoveIsNotFollowed(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	r.disk.FailCopy = map[string]error{"a.png": c.ErrDenied}
	id := r.e.Start(Request{Op: Move, Sources: []string{a}, Dest: r.dest})
	s := r.wait(id, ended)
	if len(s.Failed) != 1 || r.read(a) != "a" {
		t.Fatalf("after the move: %+v", s)
	}
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	if len(r.lib.moved) != 0 {
		t.Errorf("the library followed a move that failed: %v", r.lib.moved)
	}
}
