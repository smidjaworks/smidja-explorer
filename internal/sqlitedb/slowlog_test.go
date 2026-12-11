package sqlitedb_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/metrics"
	"reflib/internal/sqlitedb"
)

// Every query of a store is counted under its file's name (ADR 0075).
func TestQueriesAreCountedByStore(t *testing.T) {
	ctx := context.Background()
	db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "Counted.db"), schema(false, false))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sqlitedb.Close(db) }()
	before := metrics.Default.View(time.Now())
	var n int
	for range 3 {
		if err := db.NewSelect().ColumnExpr("1").Scan(ctx, &n); err != nil {
			t.Fatal(err)
		}
	}
	if countOf(metrics.Default.View(time.Now()), "counted")-countOf(before, "counted") != 3 {
		t.Errorf("three queries counted under counted")
	}
}

// countOf is how many queries a view counted for a store.
func countOf(v metrics.View, store string) int64 {
	for _, tv := range v.Timings {
		if tv.Name == metrics.StoreQuery && tv.Label == store {
			return tv.Count
		}
	}
	return 0
}
