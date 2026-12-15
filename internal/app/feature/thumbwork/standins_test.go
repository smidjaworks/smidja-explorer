package thumbwork

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/app/apptest"
	"reflib/internal/index"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

func TestStandInsGoAfterTheirLastUse(t *testing.T) {
	t.Parallel()
	s, id, path := newStandIns(t)
	s.keep = 10 * time.Millisecond
	first, done, err := s.Take(tctx, id, path)
	must(t, err)
	again, doneAgain, err := s.Take(tctx, id, path)
	must(t, err)
	if again.Path != first.Path {
		t.Errorf("a second taker made another stand-in: %s, %s", again.Path, first.Path)
	}
	done()
	time.Sleep(3 * s.keep)
	s.sweep()
	if _, err := os.Stat(first.Path); err != nil {
		t.Fatalf("a stand-in in use was removed: %v", err)
	}
	doneAgain()
	apptest.EventuallyWithin(t, 5*time.Second, "an unused stand-in gone past its time", func() bool {
		_, err := os.Stat(first.Path)
		return errors.Is(err, os.ErrNotExist)
	})
}

func TestStandInsOverTheCapGoOldestFirst(t *testing.T) {
	t.Parallel()
	s, id, path := newStandIns(t)
	s.cap = 1
	in, done, err := s.Take(tctx, id, path)
	must(t, err)
	done()
	s.sweep()
	if _, err := os.Stat(in.Path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an unused stand-in over the cap was kept: %v", err)
	}
}

func TestTheAdaptersExtensionsAreImagesWithThumbnails(t *testing.T) {
	t.Parallel()
	for _, ext := range []string{"nef", "cr3", "raf", "dng", "pur"} {
		if !slices.Contains(ProbedExts(), ext) || index.KindOf("x."+strings.ToUpper(ext)) != c.KindImage {
			t.Errorf(".%s is not read as an image with a thumbnail", ext)
		}
	}
}

// newStandIns are the stand-ins in a scratch data folder, and shot.nef, a
// raw turned on its side, as the file id at path.
func newStandIns(t *testing.T) (*StandIns, c.FileID, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "shot.nef")
	must(t, os.WriteFile(path, apptest.RawFile(t, 6), 0o644))
	s := NewStandIns(t.TempDir(), platformtest.NewFake())
	t.Cleanup(s.Close)
	return s, 1, path
}
