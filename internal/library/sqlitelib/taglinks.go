package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// A tag's links (ADR 0036, board 111).

// tagLinkRow is one row of the table tag_links.
type tagLinkRow struct {
	bun.BaseModel `bun:"table:tag_links,alias:tl"`

	TagID    int64  `bun:"tag_id,pk"`
	Position int64  `bun:"position,pk"`
	URL      string `bun:"url"`
	Title    string `bun:"title"`
}

// TagLinks lists the links of the tags, in the owner's order; nil lists every tag's.
func (l *Library) TagLinks(ctx context.Context, tags []c.TagID) (map[c.TagID][]c.TagLink, error) {
	return tagLinks(ctx, l.db, tags)
}

// tagLinks reads the links of the tags, every tag's for nil.
func tagLinks(ctx context.Context, db bun.IDB, tags []c.TagID) (map[c.TagID][]c.TagLink, error) {
	out := map[c.TagID][]c.TagLink{}
	if tags != nil && len(tags) == 0 {
		return out, nil
	}
	q := db.NewSelect().Model((*tagLinkRow)(nil)).Order("tag_id", "position")
	if tags != nil {
		q = q.Where("tag_id IN (?)", bun.List(conv.Plain(tags)))
	}
	var rows []tagLinkRow
	if err := q.Scan(ctx, &rows); err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[c.TagID(r.TagID)] = append(out[c.TagID(r.TagID)], c.TagLink{URL: r.URL, Title: r.Title})
	}
	return out, nil
}

// SetTagLinks replaces a tag's links, as one write.
func (l *Library) SetTagLinks(ctx context.Context, step c.StepID, tag c.TagID, links []c.TagLink) error {
	clean, ok := c.CleanTagLinks(links)
	if !ok {
		return c.ErrBadTagLink
	}
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		n, err := tx.NewSelect().Model((*tagRow)(nil)).Where("id = ?", int64(tag)).Count(ctx)
		if err != nil {
			return err
		}
		if n == 0 {
			return c.ErrNoRow
		}
		return writeTagLinks(ctx, tx, tag, clean)
	})
}

// writeTagLinks makes a tag's rows the links: each position written in
// place, the positions past the last deleted, so the undo log holds only
// what changed.
func writeTagLinks(ctx context.Context, tx bun.Tx, tag c.TagID, links []c.TagLink) error {
	if _, err := tx.NewDelete().Model((*tagLinkRow)(nil)).
		Where("tag_id = ?", int64(tag)).Where("position >= ?", len(links)).Exec(ctx); err != nil {
		return err
	}
	if len(links) == 0 {
		return nil
	}
	rows := make([]tagLinkRow, len(links))
	for i, link := range links {
		rows[i] = tagLinkRow{TagID: int64(tag), Position: int64(i), URL: link.URL, Title: link.Title}
	}
	_, err := tx.NewInsert().Model(&rows).
		On("CONFLICT (tag_id, position) DO UPDATE").
		Set("url = EXCLUDED.url, title = EXCLUDED.title").
		Where("tl.url IS NOT EXCLUDED.url OR tl.title IS NOT EXCLUDED.title").Exec(ctx)
	return err
}

// mergeTagLinks gives into from's links after its own, one of each
// address (board 111, D4); from's go with it.
func mergeTagLinks(ctx context.Context, tx bun.Tx, from, into c.TagID) error {
	both, err := tagLinks(ctx, tx, []c.TagID{from, into})
	if err != nil || len(both[from]) == 0 {
		return err
	}
	return writeTagLinks(ctx, tx, into, c.JoinTagLinks(both[into], both[from]))
}
