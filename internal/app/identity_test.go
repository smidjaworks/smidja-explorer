package app

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// contentMaker reads the file it is asked for, as the worker does: its
// MD5 is the MD5 of its bytes.
type contentMaker struct{}

func (contentMaker) Thumbnail(_ context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error) {
	body, err := os.ReadFile(p.Path)
	if err != nil {
		return c.ThumbnailResult{}, &c.WorkerError{Code: c.ErrNotFound, Message: err.Error()}
	}
	sum := md5.Sum(body)
	return c.ThumbnailResult{Width: 2, Height: 2, Data: []byte("webp"), MD5: hex.EncodeToString(sum[:]), SourceFormat: "png"}, nil
}

// thumbAll makes the thumbnail of every file not read yet, with its probe.
func thumbAll(t *testing.T, k *Core) {
	t.Helper()
	ctx := tctx
	ids, err := k.Lib.QueryIDs(ctx, c.Query{Unprobed: true})
	must(t, err)
	files, err := k.Lib.Files(ctx, ids)
	must(t, err)
	for _, f := range files {
		path, err := k.Lib.Path(ctx, f.ID)
		must(t, err)
		if _, err := k.Thumbs.Get(ctx, f, path, c.ThumbNormal); err != nil {
			t.Fatalf("thumbnail of %s: %v", path, err)
		}
	}
}

// A file moved outside the app takes its row back once the thumbnail's
// probe has read it, and its folder is named as changed.
func TestAMovedFileTakesItsRowWhenItIsRead(t *testing.T) {
	ctx := tctx
	root := t.TempDir()
	was := filepath.Join(root, "inbox", "a.png")
	must(t, os.MkdirAll(filepath.Dir(was), 0o755))
	must(t, os.WriteFile(was, []byte("picture"), 0o644))
	k := NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	k.Thumbs = NewThumbs(thumbs.NewMemory(), contentMaker{}, k.Lib, k.Files)
	ev := &events{}
	k.Scans.Emit = ev.Add
	k.UseEvents(ev.Add)
	_, err := k.Scan.ScanTree(ctx, root, nil)
	must(t, err)
	thumbAll(t, k)
	ids, err := k.Lib.QueryIDs(ctx, c.Query{})
	must(t, err)
	must(t, k.Lib.SetNote(ctx, 0, ids[0], "keep"))

	now := filepath.Join(root, "kept", "b.png")
	must(t, os.MkdirAll(filepath.Dir(now), 0o755))
	must(t, os.Rename(was, now))
	_, err = k.Scan.ScanTree(ctx, root, nil)
	must(t, err)
	before := ev.Count(api.EvDirsChanged)
	thumbAll(t, k)

	after, err := k.Lib.QueryIDs(ctx, c.Query{})
	must(t, err)
	path, err := k.Lib.Path(ctx, ids[0])
	must(t, err)
	if len(after) != 1 || after[0] != ids[0] || path != now {
		t.Errorf("rows %v, the row at %s; want row %d at %s", after, path, ids[0], now)
	}
	if ev.Count(api.EvDirsChanged) == before {
		t.Errorf("the folder was not named as changed")
	}
}

// aRun is a run of the app of its own, started now.
func aRun() *c.Run { return c.NewRun(time.Now()) }

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
