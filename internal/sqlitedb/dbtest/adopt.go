package dbtest

import (
	"errors"
	"slices"
	"testing"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"
)

// testAdopted: a file made before the baseline, which records the
// migrations the baseline replaced, opens with the baseline recorded in
// their place, copied first when the schema copies.
func testAdopted(t *testing.T, schema sqlitedb.Schema) {
	if len(schema.Replaces) == 0 {
		t.Skip("the schema replaced no migrations")
	}
	path := fromBeforeTheBaseline(t, schema, schema.Replaces)
	st, err := schema.State(ctx, path)
	if err != nil || st.Applied != 1 || st.Pending != 0 || st.Newer != "" || st.Update() {
		t.Errorf("the state of a file from before the baseline: %+v, %v", st, err)
	}
	db, err := sqlitedb.Open(ctx, path, schema)
	Must(t, err)
	defer func() { _ = db.Close() }()
	if names := recorded(t, db); len(names) != 1 || slices.Contains(schema.Replaces, names[0]) {
		t.Errorf("recorded after opening: %v", names)
	}
	if hasCopy(path) != schema.CopyBeforeChange {
		t.Errorf("copy before adopting: %v, want %v", hasCopy(path), schema.CopyBeforeChange)
	}
}

// testTooOld: a file that records only some of the replaced migrations is
// refused, untouched.
func testTooOld(t *testing.T, schema sqlitedb.Schema) {
	if len(schema.Replaces) < 2 {
		t.Skip("the schema replaced fewer than two migrations")
	}
	path := fromBeforeTheBaseline(t, schema, schema.Replaces[:len(schema.Replaces)-1])
	if _, err := schema.State(ctx, path); !errors.Is(err, sqlitedb.ErrTooOld) {
		t.Errorf("the state: got %v, want ErrTooOld", err)
	}
	if _, err := sqlitedb.Open(ctx, path, schema); !errors.Is(err, sqlitedb.ErrTooOld) {
		t.Errorf("opening it: got %v, want ErrTooOld", err)
	}
	if hasCopy(path) {
		t.Errorf("a refused file was copied")
	}
}

// fromBeforeTheBaseline makes a file with the schema and records names in
// place of the baseline, as a build from before it would have.
func fromBeforeTheBaseline(t *testing.T, schema sqlitedb.Schema, names []string) string {
	t.Helper()
	db, path := connect(t)
	_, err := schema.Migrate(ctx, db, path)
	Must(t, err)
	_, err = db.NewDelete().TableExpr("bun_migrations").Where("1 = 1").Exec(ctx)
	Must(t, err)
	for _, name := range names {
		_, err = db.ExecContext(ctx,
			`INSERT INTO bun_migrations (name, group_id, migrated_at) VALUES (?, 1, CURRENT_TIMESTAMP)`, name)
		Must(t, err)
	}
	Must(t, db.Close())
	return path
}

// recorded are the names in the table of migrations.
func recorded(t *testing.T, db *bun.DB) []string {
	t.Helper()
	var names []string
	Must(t, db.NewSelect().TableExpr("bun_migrations").ColumnExpr("name").Scan(ctx, &names))
	return names
}
