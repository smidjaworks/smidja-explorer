package app

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/formats"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/previews"

	c "reflib/internal/contracts"
)

// previewCore is a core over one file, a.<ext>, of a format registered for
// the extension "maker" for the test's time. The registry is the app's
// one, so each test takes an ext of its own.
func previewCore(t *testing.T, ext string) (*Core, *previews.Store, c.File, string) {
	t.Helper()
	remove, refused := formats.App().Register("maker", []string{ext})
	t.Cleanup(remove)
	if len(refused) != 0 {
		t.Fatalf("refused %v", refused)
	}
	root := t.TempDir()
	path := filepath.Join(root, "a."+ext)
	must(t, os.WriteFile(path, []byte("a made-up format"), 0o644))
	info, err := os.Stat(path)
	must(t, err)
	lib := memlib.New()
	must(t, lib.UpsertScan(tctx, root, []c.ScanEntry{{Name: "a." + ext, Kind: c.KindImage, Size: info.Size(), ModifiedAt: info.ModTime()}}))
	plat := platformtest.NewFake()
	core := NewCore(lib, plat, plat, aRun())
	core.DataDir = t.TempDir()
	memThumbs(core, &fakeMaker{})
	core.Thumbs.StandIns = thumbwork.NewStandIns(core.DataDir, core.Files)
	t.Cleanup(core.Thumbs.StandIns.Close)
	kept, err := previews.Open(core.DataDir)
	must(t, err)
	core.Thumbs.StandIns.Kept = kept
	ids, err := lib.QueryIDs(tctx, c.Query{})
	must(t, err)
	f, err := core.File(tctx, ids[0])
	must(t, err)
	return core, kept, f, path
}

// aPNG is a small picture.
func aPNG(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	must(t, png.Encode(&b, image.NewGray(image.Rect(0, 0, 4, 3))))
	return b.Bytes()
}

// Until its extension made a picture a file has none; then the thumbnail
// is made of the kept one, and the row says the original's size.
func TestAThumbnailIsMadeOfTheKeptPicture(t *testing.T) {
	t.Parallel()
	core, kept, f, path := previewCore(t, "madeup1")
	if core.Thumbs.Version(f) != "" || core.Thumbs.HasPicture(f) {
		t.Fatal("a picture before the extension made one")
	}
	if r := core.FileRow(f); r.DrawnBy != "maker" || r.Undrawn != api.UndrawnWaiting {
		t.Errorf("the row before: %q, %q", r.DrawnBy, r.Undrawn)
	}
	p := previews.Picture{Size: f.Size, ModTime: f.ModifiedAt.UnixNano(), Version: 2, Width: 4000, Height: 3000}
	must(t, kept.Put("maker", f.ID, p, aPNG(t)))
	v := core.Thumbs.Version(f)
	if v == "" || !core.Thumbs.HasPicture(f) {
		t.Fatal("no picture once it was made")
	}
	if r := core.FileRow(f); r.DrawnBy != "maker" || r.Undrawn != "" {
		t.Errorf("the row with one: %q, %q", r.DrawnBy, r.Undrawn)
	}
	_, err := core.Thumbs.Get(tctx, f, path, c.ThumbNormal)
	must(t, err)
	got, err := core.File(tctx, f.ID)
	must(t, err)
	if !got.Probed || got.Width != 4000 || got.Height != 3000 || got.StandIn.Source != thumbwork.ByExtension || got.StandIn.Width == 0 {
		t.Errorf("the row %+v", got)
	}
	p.Version = 3
	must(t, kept.Put("maker", f.ID, p, aPNG(t)))
	if core.Thumbs.Version(f) == v {
		t.Error("a later version of the pictures keeps the thumbnail")
	}
	f.Size++
	if core.Thumbs.Version(f) != "" {
		t.Error("a changed file keeps the picture of its old state")
	}
}

// The viewer's preview is made again of a later version of the extension's
// picture, as the thumbnail is, and kept until then.
func TestAPreviewIsMadeAgainOfALaterPicture(t *testing.T) {
	t.Parallel()
	core, kept, f, path := previewCore(t, "madeup6")
	maker := &fakeMaker{}
	core.Thumbs.Maker = maker
	p := previews.Picture{Size: f.Size, ModTime: f.ModifiedAt.UnixNano(), Version: 1, Width: 4000, Height: 3000}
	for i, version := range []int{1, 1, 2} {
		p.Version = version
		must(t, kept.Put("maker", f.ID, p, aPNG(t)))
		_, err := core.Thumbs.Preview(tctx, f, path)
		must(t, err)
		if got := int(maker.Calls.Load()); got != version {
			t.Errorf("preview %d, of version %d: the worker was asked %d times", i, version, got)
		}
	}
}

// What the extension said it has no picture of fails with the code of a
// built-in format without one, and no model reads it.
func TestAFileTheExtensionHasNoPictureOf(t *testing.T) {
	t.Parallel()
	for ext, tc := range map[string]struct {
		none previews.None
		code string
		row  string
	}{
		"madeup2": {previews.NoPreview, c.ErrNoPreview, api.UndrawnNone},
		"madeup3": {previews.Unreadable, c.ErrDecodeFailed, api.UndrawnUnreadable},
	} {
		core, kept, f, path := previewCore(t, ext)
		must(t, kept.Put("maker", f.ID, previews.Picture{Size: f.Size, ModTime: f.ModifiedAt.UnixNano(), Version: 1, None: tc.none}, nil))
		_, err := core.Thumbs.Get(tctx, f, path, c.ThumbNormal)
		var w *c.WorkerError
		if !errors.Is(err, thumbwork.ErrNoThumb) || !errors.As(err, &w) || w.Code != tc.code {
			t.Errorf("%s: %v, want %s", tc.none, err, tc.code)
		}
		if core.Thumbs.HasPicture(f) {
			t.Errorf("%s: the models may read it", tc.none)
		}
		if r := core.FileRow(f); r.Undrawn != tc.row {
			t.Errorf("%s: the row says %q", tc.none, r.Undrawn)
		}
	}
}

// The files are read again once for a later version of the previews, and
// not the first time.
func TestALaterVersionReadsTheFilesAgainOnce(t *testing.T) {
	t.Parallel()
	core, _, f, _ := previewCore(t, "madeup4")
	probed := func(want bool, when string) {
		t.Helper()
		got, err := core.File(tctx, f.ID)
		must(t, err)
		if got.Probed != want {
			t.Errorf("%s: probed %v", when, got.Probed)
		}
	}
	exts := []string{"madeup4"}
	must(t, core.Lib.SetProbe(tctx, f.ID, c.ProbeInfo{Width: 1, Height: 1, MD5: "m"}))
	must(t, core.previewsCaughtUp(tctx, "maker", exts, 1))
	probed(true, "the first version")
	must(t, core.previewsCaughtUp(tctx, "maker", exts, 2))
	probed(false, "a later version")
	if jobs, err := core.Lib.(*memlib.Library).Jobs(tctx); err != nil || len(jobs) != 1 || jobs[0].State != c.JobPending {
		t.Errorf("jobs %+v, %v", jobs, err)
	}
	must(t, core.Lib.SetProbe(tctx, f.ID, c.ProbeInfo{Width: 1, Height: 1, MD5: "m"}))
	must(t, core.previewsCaughtUp(tctx, "maker", exts, 2))
	probed(true, "the same version again")
}

// A preview line's files leave out those the never-send rules hold back.
func TestThePreviewFilesLeaveOutTheHeldBack(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	got, err := r.k.extensionPreviewFiles(tctx, nil, []string{"png"})
	must(t, err)
	if len(got) != 1 || got[0].ID != r.ids["a.png"] {
		t.Fatalf("files %+v, want only a.png's %d of %v", got, r.ids["a.png"], r.ids)
	}
}
