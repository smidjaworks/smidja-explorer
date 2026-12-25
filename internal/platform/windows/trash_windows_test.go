//go:build windows

package windows

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/contracts"
)

func TestTheBinTakesOnlyWhatItCanHold(t *testing.T) {
	const mb = 1 << 20
	for name, tc := range map[string]struct {
		bin  bin
		size int64
		want error
	}{
		"a file that fits":            {bin{fixed: true, capacityMB: 100}, 10 * mb, nil},
		"exactly the capacity":        {bin{fixed: true, capacityMB: 100}, 100 * mb, nil},
		"larger than the bin":         {bin{fixed: true, capacityMB: 100}, 100*mb + 1, contracts.ErrTooLargeForBin},
		"capacity unknown":            {bin{fixed: true}, 1, contracts.ErrTooLargeForBin},
		"bin switched off":            {bin{fixed: true, off: true, capacityMB: 100}, 1, contracts.ErrNoRecycleBin},
		"network or removable drive":  {bin{capacityMB: 100}, 1, contracts.ErrNoRecycleBin},
		"nothing known about a drive": {bin{}, 1, contracts.ErrNoRecycleBin},
	} {
		if got := tc.bin.accepts(tc.size); !errors.Is(got, tc.want) || (tc.want == nil && got != nil) {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}

func TestTrashRefusesWhatIsNotAFileAndMovesNothing(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "keep.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "folder")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	p := NewFiles()
	// The folder comes second: the file before it must not be moved either.
	if err := p.Trash(context.Background(), []string{file, sub}); !errors.Is(err, contracts.ErrNotAFile) {
		t.Errorf("a folder among the paths: %v", err)
	}
	if err := p.Trash(context.Background(), []string{file, filepath.Join(dir, "gone.txt")}); err == nil {
		t.Errorf("a path that is not there was accepted")
	}
	if err := p.Trash(context.Background(), []string{`\\host\share\a.txt`}); err == nil {
		t.Errorf("a network path was accepted")
	}
	for _, kept := range []string{file, sub} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("%s is gone after a refused call", kept)
		}
	}
}

// This one really puts a small file in the recycle bin of the drive that
// holds the temporary folder, so it runs only when asked for:
//
//	REFLIB_TEST_TRASH=1 go test ./internal/platform/windows -run Recycle -v
func TestTrashMovesAFileToTheRecycleBin(t *testing.T) {
	if os.Getenv("REFLIB_TEST_TRASH") == "" {
		t.Skip("set REFLIB_TEST_TRASH=1 to put a file in the recycle bin")
	}
	dir := t.TempDir()
	root := filepath.VolumeName(dir) + `\`
	a := filepath.Join(dir, "reflib test éè a.txt")
	b := filepath.Join(dir, "reflib test b.txt")
	for _, f := range []string{a, b} {
		if err := os.WriteFile(f, []byte("made by a test of reflib; safe to remove"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	before := binItems(t, root)
	if err := NewFiles().Trash(context.Background(), []string{a, b}); err != nil {
		t.Fatalf("Trash: %v", err)
	}
	for _, f := range []string{a, b} {
		if _, err := os.Stat(f); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s is still there: %v", f, err)
		}
	}
	if after := binItems(t, root); after != before+2 {
		t.Errorf("the recycle bin of %s holds %d items, want %d: the files did not land in it", root, after, before+2)
	}
}

// This one too puts a file in the recycle bin, and takes it back out
// through the shell's Restore, so it runs only when asked for:
//
//	REFLIB_TEST_TRASH=1 go test ./internal/platform/windows -run Restore -v
func TestRestorePutsAFileBackFromTheRecycleBin(t *testing.T) {
	if os.Getenv("REFLIB_TEST_TRASH") == "" {
		t.Skip("set REFLIB_TEST_TRASH=1 to put a file in the recycle bin and take it back")
	}
	dir := t.TempDir()
	a := filepath.Join(dir, "reflib test éè restore.txt")
	if err := os.WriteFile(a, []byte("made by a test of reflib; safe to remove"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := NewFiles().Restore(context.Background(), a, time.Now()); !errors.Is(err, contracts.ErrNameTaken) {
		t.Errorf("Restore onto a file that is there: %v, want ErrNameTaken", err)
	}
	start := time.Now()
	if err := NewFiles().Trash(context.Background(), []string{a}); err != nil {
		t.Fatalf("Trash: %v", err)
	}
	if err := NewFiles().Restore(context.Background(), a, start.Add(time.Hour)); !errors.Is(err, contracts.ErrNotInBin) {
		t.Errorf("Restore of a file deleted before the time given: %v, want ErrNotInBin", err)
	}
	if err := NewFiles().Restore(context.Background(), a, start); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if got, err := os.ReadFile(a); err != nil || len(got) == 0 {
		t.Errorf("the file is not back: %v", err)
	}
}
