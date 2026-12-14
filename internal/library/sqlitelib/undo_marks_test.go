package sqlitelib

import (
	"path/filepath"
	"testing"

	"reflib/internal/sqlitedb"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// faceMarkUndoDates is the migration that dates the rows of undo of face
// marks logged before a mark had its date.
const faceMarkUndoDates = "20261231000110"

// A face mark set before a mark had its date (20261231000100) is undone
// and done again after the update: the rows of undo logged then are dated
// 0, as the mark itself (review 2026-12-11).
func TestAFaceMarkLoggedBeforeItsDateIsUndone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", FileName)
	db, err := sqlitedb.Connect(path)
	testkit.Must(t, err)
	_, err = dbtest.Before(t, Schema, faceMarkUndoDates).Migrate(ctx, db, path)
	testkit.Must(t, err)
	for _, q := range []string{
		`INSERT INTO dirs (id, name, path, path_key) VALUES (1, 'pics', 'C:\pics', 'c:\pics')`,
		`INSERT INTO files (id, dir_id, name, name_key, kind, size, created_at, modified_at) VALUES (1, 1, 'a.png', 'a.png', 'image', 1, 1, 1)`,
		`INSERT INTO face_marks (id, file_id, kind, x, y, w, h) VALUES (1, 1, 'not_face', 0.25, 0.5, 0.125, 0.2)`,
		`INSERT INTO undo_steps (id, action, state, created_at) VALUES (1, 'face.notFace', 'done', 1)`,
		// as the triggers before 20261231000100 logged the mark set
		`INSERT INTO undo_rows (step_id, tbl, key, before, after) SELECT 1, 'face_marks', json_object('id', id, 'file_id', file_id), NULL,
			json_object('id', id, 'file_id', file_id, 'kind', kind, 'x', x, 'y', y, 'w', w, 'h', h, 'points', points) FROM face_marks`,
	} {
		exec(t, db, q)
	}
	testkit.Must(t, db.Close())

	lib, err := Open(ctx, path)
	testkit.Must(t, err)
	defer lib.Close()
	turned(t, "undo", c.StepUndone)(lib.UndoStep(ctx, 1))
	wantMarks(t, lib, 0)
	turned(t, "redo", c.StepDone)(lib.RedoStep(ctx, 1))
	wantMarks(t, lib, 1)
}

// A row of undo that lacks a column added since is written back with the
// column's default: a mark cleared before it had its date comes back.
func TestARowLoggedWithoutAColumnComesBack(t *testing.T) {
	lib, err := Open(ctx, filepath.Join(t.TempDir(), "data", FileName))
	testkit.Must(t, err)
	defer lib.Close()
	testkit.Must(t, lib.UpsertScan(ctx, filepath.Join(t.TempDir(), "pics"), []c.ScanEntry{{Name: "a.png", Kind: c.KindImage, Size: 1}}))
	ids, err := lib.QueryIDs(ctx, c.Query{})
	testkit.Must(t, err)
	mark := c.FaceMark{File: ids[0], Kind: c.FaceNotFace, Box: c.FaceBox{X: 0.25, Y: 0.5, W: 0.125, H: 0.2}}
	testkit.Must(t, lib.SetFaceMark(ctx, 0, mark))
	step, err := lib.NewStep(ctx, c.StepInfo{Action: "face.notFace", Files: 1})
	testkit.Must(t, err)
	testkit.Must(t, lib.ClearFaceMark(ctx, step, mark.File, mark.Kind, mark.Box))
	exec(t, lib.db, `UPDATE undo_rows SET before = json_remove(before, '$.marked_at') WHERE tbl = 'face_marks'`)
	exec(t, lib.db, `UPDATE face_marks SET marked_at = 0`)

	turned(t, "undo", c.StepUndone)(lib.UndoStep(ctx, step))
	wantMarks(t, lib, 1)
	turned(t, "redo", c.StepDone)(lib.RedoStep(ctx, step))
	wantMarks(t, lib, 0)
}

// turned checks a turn of a step ended in the state.
func turned(t *testing.T, what string, want c.StepState) func(c.UndoResult, error) {
	t.Helper()
	return func(res c.UndoResult, err error) {
		t.Helper()
		if err != nil || res.State != want {
			t.Fatalf("%s: %+v, %v; want %s", what, res, err, want)
		}
	}
}

// wantMarks checks how many face marks the library holds.
func wantMarks(t *testing.T, lib *Library, want int) {
	t.Helper()
	var n int
	testkit.Must(t, lib.db.NewRaw("SELECT count(*) FROM face_marks").Scan(ctx, &n))
	if n != want {
		t.Errorf("face marks: %d, want %d", n, want)
	}
}
