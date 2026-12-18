package transfer

import (
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
)

// A picture's source file goes with it though no group holds it (ADR 0083
// §3), uncounted as a companion is; a text file beside no picture takes
// nothing.
func TestAPictureTakesItsSourceFile(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	sea := r.put(filepath.Join(r.src, "sea.jpg"), "sea")
	r.put(filepath.Join(r.src, "sea.jpg.json"), "{}")
	notes := r.put(filepath.Join(r.src, "notes.txt"), "by hand")
	r.put(filepath.Join(r.src, "notes.txt.json"), "{}")
	s := r.wait(r.e.Start(Request{Op: Move, Sources: []string{sea, notes}, Dest: r.dest}), ended)
	if s.Phase != Finished || s.Files != 2 || s.Done != 2 || len(s.Failed) != 0 {
		t.Fatalf("after the move: %+v", s)
	}
	if got := names(t, r.dest); got != "notes.txt sea.jpg sea.jpg.json" {
		t.Errorf("dest holds %s", got)
	}
	if got := names(t, r.src); got != "notes.txt.json" {
		t.Errorf("source holds %s", got)
	}
}

// Picked with its picture, a source file goes once, in the picture's step,
// and takes the picture's free name.
func TestAPickedSourceFileGoesOnceWithItsPicture(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	sea := r.put(filepath.Join(r.src, "sea.jpg"), "sea")
	js := r.put(filepath.Join(r.src, "sea.jpg.json"), "ours")
	r.put(filepath.Join(r.dest, "sea.jpg"), "there")
	r.put(filepath.Join(r.dest, "sea.jpg.json"), "theirs")
	s := r.wait(r.e.Start(Request{Op: Move, Sources: []string{js, sea}, Dest: r.dest, Ahead: KeepBoth}), ended)
	if s.Files != 1 || s.Done != 1 || len(s.Failed) != 0 {
		t.Fatalf("after the move: %+v", s)
	}
	if got := names(t, r.dest); got != "sea (2).jpg sea (2).jpg.json sea.jpg sea.jpg.json" {
		t.Errorf("dest holds %s", got)
	}
	if got := r.read(filepath.Join(r.dest, "sea (2).jpg.json")); got != "ours" {
		t.Errorf("the source file beside the picture moved holds %q", got)
	}
	if got := names(t, r.src); got != "" {
		t.Errorf("source holds %s", got)
	}
}

// A copy beside the picture takes the copy's name, its ending spelled as
// the folder lists it. Where names compare with case (Linux), sea.jpg.JSON
// is not sea.jpg's source file, and stays behind.
func TestACopiedSourceFileKeepsItsEnding(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	sea := r.put(filepath.Join(r.src, "sea.jpg"), "sea")
	r.put(filepath.Join(r.src, "sea.jpg.JSON"), "{}")
	s := r.wait(r.e.Start(Request{Op: Copy, Sources: []string{sea}, Dest: r.src}), ended)
	if len(s.Failed) != 0 {
		t.Fatalf("after the copy: %+v", s)
	}
	want := "sea (2).jpg sea (2).jpg.JSON sea.jpg sea.jpg.JSON"
	if !c.NamesFoldCase() {
		want = "sea (2).jpg sea.jpg sea.jpg.JSON"
	}
	if got := names(t, r.src); got != want {
		t.Errorf("source holds %s, want %s", got, want)
	}
}

// A source file the groups hold too is one counted part, moved once.
func TestAGroupedSourceFileIsCountedOnce(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	sea := r.put(filepath.Join(r.src, "sea.jpg"), "sea")
	js := r.put(filepath.Join(r.src, "sea.jpg.json"), "{}")
	r.group(sea, js)
	s := r.wait(r.e.Start(Request{Op: Move, Sources: []string{sea, js}, Dest: r.dest}), ended)
	if s.Files != 2 || s.Done != 2 || s.FilesDone != 2 || len(s.Failed) != 0 {
		t.Fatalf("after the move: %+v", s)
	}
	if got := names(t, r.dest); got != "sea.jpg sea.jpg.json" {
		t.Errorf("dest holds %s", got)
	}
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	if len(r.lib.arrived) != 2 || len(r.lib.moved) != 2 {
		t.Errorf("arrived %+v, followed %v", r.lib.arrived, r.lib.moved)
	}
}
