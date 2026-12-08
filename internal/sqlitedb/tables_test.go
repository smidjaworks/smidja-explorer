package sqlitedb_test

import (
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"reflib/internal/sqlitedb"
)

func TestTableSpaceCountsIndexesAndShadowTablesWithTheirTable(t *testing.T) {
	t.Parallel()
	files := fstest.MapFS{
		"migrations/20260101000001_one.tx.up.sql": {Data: []byte(`CREATE TABLE big (id INTEGER PRIMARY KEY, v TEXT NOT NULL) STRICT;
--bun:split
CREATE INDEX big_v ON big (v);
--bun:split
CREATE TABLE small (id INTEGER PRIMARY KEY) STRICT;
--bun:split
CREATE VIRTUAL TABLE words USING fts5 (body);`)},
		"migrations/20260101000001_one.tx.down.sql": {Data: []byte("DROP TABLE words; DROP TABLE small; DROP TABLE big;")},
	}
	db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "t.db"), sqlitedb.Schema{Files: files, Dir: "migrations"})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	text := strings.Repeat("x", 2000)
	for range 200 {
		if _, err := db.ExecContext(ctx, "INSERT INTO big (v) VALUES (?)", text); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO words (body) VALUES ('a few words')"); err != nil {
		t.Fatal(err)
	}
	got, err := sqlitedb.TableSpace(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	byName := map[string]int64{}
	for _, tb := range got {
		byName[tb.Name] = tb.Bytes
	}
	if len(got) == 0 || got[0].Name != "big" || byName["big"] < 200*2000*3/2 {
		t.Errorf("the table with its index first, its rows and most of them again: %+v", got)
	}
	if byName["small"] <= 0 || byName["words"] <= 0 {
		t.Errorf("an empty table takes its page, the full-text table its shadow tables: %+v", got)
	}
	for name := range byName {
		if strings.HasPrefix(name, "words_") || name == "big_v" {
			t.Errorf("%s is listed on its own: %+v", name, got)
		}
	}
}
