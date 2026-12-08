package sqlitedb

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// A store's writer does not copy the log into the file, the checkpointer
// does; Close stops it and leaves the whole file, with no log beside it.
func TestTheLogIsCopiedInTheBackgroundAndCloseLeavesTheWholeFile(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "store.db")
	schema := Schema{Dir: "migrations", Files: fstest.MapFS{
		"migrations/20260101000001_one.tx.up.sql":   {Data: []byte("CREATE TABLE one (id INTEGER PRIMARY KEY, v TEXT) STRICT;")},
		"migrations/20260101000001_one.tx.down.sql": {Data: []byte("DROP TABLE one;")},
	}}
	db, err := Open(ctx, path, schema)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = Close(db) }()
	var every int
	if err := db.QueryRowContext(ctx, "PRAGMA wal_autocheckpoint").Scan(&every); err != nil || every != 0 {
		t.Fatalf("a writer copies the log every %d pages (%v); want 0, the checkpointer does", every, err)
	}
	if _, err := db.ExecContext(ctx, `WITH RECURSIVE n (i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 3000)
		INSERT INTO one (v) SELECT printf('%0500d', i) FROM n`); err != nil {
		t.Fatal(err)
	}
	if _, ok := running.Load(db); !ok {
		t.Fatal("no checkpointer runs for the file")
	}
	if !checkpoint(db) {
		t.Fatal("a checkpoint of an open file says it is closed")
	}
	if err := Close(db); err != nil {
		t.Fatal(err)
	}
	if _, ok := running.Load(db); ok {
		t.Error("the checkpointer still runs after Close")
	}
	if _, err := os.Stat(path + "-wal"); !os.IsNotExist(err) {
		t.Errorf("the log is still beside the closed file: %v", err)
	}
	if checkpoint(db) {
		t.Error("a checkpoint of a closed file does not say so")
	}
}
