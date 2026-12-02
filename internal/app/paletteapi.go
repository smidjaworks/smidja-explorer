package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/palette"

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
	out := api.FilePalette{File: file, Made: made, Swatches: []api.PaletteSwatch{}}
	for _, sw := range p.Swatches {
		out.Swatches = append(out.Swatches, api.PaletteSwatch{Hex: palette.Hex(sw.Lab), Share: sw.Share})
	}
	return out, nil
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
	p, made, err := s.core.paletteOf(ctx, asked)
	if err != nil || !made {
		return api.PaletteResult{Made: made, Files: []api.FileRow{}, Distance: []int{}}, err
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
	out := api.PaletteResult{Made: true, Files: rows, Distance: conv.Map(rows, func(r api.FileRow) int { return distance[r.ID] })}
	return out, nil
}
