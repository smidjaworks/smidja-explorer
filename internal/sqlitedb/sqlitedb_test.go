package sqlitedb_test

import (
	"context"
	"path/filepath"
	"testing"
	"testing/fstest"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
)

var ctx = context.Background()

// schema is a schema of two migrations, the second of which can be left out
// to stand for an older build.
func schema(withSecond, copyFirst bool) sqlitedb.Schema {
	files := fstest.MapFS{
		"migrations/20260101000001_one.tx.up.sql":   {Data: []byte("CREATE TABLE one (id INTEGER PRIMARY KEY) STRICT;")},
		"migrations/20260101000001_one.tx.down.sql": {Data: []byte("DROP TABLE one;")},
	}
	if withSecond {
		files["migrations/20260101000002_two.tx.up.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE two (id INTEGER PRIMARY KEY) STRICT;")}
		files["migrations/20260101000002_two.tx.down.sql"] = &fstest.MapFile{Data: []byte("DROP TABLE two;")}
	}
	return sqlitedb.Schema{Files: files, Dir: "migrations", CopyBeforeChange: copyFirst}
}

func TestTheVersionCountsTheMigrations(t *testing.T) {
	for want, s := range map[int]sqlitedb.Schema{1: schema(false, false), 2: schema(true, false)} {
		if got, err := s.Version(); err != nil || got != want {
			t.Errorf("version %d, %v; want %d", got, err, want)
		}
	}
}

func TestEverySchemaRule(t *testing.T) {
	t.Run("WithACopy", func(t *testing.T) { dbtest.Run(t, schema(true, true), "one", "two") })
	t.Run("WithoutACopy", func(t *testing.T) { dbtest.Run(t, schema(true, false), "one", "two") })
}

// upgrade opens a file with the first migration only, then with both, and
// reports whether the second opening left a copy.
func upgrade(t *testing.T, copyFirst bool) (copied bool) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	for _, withSecond := range []bool{false, true} {
		db, err := sqlitedb.Open(ctx, path, schema(withSecond, copyFirst))
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
	}
	backup, err := sqlitedb.NewestBackup(path)
	return err == nil && backup != ""
}

func TestAFileWithASchemaIsCopiedBeforeAMigrationOnlyWhenAsked(t *testing.T) {
	if !upgrade(t, true) {
		t.Errorf("no copy was made of a file that is to be copied")
	}
	if upgrade(t, false) {
		t.Errorf("a file that can be made again was copied")
	}
}

func TestAFailedMigrationIsNotRecorded(t *testing.T) {
	bad := schema(true, false)
	files, _ := bad.Files.(fstest.MapFS)
	files["migrations/20260101000002_two.tx.up.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE two (id INTEGER);\n--bun:split\nNOT SQL;")}
	path := filepath.Join(t.TempDir(), "test.db")
	if _, err := sqlitedb.Open(ctx, path, bad); err == nil {
		t.Fatalf("a broken script was applied")
	}

	db, err := sqlitedb.Connect(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var applied []string
	if err := db.NewSelect().TableExpr("bun_migrations").Column("name").Order("name").Scan(ctx, &applied); err != nil {
		t.Fatal(err)
	}
	if len(applied) != 1 || applied[0] != "20260101000001" {
		t.Errorf("recorded as applied: %v, want only the first", applied)
	}
	var tables int
	if err := db.NewRaw(`SELECT COUNT(*) FROM sqlite_master WHERE name = 'two'`).Scan(ctx, &tables); err != nil {
		t.Fatal(err)
	}
	if tables != 0 {
		t.Errorf("the failed script left its table behind")
	}
}

func TestIDs(t *testing.T) {
	type id int64
	got := sqlitedb.IDs([]id{3, 1})
	if len(got) != 2 || got[0] != 3 || got[1] != 1 {
		t.Errorf("got %v", got)
	}
}

func TestFoldIsGoLowerCase(t *testing.T) {
	db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "x.db"), schema(false, false))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for in, want := range map[string]string{"Ärger": "ärger", "ÉTUDE": "étude", "ABC": "abc", "": ""} {
		var got string
		if err := db.NewRaw("SELECT fold(?)", in).Scan(ctx, &got); err != nil || got != want {
			t.Errorf("fold(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	var null *string
	if err := db.NewRaw("SELECT fold(NULL)").Scan(ctx, &null); err != nil || null != nil {
		t.Errorf("fold(NULL) = %v, %v; want NULL", null, err)
	}
}
