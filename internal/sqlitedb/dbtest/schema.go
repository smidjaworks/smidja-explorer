// Package dbtest is the set of tests the schema of every database file must
// pass: its scripts go up and down, a file from a newer app is refused, and
// a file from before the baseline is adopted.
// Each store package runs it over its own sqlitedb.Schema.
//
// Beside it, the helpers of the stores' own tests: template.go gives a test
// a copy of a migrated file, made once for the run, in place of migrating
// one of its own; plan.go reads SQLite's plan of a query.
package dbtest

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"
)

var ctx = context.Background()

// Run runs every test, each on a new file and side by side. tables are the
// tables the schema creates; the down scripts must leave none of them.
func Run(t *testing.T, schema sqlitedb.Schema, tables ...string) {
	for name, test := range map[string]func(*testing.T){
		"MigrationsGoUpAndDown":                  func(t *testing.T) { testUpAndDown(t, schema, tables) },
		"AFileFromANewerAppIsRefused":            func(t *testing.T) { testNewerIsRefused(t, schema) },
		"TheStateOfAFileIsReadWithoutChangingIt": func(t *testing.T) { testState(t, schema) },
		"AFileFromBeforeTheBaselineIsAdopted":    func(t *testing.T) { testAdopted(t, schema) },
		"AFileOlderThanTheBaselineIsRefused":     func(t *testing.T) { testTooOld(t, schema) },
		"ACopyPutBackOpensAgain":                 func(t *testing.T) { testCopyPutBackOpens(t, schema) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			test(t)
		})
	}
}

func connect(t *testing.T) (*bun.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data", "test.db")
	db, err := sqlitedb.Connect(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, path
}

func countTables(t *testing.T, db *bun.DB, tables []string) int {
	t.Helper()
	var n int
	err := db.NewSelect().TableExpr("sqlite_master").ColumnExpr("COUNT(*)").
		Where("type = 'table'").Where("name IN (?)", bun.List(tables)).Scan(ctx, &n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func hasCopy(path string) bool {
	backup, err := sqlitedb.NewestBackup(path)
	return err == nil && backup != ""
}

func testUpAndDown(t *testing.T, schema sqlitedb.Schema, tables []string) {
	db, path := connect(t)
	ran, err := schema.Migrate(ctx, db, path)
	if err != nil || len(ran) == 0 {
		t.Fatalf("a new file got migrations %v, %v", ran, err)
	}
	if got := countTables(t, db, tables); got != len(tables) {
		t.Errorf("the up scripts made %d of the tables %v", got, tables)
	}
	if again, err := schema.Migrate(ctx, db, path); err != nil || len(again) != 0 {
		t.Errorf("migrating twice: %v, %v", again, err)
	}
	if hasCopy(path) {
		t.Errorf("a file without a schema was copied")
	}

	undone, err := schema.Rollback(ctx, db, path)
	if err != nil || len(undone) != len(ran) {
		t.Errorf("rolled back %v, %v; applied %v", undone, err, ran)
	}
	if hasCopy(path) != schema.CopyBeforeChange {
		t.Errorf("copy before the rollback: %v, want %v", hasCopy(path), schema.CopyBeforeChange)
	}
	if got := countTables(t, db, tables); got != 0 {
		t.Errorf("the down scripts left %d tables", got)
	}
	if _, err := schema.Migrate(ctx, db, path); err != nil {
		t.Errorf("up again after down: %v", err)
	}
}

func testNewerIsRefused(t *testing.T, schema sqlitedb.Schema) {
	db, path := connect(t)
	if _, err := schema.Migrate(ctx, db, path); err != nil {
		t.Fatal(err)
	}
	_, err := db.ExecContext(ctx,
		`INSERT INTO bun_migrations (name, group_id, migrated_at) VALUES ('29990101000000', 99, CURRENT_TIMESTAMP)`)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := sqlitedb.Open(ctx, path, schema); !errors.Is(err, sqlitedb.ErrNewerSchema) {
		t.Errorf("opening it: got %v, want ErrNewerSchema", err)
	}
	if hasCopy(path) {
		t.Errorf("a refused file was copied")
	}
}

func testState(t *testing.T, schema sqlitedb.Schema) {
	path := filepath.Join(t.TempDir(), "data", "test.db")
	fresh, err := schema.State(ctx, path)
	if err != nil || fresh.Applied != 0 || fresh.Pending == 0 || fresh.Update() {
		t.Fatalf("a file that is not there: %+v, %v", fresh, err)
	}
	db, err := sqlitedb.Open(ctx, path, schema)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx,
		`INSERT INTO bun_migrations (name, group_id, migrated_at) VALUES ('29990101000000', 99, CURRENT_TIMESTAMP)`)
	Must(t, err)
	Must(t, db.Close())
	st, err := schema.State(ctx, path)
	if err != nil || st.Pending != 0 || st.Newer != "29990101000000" || st.Update() {
		t.Errorf("a file from a newer app: %+v, %v", st, err)
	}
}

// testCopyPutBackOpens: the copy made before a change of the schema opens
// again once it is put back after that change failed, with what it held.
func testCopyPutBackOpens(t *testing.T, schema sqlitedb.Schema) {
	if !schema.CopyBeforeChange {
		t.Skip("the file is not copied before a change")
	}
	db, path := connect(t)
	_, err := schema.Migrate(ctx, db, path)
	Must(t, err)
	_, err = db.ExecContext(ctx, "CREATE TABLE of_the_owner (x INTEGER)")
	Must(t, err)
	_, err = db.ExecContext(ctx, "INSERT INTO of_the_owner VALUES (7)")
	Must(t, err)
	_, err = schema.Rollback(ctx, db, path) // the change that is to be undone
	Must(t, err)
	Must(t, db.Close())
	backup, err := sqlitedb.NewestBackup(path)
	Must(t, err)
	_, err = sqlitedb.PutCopyBack(path, backup)
	Must(t, err)

	again, err := sqlitedb.Open(ctx, path, schema)
	Must(t, err)
	defer again.Close()
	var x int
	Must(t, again.QueryRowContext(ctx, "SELECT x FROM of_the_owner").Scan(&x))
	if x != 7 {
		t.Errorf("the copy put back holds %d, want 7", x)
	}
}
