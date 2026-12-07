package sqlitelib

import (
	"path/filepath"
	"testing"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
)

// writtenIdentity is the migration that keys the metadata files the app
// wrote by what they describe (ADR 0061 §5.4).
const writtenIdentity = "20261230000030"

// oldWrittenRows are two sidecars recorded by path, one of a picture the
// library has, one of none, and a sequence's file.
const oldWrittenRows = `
INSERT INTO dirs (id, name, path, path_key) VALUES (1, 'a', 'C:\Lib\a', 'c:\lib\a');
INSERT INTO files (id, dir_id, name, name_key, kind, size, created_at, modified_at) VALUES
    (7, 1, 'X.png', 'x.png', 'image', 30, 1, 1);
INSERT INTO written_files (path_key, path, md5, size, modified, written_at) VALUES
    ('c:\lib\a\x.png.reflib.json', 'C:\Lib\a\X.png.reflib.json', 'aa', 10, 2, 3),
    ('c:\lib\a\gone.png.reflib.json', 'C:\Lib\a\gone.png.reflib.json', 'bb', 10, 2, 3),
    ('c:\lib\a\k.sequence.reflib.json', 'C:\Lib\a\k.sequence.reflib.json', 'cc', 10, 2, 3);`

// The migration carries over the sidecar whose picture it finds, by its
// picture; the down script gives back the record by path.
func TestWrittenFilesMigrateToTheirPictures(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", FileName)
	db, err := sqlitedb.Connect(path)
	must(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = dbtest.Before(t, Schema, writtenIdentity).Migrate(ctx, db, path)
	must(t, err)
	exec(t, db, oldWrittenRows)

	through := dbtest.Before(t, Schema, writtenIdentity+"_~")
	ran, err := through.Migrate(ctx, db, path)
	if err != nil || len(ran) != 1 {
		t.Fatalf("ran %v, %v; want the one migration", ran, err)
	}
	wantRows(t, db, "SELECT kind || '|' || file_id || '|' || path || '|' || md5 FROM written_files",
		`sidecar|7|C:\Lib\a\X.png.reflib.json|aa`)

	undone, err := through.Rollback(ctx, db, path)
	if err != nil || len(undone) != 1 {
		t.Fatalf("rolled back %v, %v; want the one migration", undone, err)
	}
	wantRows(t, db, "SELECT path_key || '|' || md5 FROM written_files", `c:\lib\a\x.png.reflib.json|aa`)
	if _, err := through.Migrate(ctx, db, path); err != nil {
		t.Errorf("up again: %v", err)
	}
}
