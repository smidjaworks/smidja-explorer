package dbtest

import (
	"io/fs"
	"path"
	"strings"
	"testing"
	"testing/fstest"

	"reflib/internal/sqlitedb"
)

// Before is the schema as it was before the migration named: its scripts
// whose name sorts before name ("20261202000010"), the rest left out. A
// test migrates a file with it, writes rows in the old shape, then
// migrates with the whole schema to see the migration carry them over.
func Before(t testing.TB, schema sqlitedb.Schema, name string) sqlitedb.Schema {
	t.Helper()
	files := fstest.MapFS{}
	err := fs.WalkDir(schema.Files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".sql") || path.Base(p) >= name {
			return err
		}
		data, err := fs.ReadFile(schema.Files, p)
		files[p] = &fstest.MapFile{Data: data}
		return err
	})
	Must(t, err)
	schema.Files = files
	return schema
}
