package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/palette"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// PaletteService is the colour palettes as the UI calls them (ADR 0057).
type PaletteService struct{ core *Core }

var _ api.PaletteAPI = (*PaletteService)(nil)

func NewPaletteService(core *Core) *PaletteService { return &PaletteService{core: core} }

// How many files "like this palette" returns.
const (
	paletteLikeLimit = 200
	paletteLikeMax   = 1000
)

// Palette is the file's palette, with each colour as a hex code.
func (s *PaletteService) Palette(file int64) (api.FilePalette, error) {
	p, made, err := s.core.paletteOf(context.Background(), c.FileID(file))
	if err != nil {
		return api.FilePalette{}, err
	}
	return filePalette(c.FileID(file), p, made, nil), nil
}

// filePalette is a palette as the UI gets it, its band for the colours
// searched marked.
func filePalette(file c.FileID, p c.Palette, made bool, colours []c.ColourTerm) api.FilePalette {
	out := api.FilePalette{File: int64(file), Made: made, Swatches: []api.PaletteSwatch{}}
	for _, sw := range p.Swatches {
		out.Swatches = append(out.Swatches, api.PaletteSwatch{Hex: palette.Hex(sw.Lab), Share: sw.Share})
	}
	if at := palette.Nearest(p, colours); at >= 0 {
		out.Matched = out.Swatches[at].Hex
	}
	return out
}

// Palettes are the palettes of the rows on screen, each one's band for
// the colours the text searches marked.
func (s *PaletteService) Palettes(files []int64, text string) ([]api.FilePalette, error) {
	ids := conv.Typed[c.FileID](files)
	got, err := s.core.Lib.Palettes(context.Background(), ids)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	colours := search.Parse(text).Colours
	return conv.Map(ids, func(id c.FileID) api.FilePalette {
		p, made := got[id]
		return filePalette(id, p, made, colours)
	}), nil
}

// paletteOf is a known file's palette; made is false when it has none.
func (k *Core) paletteOf(ctx context.Context, file c.FileID) (p c.Palette, made bool, err error) {
	files, err := k.Lib.Files(ctx, []c.FileID{file})
	if err != nil {
		return c.Palette{}, false, storeError(err, errFileUnknown())
	}
	if len(files) == 0 {
		return c.Palette{}, false, errFileUnknown()
	}
	got, err := k.Lib.Palettes(ctx, []c.FileID{file})
	if err != nil {
		return c.Palette{}, false, storeError(err, errFileUnknown())
	}
	p, made = got[file]
	return p, made, nil
}

// PaletteLike lists the files of the scope with a palette like the
// file's, the file itself left out.
func (s *PaletteService) PaletteLike(ctx context.Context, q api.PaletteQuery) (api.PaletteResult, error) {
	asked := c.FileID(q.File)
	empty := api.PaletteResult{Files: []api.FileRow{}, Distance: []int{}, Closeness: []string{}, Palettes: []api.FilePalette{}}
	p, made, err := s.core.paletteOf(ctx, asked)
	if err != nil || !made {
		empty.Made = made
		return empty, err
	}
	limit := pageLimit(q.Limit, paletteLikeLimit, paletteLikeMax)
	hits, err := s.core.Lib.PalettesLike(ctx, p, s.core.scopeQuery(q.Scope, q.Dir), limit+1)
	if err != nil {
		return api.PaletteResult{}, storeError(err, errFolderUnknown())
	}
	distance := map[int64]int{}
	ids := []int64{}
	for _, h := range hits {
		if h.File != asked && len(ids) < limit {
			ids = append(ids, int64(h.File))
			distance[int64(h.File)] = h.Distance
		}
	}
	rows, err := NewLibraryService(s.core).Rows(ids)
	if err != nil {
		return api.PaletteResult{}, err
	}
	found := conv.Map(rows, func(r api.FileRow) int64 { return r.ID })
	palettes, err := s.Palettes(found, "")
	if err != nil {
		return api.PaletteResult{}, err
	}
	out := api.PaletteResult{Made: true, Files: rows, Palettes: palettes}
	out.Distance = conv.Map(rows, func(r api.FileRow) int { return distance[r.ID] })
	out.Closeness = conv.Map(out.Distance, closeness)
	return out, nil
}

// closeness is how alike a distance is, as an api Close code.
func closeness(distance int) string {
	switch {
	case distance < palette.VeryClose:
		return api.CloseVery
	case distance < palette.Close:
		return api.CloseNear
	default:
		return api.CloseSomewhat
	}
}

// Coverage is how many library images get a palette, and how many have
// theirs of the current version: no palette has version 0, so the images
// without one of it are all of them.
func (s *PaletteService) Coverage() (api.PaletteCoverage, error) {
	ctx := context.Background()
	exts := probedExts()
	images, err := s.core.Lib.CountUnpaletted(ctx, 0, exts)
	if err != nil {
		return api.PaletteCoverage{}, storeError(err, errFileUnknown())
	}
	left, err := s.core.Lib.CountUnpaletted(ctx, palette.Version, exts)
	if err != nil {
		return api.PaletteCoverage{}, storeError(err, errFileUnknown())
	}
	return api.PaletteCoverage{Images: images, Read: images - left}, nil
}
