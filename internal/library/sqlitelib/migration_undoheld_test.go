package sqlitelib

import "testing"

// What a file held before it was written again moves from its record to the
// step that wrote it, and back; one whose step was dropped has nothing an
// undo could ask for.
func TestWhatAFileHeldMovesToItsStep(t *testing.T) {
	t.Parallel()
	migratesUpAndDown(t, columnMigration{
		version: "20261231000200",
		row: `INSERT INTO undo_steps (id, action, state, created_at) VALUES (7, 'file.metadata', 'done', 1);
			INSERT INTO written_files (kind, sequence_uid, path_key, path, md5, size, modified, written_at, step_id, before) VALUES
			('sequence', 'a', 'a.json', 'A.json', 'aa', 1, 1, 1, 7, CAST('old a' AS BLOB)),
			('sequence', 'b', 'b.json', 'B.json', 'bb', 1, 1, 1, 7, NULL),
			('sequence', 'c', 'c.json', 'C.json', 'cc', 1, 1, 1, 5, CAST('old c' AS BLOB));`,
		after:  "SELECT step_id || ' ' || path || ' ' || CAST(held AS TEXT) FROM undo_held",
		want:   "7 A.json old a",
		before: "SELECT path || ' ' || coalesce(CAST(before AS TEXT), 'none') FROM written_files ORDER BY path",
		was:    "A.json old a;B.json none;C.json none",
	})
}
