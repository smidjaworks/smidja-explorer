package sqlitelib

import (
	"context"
	"database/sql"
	"errors"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// Tags lists the tags of one type sorted by name; an empty type lists all.
func (l *Library) Tags(ctx context.Context, t c.TagType) ([]c.Tag, error) {
	var rows []tagRow
	q := l.db.NewSelect().Model(&rows).Order("name", "id")
	if t != "" {
		q = q.Where("type = ?", string(t))
	}
	if err := q.Scan(ctx); err != nil {
		return nil, err
	}
	return mapSlice(rows, tagRow.tag), nil
}

// PutTag creates a tag, or updates the one with the given ID. Creating a tag
// whose type and name already exist returns the existing ID.
func (l *Library) PutTag(ctx context.Context, t c.Tag) (c.TagID, error) {
	row := newTagRow(t)
	if row.ID != 0 {
		err := changed(l.db.NewUpdate().Model(&row).Column("type", "name", "name_key", "parent_id").WherePK().Exec(ctx))
		return t.ID, err
	}
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		err := tx.NewSelect().Model((*tagRow)(nil)).Column("id").
			Where("type = ?", row.Type).Where("name_key = ?", row.NameKey).Scan(ctx, &row.ID)
		if !errors.Is(err, sql.ErrNoRows) {
			return err // found, or failed
		}
		_, err = tx.NewInsert().Model(&row).Exec(ctx)
		return err
	})
	return c.TagID(row.ID), err
}

func (l *Library) PutAlias(ctx context.Context, a c.Alias) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "tags", int64(a.Tag)); err != nil {
			return err
		}
		row := aliasRow{Text: a.Text, TagID: int64(a.Tag)}
		_, err := tx.NewInsert().Model(&row).
			On("CONFLICT (text) DO UPDATE").Set("tag_id = EXCLUDED.tag_id").Exec(ctx)
		return err
	})
}

// Assignments returns a file's tags in every state, ordered by tag ID.
func (l *Library) Assignments(ctx context.Context, file c.FileID) ([]c.TagAssignment, error) {
	var rows []assignmentRow
	if err := l.db.NewSelect().Model(&rows).Where("file_id = ?", int64(file)).Order("tag_id").Scan(ctx); err != nil {
		return nil, err
	}
	return mapSlice(rows, assignmentRow.assignment), nil
}

func (l *Library) ReplaceSuggestions(ctx context.Context, file c.FileID, r c.MergeResult) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "files", int64(file)); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*assignmentRow)(nil)).
			Where("file_id = ?", int64(file)).Where("state = ?", c.TagSuggested).Exec(ctx); err != nil {
			return err
		}
		if _, err := tx.NewDelete().Model((*reviewRow)(nil)).Where("file_id = ?", int64(file)).Exec(ctx); err != nil {
			return err
		}
		if err := l.suggest(ctx, tx, file, r.Assignments); err != nil {
			return err
		}
		if len(r.Review) == 0 {
			return nil
		}
		items := mapSlice(r.Review, func(item c.ReviewItem) reviewRow { return newReviewRow(file, item) })
		_, err := tx.NewInsert().Model(&items).Exec(ctx)
		return err
	})
}

// suggest writes the suggested tags of a file. A tag the owner has confirmed
// or rejected is already there and is never changed: the insert skips it.
func (l *Library) suggest(ctx context.Context, tx bun.Tx, file c.FileID, proposed []c.TagAssignment) error {
	if len(proposed) == 0 {
		return nil
	}
	now := l.clock()
	rows := mapSlice(proposed, func(a c.TagAssignment) assignmentRow {
		a.File, a.State = file, c.TagSuggested
		if a.UpdatedAt.IsZero() {
			a.UpdatedAt = now
		}
		return newAssignmentRow(a)
	})
	_, err := tx.NewInsert().Model(&rows).On("CONFLICT (file_id, tag_id) DO NOTHING").Exec(ctx)
	return err
}

// SetState is the owner confirming, rejecting or adding a tag by hand. A tag
// that was only suggested keeps its confidence and producers; a new one is
// the owner's own.
func (l *Library) SetState(ctx context.Context, files []c.FileID, tag c.TagID, s c.TagState) error {
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "tags", int64(tag)); err != nil {
			return err
		}
		var known []int64
		if len(files) > 0 {
			if err := tx.NewSelect().Model((*fileRow)(nil)).Column("id").
				Where("id IN (?)", bun.List(raw(files))).Scan(ctx, &known); err != nil {
				return err
			}
		}
		if len(known) == 0 {
			return nil
		}
		now := l.clock()
		rows := mapSlice(known, func(id int64) assignmentRow {
			return newAssignmentRow(c.TagAssignment{
				File: c.FileID(id), Tag: tag, State: s, Confidence: 1,
				Producers: []string{c.ProducerManual}, UpdatedAt: now,
			})
		})
		_, err := tx.NewInsert().Model(&rows).
			On("CONFLICT (file_id, tag_id) DO UPDATE").
			Set("state = EXCLUDED.state").
			Set("updated_at = EXCLUDED.updated_at").
			Exec(ctx)
		return err
	})
}

// ReviewItems returns open items of one kind, oldest first; an empty kind
// returns every kind.
func (l *Library) ReviewItems(ctx context.Context, kind c.ReviewKind, limit int) ([]c.ReviewItem, error) {
	var rows []reviewRow
	q := l.db.NewSelect().Model(&rows).Order("id")
	if kind != "" {
		q = q.Where("kind = ?", string(kind))
	}
	if limit > 0 {
		q = q.Limit(int64(limit))
	}
	if err := q.Scan(ctx); err != nil {
		return nil, err
	}
	return mapSlice(rows, reviewRow.item), nil
}

func (l *Library) ResolveReview(ctx context.Context, id c.ReviewID) error {
	return changed(l.db.NewDelete().Model((*reviewRow)(nil)).Where("id = ?", int64(id)).Exec(ctx))
}
