package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/app/feature/palettes"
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
// palettes as the assembly wires them, and no background running.
type paletteLib struct {
	core   *Core
	store  c.ThumbStore
	pals   *palettes.Palettes
	dir    string
	held   bool
	thumbs []byte
}

func newPaletteLib(t *testing.T) *paletteLib {
	t.Helper()
	p := &paletteLib{dir: filepath.Join(t.TempDir(), "lib"), store: thumbs.NewMemory(), thumbs: aWebP(t)}
	p.core = NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	p.core.Thumbs = thumbwork.NewThumbs(p.store, webpMaker{p.thumbs}, p.core.Lib, p.core.Files)
	p.pals = palettes.NewPalettes(p.core.Lib, p.store, thumbwork.ProbedExts())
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
	t.Parallel()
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
