package transfer

import (
	"path/filepath"
	"testing"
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
