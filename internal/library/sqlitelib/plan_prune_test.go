package sqlitelib

import (
	"testing"
	"time"

	"reflib/internal/sqlitedb/dbtest"
)

// Each part of a prune finds the folders to keep from the rows that make
// them so: the files are read by their ID or through the partial indexes of
// notes and turns, never all of them.
func TestThePruneReadsNoFileWhole(t *testing.T) {
	t.Parallel()
	l := open(t)
	plan := dbtest.Plan(t, l.db, l.db.NewRaw(keptDirs+" SELECT id FROM dirs WHERE id NOT IN (SELECT id FROM keep)", "[]", time.Now().UnixNano()).String())
	wantPlan(t, plan, "batch_files_batch (batch_id=?)", "sequence_steps_sequence (sequence_id=?)", "SCAN f USING INDEX files_noted")
	wantNoPlan(t, plan, "SCAN f\n", "SCAN f USING COVERING INDEX files_dir_created")
}
