package exchanges

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/datafiles"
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
