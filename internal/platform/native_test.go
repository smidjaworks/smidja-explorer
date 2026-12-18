package platform

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// System is one of the codes the UI knows (api.BootInfo.System).
func TestSystemCode(t *testing.T) {
	if code := System(); code != "windows" && code != "linux" && code != "other" {
		t.Fatalf("System() = %q", code)
	}
}

// These run against the real system, whichever it is, through the interface.
func TestNative(t *testing.T) {
	p := New()
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	places, err := p.Places()
	if err != nil || len(places) == 0 {
		t.Fatalf("Places: %v, %v", places, err)
	}
	for _, pl := range places {
		if pl.Path == "" || pl.Name == "" || (pl.Kind != "drive" && pl.Kind != "known") {
			t.Errorf("bad place: %+v", pl)
		}
	}

	kind, err := p.DriveKind(dir)
	if err != nil || (kind != "fixed" && kind != "removable" && kind != "network") {
		t.Errorf("DriveKind(%s) = %q, %v", dir, kind, err)
	}

	files := NewFiles()
	entry, err := files.Stat(context.Background(), file)
	created := entry.Created
	if err != nil || time.Since(created) > time.Minute || time.Since(created) < -time.Minute {
		t.Errorf("Stat's created time = %v, %v; want about now", created, err)
	}

	info, _ := os.Stat(file)
	if got := native().Marks.Created(info); !got.Equal(created) {
		t.Errorf("Created(info) = %v, Stat(path).Created = %v", got, created)
	}
	if Hidden(info) {
		t.Errorf("a plain file is reported hidden")
	}

	if _, ok, err := files.ReadOrigin(context.Background(), file); ok || err != nil {
		t.Errorf("ReadOrigin of a local file: ok=%v err=%v", ok, err)
	}
	// Only the refusal is tested: opening a real file would start a program.
	if err := files.OpenWithSystem(context.Background(), filepath.Join(dir, "gone.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Open of a file that is not there: %v", err)
	}
	if _, err := p.Activity(nil); err != nil {
		t.Errorf("Activity: %v", err)
	}
	if mem, err := p.ProcessMemory(os.Getpid()); !errors.Is(err, ErrNotImplemented) && (err != nil || mem.Now <= 0 || mem.Peak < mem.Now) {
		t.Errorf("ProcessMemory of this process: %+v, %v", mem, err)
	}
}
