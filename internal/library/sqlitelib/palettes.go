package sqlitelib

import (
	"context"
	"strings"

	"reflib/internal/sqlitedb"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/palette"
)

// The palettes (ADR 0057): a row per file in palettes, its colours in
// palette_colours, each filed by its cell of OKLab so a colour searched
// for reads the index of the cells near it and nothing else.

func (l *Library) SetPalette(ctx context.Context, file c.FileID, p c.Palette) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "files", int64(file)); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*paletteRow)(nil)).Where("file_id = ?", int64(file)).Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.NewInsert().Model(&paletteRow{FileID: int64(file), Version: p.Version}).Exec(ctx); err != nil {
			return err
		}
		if len(p.Swatches) == 0 {
			return nil
		}
		rows := make([]paletteColourRow, len(p.Swatches))
		for i, s := range p.Swatches {
			rows[i] = paletteColourRow{
				FileID: int64(file), Rank: i, L: s.L, A: s.A, B: s.B, Share: s.Share, Cell: palette.Cell(s.Lab),
			}
		}
		_, err := tx.NewInsert().Model(&rows).Exec(ctx)
		return err
	})
}

func (l *Library) Palettes(ctx context.Context, files []c.FileID) (map[c.FileID]c.Palette, error) {
	out := map[c.FileID]c.Palette{}
	if len(files) == 0 {
		return out, nil
	}
	ids := bun.List(conv.Plain(files))
	err := l.readTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var heads []paletteRow
		if err := tx.NewSelect().Model(&heads).Where("file_id IN (?)", ids).Scan(ctx); err != nil {
			return err
		}
		for _, h := range heads {
			out[c.FileID(h.FileID)] = c.Palette{Version: h.Version, Swatches: []c.Swatch{}}
		}
		return colours(ctx, tx.NewSelect().Model((*paletteColourRow)(nil)).Column("file_id").Where("file_id IN (?)", ids), tx, out)
	})
	return out, err
}

func (l *Library) CountPalettesIn(ctx context.Context, q c.Query) (int, error) {
	sel, err := l.matching(q)
	if err != nil {
		return 0, err
	}
	return l.countOf(ctx, l.db.NewSelect().Model((*paletteRow)(nil)).Column("file_id").Where("file_id IN (?)", sel))
}

// colours reads the colours of the files of sel, a select of file IDs,
// into the palettes of out, in their order; a file not in out gets a
// palette of its own.
//
// The rows are scanned column by column: "like this palette" reads tens
// of thousands of them, and a model's reflection doubled the time.
func colours(ctx context.Context, sel *bun.SelectQuery, db bun.IDB, out map[c.FileID]c.Palette) error {
	rows, err := db.NewSelect().Model((*paletteColourRow)(nil)).Column("file_id", "l", "a", "b", "share").
		Where("file_id IN (?)", sel).Order("file_id", "rank").Rows(ctx)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var file int64
		var s c.Swatch
		if err := rows.Scan(&file, &s.L, &s.A, &s.B, &s.Share); err != nil {
			return err
		}
		p := out[c.FileID(file)]
		p.Swatches = append(p.Swatches, s)
		out[c.FileID(file)] = p
	}
	return rows.Err()
}

func (l *Library) Unpaletted(ctx context.Context, version int, exts []string, before c.FileID, limit int) ([]c.File, error) {
	var rows []fileRow
	if err := unpalettedPage(l.db.NewSelect().Model(&rows), version, exts, before, limit).Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, fileRow.file), nil
}

// unpalettedPage is a page of Unpaletted: the files before the cursor
// (none for the first page), the newest first.
func unpalettedPage(sel *bun.SelectQuery, version int, exts []string, before c.FileID, limit int) *bun.SelectQuery {
	sel = unpaletted(sel, version, exts, pagedFile)
	if before != 0 {
		sel = sel.Where("f.id < ?", int64(before))
	}
	return sel.Order("f.id DESC").Apply(sqlitedb.Limit(limit))
}

func (l *Library) CountUnpaletted(ctx context.Context, version int, exts []string) (int, error) {
	n, err := unpaletted(l.db.NewSelect().Model((*fileRow)(nil)), version, exts, countedFile).Count(ctx)
	return int(n), err
}

// unpaletted keeps the files of every page of Unpaletted; base is
// countedFile, or pagedFile for a page.
func unpaletted(sel *bun.SelectQuery, version int, exts []string, base string) *bun.SelectQuery {
	if len(exts) == 0 {
		return sel.Where("0")
	}
	return sel.Where("f.kind = ?", c.KindImage).Where("f.ext IN (?)", bun.List(exts)).
		Where("f.probed").Where(base).
		Where("NOT EXISTS (SELECT 1 FROM palettes AS pl WHERE pl.file_id = f.id AND pl.version = ?)", version)
}

// nearColour tests a file for a colour as a palette.Match does: its
// arguments are those of nearArgs. The cells near the colour are read
// through palette_colours_cell, once for the query.
const nearColour = `f.id IN (SELECT pc.file_id FROM palette_colours AS pc
	WHERE pc.cell IN (?) AND pc.share >= ? AND (pc.l - ?) * (pc.l - ?) + (pc.a - ?) * (pc.a - ?) + (pc.b - ?) * (pc.b - ?) <= ?)`

// nearArgs are nearColour's arguments for the test.
func nearArgs(m palette.Match) []any {
	v := m.Lab
	return []any{bun.List(palette.Cells(v, m.Near)), m.Share, v.L, v.L, v.A, v.A, v.B, v.B, m.Near * m.Near}
}

// byColours: every colour not negated, none of the negated ones.
func byColours(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	for _, t := range q.Colours {
		cond := nearColour
		if t.Negated {
			cond = "NOT " + cond
		}
		sel = sel.Where(cond, nearArgs(palette.ColourMatch(t.Lab))...)
	}
	return sel
}

// colourCover is how much of a file's image the colours near one colour
// cover, as palette.Match.Cover adds it up; its arguments are coverArgs.
const colourCover = `(SELECT TOTAL(pc.share) FROM palette_colours AS pc WHERE pc.file_id = f.id
	AND (pc.l - ?) * (pc.l - ?) + (pc.a - ?) * (pc.a - ?) + (pc.b - ?) * (pc.b - ?) <= ?)`

// coverArgs are colourCover's arguments for a colour.
func coverArgs(m palette.Match) []any {
	v := m.Lab
	return []any{v.L, v.L, v.A, v.A, v.B, v.B, m.Near * m.Near}
}

// byCover sorts by "Best match" with colours and no words (ADR 0057): by
// palette.Covered, the least cover of the colours searched, the most
// first; Ascending turns it round. The expression is made of the constant
// colourCover alone, one per colour, its values bound.
func byCover(sel *bun.SelectQuery, q c.Query, ascending bool) *bun.SelectQuery {
	var parts []string
	var args []any
	for _, t := range q.Colours {
		if !t.Negated {
			parts = append(parts, colourCover)
			args = append(args, coverArgs(palette.ColourMatch(t.Lab))...)
		}
	}
	expr := parts[0]
	if len(parts) > 1 {
		expr = "MIN(" + strings.Join(parts, ", ") + ")"
	}
	return sel.OrderExpr(expr+direction(ascending), args...)
}

func (l *Library) PalettesLike(ctx context.Context, p c.Palette, q c.Query, limit int) ([]c.PaletteHit, error) {
	m, ok := palette.LikeMatch(p)
	if !ok {
		return []c.PaletteHit{}, nil
	}
	sel, err := l.matching(q)
	if err != nil {
		return nil, err
	}
	sel = sel.Where(nearColour, nearArgs(m)...)
	found := map[c.FileID]c.Palette{}
	if err := colours(ctx, sel, l.db, found); err != nil {
		return nil, err
	}
	return palette.Rank(p, found, limit), nil
}
