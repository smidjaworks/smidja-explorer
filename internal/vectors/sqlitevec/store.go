// Package sqlitevec is contracts.VectorStore in a SQLite file, vectors.db
// (ADR 0027). The file holds only embeddings, at half precision, and can be
// deleted: the app embeds again. It is opened and migrated through sqlitedb,
// like library.db, but is not copied before its schema changes (ADR 0031).
// store.go has the vectors, upkeep.go their reads by model and removal,
// lookalike.go the cells, neighbour lists and groups, tagvectors.go the
// tags' vectors, faces.go and facegroups.go the faces, their neighbours and
// groups, replaced.go the migrations the baseline replaced.
// layouts.go keeps the pictures' layouts (ADR 0077), of no model.
package sqlitevec

import (
	"context"
	"embed"
	"slices"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/sqlitedb"
	"reflib/internal/vectors"
)

// FileName is the name of the embeddings file inside the data folder.
const FileName = "vectors.db"

// TextFileName is the file of the descriptions' vectors by the text model
// (ADR 0027, 0059 §4): the same schema and store as vectors.db, apart from
// it, made again from the descriptions in library.db. Its look-alike
// tables and its faces' stay empty.
const TextFileName = "textvectors.db"

// MigrationsDir is where the migration files are, from the repository root.
const MigrationsDir = "internal/vectors/sqlitevec/migrations"

//go:embed migrations/*.sql
var migrationFiles embed.FS

// PageSize is the page size of vectors.db: 13 rows of 1,152 halves fit a
// 32 KB page, one fits a 4 KB page (ADR 0047 §6).
const PageSize = 32768

// Schema is the schema of vectors.db, kept at 32 KB pages and in
// incremental vacuum mode, so the room of a model's deleted rows goes back
// in steps (ADR 0031).
var Schema = sqlitedb.Schema{
	Files: migrationFiles, Dir: MigrationsDir, PageSize: PageSize, IncrementalVacuum: true, Replaces: replaced,
}

// vectorRow is one row of the table vectors.
type vectorRow struct {
	bun.BaseModel `bun:"table:vectors"`

	ModelID   string `bun:"model_id,pk"`
	FileID    int64  `bun:"file_id,pk"`
	ViewKind  string `bun:"view_kind,pk"`
	ViewIndex int64  `bun:"view_index,pk"`
	TimeMs    int64  `bun:"time_ms"`
	Vec       []byte `bun:"vec"` // vectors.Encode
}

func (r vectorRow) view() c.ViewRef {
	return c.ViewRef{Kind: viewKind(r.ViewKind), Index: int(r.ViewIndex), TimeMs: r.TimeMs}
}

// viewKind is a stored kind as the constant of that name, so the vectors
// held in memory share one string per kind rather than one each; another
// kind is kept as read.
func viewKind(kind string) c.ViewKind {
	switch c.ViewKind(kind) {
	case c.ViewImage:
		return c.ViewImage
	case c.ViewText:
		return c.ViewText
	case c.ViewFace:
		return c.ViewFace
	}
	return c.ViewKind(kind)
}

// Store implements contracts.VectorStore. Create it with Open.
type Store struct {
	sqlitedb.Store
}

var _ c.VectorStore = (*Store)(nil)

// Open opens the embeddings file, creating it and its folder if needed, and
// brings its schema up to date.
func Open(ctx context.Context, path string) (*Store, error) {
	db, err := sqlitedb.Open(ctx, path, Schema)
	if err != nil {
		return nil, err
	}
	return &Store{sqlitedb.Store{DB: db}}, nil
}

func (s *Store) PutVector(ctx context.Context, model string, file c.FileID, view c.ViewRef, vec []float32) error {
	row := vectorRow{
		ModelID: model, FileID: int64(file),
		ViewKind: string(view.Kind), ViewIndex: int64(view.Index), TimeMs: view.TimeMs,
		Vec: vectors.Encode(vec),
	}
	return s.DB.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewInsert().Model(&row).
			On("CONFLICT (model_id, file_id, view_kind, view_index) DO UPDATE").
			Set("time_ms = EXCLUDED.time_ms").
			Set("vec = EXCLUDED.vec").
			Exec(ctx)
		if err != nil {
			return err
		}
		_, err = tx.NewDelete().Model((*neighbourRow)(nil)).
			Where("model_id = ?", model).Where("file_id = ?", int64(file)).Exec(ctx)
		return err
	})
}

// EachVector reads the rows one at a time from an open cursor: memory use
// does not grow with the number of vectors. fn gets a slice of its own.
func (s *Store) EachVector(ctx context.Context, model string, fn func(c.FileID, c.ViewRef, []float32) error) error {
	rows, err := s.DB.NewSelect().Model((*vectorRow)(nil)).
		Column("file_id", "view_kind", "view_index", "time_ms", "vec").
		Where("model_id = ?", model).
		Rows(ctx)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var row vectorRow
		if err := s.DB.ScanRow(ctx, rows, &row); err != nil {
			return err
		}
		vec, err := vectors.Decode(row.Vec)
		if err != nil {
			return err
		}
		if err := fn(c.FileID(row.FileID), row.view(), vec); err != nil {
			return err
		}
	}
	return rows.Err()
}

func (s *Store) CountVectors(ctx context.Context, model string) (int, error) {
	n, err := s.DB.NewSelect().Model((*vectorRow)(nil)).Where("model_id = ?", model).Count(ctx)
	return int(n), err
}

func (s *Store) HasVectors(ctx context.Context, model string, files []c.FileID) (map[c.FileID]bool, error) {
	out := map[c.FileID]bool{}
	if len(files) == 0 {
		return out, nil
	}
	var have []int64
	err := s.DB.NewSelect().Model((*vectorRow)(nil)).Distinct().Column("file_id").
		Where("model_id = ?", model).
		Where("file_id IN (?)", bun.List(conv.Plain(files))).
		Scan(ctx, &have)
	if err != nil {
		return nil, err
	}
	for _, id := range have {
		out[c.FileID(id)] = true
	}
	return out, nil
}

// CountFilesWithVectors counts in parts of sqlitedb.Chunk; a file given
// twice is counted once, as HasVectors's map holds it once.
func (s *Store) CountFilesWithVectors(ctx context.Context, model string, files []c.FileID) (int, error) {
	files = slices.Compact(slices.Sorted(slices.Values(files)))
	total := 0
	err := sqlitedb.EachChunk(files, func(part []c.FileID) error {
		var n int
		err := s.DB.NewSelect().Model((*vectorRow)(nil)).ColumnExpr("COUNT(DISTINCT file_id)").
			Where("model_id = ?", model).Where("file_id IN (?)", bun.List(conv.Plain(part))).Scan(ctx, &n)
		total += n
		return err
	})
	return total, err
}

// DeleteFileVectors deletes the files' rows of every table, in one
// transaction.
func (s *Store) DeleteFileVectors(ctx context.Context, files []c.FileID) error {
	if len(files) == 0 {
		return nil
	}
	ids := bun.List(conv.Plain(files))
	return s.DB.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		tables := []any{(*vectorRow)(nil), (*neighbourRow)(nil), (*groupRow)(nil), (*faceRow)(nil), (*faceSeenRow)(nil), (*layoutRow)(nil)}
		for _, model := range tables {
			if _, err := tx.NewDelete().Model(model).Where("file_id IN (?)", ids).Exec(ctx); err != nil {
				return err
			}
		}
		return deleteFaceGroupsOf(ctx, tx, conv.Plain(files))
	})
}
