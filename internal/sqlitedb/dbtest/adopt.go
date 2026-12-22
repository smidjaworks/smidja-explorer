package dbtest

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/uptrace/bun"

	"reflib/internal/sqlitedb"
)

// testAdopted: a file made before the baseline, which records the
// migrations the baseline replaced, opens with the baseline recorded in
// their place, copied first when the schema copies; the migrations after
// the baseline it holds stay, those it lacks run.
func testAdopted(t *testing.T, schema sqlitedb.Schema) {
	if len(schema.Replaces) == 0 {
		t.Skip("the schema replaced no migrations")
	}
	later := laterNames(t, schema)
	// Side by side: each count of later migrations is a file of its own, and their
	// number grows with every migration.
	for held := range len(later) + 1 {
		t.Run(fmt.Sprintf("Holding%dLater", held), func(t *testing.T) {
			t.Parallel()
			testAdoptedHolding(t, schema, later, held)
		})
	}
}

// testAdoptedHolding: a file from before the baseline that holds the first
// held of the later migrations is adopted, and the rest of them run.
func testAdoptedHolding(t *testing.T, schema sqlitedb.Schema, later []string, held int) {
	t.Helper()
	upTo := schema
	if held < len(later) {
		upTo = Before(t, schema, later[held])
	}
	path := fromBeforeTheBaseline(t, upTo, append(slices.Clone(schema.Replaces), later[:held]...))
	st, err := schema.State(ctx, path)
	if err != nil || st.Applied != 1+held || st.Pending != len(later)-held || st.Newer != "" {
		t.Errorf("the state %+v, %v", st, err)
	}
	db, err := sqlitedb.Open(ctx, path, schema)
	Must(t, err)
	names := recorded(t, db)
	Must(t, db.Close())
	if len(names) != 1+len(later) || slices.ContainsFunc(names, func(n string) bool { return slices.Contains(schema.Replaces, n) }) {
		t.Errorf("recorded after opening %v", names)
	}
	if hasCopy(path) != schema.CopyBeforeChange {
		t.Errorf("copy before adopting: %v, want %v", hasCopy(path), schema.CopyBeforeChange)
	}
}

// laterNames are the schema's migrations after its baseline.
func laterNames(t *testing.T, schema sqlitedb.Schema) []string {
	t.Helper()
	all, _, err := schema.Read(ctx, func() *bun.DB { db, _ := connect(t); return db }())
	Must(t, err)
	names := []string{}
	for _, m := range all[1:] {
		names = append(names, m.Name)
	}
	return names
}

// testTooOld: a file that records only some of the replaced migrations is
// refused, untouched.
func testTooOld(t *testing.T, schema sqlitedb.Schema) {
	if len(schema.Replaces) < 2 {
		t.Skip("the schema replaced fewer than two migrations")
	}
	path := fromBeforeTheBaseline(t, Before(t, schema, "20261201000000_~"), schema.Replaces[:len(schema.Replaces)-1])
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
// place of what it applied, as a build from before the baseline would have.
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
