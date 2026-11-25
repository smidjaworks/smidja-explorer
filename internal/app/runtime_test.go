package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTheLogStartsANewFileAtItsLimitAndKeepsOneOld(t *testing.T) {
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

func TestTheWindowPlaceIsSavedAndReadBack(t *testing.T) {
	dir := t.TempDir()
	if _, ok := LoadWindowPlace(dir); ok {
		t.Fatal("a place was read where none was saved")
	}
	want := WindowPlace{Bounds: Area{X: -1200, Y: 40, Width: 1100, Height: 700}, Maximised: true}
	if err := want.Save(dir); err != nil {
		t.Fatal(err)
	}
	if got, ok := LoadWindowPlace(dir); !ok || got != want {
		t.Errorf("read %+v, %v; want %+v", got, ok, want)
	}
	if err := os.WriteFile(filepath.Join(dir, WindowPlaceName), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := LoadWindowPlace(dir); ok {
		t.Error("a damaged file gave a place")
	}
}

func TestAPlaceOnAScreenThatIsGoneIsNotUsed(t *testing.T) {
	screens := []Area{{X: 0, Y: 0, Width: 1920, Height: 1040}, {X: 1920, Y: 0, Width: 2560, Height: 1400}}
	cases := []struct {
		name   string
		bounds Area
		want   bool
	}{
		{"on the first", Area{X: 100, Y: 100, Width: 1280, Height: 800}, true},
		{"on the second", Area{X: 2500, Y: 300, Width: 1280, Height: 800}, true},
		{"across both", Area{X: 1500, Y: 0, Width: 1280, Height: 800}, true},
		{"on a screen to the left that is gone", Area{X: -1500, Y: 100, Width: 1280, Height: 800}, false},
		{"only its right edge showing", Area{X: -1250, Y: 100, Width: 1280, Height: 800}, false},
		{"its top above every screen", Area{X: 100, Y: -790, Width: 1280, Height: 800}, false},
	}
	for _, c := range cases {
		if got := (WindowPlace{Bounds: c.bounds}).OnScreen(screens); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
