package datafolder

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/testkit"
)

func TestTheLogStartsANewFileAtItsLimitAndKeepsOneOld(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "logs")
	l, err := OpenLog(dir)
	if err != nil {
		t.Fatal(err)
	}
	l.limit = 100
	line := strings.Repeat("a", 39) + "\n" // 40 bytes
	for i := range 7 {
		if _, err := l.Write([]byte(line)); err != nil {
			t.Fatalf("write %d: %v", i, err)
		}
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	// Two lines a file: the 7th line is alone in the new log, the 5th and
	// 6th in the old one; the first four were turned out.
	if got := size(t, filepath.Join(dir, LogName)); got != 40 {
		t.Errorf("log holds %d bytes, want 40", got)
	}
	if got := size(t, filepath.Join(dir, OldLogName)); got != 80 {
		t.Errorf("old log holds %d bytes, want 80", got)
	}
	if _, err := l.Write([]byte(line)); err == nil {
		t.Error("a write after Close succeeded")
	}

	again, err := OpenLog(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = again.Close() }()
	if again.size != 40 {
		t.Errorf("a log opened again counts %d bytes, want the 40 it holds", again.size)
	}
}

// When the old log cannot be replaced (another program holds it), the log
// goes on in the file it has: it is never closed for the rest of the run.
func TestTheLogGoesOnWhenTheOldLogCannotBeReplaced(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "logs")
	l, err := OpenLog(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	// A folder that is not empty in the old log's place: no rename replaces it.
	if err := os.MkdirAll(filepath.Join(dir, OldLogName, "held"), 0o755); err != nil {
		t.Fatal(err)
	}
	l.limit = 100
	line := strings.Repeat("a", 39) + "\n"
	for i := range 4 {
		if _, err := l.Write([]byte(line)); err != nil {
			t.Fatalf("write %d after the old log could not be replaced: %v", i, err)
		}
	}
	if got := size(t, filepath.Join(dir, LogName)); got != 160 {
		t.Errorf("log holds %d bytes, want all 160", got)
	}
}

func size(t *testing.T, path string) int64 {
	t.Helper()
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return st.Size()
}

// A tool's output starts again, empty, when it would pass its limit.
func TestAToolsLogIsCapped(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	dir := t.TempDir()
	l, err := OpenToolLog(dir, "dead-links")
	if err != nil {
		t.Fatal(err)
	}
	big := []byte(strings.Repeat("a", toolLogLimit-10))
	for _, p := range [][]byte{big, []byte("past the limit\n")} {
		if _, err := l.Write(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "extensions", "dead-links.log"))
	if err != nil || string(data) != "past the limit\n" {
		t.Errorf("log %q, %v", data[:min(len(data), 40)], err)
	}
	if _, err := OpenToolLog(dir, `..\x`); err == nil {
		t.Error("a tool's log outside its folder")
	}
}

// A log whose next file could not be opened writes again once it can; one
// that was closed does not.
func TestALogLeftWithoutAFileOpensItAgain(t *testing.T) {
	t.Parallel()
	l, err := OpenLog(filepath.Join(t.TempDir(), "logs"))
	if err != nil {
		t.Fatal(err)
	}
	_ = l.f.Close()
	l.f = nil // as a turn that failed leaves it
	if _, err := l.Write([]byte("a line\n")); err != nil {
		t.Fatalf("a write after a failed turn: %v", err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Write([]byte("a line\n")); !errors.Is(err, os.ErrClosed) {
		t.Errorf("a write after Close: %v", err)
	}
}
