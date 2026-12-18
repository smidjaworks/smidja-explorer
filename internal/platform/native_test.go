package platform

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/contracts"
)

// System is one of the codes the UI knows (api.BootInfo.System).
func TestSystemCode(t *testing.T) {
	if code := System(); code != "windows" && code != "linux" && code != "other" {
		t.Fatalf("System() = %q", code)
	}
}

// The name rule in contracts is the system's, set by this package's init:
// Windows folds case, Linux keeps it (ADR 0011).
func TestTheNameRuleIsTheSystems(t *testing.T) {
	if got, want := contracts.NamesFoldCase(), native().NamesFoldCase; got != want {
		t.Fatalf("contracts.NamesFoldCase() = %v, want the system's %v", got, want)
	}
	if want := System() != "linux"; native().NamesFoldCase != want {
		t.Errorf("on %s names fold case: %v, want %v", System(), native().NamesFoldCase, want)
	}
}

// The owner's files and the marks of the real system, whichever it is,
// through the interfaces; the platform's roles are roles_test.go's.
func TestNative(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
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
}
