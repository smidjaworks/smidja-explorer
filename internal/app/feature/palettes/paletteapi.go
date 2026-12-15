package palettes

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/palette"
	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// PaletteService is the colour palettes as the UI calls them (ADR 0057).
type PaletteService struct {
	b    *base.Base
	exts func() []string // the extensions whose images get a palette
}

var _ api.PaletteAPI = (*PaletteService)(nil)

// NewPaletteService is the palettes of the base's library, of the images
// of exts.
func NewPaletteService(b *base.Base, exts func() []string) *PaletteService {
	return &PaletteService{b: b, exts: exts}
}

// Palette is the file's palette, with each colour as a hex code.
func (s *PaletteService) Palette(file int64) (api.FilePalette, error) {
	ctx := context.Background()
	if _, err := s.b.File(ctx, c.FileID(file)); err != nil {
		return api.FilePalette{}, err
	}
	p, made, err := PaletteOf(ctx, s.b, c.FileID(file))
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
	ctx := context.Background()
	ids, err := s.b.ShownFiles(ctx, conv.Typed[c.FileID](files))
	if err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	got, err := s.b.Lib.Palettes(ctx, ids)
	if err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	colours := search.Parse(text).Colours
	return conv.Map(ids, func(id c.FileID) api.FilePalette {
		p, made := got[id]
		return filePalette(id, p, made, colours)
	}), nil
}

// PaletteOf is a known file's palette; made is false when it has none.
func PaletteOf(ctx context.Context, k *base.Base, file c.FileID) (p c.Palette, made bool, err error) {
	files, err := k.Lib.Files(ctx, []c.FileID{file})
	if err != nil {
		return c.Palette{}, false, apierr.Store(err, apierr.FileUnknown())
	}
	if len(files) == 0 {
		return c.Palette{}, false, apierr.FileUnknown()
	}
	got, err := k.Lib.Palettes(ctx, []c.FileID{file})
	if err != nil {
		return c.Palette{}, false, apierr.Store(err, apierr.FileUnknown())
	}
	p, made = got[file]
	return p, made, nil
}

// PaletteLike lists the files of the scope with a palette like the
// file's, the file itself left out.
func (s *PaletteService) PaletteLike(ctx context.Context, q api.PaletteQuery) (api.PaletteResult, error) {
	asked := c.FileID(q.File)
	empty := api.PaletteResult{Files: []api.FileRow{}, Distance: []int{}, Closeness: []string{}, Palettes: []api.FilePalette{}}
	if _, err := s.b.File(ctx, asked); err != nil {
		return empty, err
	}
	p, made, err := PaletteOf(ctx, s.b, asked)
	if err != nil || !made {
		empty.Made = made
		return empty, err
	}
	limit := base.ScopedLimit(q.ScopeQuery)
	hits, err := s.b.Lib.PalettesLike(ctx, p, s.b.ScopeQuery(q.ScopeQuery), limit+1)
	if err != nil {
		return api.PaletteResult{}, apierr.Store(err, apierr.FolderUnknown())
	}
	distance := map[c.FileID]int{}
	ids := []c.FileID{}
	for _, h := range hits {
		if h.File != asked && len(ids) < limit {
			ids = append(ids, h.File)
			distance[h.File] = h.Distance
		}
	}
	rows, near, err := base.RowsWith(ctx, s.b, ids, distance)
	if err != nil {
		return api.PaletteResult{}, err
	}
	found := conv.Map(rows, func(r api.FileRow) int64 { return r.ID })
	palettes, err := s.Palettes(found, "")
	if err != nil {
		return api.PaletteResult{}, err
	}
	out := api.PaletteResult{Made: true, Files: rows, Palettes: palettes, Distance: near}
	out.Closeness = conv.Map(near, closeness)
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
	images, err := s.b.Lib.CountUnpaletted(ctx, 0, s.exts())
	if err != nil {
		return api.PaletteCoverage{}, apierr.Store(err, apierr.FileUnknown())
	}
	left, err := s.b.Lib.CountUnpaletted(ctx, palette.Version, s.exts())
	if err != nil {
		return api.PaletteCoverage{}, apierr.Store(err, apierr.FileUnknown())
	}
	return api.PaletteCoverage{Images: images, Read: images - left}, nil
}
