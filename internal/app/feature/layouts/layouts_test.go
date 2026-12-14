package layouts

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/app/apptest"
	"reflib/internal/app/job"
	"reflib/internal/layout"
	"reflib/internal/library/memlib"
	"reflib/internal/thumbs"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

var (
	tctx = apptest.Ctx
	must = apptest.Must
)

// layoutLib is the layouts over a library folder, the thumbnails' store and
// the layouts' store, with no background running.
type layoutLib struct {
	lib     *memlib.Library
	store   c.ThumbStore
	vecs    *vectors.Memory
	job     *Layouts
	dir     string
	held    bool
	webpPic []byte
}

func newLayoutLib(t *testing.T) *layoutLib {
	t.Helper()
	pic, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "worker", "testdata", "formats", "whole.webp"))
	must(t, err)
	l := &layoutLib{lib: memlib.New(), store: thumbs.NewMemory(), vecs: vectors.NewMemory(), dir: filepath.Join(t.TempDir(), "lib"), webpPic: pic}
	l.job = NewLayouts(l.lib, l.store, l.vecs)
	job.NewJobRunner(job.NewJobBoard(l.lib), func() (func(string) func() bool, c.Governor) { return nil, nil }).Add(l.job)
	l.job.Held = func() bool { return l.held }
	_, err = l.lib.EnsureDir(tctx, l.dir)
	must(t, err)
	return l
}

// file lists a file of the folder and gives its ID.
func (l *layoutLib) file(t *testing.T, name string, kind c.MediaKind) c.FileID {
	t.Helper()
	at := time.Unix(1_700_000_000, 0)
	must(t, l.lib.UpsertScan(tctx, l.dir, []c.ScanEntry{{Name: name, Kind: kind, Size: 9, CreatedAt: at, ModifiedAt: at}}))
	d, err := l.lib.DirByPath(tctx, l.dir)
	must(t, err)
	ids, err := l.lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{d.ID}, ShowHidden: true})
	must(t, err)
	files, err := l.lib.Files(tctx, ids)
	must(t, err)
	for _, f := range files {
		if f.Name == name {
			return f.ID
		}
	}
	t.Fatalf("%s has no row", name)
	return 0
}

// layoutOf is the file's stored layout; ok is false when it has none.
func (l *layoutLib) layoutOf(t *testing.T, id c.FileID) ([]byte, bool) {
	t.Helper()
	got, err := l.vecs.Layouts(tctx, layout.Version, []c.FileID{id})
	must(t, err)
	cells, ok := got[id]
	return cells, ok
}

// A file read for the first time gets its layout from the worker's greys.
func TestTheGreysOfAProbeMakeALayout(t *testing.T) {
	t.Parallel()
	l := newLayoutLib(t)
	grey := make([]byte, layout.GreySide*layout.GreySide)
	for i := range grey {
		if i%layout.GreySide > 16 {
			grey[i] = 255
		}
	}
	l.job.Made(tctx, 7, grey)
	l.job.Made(tctx, 8, grey[:10])
	cells, ok := l.layoutOf(t, 7)
	want := layout.Of(layout.Greys(grey))
	if !ok || string(cells) != string(want[:]) {
		t.Errorf("the layout of the greys: %v", ok)
	}
	if _, ok := l.layoutOf(t, 8); ok {
		t.Error("greys of another length made a layout")
	}
}

// The job makes the layouts of the images with a thumbnail and none, from
// the thumbnail; one that cannot be read gets an empty map, so it is not
// read again; a video and a file deleted get none.
func TestTheLayoutJobFillsInTheLibrary(t *testing.T) {
	t.Parallel()
	l := newLayoutLib(t)
	pic, broken, video, gone := l.file(t, "a.webp", c.KindImage), l.file(t, "b.png", c.KindImage),
		l.file(t, "c.mp4", c.KindVideo), l.file(t, "d.png", c.KindImage)
	for _, id := range []c.FileID{pic, video, gone} {
		must(t, l.store.Put(tctx, id, c.ThumbNormal, "v1", l.webpPic))
	}
	must(t, l.store.Put(tctx, broken, c.ThumbNormal, "v1", []byte("not a picture")))
	must(t, l.lib.MarkDeleted(tctx, []c.FileID{gone}, time.Now()))
	l.file(t, "e.png", c.KindImage) // no thumbnail: nothing to read
	todo, err := l.job.missing(tctx)
	must(t, err)
	if len(todo) != 2 || todo[0] != broken || todo[1] != pic {
		t.Fatalf("to do: %v; want %d then %d, newest first", todo, broken, pic)
	}
	must(t, l.job.pass(tctx))
	if cells, ok := l.layoutOf(t, pic); !ok || len(cells) != layout.Cells {
		t.Errorf("the picture: %d cells, %v", len(cells), ok)
	}
	if cells, ok := l.layoutOf(t, broken); !ok || string(cells) != string(make([]byte, layout.Cells)) {
		t.Errorf("an unreadable thumbnail: %v", ok)
	}
	for _, id := range []c.FileID{video, gone} {
		if _, ok := l.layoutOf(t, id); ok {
			t.Errorf("file %d got a layout", id)
		}
	}
	if todo, err := l.job.missing(tctx); err != nil || len(todo) != 0 {
		t.Errorf("left after the pass: %v, %v", todo, err)
	}
}

// A pass waits while the work is held and ends with its context.
func TestTheLayoutJobWaitsWhileHeld(t *testing.T) {
	t.Parallel()
	l := newLayoutLib(t)
	id := l.file(t, "a.webp", c.KindImage)
	must(t, l.store.Put(tctx, id, c.ThumbNormal, "v1", l.webpPic))
	l.held = true
	ctx, cancel := context.WithTimeout(tctx, 50*time.Millisecond)
	defer cancel()
	if err := l.job.pass(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a held pass ended with %v", err)
	}
	if _, ok := l.layoutOf(t, id); ok {
		t.Error("a held pass made a layout")
	}
}
