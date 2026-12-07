package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"
	"reflib/internal/palette"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// aWebP is a small WebP image of the worker's tests, as a thumbnail is
// stored.
func aWebP(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "worker", "testdata", "formats", "whole.webp"))
	must(t, err)
	return b
}

// webpMaker makes every thumbnail of the WebP image.
type webpMaker struct{ data []byte }

func (m webpMaker) Thumbnail(_ context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error) {
	return c.ThumbnailResult{Width: 4, Height: 3, Data: m.data}, nil
}

// paletteLib is a core over a library folder with the thumbnails and the
// palettes, and no background running.
type paletteLib struct {
	core   *Core
	store  c.ThumbStore
	pals   *Palettes
	dir    string
	held   bool
	thumbs []byte
}

func newPaletteLib(t *testing.T) *paletteLib {
	t.Helper()
	p := &paletteLib{dir: filepath.Join(t.TempDir(), "lib"), store: thumbs.NewMemory(), thumbs: aWebP(t)}
	p.core = NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	p.core.Thumbs = thumbwork.NewThumbs(p.store, webpMaker{p.thumbs}, p.core.Lib, p.core.Files)
	p.pals = NewPalettes(p.core.Lib, p.store, thumbwork.ProbedExts())
	p.core.UsePalettes(p.pals)
	p.pals.Held = func() bool { return p.held }
	d, err := p.core.Lib.EnsureDir(tctx, p.dir)
	must(t, err)
	must(t, p.core.Lib.SetLibrary(tctx, d.ID, true))
	return p
}

// image lists an image of the library, read by the worker, and gives its
// ID.
func (p *paletteLib) image(t *testing.T, name string) c.FileID {
	t.Helper()
	at := time.Unix(1_700_000_000, 0)
	must(t, p.core.Lib.UpsertScan(tctx, p.dir, []c.ScanEntry{{Name: name, Kind: c.KindImage, Size: 9, CreatedAt: at, ModifiedAt: at}}))
	d, err := p.core.Lib.DirByPath(tctx, p.dir)
	must(t, err)
	ids, err := p.core.Lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{d.ID}})
	must(t, err)
	files, err := p.core.Lib.Files(tctx, ids)
	must(t, err)
	for _, f := range files {
		if f.Name == name {
			must(t, p.core.Lib.SetProbe(tctx, f.ID, c.ProbeInfo{Width: 4, Height: 3}))
			return f.ID
		}
	}
	t.Fatalf("%s has no row", name)
	return 0
}

// palette is the file's palette; ok is false when it has none.
func (p *paletteLib) palette(t *testing.T, id c.FileID) (c.Palette, bool) {
	t.Helper()
	got, err := p.core.Lib.Palettes(tctx, []c.FileID{id})
	must(t, err)
	pal, ok := got[id]
	return pal, ok
}

func TestAThumbnailMadeGetsItsPalette(t *testing.T) {
	p := newPaletteLib(t)
	id := p.image(t, "a.webp")
	files, err := p.core.Lib.Files(tctx, []c.FileID{id})
	must(t, err)
	_, err = p.core.Thumbs.Get(tctx, files[0], filepath.Join(p.dir, "a.webp"), c.ThumbNormal)
	must(t, err)
	pal, ok := p.palette(t, id)
	if !ok || pal.Version != palette.Version || len(pal.Swatches) == 0 {
		t.Fatalf("the thumbnail's palette: %+v, %v", pal, ok)
	}
	_, err = p.core.Thumbs.Get(tctx, files[0], filepath.Join(p.dir, "a.webp"), c.ThumbLarge)
	must(t, err)
	if again, _ := p.palette(t, id); len(again.Swatches) != len(pal.Swatches) {
		t.Errorf("the large thumbnail changed the palette: %+v", again)
	}
}

// While the work is held a thumbnail made only wakes the job, which makes
// the palette once it may.
func TestAThumbnailMadeWhileHeldWaitsForTheJob(t *testing.T) {
	p := newPaletteLib(t)
	id := p.image(t, "a.webp")
	p.held = true
	p.pals.Made(tctx, id, p.thumbs)
	if _, ok := p.palette(t, id); ok {
		t.Fatal("a palette was made while the work was held")
	}
	if !woken(p.pals.Wake) {
		t.Error("the job was not woken")
	}
}

// The job makes the palettes of the images with a thumbnail, newest
// first; one whose thumbnail cannot be read gets none, so it is not read
// again; one with no thumbnail waits for it.
func TestThePaletteJobFillsInTheLibrary(t *testing.T) {
	p := newPaletteLib(t)
	first := p.image(t, "first.webp")
	broken := p.image(t, "broken.png")
	waiting := p.image(t, "waiting.png")
	must(t, p.store.Put(tctx, first, c.ThumbNormal, "v1", p.thumbs))
	must(t, p.store.Put(tctx, broken, c.ThumbNormal, "v1", []byte("not a picture")))
	must(t, p.pals.pass(tctx))
	if pal, ok := p.palette(t, first); !ok || len(pal.Swatches) == 0 {
		t.Errorf("the first file: %+v, %v", pal, ok)
	}
	if pal, ok := p.palette(t, broken); !ok || len(pal.Swatches) != 0 {
		t.Errorf("an unreadable thumbnail: %+v, %v", pal, ok)
	}
	if _, ok := p.palette(t, waiting); ok {
		t.Error("a file with no thumbnail got a palette")
	}
	left, err := p.core.Lib.CountUnpaletted(tctx, palette.Version, p.pals.exts)
	must(t, err)
	if left != 1 {
		t.Errorf("%d left, want the one with no thumbnail", left)
	}
}

// A pass waits while the work is held and ends with its context.
func TestThePaletteJobWaitsWhileHeld(t *testing.T) {
	p := newPaletteLib(t)
	id := p.image(t, "a.webp")
	must(t, p.store.Put(tctx, id, c.ThumbNormal, "v1", p.thumbs))
	p.held = true
	ctx, cancel := context.WithTimeout(tctx, 50*time.Millisecond)
	defer cancel()
	if err := p.pals.pass(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a held pass ended with %v", err)
	}
	if _, ok := p.palette(t, id); ok {
		t.Error("a held pass made a palette")
	}
}

func TestThePaletteServiceSaysAFilesPaletteAndThoseLikeIt(t *testing.T) {
	p := newPaletteLib(t)
	s := NewPaletteService(p.core.Base, p.pals.Exts())
	red, _ := palette.FromHex("#ff0000")
	white, _ := palette.FromHex("#ffffff")
	asked, like, none := p.image(t, "a.png"), p.image(t, "b.png"), p.image(t, "c.png")
	pal := c.Palette{Version: palette.Version, Swatches: []c.Swatch{{Lab: red, Share: 700}, {Lab: white, Share: 300}}}
	must(t, p.core.Lib.SetPalette(tctx, asked, pal))
	must(t, p.core.Lib.SetPalette(tctx, like, pal))
	got, err := s.Palette(int64(asked))
	must(t, err)
	if !got.Made || len(got.Swatches) != 2 || got.Swatches[0] != (api.PaletteSwatch{Hex: "#ff0000", Share: 700}) {
		t.Errorf("the palette: %+v", got)
	}
	if got, err := s.Palette(int64(none)); err != nil || got.Made || len(got.Swatches) != 0 {
		t.Errorf("no palette yet: %+v, %v", got, err)
	}
	var apiErr *api.APIError
	if _, err := s.Palette(9999); !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonFileUnknown {
		t.Errorf("an unknown file: %v", err)
	}
	found, err := s.PaletteLike(tctx, api.PaletteQuery{File: int64(asked)})
	must(t, err)
	if !found.Made || len(found.Files) != 1 || found.Files[0].ID != int64(like) || found.Distance[0] != 0 {
		t.Errorf("like the palette: %+v", found)
	}
	if found, err := s.PaletteLike(tctx, api.PaletteQuery{File: int64(none)}); err != nil || found.Made || len(found.Files) != 0 {
		t.Errorf("like no palette: %+v, %v", found, err)
	}
}

func TestTheRowsOfAColourSearchComeWithTheirPalettes(t *testing.T) {
	p := newPaletteLib(t)
	s := NewPaletteService(p.core.Base, p.pals.Exts())
	red, _ := palette.FromHex("#ff0000")
	white, _ := palette.FromHex("#ffffff")
	a, b := p.image(t, "a.png"), p.image(t, "b.png")
	must(t, p.core.Lib.SetPalette(tctx, a, c.Palette{Version: palette.Version, Swatches: []c.Swatch{{Lab: white, Share: 700}, {Lab: red, Share: 300}}}))
	got, err := s.Palettes([]int64{int64(b), int64(a)}, "harbour color:#f00")
	must(t, err)
	if len(got) != 2 || got[0].Made || got[1].File != int64(a) || !got[1].Made || got[1].Matched != "#ff0000" {
		t.Errorf("the rows' palettes: %+v", got)
	}
	plain, err := s.Palettes([]int64{int64(a)}, "")
	must(t, err)
	if plain[0].Matched != "" {
		t.Errorf("no colour searched, yet marked %q", plain[0].Matched)
	}
	cover, err := s.Coverage()
	must(t, err)
	if cover != (api.PaletteCoverage{Images: 2, Read: 1}) {
		t.Errorf("coverage %+v, want 1 of 2", cover)
	}
}

func TestClosenessFollowsTheLimits(t *testing.T) {
	for d, want := range map[int]string{
		0: api.CloseVery, palette.VeryClose - 1: api.CloseVery, palette.VeryClose: api.CloseNear, palette.Close: api.CloseSomewhat,
	} {
		if got := closeness(d); got != want {
			t.Errorf("distance %d: %s, want %s", d, got, want)
		}
	}
}
