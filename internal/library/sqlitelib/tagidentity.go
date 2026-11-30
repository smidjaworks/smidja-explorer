package sqlitelib

import (
	"cmp"
	"context"
	"slices"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// Tag identity (ADR 0049): a character's series, the owner's check of an
// alias, the tags a tag is confirmed with, and the name census' stated
// kinds.

// withSeries fills the series of the characters among tags.
func withSeries(ctx context.Context, db bun.IDB, tags []c.Tag) error {
	var rows []seriesRow
	if err := db.NewSelect().Model(&rows).Order("character_id", "series_id").Scan(ctx); err != nil {
		return err
	}
	of := map[c.TagID][]c.TagID{}
	for _, r := range rows {
		of[c.TagID(r.CharacterID)] = append(of[c.TagID(r.CharacterID)], c.TagID(r.SeriesID))
	}
	for i := range tags {
		tags[i].Series = of[tags[i].ID]
	}
	return nil
}

// dropUnfitSeries deletes the series rows a tag of its type cannot have:
// as a character when it is none, as a series when it is none.
func dropUnfitSeries(ctx context.Context, tx bun.Tx, row tagRow) error {
	q := tx.NewDelete().Model((*seriesRow)(nil))
	switch c.TagType(row.Type) {
	case c.TagCharacter:
		q = q.Where("series_id = ?", row.ID)
	case c.TagSeries:
		q = q.Where("character_id = ?", row.ID)
	default:
		q = q.Where("character_id = ? OR series_id = ?", row.ID, row.ID)
	}
	_, err := q.Exec(ctx)
	return err
}

// moveCharacters gives series into the characters of series from; the
// rows of from go with it.
func moveCharacters(ctx context.Context, tx bun.Tx, from, into int64) error {
	var chars []int64
	if err := tx.NewSelect().Model((*seriesRow)(nil)).Column("character_id").
		Where("series_id = ?", from).Order("character_id").Scan(ctx, &chars); err != nil || len(chars) == 0 {
		return err
	}
	rows := mapSlice(chars, func(id int64) seriesRow { return seriesRow{CharacterID: id, SeriesID: into} })
	_, err := tx.NewInsert().Model(&rows).On("CONFLICT (character_id, series_id) DO NOTHING").Exec(ctx)
	return err
}

// SetSeries replaces a character's series, writing only the rows that change.
func (l *Library) SetSeries(ctx context.Context, step c.StepID, character c.TagID, series []c.TagID) error {
	want := sqlitedb.IDs(uniqueIDs(series))
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := mustBeOfType(ctx, tx, c.TagCharacter, []int64{int64(character)}); err != nil {
			return err
		}
		if err := mustBeOfType(ctx, tx, c.TagSeries, want); err != nil {
			return err
		}
		var have []int64
		if err := tx.NewSelect().Model((*seriesRow)(nil)).Column("series_id").
			Where("character_id = ?", int64(character)).Scan(ctx, &have); err != nil {
			return err
		}
		return replaceSeries(ctx, tx, int64(character), have, want)
	})
}

// replaceSeries deletes the series of a character not wanted and adds the
// wanted ones it does not have.
func replaceSeries(ctx context.Context, tx bun.Tx, character int64, have, want []int64) error {
	gone := slices.DeleteFunc(slices.Clone(have), func(id int64) bool { return slices.Contains(want, id) })
	added := slices.DeleteFunc(slices.Clone(want), func(id int64) bool { return slices.Contains(have, id) })
	if len(gone) > 0 {
		if _, err := tx.NewDelete().Model((*seriesRow)(nil)).Where("character_id = ?", character).
			Where("series_id IN (?)", bun.List(gone)).Exec(ctx); err != nil {
			return err
		}
	}
	if len(added) == 0 {
		return nil
	}
	rows := mapSlice(added, func(id int64) seriesRow { return seriesRow{CharacterID: character, SeriesID: id} })
	_, err := tx.NewInsert().Model(&rows).Exec(ctx)
	return err
}

// uniqueIDs is the IDs sorted, each once.
func uniqueIDs[T cmp.Ordered](ids []T) []T {
	out := slices.Clone(ids)
	slices.Sort(out)
	return slices.Compact(out)
}

// mustBeOfType says ErrNoRow unless every tag of ids is of type t.
func mustBeOfType(ctx context.Context, tx bun.Tx, t c.TagType, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	n, err := tx.NewSelect().Model((*tagRow)(nil)).Where("id IN (?)", bun.List(ids)).
		Where("type = ?", string(t)).Count(ctx)
	if err == nil && n != int64(len(ids)) {
		return c.ErrNoRow
	}
	return err
}

// Series lists the series of each character, by ID.
func (l *Library) Series(ctx context.Context, characters []c.TagID) (map[c.TagID][]c.TagID, error) {
	out := map[c.TagID][]c.TagID{}
	err := eachChunk(characters, func(part []int64) error {
		var rows []seriesRow
		if err := l.db.NewSelect().Model(&rows).Where("character_id IN (?)", bun.List(part)).
			Order("character_id", "series_id").Scan(ctx); err != nil {
			return err
		}
		for _, r := range rows {
			out[c.TagID(r.CharacterID)] = append(out[c.TagID(r.CharacterID)], c.TagID(r.SeriesID))
		}
		return nil
	})
	return out, err
}

// Characters lists the characters of a series, by ID.
func (l *Library) Characters(ctx context.Context, series c.TagID) ([]c.TagID, error) {
	var ids []int64
	err := l.db.NewSelect().Model((*seriesRow)(nil)).Column("character_id").
		Where("series_id = ?", int64(series)).Order("character_id").Scan(ctx, &ids)
	return mapSlice(ids, func(id int64) c.TagID { return c.TagID(id) }), err
}

// CheckAlias keeps the owner's "It is the same" on an alias.
func (l *Library) CheckAlias(ctx context.Context, step c.StepID, text string) error {
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		return changed(tx.NewUpdate().Model((*aliasRow)(nil)).Set("checked_at = ?", nanos(l.clock())).
			Where("text = ?", text).Exec(ctx))
	})
}

// Related counts the other tags confirmed on the library files on disk that
// have tag confirmed: one self-join of file_tags (ADR 0049 §4).
func (l *Library) Related(ctx context.Context, tag c.TagID) ([]c.TagCooccurrence, error) {
	var rows []tagCount
	q := l.db.NewSelect().TableExpr("file_tags AS a").
		Join("JOIN file_tags AS b ON b.file_id = a.file_id AND b.tag_id <> a.tag_id").
		ColumnExpr("b.tag_id, COUNT(*) AS n")
	err := onLibraryDisk(q, "a.file_id").
		Where("a.tag_id = ?", int64(tag)).Where("a.state = ?", c.TagConfirmed).Where("b.state = ?", c.TagConfirmed).
		Group("b.tag_id").OrderExpr("n DESC, b.tag_id").Scan(ctx, &rows)
	return mapSlice(rows, func(r tagCount) c.TagCooccurrence {
		return c.TagCooccurrence{Tag: c.TagID(r.Tag), Files: r.N}
	}), err
}

// PutNameKinds replaces the name census' stated kinds.
func (l *Library) PutNameKinds(ctx context.Context, kinds []c.NameKind) error {
	rows := make([]nameKindRow, 0, len(kinds))
	for _, k := range kinds {
		if k.Files > 0 {
			rows = append(rows, nameKindRow{Key: k.Key, Kind: string(k.Kind), Files: k.Files})
		}
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*nameKindRow)(nil)).Where("1 = 1").Exec(ctx); err != nil {
			return err
		}
		for start := 0; start < len(rows); start += censusChunk {
			part := rows[start:min(start+censusChunk, len(rows))]
			if _, err := tx.NewInsert().Model(&part).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

// NameKinds reads the stated kinds of the keys.
func (l *Library) NameKinds(ctx context.Context, keys []string) (map[string][]c.NameKind, error) {
	out := map[string][]c.NameKind{}
	for start := 0; start < len(keys); start += censusChunk {
		var rows []nameKindRow
		if err := l.db.NewSelect().Model(&rows).
			Where("nk.key IN (?)", bun.List(keys[start:min(start+censusChunk, len(keys))])).Scan(ctx); err != nil {
			return nil, err
		}
		for _, r := range rows {
			out[r.Key] = append(out[r.Key], c.NameKind{Key: r.Key, Kind: c.TagType(r.Kind), Files: r.Files})
		}
	}
	for _, kinds := range out {
		c.SortNameKinds(kinds)
	}
	return out, nil
}
