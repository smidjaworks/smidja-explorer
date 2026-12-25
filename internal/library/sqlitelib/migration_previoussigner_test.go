package sqlitelib

import "testing"

// previousSigner is the migration of the key of the version kept for Go
// back (ADR 0076).
const previousSigner = "20261231000290"

// A version kept from before takes the key of the version in use; an
// extension with none kept has no key of one.
func TestPreviousSignerMigratesUpAndDown(t *testing.T) {
	t.Parallel()
	migratesUpAndDown(t, columnMigration{
		version: previousSigner,
		row: `INSERT INTO extensions (id, name, version, form, manifest, signer, previous_path, added_at) VALUES
			('a', 'A', '2', 'archive', '{}', 'k', 'C:\a\1', 7), ('b', 'B', '1', 'archive', '{}', 'k', '', 7);`,
		after:  "SELECT group_concat(id || '|' || signer || '|' || previous_signer, ' ') FROM (SELECT * FROM extensions ORDER BY id)",
		want:   `a|k|k b|k|`,
		before: "SELECT group_concat(id || '|' || signer, ' ') FROM (SELECT * FROM extensions ORDER BY id)",
		was:    `a|k b|k`,
	})
}
