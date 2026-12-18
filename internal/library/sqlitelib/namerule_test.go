package sqlitelib

import (
	"path/filepath"
	"testing"

	"reflib/internal/testkit"
)

// nameRuleRows puts a folder with three files, a source and a written file
// in, keyed as fold makes them; the file C.png is set aside.
func nameRuleRows(t *testing.T, l *Library) {
	t.Helper()
	dir := filepath.FromSlash("/Lib/Art")
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{"INSERT INTO dirs (id, name, path, path_key, visited_at) VALUES (1, 'Art', ?, lower(?), 1)", []any{dir, dir}},
		{`INSERT INTO files (id, dir_id, name, name_key, ext, kind, size, created_at, modified_at) VALUES
			(1, 1, 'A.png', 'a.png', 'png', 'image', 1, 1, 1), (2, 1, 'b.png', 'b.png', 'png', 'image', 1, 1, 1),
			(3, 1, 'C.png', 'c.png//aside/3', 'png', 'image', 1, 1, 1)`, nil},
		{"INSERT INTO sources (id, site, site_key) VALUES (1, 'Pixiv', 'pixiv')", nil},
		{`INSERT INTO written_files (kind, file_id, path_key, path, md5, size, modified, written_at)
			VALUES ('xmp', 1, lower(?), ?, '', 1, 1, 1)`, []any{filepath.Join(dir, "A.xmp"), filepath.Join(dir, "A.xmp")}},
	} {
		_, err := l.db.ExecContext(ctx, q.sql, q.args...)
		testkit.Must(t, err)
	}
}

// A library made under the rule that folds, opened under the rule of names
// with case, has every key made again as the names are, and records it;
// back under the first rule its keys are as they were. A row set aside
// stays aside.
func TestKeysAreMadeAgainUnderTheOtherNameRule(t *testing.T) {
	t.Parallel()
	l := open(t)
	wantRows(t, l.db, "SELECT rule FROM name_rule", "fold")
	nameRuleRows(t, l)
	dir := filepath.FromSlash("/Lib/Art")
	keys := "SELECT v FROM (SELECT 1 AS o, path_key AS v FROM dirs WHERE id = 1 UNION ALL SELECT 2, name_key FROM files " +
		"UNION ALL SELECT 3, site_key FROM sources UNION ALL SELECT 4, path_key FROM written_files) ORDER BY o, v"

	testkit.Must(t, keepNameRule(ctx, l.db, false))
	wantRows(t, l.db, "SELECT rule FROM name_rule", "case")
	wantRows(t, l.db, keys, dir, "A.png", "C.png//aside/3", "b.png", "Pixiv", filepath.Join(dir, "A.xmp"))

	testkit.Must(t, keepNameRule(ctx, l.db, true))
	wantRows(t, l.db, "SELECT rule FROM name_rule", "fold")
	low := filepath.FromSlash("/lib/art")
	wantRows(t, l.db, keys, low, "a.png", "b.png", "c.png//aside/3", "pixiv", filepath.Join(low, "a.xmp"))
}

// Two files whose names differ only in case, one name under the rule that
// folds: the one on screen keeps the key and the missing one is set aside,
// whichever is older.
func TestTwoNamesThatBecomeOneSetTheSecondAside(t *testing.T) {
	t.Parallel()
	l := open(t)
	dir := filepath.FromSlash("/Lib/Art")
	_, err := l.db.ExecContext(ctx, `UPDATE name_rule SET rule = 'case';
		INSERT INTO dirs (id, name, path, path_key, visited_at) VALUES (1, 'Art', ?, ?, 1);
		INSERT INTO files (id, dir_id, name, name_key, ext, kind, size, created_at, modified_at, missing) VALUES
			(1, 1, 'a.png', 'a.png', 'png', 'image', 1, 1, 1, 1), (2, 1, 'A.png', 'A.png', 'png', 'image', 1, 1, 1, 0),
			(3, 1, 'B.png', 'B.png', 'png', 'image', 1, 1, 1, 0), (4, 1, 'b.png', 'b.png', 'png', 'image', 1, 1, 1, 0)`, dir, dir)
	testkit.Must(t, err)

	testkit.Must(t, keepNameRule(ctx, l.db, true))
	wantRows(t, l.db, "SELECT id || ' ' || name_key FROM files ORDER BY id",
		"1 a.png//aside/1", "2 a.png", "3 b.png", "4 b.png//aside/4")
}
