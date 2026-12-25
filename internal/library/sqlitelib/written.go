package sqlitelib

import (
	"context"
	"path/filepath"
	"slices"

	"github.com/uptrace/bun"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The metadata files the app wrote (ADR 0061 §5.4), by what they describe:
// a picture's sidecar or XMP file by the picture, a sequence's file by its
// UID; found by path too, for an undo.

type writtenRow struct {
	bun.BaseModel `bun:"table:written_files,alias:wf"`

	ID          int64   `bun:"id,pk,autoincrement"`
	Kind        string  `bun:"kind"`
	FileID      *int64  `bun:"file_id"`
	SequenceUID *string `bun:"sequence_uid"`
	PathKey     string  `bun:"path_key"`
	Path        string  `bun:"path"`
	MD5         string  `bun:"md5"`
	Size        int64   `bun:"size"`
	Modified    int64   `bun:"modified"`
	WrittenAt   int64   `bun:"written_at"`
	StepID      int64   `bun:"step_id"`
}

// heldRow is what one file a step wrote again held before.
type heldRow struct {
	bun.BaseModel `bun:"table:undo_held,alias:uh"`

	StepID int64  `bun:"step_id,pk"`
	Path   string `bun:"path,pk"`
	Held   []byte `bun:"held"`
	Theirs bool   `bun:"theirs"`
}

// writtenChunk is how many paths one statement names.
const writtenChunk = 500

// writtenRowOf is a record as its row.
func writtenRowOf(f c.WrittenFile) writtenRow {
	r := writtenRow{
		Kind: string(f.Kind), PathKey: c.PathKey(f.Path), Path: f.Path, MD5: f.MD5, Size: f.Size,
		Modified: nanos(f.Modified), WrittenAt: nanos(f.WrittenAt), StepID: int64(f.Step),
	}
	if f.Kind == c.WrittenSequence {
		uid := f.Sequence
		r.SequenceUID = &uid
	} else {
		id := int64(f.File)
		r.FileID = &id
	}
	return r
}

// record is a row as its record.
func (r writtenRow) record() c.WrittenFile {
	out := c.WrittenFile{
		Kind: c.WrittenKind(r.Kind), Path: r.Path, MD5: r.MD5, Size: r.Size, Modified: fromNanos(r.Modified),
		WrittenAt: fromNanos(r.WrittenAt), Step: c.StepID(r.StepID),
	}
	if r.FileID != nil {
		out.File = c.FileID(*r.FileID)
	}
	if r.SequenceUID != nil {
		out.Sequence = *r.SequenceUID
	}
	return out
}

func (l *Library) RecordWritten(ctx context.Context, files []c.WrittenFile) error {
	if len(files) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		for _, f := range files {
			if err := recordOne(ctx, tx, writtenRowOf(f)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *Library) KeepHeld(ctx context.Context, step c.StepID, held map[string]c.HeldFile) error {
	if len(held) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		if err := mustExist(ctx, tx, "undo_steps", int64(step)); err != nil {
			return err
		}
		for path, h := range held {
			row := heldRow{StepID: int64(step), Path: path, Held: h.Data, Theirs: h.Theirs}
			_, err := tx.NewInsert().Model(&row).On("CONFLICT (step_id, path) DO UPDATE").
				Set("held = EXCLUDED.held").Set("theirs = EXCLUDED.theirs").Exec(ctx)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *Library) HeldBefore(ctx context.Context, step c.StepID) (map[string]c.HeldFile, error) {
	var rows []heldRow
	if err := l.db.NewSelect().Model(&rows).Where("step_id = ?", int64(step)).Scan(ctx); err != nil {
		return nil, err
	}
	out := make(map[string]c.HeldFile, len(rows))
	for _, r := range rows {
		out[r.Path] = c.HeldFile{Data: r.Held, Theirs: r.Theirs}
	}
	return out, nil
}

// recordOne replaces the record of the row's identity.
func recordOne(ctx context.Context, tx bun.Tx, row writtenRow) error {
	q := tx.NewDelete().Model((*writtenRow)(nil))
	if row.SequenceUID != nil {
		q = q.Where("sequence_uid = ?", *row.SequenceUID)
	} else {
		q = q.Where("file_id = ? AND kind = ?", *row.FileID, row.Kind)
	}
	if _, err := q.Exec(ctx); err != nil {
		return err
	}
	_, err := tx.NewInsert().Model(&row).Exec(ctx)
	return err
}

func (l *Library) WrittenFiles(ctx context.Context, paths []string) (map[string]c.WrittenFile, error) {
	out := map[string]c.WrittenFile{}
	for part := range slices.Chunk(keysOf(paths), writtenChunk) {
		var rows []writtenRow
		if err := l.db.NewSelect().Model(&rows).Where("path_key IN (?)", bun.List(part)).Order("written_at").Scan(ctx); err != nil {
			return nil, err
		}
		for _, r := range rows {
			out[r.PathKey] = r.record()
		}
	}
	return out, nil
}

func (l *Library) WrittenOf(ctx context.Context, kind c.WrittenKind, files []c.FileID) (map[c.FileID]c.WrittenFile, error) {
	out := map[c.FileID]c.WrittenFile{}
	for part := range slices.Chunk(conv.Plain(files), writtenChunk) {
		var rows []writtenRow
		err := l.db.NewSelect().Model(&rows).Where("kind = ? AND file_id IN (?)", string(kind), bun.List(part)).Scan(ctx)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			out[c.FileID(*r.FileID)] = r.record()
		}
	}
	return out, nil
}

func (l *Library) WrittenSequencesOf(ctx context.Context, uids []string) (map[string]c.WrittenFile, error) {
	out := map[string]c.WrittenFile{}
	for part := range slices.Chunk(uids, writtenChunk) {
		var rows []writtenRow
		if err := l.db.NewSelect().Model(&rows).Where("sequence_uid IN (?)", bun.List(part)).Scan(ctx); err != nil {
			return nil, err
		}
		for _, r := range rows {
			out[*r.SequenceUID] = r.record()
		}
	}
	return out, nil
}

func (l *Library) RepathWritten(ctx context.Context, from, to string) error {
	fromKey := c.PathKey(from)
	below := fromKey + string(filepath.Separator)
	if fromKey == "" || fromKey == c.PathKey(to) {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var rows []writtenRow
		err := tx.NewSelect().Model(&rows).
			Where("path_key = ? OR instr(path_key, ?) = 1", fromKey, below).Scan(ctx)
		if err != nil {
			return err
		}
		for _, r := range rows {
			path := to + r.Path[min(len(from), len(r.Path)):]
			if c.PathKey(r.Path) == fromKey {
				path = to
			}
			_, err := tx.NewUpdate().Model((*writtenRow)(nil)).Set("path = ?, path_key = ?", path, c.PathKey(path)).
				Where("id = ?", r.ID).Exec(ctx)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *Library) ForgetWritten(ctx context.Context, paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		for part := range slices.Chunk(keysOf(paths), writtenChunk) {
			if _, err := tx.NewDelete().Model((*writtenRow)(nil)).Where("path_key IN (?)", bun.List(part)).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

// keysOf are the paths' keys, each once.
func keysOf(paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		out = append(out, c.PathKey(p))
	}
	slices.Sort(out)
	return slices.Compact(out)
}
