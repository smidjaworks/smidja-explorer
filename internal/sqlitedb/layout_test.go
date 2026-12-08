package sqlitedb_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
)

// pragmas reads the page size, the vacuum mode and the journal mode.
func pragmas(t *testing.T, db *bun.DB) (size, vacuum int, journal string) {
	t.Helper()
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for query, into := range map[string]any{"PRAGMA page_size": &size, "PRAGMA auto_vacuum": &vacuum, "PRAGMA journal_mode": &journal} {
		if err := conn.QueryRowContext(ctx, query).Scan(into); err != nil {
			t.Fatal(query, err)
		}
	}
	return size, vacuum, journal
}

func laidOut(withSecond bool) sqlitedb.Schema {
	s := schema(withSecond, false)
	s.PageSize, s.IncrementalVacuum = 32768, true
	return s
}

func TestANewFileGetsItsPageSizeAndStaysInWAL(t *testing.T) {
	t.Parallel()
	db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "new.db"), laidOut(true))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if size, vacuum, journal := pragmas(t, db); size != 32768 || vacuum != 2 || journal != "wal" {
		t.Errorf("page size %d, auto_vacuum %d, journal %s; want 32768, 2, wal", size, vacuum, journal)
	}
}

func TestAFileWithRowsIsRebuiltAtThePageSizeAndKeepsThem(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sqlitedb.Open(ctx, path, schema(false, false))
	if err != nil {
		t.Fatal(err)
	}
	if size, _, _ := pragmas(t, db); size == 32768 {
		t.Fatal("the plain schema made 32 KB pages; the test proves nothing")
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO one (id) VALUES (7)"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlitedb.Open(ctx, path, laidOut(true))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if size, vacuum, journal := pragmas(t, db); size != 32768 || vacuum != 2 || journal != "wal" {
		t.Errorf("page size %d, auto_vacuum %d, journal %s; want 32768, 2, wal", size, vacuum, journal)
	}
	var id int
	if err := db.QueryRowContext(ctx, "SELECT id FROM one").Scan(&id); err != nil || id != 7 {
		t.Errorf("the row after the rebuild: %d, %v", id, err)
	}
}

func TestAPageSizeSQLiteWouldIgnoreIsAnError(t *testing.T) {
	t.Parallel()
	s := schema(false, false)
	s.PageSize = 3000
	if db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "bad.db"), s); err == nil {
		_ = db.Close()
		t.Fatal("a page size of 3000 was taken")
	}
}

func TestEverySchemaRuleWithALayout(t *testing.T) {
	t.Parallel()
	dbtest.Run(t, laidOut(true), "one", "two")
}
