package sqlitevec

import (
	"embed"
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/sqlitedb"
	"reflib/internal/vectors"
)

// pageSize reads the file's page size and vacuum mode.
func pageSize(t *testing.T, s *Store) (size, vacuum int) {
	t.Helper()
	must(t, s.db.QueryRowContext(ctx, "PRAGMA page_size").Scan(&size))
	must(t, s.db.QueryRowContext(ctx, "PRAGMA auto_vacuum").Scan(&vacuum))
	return size, vacuum
}

//go:embed migrations/20261123120002_init.tx.*.sql
var firstSchemaFiles embed.FS

// A vectors.db made before the page size was an option: 4 KB pages, no
// incremental vacuum, the first schema, with rows.
func makeOldFile(t *testing.T, path string) {
	t.Helper()
	old := sqlitedb.Schema{Files: firstSchemaFiles, Dir: MigrationsDir}
	db, err := sqlitedb.Open(ctx, path, old)
	must(t, err)
	var size int
	must(t, db.QueryRowContext(ctx, "PRAGMA page_size").Scan(&size))
	if size != 4096 {
		t.Fatalf("the old file has pages of %d bytes; the test wants 4096", size)
	}
	_, err = db.ExecContext(ctx, "INSERT INTO vectors (model_id, file_id, view_kind, view_index, vec) VALUES ('m', 7, 'image', 0, ?)",
		vectors.Encode([]float32{0.5, -1}))
	must(t, err)
	must(t, db.Close())
}

func TestANewFileHas32KBPagesAndIncrementalVacuum(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), FileName))
	if size, vacuum := pageSize(t, s); size != PageSize || vacuum != 2 {
		t.Errorf("page size %d, auto_vacuum %d; want %d, 2", size, vacuum, PageSize)
	}
}

func TestAFileAt4KBIsRebuiltAt32KBWithItsRows(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	makeOldFile(t, path)
	s := open(t, path)
	if size, vacuum := pageSize(t, s); size != PageSize || vacuum != 2 {
		t.Errorf("page size %d, auto_vacuum %d after opening; want %d, 2", size, vacuum, PageSize)
	}
	got, err := s.GetVectors(ctx, "m", []c.FileID{7})
	if err != nil || len(got[7]) != 1 || got[7][0].Vec[0] != 0.5 || got[7][0].Vec[1] != -1 {
		t.Errorf("the row after the rebuild: %+v, %v", got, err)
	}
	if groups, err := s.Groups(ctx, "m", 0, 1); err != nil || len(groups) != 0 {
		t.Errorf("the new tables after the rebuild: %v, %v", groups, err)
	}
}

// insertMany writes n rows of model straight into the table, faster than
// PutVector one at a time.
func insertMany(t *testing.T, s *Store, model string, n, dim int) {
	t.Helper()
	rows := make([]vectorRow, n)
	for i := range rows {
		rows[i] = vectorRow{ModelID: model, FileID: int64(i + 1), ViewKind: string(c.ViewImage), Vec: vectors.Encode(make([]float32, dim))}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	must(t, err)
	must(t, insertRows(ctx, tx, rows))
	must(t, tx.Commit())
}

// A model's rows go in several steps, and the room comes back to the disk
// in steps of Compact (ADR 0047 §6).
func TestDeletingAModelInStepsGivesTheRoomBack(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), FileName))
	insertMany(t, s, "old", 2*deleteStep+10, 256)
	insertMany(t, s, "new", 10, 256)
	must(t, s.DeleteModelData(ctx, "old"))
	if n, err := s.CountVectors(ctx, "old"); err != nil || n != 0 {
		t.Fatalf("%d rows of the old model left, %v", n, err)
	}
	if n, err := s.CountVectors(ctx, "new"); err != nil || n != 10 {
		t.Errorf("%d rows of the new model, %v; want 10", n, err)
	}
	before, err := s.Space(ctx)
	must(t, err)
	if before.Free < 4<<20 {
		t.Fatalf("only %d bytes free after deleting 10,000 vectors", before.Free)
	}
	steps := 0
	for free := before.Free; free > 0; steps++ {
		if steps > 100 {
			t.Fatalf("still %d bytes free after 100 steps", free)
		}
		free, err = s.Compact(ctx, 1<<20)
		must(t, err)
	}
	after, err := s.Space(ctx)
	must(t, err)
	if steps < 2 || after.Free != 0 || after.Bytes >= before.Bytes {
		t.Errorf("%d steps; space %+v before, %+v after", steps, before, after)
	}
}
