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

// Schema is the schema of thumbs.db.
var Schema = sqlitedb.Schema{Files: migrationFiles, Dir: MigrationsDir}

// thumbRow is one row of the table thumbs.
type thumbRow struct {
	bun.BaseModel `bun:"table:thumbs"`

	FileID  int64  `bun:"file_id,pk"`
	Size    string `bun:"size,pk"`
	Version string `bun:"version"`
	WebP    []byte `bun:"webp"`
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
func (s *Store) Close() error { return s.db.Close() }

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

func (s *Store) Delete(ctx context.Context, ids []c.FileID) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := s.db.NewDelete().Model((*thumbRow)(nil)).
		Where("file_id IN (?)", bun.List(sqlitedb.IDs(ids))).
		Exec(ctx)
	return err
}
