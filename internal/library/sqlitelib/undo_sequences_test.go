package sqlitelib

import (
	"path/filepath"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// A sequence made after a restart does not take the ID of one a step of
// undo brings back.
func TestASequenceOfTheUndoLogKeepsItsIDAcrossAStart(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "data", FileName)
	lib, err := Open(ctx, path)
	testkit.Must(t, err)
	for _, q := range []string{
		`INSERT INTO dirs (id, name, path, path_key) VALUES (1, 'pics', '/pics', '/pics')`,
		`INSERT INTO files (id, dir_id, name, name_key, kind, size, created_at, modified_at) VALUES
			(1, 1, 'a.png', 'a.png', 'image', 1, 1, 1), (2, 1, 'b.png', 'b.png', 'image', 1, 1, 1)`,
	} {
		exec(t, lib.db, q)
	}
	two := []c.SequenceStep{{File: 1}, {File: 2}}
	gone, err := lib.MakeSequence(ctx, 0, c.Sequence{Name: "knight", Steps: two})
	testkit.Must(t, err)
	step, err := lib.NewStep(ctx, c.StepInfo{Action: "sequence.reject"})
	testkit.Must(t, err)
	testkit.Must(t, lib.RejectSequence(ctx, step, gone))
	testkit.Must(t, lib.Close())

	lib, err = Open(ctx, path)
	testkit.Must(t, err)
	defer lib.Close()
	made, err := lib.MakeSequence(ctx, 0, c.Sequence{Name: "dragon", Steps: two})
	testkit.Must(t, err)
	if made <= gone {
		t.Errorf("the ID %d after %d", made, gone)
	}
}
