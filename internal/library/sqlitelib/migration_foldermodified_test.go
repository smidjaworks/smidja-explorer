package sqlitelib

import "testing"

// folderModified is the migration of the folders' modified times (ADR 0020).
const folderModified = "20261231000280"

// A folder from before has no modified time and keeps its row.
func TestFolderModifiedMigratesUpAndDown(t *testing.T) {
	t.Parallel()
	migratesUpAndDown(t, columnMigration{
		version: folderModified,
		row:     `INSERT INTO dirs (id, name, path, path_key, listed_at) VALUES (1, 'a', 'C:\a', 'c:\a', 7);`,
		after:   "SELECT path || '|' || listed_at || '|' || modified_at FROM dirs",
		want:    `C:\a|7|0`,
		before:  "SELECT path || '|' || listed_at FROM dirs",
		was:     `C:\a|7`,
	})
}
