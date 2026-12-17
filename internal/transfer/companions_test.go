package transfer

import (
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
)

// A moved picture takes its sidecar and XMP file with it, once even when
// the owner picked the sidecar too; the library follows each.
func TestAMovedPictureTakesItsCompanions(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	side := r.put(filepath.Join(r.src, "a.png.reflib.json"), "{}")
	r.put(filepath.Join(r.src, "a.png.xmp"), "<x/>")
	r.put(filepath.Join(r.src, "b.png.reflib.json"), "{}") // another picture's, not picked
	id := r.e.Start(Request{Op: Move, Sources: []string{a, side}, Dest: r.dest})
	s := r.wait(id, ended)
	if s.Phase != Finished || s.Done != 1 || s.Files != 1 || len(s.Failed) != 0 {
		t.Fatalf("after the move: %+v", s)
	}
	if got := names(t, r.dest); got != "a.png a.png.reflib.json a.png.xmp" {
		t.Errorf("dest holds %s", got)
	}
	if got := names(t, r.src); got != "b.png.reflib.json" {
		t.Errorf("source holds %s", got)
	}
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	if len(r.lib.moved) != 3 || len(r.lib.finished) != 3 {
		t.Errorf("followed %v, finished %+v", r.lib.moved, r.lib.finished)
	}
	if len(r.lib.arrived) != 1 {
		t.Errorf("arrived %+v: a companion is not a file that arrives", r.lib.arrived)
	}
}

// A copy that lands under a free name gives its companions that name; a
// companion whose name is taken stays, listed as failed, never written
// over.
func TestACopiedPicturesCompanionsTakeItsName(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.put(filepath.Join(r.dest, "a.png"), "there")
	r.put(filepath.Join(r.dest, "a.png.reflib.json"), "theirs")
	r.put(filepath.Join(r.dest, "a (2).png.xmp"), "in the way")
	a := r.put(filepath.Join(r.src, "a.png"), "a")
	r.put(filepath.Join(r.src, "a.png.reflib.json"), "ours")
	r.put(filepath.Join(r.src, "a.png.xmp"), "xmp")
	id := r.e.Start(Request{Op: Copy, Sources: []string{a}, Dest: r.dest, Ahead: KeepBoth})
	s := r.wait(id, ended)
	if s.Done != 1 || len(s.Failed) != 1 || s.Failed[0].Code != CodeTaken || s.Failed[0].Path != filepath.Join(r.src, "a.png.xmp") {
		t.Fatalf("after the copy: %+v", s)
	}
	if got := r.read(filepath.Join(r.dest, "a (2).png.reflib.json")); got != "ours" {
		t.Errorf("the sidecar beside the copy holds %q", got)
	}
	if got := r.read(filepath.Join(r.dest, "a.png.reflib.json")); got != "theirs" {
		t.Errorf("the sidecar of the picture there holds %q", got)
	}
	if got := r.read(filepath.Join(r.dest, "a (2).png.xmp")); got != "in the way" {
		t.Errorf("the file in the way holds %q", got)
	}
}

// A folder walked file by file carries each picture's companions under
// the picture's name, counted with it.
func TestAWalkedFolderCountsCompanionsWithTheirPicture(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.put(filepath.Join(r.src, "set", "a.png"), "a")
	r.put(filepath.Join(r.src, "set", "a.png.reflib.json"), "{}")
	id := r.e.Start(Request{Op: Copy, Sources: []string{filepath.Join(r.src, "set")}, Dest: r.dest})
	s := r.wait(id, ended)
	if s.Files != 1 || s.Done != 1 || len(s.Failed) != 0 {
		t.Fatalf("after the copy: %+v", s)
	}
	if got := names(t, r.dest); got != "set set/a.png set/a.png.reflib.json" {
		t.Errorf("dest holds %s", got)
	}
}

// group says the lead's parts as the library would.
func (r *rig) group(lead string, parts ...string) {
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	r.lib.parts = map[string][]string{c.PathKey(lead): parts}
}

// The parts of a group go where its lead goes, counted, one picked too only
// once; a companion of a part goes with them.
func TestAMovedLeadTakesItsGroup(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	film := r.put(filepath.Join(r.src, "film.mp4"), "film")
	en := r.put(filepath.Join(r.src, "film.en.srt"), "en")
	cs := r.put(filepath.Join(r.src, "film.cs.srt"), "cs")
	notes := r.put(filepath.Join(r.src, "notes.txt"), "by hand")
	r.put(filepath.Join(r.src, "notes.txt.xmp"), "<x/>")
	r.put(filepath.Join(r.src, "other.srt"), "another's")
	r.group(film, en, cs, notes, filepath.Join(r.src, "gone.srt"))
	s := r.wait(r.e.Start(Request{Op: Move, Sources: []string{en, film}, Dest: r.dest}), ended)
	if s.Phase != Finished || s.Files != 4 || s.Done != 4 || s.FilesDone != 4 || s.BytesDone != s.Bytes || len(s.Failed) != 0 {
		t.Fatalf("after the move: %+v", s)
	}
	if got := names(t, r.dest); got != "film.cs.srt film.en.srt film.mp4 notes.txt notes.txt.xmp" {
		t.Errorf("dest holds %s", got)
	}
	if got := names(t, r.src); got != "other.srt" {
		t.Errorf("source holds %s", got)
	}
	if len(r.lib.arrived) != 4 || len(r.lib.moved) != 5 {
		t.Errorf("arrived %+v, followed %v", r.lib.arrived, r.lib.moved)
	}
}

// Parts take their lead's new name when Keep both gives it one, keep a name
// of their own, and stay when theirs is taken.
func TestACopiedGroupTakesItsLeadsName(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	film := r.put(filepath.Join(r.src, "film.mp4"), "film")
	en := r.put(filepath.Join(r.src, "film.en.srt"), "en")
	notes := r.put(filepath.Join(r.src, "notes.txt"), "ours")
	r.put(filepath.Join(r.dest, "film.mp4"), "there")
	r.put(filepath.Join(r.dest, "notes.txt"), "theirs")
	r.group(film, en, notes)
	s := r.wait(r.e.Start(Request{Op: Copy, Sources: []string{film}, Dest: r.dest, Ahead: KeepBoth}), ended)
	if s.Files != 3 || s.Done != 2 || s.FilesDone != 3 || len(s.Failed) != 1 || s.Failed[0].Path != notes || s.Failed[0].Code != CodeTaken {
		t.Fatalf("after the copy: %+v", s)
	}
	if got := names(t, r.dest); got != "film (2).en.srt film (2).mp4 film.mp4 notes.txt" {
		t.Errorf("dest holds %s", got)
	}
	s = r.wait(r.e.Start(Request{Op: Copy, Sources: []string{film}, Dest: r.src}), ended)
	if got := names(t, r.src); len(s.Failed) != 0 || got != "film (2).en.srt film (2).mp4 film.en.srt film.mp4 notes (2).txt notes.txt" {
		t.Errorf("copied beside it: %s, %+v", got, s.Failed)
	}
}

// A lead that stays keeps its parts with it.
func TestASkippedLeadKeepsItsGroup(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	film := r.put(filepath.Join(r.src, "film.mp4"), "film")
	en := r.put(filepath.Join(r.src, "film.en.srt"), "en")
	r.put(filepath.Join(r.dest, "film.mp4"), "there")
	r.group(film, en)
	s := r.wait(r.e.Start(Request{Op: Move, Sources: []string{film, en}, Dest: r.dest, Ahead: Skip}), ended)
	if s.Skipped != 2 || s.Done != 0 || s.FilesDone != 2 || s.Files != 2 || s.BytesDone != s.Bytes {
		t.Fatalf("after the move: %+v", s)
	}
	if got := names(t, r.src); got != "film.en.srt film.mp4" {
		t.Errorf("source holds %s", got)
	}
}

// A copy made again brings the subtitles added since, though the film is
// there and skipped; those there already are skipped with it.
func TestASkippedCopyBringsTheNewParts(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	film := r.put(filepath.Join(r.src, "film.mp4"), "film")
	en := r.put(filepath.Join(r.src, "film.en.srt"), "en")
	cs := r.put(filepath.Join(r.src, "film.cs.srt"), "cs")
	r.put(filepath.Join(r.dest, "film.mp4"), "there")
	r.put(filepath.Join(r.dest, "film.cs.srt"), "there")
	r.group(film, en, cs)
	s := r.wait(r.e.Start(Request{Op: Copy, Sources: []string{film}, Dest: r.dest, Ahead: Skip}), ended)
	if s.Skipped != 2 || s.Done != 1 || s.FilesDone != 3 || s.BytesDone != s.Bytes || len(s.Failed) != 0 {
		t.Fatalf("after the copy: %+v", s)
	}
	if got := names(t, r.dest); got != "film.cs.srt film.en.srt film.mp4" {
		t.Errorf("dest holds %s", got)
	}
}

// A plan the owner was shown takes no file it left out, as one already
// there under another name.
func TestAPlannedCopyTakesOnlyWhatItNames(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{KindCopyUp, KindImport} {
		r := newRig(t)
		film := r.put(filepath.Join(r.src, "film.mp4"), "film")
		en := r.put(filepath.Join(r.src, "film.en.srt"), "en")
		cs := r.put(filepath.Join(r.src, "film.cs.srt"), "cs")
		r.group(film, en, cs)
		s := r.wait(r.e.Start(Request{Op: Copy, Kind: kind, Sources: []string{film, cs}, Dest: r.dest}), ended)
		if got := names(t, r.dest); got != "film.cs.srt film.mp4" || s.Files != 2 || s.Done != 2 {
			t.Errorf("%s: dest holds %s, %+v", kind, got, s)
		}
	}
}
