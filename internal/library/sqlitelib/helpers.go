package sqlitelib

import (
	"context"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/sqlitedb"
)

// inLibraries is a list of folder IDs for an IN test: every folder in a
// library today, the marked ones and those below them, without the excluded
// folders and what is below them (ADR 0043: sites and batches cover the
// library folders only). Files outside keep what was read of them, hidden.
const inLibraries = `(
	WITH RECURSIVE lib (id) AS (
		SELECT id FROM dirs WHERE own_library
		UNION
		SELECT d.id FROM dirs AS d JOIN lib ON d.parent_id = lib.id WHERE d.excluded = '' OR d.own_library
	)
	SELECT id FROM lib
)`

// countedFile is the test of a file the counts take, the files table named
// f: on disk, not deleted, in a library folder.
const countedFile = "NOT f.missing AND f.deleted_at = 0 AND f.dir_id IN " + inLibraries

// eachChunk calls fn with the IDs as plain numbers, in parts of
// sqlitedb.Chunk.
func eachChunk[T ~int64](ids []T, fn func(part []int64) error) error {
	return sqlitedb.EachChunk(ids, func(part []T) error { return fn(conv.Plain(part)) })
}

// storedFiles is those of the files that are stored, as raw IDs.
func storedFiles(ctx context.Context, tx bun.Tx, files []c.FileID) ([]int64, error) {
	var known []int64
	if len(files) == 0 {
		return known, nil
	}
	err := tx.NewSelect().Model((*fileRow)(nil)).Column("id").
		Where("id IN (?)", bun.List(conv.Plain(files))).Scan(ctx, &known)
	return known, err
}
