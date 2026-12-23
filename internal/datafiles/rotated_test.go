package datafiles

import (
	"os"
	"strings"
	"testing"

	"reflib/internal/testkit"
)

// rotatedOf is a log of four files in a new folder, each holding its own
// name of the digits given: "0123" is every file, "0" the current one alone.
func rotatedOf(t *testing.T, files string) Rotated {
	t.Helper()
	r := Rotated{Dir: t.TempDir(), Name: "calls.jsonl", Keep: 4}
	for _, d := range files {
		if err := os.WriteFile(r.Path(int(d-'0')), []byte(string(d)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

// held is what each number holds, "-" for no file.
func held(r Rotated) string {
	var out strings.Builder
	for i := range r.Keep + 1 {
		data, err := os.ReadFile(r.Path(i))
		if err != nil {
			data = []byte("-")
		}
		out.Write(data)
	}
	return out.String()
}

func TestATurnMovesEachFileOnAndDropsTheOldest(t *testing.T) {
	t.Parallel()
	for files, want := range map[string]string{"0123": "-012-", "0": "-0---", "01": "-01--"} {
		r := rotatedOf(t, files)
		if err := r.Turn(); err != nil || held(r) != want {
			t.Errorf("%s: holds %s, want %s (%v)", files, held(r), want, err)
		}
	}
}

// A current file that cannot be moved costs no older one, however often the
// turn is tried.
func TestATurnThatCannotMoveTheFileDropsNone(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := rotatedOf(t, "0123")
	f, err := os.Open(r.Path(0))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if os.Rename(r.Path(0), r.Path(0)+".moved") == nil {
		t.Skip("an open file can be moved here")
	}
	for range 3 {
		if err := r.Turn(); err == nil {
			t.Fatal("a held file was turned")
		}
	}
	if got := held(r); got != "0123-" {
		t.Errorf("holds %s, want every file where it was", got)
	}
}

// A turn cut short after the current file moved is ended by the next: the
// file left at the number past the last is kept, and a free number is used
// before the oldest goes.
func TestATurnCutShortIsEnded(t *testing.T) {
	t.Parallel()
	for files, want := range map[string]string{"1234": "-412-", "134": "-413-", "4": "-4---"} {
		r := rotatedOf(t, files)
		if err := r.Settle(); err != nil || held(r) != want {
			t.Errorf("%s: holds %s, want %s (%v)", files, held(r), want, err)
		}
	}
}
