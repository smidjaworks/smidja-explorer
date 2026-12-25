package exchanges

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/app/base"
	"reflib/internal/datafiles"
	"reflib/internal/library/memlib"
)

// A file of the rest never opens one that is there: an import in the same
// second, or a file of anyone's of that name, keeps what it holds
// (review 2026-12-04, B16).
func TestTheRestOfAnImportNeverTruncatesAFileOfItsName(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	at := time.Date(2026, 12, 4, 10, 15, 0, 0, time.UTC)
	taken := filepath.Join(dir, RestName(at))
	if err := os.WriteFile(taken, []byte("kept"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := createRest(dir, at)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if data, _ := os.ReadFile(taken); string(data) != "kept" {
		t.Fatalf("the file there holds %q", data)
	}
	if name := filepath.Base(f.Name()); name == filepath.Base(taken) || datafiles.Of(name) != datafiles.Record {
		t.Fatalf("the new file is %s", name)
	}
}

// After a restart the last import's rest is found by its name: of two made
// in one second the numbered one is the later, and a later second goes
// before any number.
func TestTheLastRestIsTheNewestOfItsSecond(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	k := &Exchanges{Base: &base.Base{DataDir: dir, Lib: memlib.New()}}
	at := time.Date(2026, 12, 4, 10, 15, 0, 0, time.UTC)
	for i, when := range []time.Time{at, at, at.Add(time.Second)} {
		f, err := createRest(dir, when)
		must(t, err)
		must(t, f.Close())
		if got := k.lastRest(); got != f.Name() {
			t.Errorf("after %d: the last rest is %s, want %s", i+1, filepath.Base(got), filepath.Base(f.Name()))
		}
	}
	for i := 2; i <= 10; i++ {
		f, err := createRest(dir, at.Add(time.Second))
		must(t, err)
		must(t, f.Close())
		if got := k.lastRest(); got != f.Name() {
			t.Errorf("the last rest is %s, want %s", filepath.Base(got), filepath.Base(f.Name()))
		}
	}
}
