package transfer

import (
	"context"
	"path/filepath"
	"testing"
	"time"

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
