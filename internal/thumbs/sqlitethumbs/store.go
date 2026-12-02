// Package sqlitethumbs is contracts.ThumbStore in a SQLite file, thumbs.db
// (ADR 0004, 0026). The file holds only thumbnails and can be deleted: the
// app fills it again. It is opened and migrated through sqlitedb, like
// library.db, but is not copied before its schema changes (ADR 0031).
package sqlitethumbs

import (
	"context"
	"database/sql"
	"embed"
	"errors"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/sqlitedb"
)

// FileName is the name of the thumbnail file inside the data folder.
const FileName = "thumbs.db"

// MigrationsDir is where the migration files are, from the repository root.
const MigrationsDir = "internal/thumbs/sqlitethumbs/migrations"

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Schema is the schema of thumbs.db. Its vacuum mode is checked at every
// open, as vectors.db's is: a file that lost it (a rollback, a copy made
// elsewhere) takes it again, not only through the migration that set it.
var Schema = sqlitedb.Schema{Files: migrationFiles, Dir: MigrationsDir, IncrementalVacuum: true}

// thumbRow is one row of the table thumbs.
type thumbRow struct {
	bun.BaseModel `bun:"table:thumbs"`

	FileID  int64  `bun:"file_id,pk"`
	Size    string `bun:"size,pk"`
	Version string `bun:"version"`
	WebP    []byte `bun:"webp"`
}

// previewRow is one row of the table previews.
type previewRow struct {
	bun.BaseModel `bun:"table:previews"`

	FileID  int64  `bun:"file_id,pk"`
	Version string `bun:"version"`
	JPEG    []byte `bun:"jpeg"`
	Bytes   int64  `bun:"bytes"`
	Used    int64  `bun:"used"`
}

// Store implements contracts.ThumbStore. Create it with Open.
type Store struct {
	db *bun.DB
}

var _ c.ThumbStore = (*Store)(nil)

// Open opens the thumbnail file, creating it and its folder if needed, and
// brings its schema up to date.
func Open(ctx context.Context, path string) (*Store, error) {
	db, err := sqlitedb.Open(ctx, path, Schema)
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close flushes and closes the file.
func (s *Store) Close() error { return sqlitedb.Close(s.db) }

func (s *Store) Put(ctx context.Context, id c.FileID, size c.ThumbSize, version string, webp []byte) error {
	if webp == nil {
		webp = []byte{} // nil would be written as NULL
	}
	row := thumbRow{FileID: int64(id), Size: string(size), Version: version, WebP: webp}
	_, err := s.db.NewInsert().Model(&row).
		On("CONFLICT (file_id, size) DO UPDATE").
		Set("version = EXCLUDED.version").
		Set("webp = EXCLUDED.webp").
		Exec(ctx)
	return err
}

func (s *Store) Get(ctx context.Context, id c.FileID, size c.ThumbSize, version string) ([]byte, bool, error) {
	var row thumbRow
	err := s.db.NewSelect().Model(&row).Column("webp").
		Where("file_id = ?", int64(id)).
		Where("size = ?", string(size)).
		Where("version = ?", version).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return row.WebP, true, nil
}

func (s *Store) StoredVersion(ctx context.Context, id c.FileID, size c.ThumbSize) (string, bool, error) {
	var row thumbRow
	err := s.db.NewSelect().Model(&row).Column("version").
		Where("file_id = ?", int64(id)).
		Where("size = ?", string(size)).
		Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return row.Version, true, nil
}

// Delete removes the thumbnails and the previews of the files, in one
// transaction.
func (s *Store) Delete(ctx context.Context, ids []c.FileID) error {
	if len(ids) == 0 {
		return nil
	}
	list := bun.List(sqlitedb.IDs(ids))
	return s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*thumbRow)(nil)).Where("file_id IN (?)", list).Exec(ctx); err != nil {
			return err
		}
		_, err := tx.NewDelete().Model((*previewRow)(nil)).Where("file_id IN (?)", list).Exec(ctx)
		return err
	})
}

// nextUse is the value of previews.used that makes a row the most recently
// used.
const nextUse = "(SELECT COALESCE(MAX(used), 0) + 1 FROM previews)"

func (s *Store) PutPreview(ctx context.Context, id c.FileID, version string, jpeg []byte) error {
	if jpeg == nil {
		jpeg = []byte{} // nil would be written as NULL
	}
	row := previewRow{FileID: int64(id), Version: version, JPEG: jpeg, Bytes: int64(len(jpeg))}
	_, err := s.db.NewInsert().Model(&row).
		Value("used", nextUse).
		On("CONFLICT (file_id) DO UPDATE").
		Set("version = EXCLUDED.version").
		Set("jpeg = EXCLUDED.jpeg").
		Set("bytes = EXCLUDED.bytes").
		Set("used = EXCLUDED.used").
		Exec(ctx)
	return err
}

// GetPreview reads the preview and marks it used, in one transaction.
func (s *Store) GetPreview(ctx context.Context, id c.FileID, version string) ([]byte, bool, error) {
	var row previewRow
	err := s.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		err := tx.NewSelect().Model(&row).Column("jpeg").
			Where("file_id = ?", int64(id)).
			Where("version = ?", version).
			Scan(ctx)
		if err != nil {
			return err
		}
		_, err = tx.NewUpdate().Model((*previewRow)(nil)).
			Set("used = "+nextUse).
			Where("file_id = ?", int64(id)).
			Exec(ctx)
		return err
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return row.JPEG, true, nil
}

// TrimPreviews keeps the most recently used previews whose bytes add up to
// at most maxBytes, and at least the last one used.
func (s *Store) TrimPreviews(ctx context.Context, maxBytes int64) error {
	var rows []previewRow
	err := s.db.NewSelect().Model(&rows).Column("file_id", "bytes").Order("used DESC").Scan(ctx)
	if err != nil {
		return err
	}
	var total int64
	var gone []c.FileID
	for i, r := range rows {
		total += r.Bytes
		if i > 0 && total > maxBytes {
			gone = append(gone, c.FileID(r.FileID))
		}
	}
	if len(gone) == 0 {
		return nil
	}
	_, err = s.db.NewDelete().Model((*previewRow)(nil)).
		Where("file_id IN (?)", bun.List(sqlitedb.IDs(gone))).
		Exec(ctx)
	return err
}

// FileIDs lists the files with a thumbnail or a preview after the given
// one, in order of ID. Both tables are read through their keys.
func (s *Store) FileIDs(ctx context.Context, after c.FileID, limit int) ([]c.FileID, error) {
	var ids []int64
	err := s.db.NewRaw(`SELECT file_id FROM thumbs WHERE file_id > ?
		UNION SELECT file_id FROM previews WHERE file_id > ?
		ORDER BY file_id LIMIT ?`, int64(after), int64(after), limit).Scan(ctx, &ids)
	if err != nil {
		return nil, err
	}
	return sqlitedb.Typed[c.FileID](ids), nil
}

// Space is the size of thumbs.db and the room deleted rows left in it.
func (s *Store) Space(ctx context.Context) (c.StoreSpace, error) {
	size, free, err := sqlitedb.Space(ctx, s.db)
	return c.StoreSpace{Bytes: size, Free: free}, err
}

// sizeBytes is the bytes of the pictures of one size.
type sizeBytes struct {
	Size  string `bun:"size"`
	Bytes int64  `bun:"bytes"`
}

// Bytes sums the pictures by size, and the previews by their kept length.
// length() of a blob reads its length from the row, not the picture.
func (s *Store) Bytes(ctx context.Context) (c.ThumbBytes, error) {
	var sizes []sizeBytes
	err := s.db.NewSelect().Model((*thumbRow)(nil)).ColumnExpr("size, COALESCE(SUM(length(webp)), 0) AS bytes").
		Group("size").Scan(ctx, &sizes)
	if err != nil {
		return c.ThumbBytes{}, err
	}
	var out c.ThumbBytes
	for _, r := range sizes {
		if c.ThumbSize(r.Size) == c.ThumbLarge {
			out.Large += r.Bytes
		} else {
			out.Normal += r.Bytes
		}
	}
	err = s.db.NewSelect().Model((*previewRow)(nil)).ColumnExpr("COALESCE(SUM(bytes), 0)").Scan(ctx, &out.Previews)
	return out, err
}

// Compact gives free pages back to the disk, step bytes at most; the file's
// auto_vacuum is INCREMENTAL, so each step is short.
func (s *Store) Compact(ctx context.Context, step int64) (int64, error) {
	return sqlitedb.Shrink(ctx, s.db, step)
}
