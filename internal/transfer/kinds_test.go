package transfer

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/testkit"
)

func TestFoldersAreMadeFirstAndEachFileIsToldAsItLands(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "x", "a.png"), "a")
	b := r.put(filepath.Join(r.src, "x", "y", "b.png"), "bb")
	into := filepath.Join(r.dest, "src")
	id := r.e.Start(Request{
		Op: Copy, Sources: []string{a, b}, Dest: into, Kind: KindImport,
		Dirs: []string{into, filepath.Join(into, "x"), filepath.Join(into, "x", "y")},
		To:   []string{filepath.Join(into, "x", "a.png"), filepath.Join(into, "x", "y", "b.png")},
	})
	s := r.wait(id, ended)
	if s.Done != 2 || len(s.Failed) != 0 || s.Kind != KindImport {
		t.Fatalf("state: %+v", s)
	}
	if got := names(t, r.dest); got != "src src/x src/x/a.png src/x/y src/x/y/b.png" {
		t.Errorf("dest holds %s", got)
	}
	if len(r.lib.arrived) != 2 || r.lib.arrived[0].From != a || r.lib.arrived[1].From != b {
		t.Errorf("arrived: %+v", r.lib.arrived)
	}
	dirs := 0
	for _, d := range r.lib.finished {
		if d.Dir && d.From == "" {
			dirs++
		}
	}
	if dirs != 3 {
		t.Errorf("the folders made are not in the step: %+v", r.lib.finished)
	}
}

func TestAnAnswerGivenAheadIsNeverAsked(t *testing.T) {
	t.Parallel()
	for _, ahead := range []Choice{KeepBoth, Skip} {
		r := newRig(t)
		r.put(filepath.Join(r.dest, "001.jpg"), "here")
		one := r.put(filepath.Join(r.src, "a", "001.jpg"), "one")
		two := r.put(filepath.Join(r.src, "b", "001.jpg"), "two")
		id := r.e.Start(Request{Op: Copy, Sources: []string{one, two}, Dest: r.dest, Kind: KindCopyUp, Ahead: ahead})
		s := r.wait(id, func(s State) bool { return ended(s) || asking(s) })
		if s.Phase != Finished {
			t.Fatalf("%s: %+v", ahead, s)
		}
		switch ahead {
		case KeepBoth:
			if s.Done != 2 || s.Renamed != 2 || names(t, r.dest) != "001 (2).jpg 001 (3).jpg 001.jpg" {
				t.Errorf("keep both: %+v, %s", s, names(t, r.dest))
			}
		case Skip:
			if s.Done != 0 || s.Skipped != 2 || r.read(filepath.Join(r.dest, "001.jpg")) != "here" {
				t.Errorf("skip: %+v", s)
			}
		}
	}
}

func TestTwoFilesForOneNameCountAsAClash(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	one := r.put(filepath.Join(r.src, "a", "001.jpg"), "one")
	two := r.put(filepath.Join(r.src, "b", "001.jpg"), "two")
	id := r.e.Start(Request{Op: Copy, Sources: []string{one, two}, Dest: r.dest})
	s := r.wait(id, asking)
	if s.Clash == nil || s.ClashesLeft != 0 {
		t.Fatalf("the second is asked about: %+v", s)
	}
	testkit.Must(t, r.e.Answer(context.Background(), id, s.Clash.Seq, KeepBoth, false))
	if s = r.wait(id, ended); s.Done != 2 {
		t.Errorf("%+v", s)
	}
}

func TestAClashNamesTheFolderTheFileLandsIn(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "mori", "3.png"), "new")
	r.put(filepath.Join(r.dest, "mori", "3.png"), "old")
	id := r.e.Start(Request{
		Op: Copy, Sources: []string{a}, Dest: r.dest, Kind: KindImport,
		To: []string{filepath.Join(r.dest, "mori", "3.png")},
	})
	s := r.wait(id, asking)
	if s.Clash == nil || s.Clash.Name != "3.png" || s.Clash.Dir != "mori" {
		t.Fatalf("the clash names mori, not Dest: %+v", s.Clash)
	}
	testkit.Must(t, r.e.Answer(context.Background(), id, s.Clash.Seq, Skip, false))
	r.wait(id, ended)
}

func TestAHeldTransferWaitsAndSaysWhy(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.lib.holdFor = 2
	r.e.holdAgain = time.Millisecond // asked again at once: the test waits on no clock
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	id := r.e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest, Kind: KindImport})
	// The hold is told the moment it starts, so it is read from what the
	// engine told, never from a poll that may come after it ended.
	held := r.told(id, func(s State) bool { return s.Held != "" })
	if held.Held != "game" || held.Done != 0 {
		t.Errorf("held: %+v", held)
	}
	if s := r.wait(id, ended); s.Done != 1 || s.Held != "" {
		t.Errorf("after: %+v", s)
	}
}

// Trying again an import that could not make a folder makes it first and
// takes the files that needed it there; the folder is no source, so one made
// meanwhile is never copied onto itself. Tried again while it still cannot be
// made, it fails the same way and can be tried once more.
func TestAFolderThatCouldNotBeMadeIsMadeByTheRetry(t *testing.T) {
	t.Parallel()
	for name, meanwhile := range map[string]bool{"made by the retry": false, "made meanwhile": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			a := r.put(filepath.Join(r.src, "a.png"), "a")
			b := r.put(filepath.Join(r.src, "x", "y", "b.png"), "bb")
			x := filepath.Join(r.dest, "x")
			y := filepath.Join(x, "y")
			r.disk.FailMakeDir = map[string]error{"x": c.ErrDenied}
			id := r.e.Start(Request{
				Op: Copy, Sources: []string{a, b}, Dest: r.dest, Kind: KindImport, Dirs: []string{x, y},
				To: []string{filepath.Join(r.dest, "a.png"), filepath.Join(y, "b.png")},
			})
			for try := range 2 {
				s := r.wait(id, ended)
				if len(s.Failed) != 3 || s.Failed[0].Path != x || s.Failed[0].Code != CodeDenied || s.Failed[1].Path != y || s.Failed[2].Path != b {
					t.Fatalf("try %d: %+v", try, s.Failed)
				}
				if try == 1 {
					break
				}
				id = r.retry(id)
			}
			r.disk.FailMakeDir = nil
			if meanwhile {
				r.put(filepath.Join(x, "own.png"), "own")
			}
			s := r.wait(r.retry(id), ended)
			if s.Done != 1 || len(s.Failed) != 0 || !slices.Equal(s.Sources, []string{b}) || !slices.Equal(s.Dirs, []string{x, y}) {
				t.Fatalf("tried again: %+v", s)
			}
			want := "a.png x x/y x/y/b.png"
			if meanwhile {
				want = "a.png x x/own.png x/y x/y/b.png"
			}
			if got := names(t, r.dest); got != want {
				t.Errorf("dest holds %s, want %s", got, want)
			}
			if made, there := r.dirsDone(); len(made)+len(there) != 2 || (len(there) == 1) != meanwhile {
				t.Errorf("made %v, found %v", made, there)
			}
		})
	}
}

// retry tries again what failed in the transfer.
func (r *rig) retry(id int64) int64 {
	r.t.Helper()
	again, err := r.e.Retry(id)
	testkit.Must(r.t, err)
	return again
}

// A source that lies below a folder that could not be made is tried again on
// its own; folders alone, with no file to go into them, are nothing to try.
func TestARetryTakesNoFolderToMakeForASource(t *testing.T) {
	t.Parallel()
	at := t.TempDir()
	set := filepath.Join(at, "set")
	in, out := filepath.Join(set, "f.jpg"), filepath.Join(set, "new", "f.jpg")
	r := Request{Op: Copy, Dest: at}
	planRetry(&r, []Failure{
		{Path: set, To: set, Code: CodeDenied, Make: true},
		{Path: in, To: out, Code: CodeGone},
	})
	if !slices.Equal(r.Dirs, []string{set}) || !slices.Equal(r.Sources, []string{in}) || !slices.Equal(r.To, []string{out}) {
		t.Errorf("the retry: %+v", r)
	}
	g := newRig(t)
	g.disk.FailMakeDir = map[string]error{"x": c.ErrDenied}
	id := g.e.Start(Request{Op: Copy, Dest: g.dest, Kind: KindImport, Dirs: []string{filepath.Join(g.dest, "x")}})
	g.wait(id, ended)
	if _, err := g.e.Retry(id); !errors.Is(err, errNothingLeft) {
		t.Errorf("a folder alone tried again: %v", err)
	}
}
