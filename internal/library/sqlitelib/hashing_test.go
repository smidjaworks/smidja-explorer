package sqlitelib

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/uptrace/bun"
)

// planOf is SQLite's plan for the query, one step a line.
func planOf(t *testing.T, lib *Library, q *bun.SelectQuery) string {
	t.Helper()
	rows, err := lib.db.QueryContext(context.Background(), "EXPLAIN QUERY PLAN "+q.String())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan []string
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return strings.Join(plan, "\n")
}

// Unhashed reads the sizes of the missing files once, not once for each
// file it looks at: no subquery of its plan depends on the row.
func TestUnhashedPlanHasNoCorrelatedSubquery(t *testing.T) {
	lib := open(t)
	plan := planOf(t, lib, unhashedQuery(lib.db.NewSelect().Model((*fileRow)(nil)), []string{".png"}, 1<<30))
	if strings.Contains(plan, "CORRELATED") {
		t.Errorf("the plan has a correlated subquery:\n%s", plan)
	}
	if !strings.Contains(plan, "files_missing") {
		t.Errorf("the missing files' sizes are not read through files_missing:\n%s", plan)
	}
}

// The purge finds the deleted rows through files_deleted, not by a scan
// of every file.
func TestPurgePlanUsesTheDeletedIndex(t *testing.T) {
	lib := open(t)
	plan := planOf(t, lib, deletedBefore(lib.db.NewSelect(), time.Now()))
	if !strings.Contains(plan, "files_deleted") {
		t.Errorf("the purge does not use files_deleted:\n%s", plan)
	}
}

// A new file looks for its missing twins through files_md5.
func TestClaimPlanUsesTheMD5Index(t *testing.T) {
	lib := open(t)
	plan := planOf(t, lib, missingTwins(lib.db.NewSelect().Model((*fileRow)(nil)), fileRow{ID: 1, Size: 10, MD5: "m1"}))
	if !strings.Contains(plan, "files_md5") {
		t.Errorf("the claim does not use files_md5:\n%s", plan)
	}
}
