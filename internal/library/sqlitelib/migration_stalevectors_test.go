package sqlitelib

import "testing"

// No file from before is listed as holding vectors of what it was, and the
// down script leaves the files.
func TestStaleVectorsMigrateUpAndDown(t *testing.T) {
	t.Parallel()
	migratesUpAndDown(t, columnMigration{
		version: "20261231000260",
		row: `INSERT INTO dirs (id, name, path, path_key, visited_at) VALUES (1, 'a', 'C:\a', 'c:\a', 1);
			INSERT INTO files (id, dir_id, name, name_key, ext, kind, size, created_at, modified_at) VALUES (1, 1, 'a.png', 'a.png', 'png', 'image', 1, 1, 1);`,
		after:  "SELECT 'listed ' || COUNT(*) FROM stale_vectors",
		want:   "listed 0",
		before: "SELECT name FROM files",
		was:    "a.png",
	})
}
