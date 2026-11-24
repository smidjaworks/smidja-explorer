package sqlitelib

import (
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
)

// The migration fills the file type of the rows already stored with SQL; the
// store sets it on every write with contracts.FileExt. Both must agree.
func TestTheMigrationFillsTheFileTypeAsTheStoreWritesIt(t *testing.T) {
	lib, err := Open(ctx, filepath.Join(t.TempDir(), FileName))
	must(t, err)
	defer lib.Close()
	const fill = `SELECT CASE WHEN instr(?0, '.') > 0
		THEN lower(replace(?0, rtrim(?0, replace(?0, '.', '')), '')) ELSE '' END`
	for _, name := range []string{"a.png", "B.JPG", "x.tar.gz", "README", "dots.", ".gitignore", "a.b.c.webp", "Mixed.JpEg"} {
		var got string
		must(t, lib.db.NewRaw(fill, name).Scan(ctx, &got))
		if want := c.FileExt(name); got != want {
			t.Errorf("%q: the migration gives %q, the store %q", name, got, want)
		}
	}
}
