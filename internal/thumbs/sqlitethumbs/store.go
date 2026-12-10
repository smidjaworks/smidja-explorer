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
	"reflib/internal/conv"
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
var Schema = sqlitedb.Schema{Files: migrationFiles, Dir: MigrationsDir, IncrementalVacuum: true, Replaces: replaced}

// thumbRow is one row of the table thumbs.
type thumbRow struct {
	bun.BaseModel `bun:"table:thumbs"`

	FileID  int64  `bun:"file_id,pk"`
	Size    string `bun:"size,pk"`
	Version string `bun:"version"`
	WebP    []byte `bun:"webp"`
}

// cache is one of the two caches that keep one picture per file, the least
// recently used going first: the viewer's previews (ADR 0026) and the
// tiles' animations (ADR 0068). They differ in their names only. Each is
// two tables: table, a small row per file with its version, its picture's
// length and its last use, which the use, the sum and the trim read and
// write; and pictures, the picture itself, written once and deleted with
// its row (ON DELETE CASCADE).
type cache struct {
	table    bun.Ident // the small rows
	pictures bun.Ident // the pictures
	blob     bun.Ident // the pictures' column of the picture
}

var (
	previews   = cache{table: "previews", pictures: "preview_pictures", blob: "jpeg"}
	animations = cache{table: "animations", pictures: "animation_pictures", blob: "webp"}
)

// caches are both, for what is done to each.
var caches = []cache{previews, animations}

// cacheRow is what is read of a row of a cache.
type cacheRow struct {
	FileID int64  `bun:"file_id"`
	Data   []byte `bun:"data"`
	Bytes  int64  `bun:"bytes"`
}

// Store implements contracts.ThumbStore. Create it with Open.
type Store struct {
	sqlitedb.Store
}

var _ c.ThumbStore = (*Store)(nil)

// Open opens the thumbnail file, creating it and its folder if needed, and
// brings its schema up to date.
func Open(ctx context.Context, path string) (*Store, error) {
	db, err := sqlitedb.Open(ctx, path, Schema)
	if err != nil {
		return nil, err
	}
	return &Store{sqlitedb.Store{DB: db}}, nil
}

func (s *Store) Put(ctx context.Context, id c.FileID, size c.ThumbSize, version string, webp []byte) error {
	if webp == nil {
		webp = []byte{} // nil would be written as NULL
	}
	row := thumbRow{FileID: int64(id), Size: string(size), Version: version, WebP: webp}
	_, err := s.DB.NewInsert().Model(&row).
		On("CONFLICT (file_id, size) DO UPDATE").
		Set("version = EXCLUDED.version").
		Set("webp = EXCLUDED.webp").
		Exec(ctx)
	return err
}

func (s *Store) Get(ctx context.Context, id c.FileID, size c.ThumbSize, version string) ([]byte, bool, error) {
	var row thumbRow
	err := s.DB.NewSelect().Model(&row).Column("webp").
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
	err := s.DB.NewSelect().Model(&row).Column("version").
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

// Delete removes the thumbnails, the previews and the animations of the
// files, in one transaction.
func (s *Store) Delete(ctx context.Context, ids []c.FileID) error {
	if len(ids) == 0 {
		return nil
	}
	list := bun.List(conv.Plain(ids))
	return s.DB.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().Model((*thumbRow)(nil)).Where("file_id IN (?)", list).Exec(ctx); err != nil {
			return err
		}
		for _, k := range caches {
			if _, err := tx.NewDelete().TableExpr("?", k.table).Where("file_id IN (?)", list).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) PutPreview(ctx context.Context, id c.FileID, version string, jpeg []byte) error {
	return s.putCached(ctx, previews, id, version, jpeg)
}

func (s *Store) GetPreview(ctx context.Context, id c.FileID, version string) ([]byte, bool, error) {
	return s.getCached(ctx, previews, id, version)
}

func (s *Store) TrimPreviews(ctx context.Context, maxBytes int64) error {
	return s.trimCache(ctx, previews, maxBytes)
}

func (s *Store) PutAnimation(ctx context.Context, id c.FileID, version string, webp []byte) error {
	return s.putCached(ctx, animations, id, version, webp)
}

func (s *Store) GetAnimation(ctx context.Context, id c.FileID, version string) ([]byte, bool, error) {
	return s.getCached(ctx, animations, id, version)
}

func (s *Store) TrimAnimations(ctx context.Context, maxBytes int64) error {
	return s.trimCache(ctx, animations, maxBytes)
}

// nextUse is the value of a cache's used that makes a row the most
// recently used; its argument is the cache's table, the statement's ?0.
const nextUse = "(SELECT COALESCE(MAX(used), 0) + 1 FROM ?0)"

// putCached stores the picture of a file in a cache, in place of the one
// it had, as the most recently used, in one transaction.
func (s *Store) putCached(ctx context.Context, k cache, id c.FileID, version string, data []byte) error {
	if data == nil {
		data = []byte{} // nil would be written as NULL
	}
	return s.DB.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.NewRaw(`INSERT INTO ?0 (file_id, version, bytes, used)
			VALUES (?1, ?2, ?3, `+nextUse+`)
			ON CONFLICT (file_id) DO UPDATE SET version = EXCLUDED.version,
				bytes = EXCLUDED.bytes, used = EXCLUDED.used`,
			k.table, int64(id), version, int64(len(data))).Exec(ctx)
		if err != nil {
			return err
		}
		_, err = tx.NewRaw(`INSERT INTO ?0 (file_id, ?1) VALUES (?2, ?3)
			ON CONFLICT (file_id) DO UPDATE SET ?1 = EXCLUDED.?1`,
			k.pictures, k.blob, int64(id), data).Exec(ctx)
		return err
	})
}

// getCached reads a file's picture of a cache and marks it used, in one
// transaction. The mark writes the small row alone.
func (s *Store) getCached(ctx context.Context, k cache, id c.FileID, version string) ([]byte, bool, error) {
	var row cacheRow
	err := s.DB.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		err := tx.NewSelect().TableExpr("? AS u", k.table).
			Join("JOIN ? AS p ON p.file_id = u.file_id", k.pictures).
			ColumnExpr("p.? AS data", k.blob).
			Where("u.file_id = ?", int64(id)).
			Where("u.version = ?", version).
			Scan(ctx, &row)
		if err != nil {
			return err
		}
		_, err = tx.NewUpdate().TableExpr("?", k.table).
			Set("used = "+nextUse, k.table).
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
	return row.Data, true, nil
}

// trimCache keeps the most recently used pictures of a cache whose bytes
// add up to at most maxBytes, and at least the last one used.
func (s *Store) trimCache(ctx context.Context, k cache, maxBytes int64) error {
	var rows []cacheRow
	err := s.DB.NewSelect().TableExpr("?", k.table).Column("file_id", "bytes").Order("used DESC").Scan(ctx, &rows)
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
	_, err = s.DB.NewDelete().TableExpr("?", k.table).
		Where("file_id IN (?)", bun.List(conv.Plain(gone))).
		Exec(ctx)
	return err
}

// cachedBytes is what the pictures of a cache take, by their kept length.
func (s *Store) cachedBytes(ctx context.Context, k cache) (n int64, err error) {
	err = s.DB.NewRaw("SELECT COALESCE(SUM(bytes), 0) FROM ?", k.table).Scan(ctx, &n)
	return n, err
}

// FileIDs lists the files with a thumbnail, a preview or an animation after
// the given one, in order of ID. Each table is read through its key.
func (s *Store) FileIDs(ctx context.Context, after c.FileID, limit int) ([]c.FileID, error) {
	var ids []int64
	err := s.DB.NewRaw(`SELECT file_id FROM thumbs WHERE file_id > ?0
		UNION SELECT file_id FROM previews WHERE file_id > ?0
		UNION SELECT file_id FROM animations WHERE file_id > ?0
		ORDER BY file_id LIMIT ?1`, int64(after), limit).Scan(ctx, &ids)
	if err != nil {
		return nil, err
	}
	return conv.Typed[c.FileID](ids), nil
}

// sizeBytes is the bytes of the pictures of one size.
type sizeBytes struct {
	Size  string `bun:"size"`
	Bytes int64  `bun:"bytes"`
}

// Bytes sums the pictures by size, and the previews and the animations by
// their kept length.
// length() of a blob reads its length from the row, not the picture.
func (s *Store) Bytes(ctx context.Context) (c.ThumbBytes, error) {
	var sizes []sizeBytes
	err := s.DB.NewSelect().Model((*thumbRow)(nil)).ColumnExpr("size, COALESCE(SUM(length(webp)), 0) AS bytes").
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
	if out.Previews, err = s.cachedBytes(ctx, previews); err != nil {
		return out, err
	}
	out.Animations, err = s.cachedBytes(ctx, animations)
	return out, err
}
