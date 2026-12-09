package memlib

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
	"reflib/internal/palette"
)

// The palettes (ADR 0057), by file; the map is made on first use.

func (l *Library) SetPalette(_ context.Context, file c.FileID, p c.Palette) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.files[file] == nil {
		return c.ErrNoRow
	}
	if l.palettes == nil {
		l.palettes = map[c.FileID]c.Palette{}
	}
	l.palettes[file] = copyPalette(p)
	return nil
}

// copyPalette is p with swatches of its own, never nil.
func copyPalette(p c.Palette) c.Palette {
	return c.Palette{Version: p.Version, Swatches: append([]c.Swatch{}, p.Swatches...)}
}

func (l *Library) Palettes(_ context.Context, files []c.FileID) (map[c.FileID]c.Palette, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[c.FileID]c.Palette{}
	for _, f := range files {
		if p, ok := l.palettes[f]; ok {
			out[f] = copyPalette(p)
		}
	}
	return out, nil
}

func (l *Library) CountPalettesIn(ctx context.Context, q c.Query) (int, error) {
	files, err := l.matchingIDs(ctx, q)
	if err != nil {
		return 0, err
	}
	palettes, err := l.Palettes(ctx, files)
	return len(palettes), err
}

func (l *Library) Unpaletted(_ context.Context, version int, exts []string, before c.FileID, limit int) ([]c.File, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.File{}
	for id, f := range l.files {
		if (before == 0 || id < before) && l.unpaletted(f, version, exts) {
			out = append(out, *f)
		}
	}
	slices.SortFunc(out, func(x, y c.File) int { return cmp.Compare(y.ID, x.ID) })
	out = conv.First(out, limit)
	return out, nil
}

func (l *Library) CountUnpaletted(ctx context.Context, version int, exts []string) (int, error) {
	files, err := l.Unpaletted(ctx, version, exts, 0, -1)
	return len(files), err
}

// unpaletted says whether Unpaletted lists the file. The lock is held.
func (l *Library) unpaletted(f *c.File, version int, exts []string) bool {
	p, ok := l.palettes[f.ID]
	return f.Kind == c.KindImage && slices.Contains(exts, c.FileExt(f.Name)) && f.Probed &&
		l.counted(f.ID) && (!ok || p.Version != version)
}

// colours: every colour not negated, none of the negated ones. The lock
// is held.
func (l *Library) colours(f c.FileID, terms []c.ColourTerm) bool {
	for _, t := range terms {
		if palette.ColourMatch(t.Lab).In(l.palettes[f]) == t.Negated {
			return false
		}
	}
	return true
}

// coverScores is how much of each file's image the colours searched cover,
// for "Best match" without words (palette.Covered). The lock is held.
func (l *Library) coverScores(files []*c.File, terms []c.ColourTerm) map[c.FileID]float64 {
	out := make(map[c.FileID]float64, len(files))
	for _, f := range files {
		out[f.ID] = float64(palette.Covered(l.palettes[f.ID], terms))
	}
	return out
}

func (l *Library) PalettesLike(ctx context.Context, p c.Palette, q c.Query, limit int) ([]c.PaletteHit, error) {
	m, ok := palette.LikeMatch(p)
	if !ok {
		return []c.PaletteHit{}, nil
	}
	ids, err := l.matchingIDs(ctx, q)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	found := map[c.FileID]c.Palette{}
	for _, id := range ids {
		if other, ok := l.palettes[id]; ok && m.In(other) {
			found[id] = other
		}
	}
	return palette.Rank(p, found, limit), nil
}
