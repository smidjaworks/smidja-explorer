package sqlitelib

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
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

// The twins read the sizes of the missing files once, not once for each
// file looked at: no subquery of the plan depends on the row. The files
// of those sizes are found through files_unhashed.
func TestUnhashedTwinsPlanHasNoCorrelatedSubquery(t *testing.T) {
	lib := open(t)
	plan := planOf(t, lib, twinsQuery(lib.db.NewSelect().Model((*fileRow)(nil)), []string{"png"}))
	if strings.Contains(plan, "CORRELATED") {
		t.Errorf("the plan has a correlated subquery:\n%s", plan)
	}
	wantPlan(t, plan, "files_missing", "files_unhashed")
}

// A page of the sweep reads files_unhashed from the cursor in its order:
// no sort, no scan of every file.
func TestUnhashedPagePlanReadsFromTheCursor(t *testing.T) {
	lib := open(t)
	q := unhashedQuery(lib.db.NewSelect().Model((*fileRow)(nil)), []string{"png"}, 1<<30, c.HashCursor{Size: 10, ID: 5}, 500)
	plan := planOf(t, lib, q)
	wantPlan(t, plan, "SEARCH f USING INDEX files_unhashed")
	if strings.Contains(plan, "TEMP B-TREE") {
		t.Errorf("the page is sorted, not read in the index's order:\n%s", plan)
	}
}

// The hasher's count reads files_unhashed, not every file.
func TestCountUnhashedPlanReadsTheIndex(t *testing.T) {
	lib := open(t)
	q := unhashedCountQuery(lib.db.NewSelect().Model((*fileRow)(nil)).ColumnExpr("count(*)"), []string{"png"}, 1<<30)
	wantPlan(t, planOf(t, lib, q), "USING INDEX files_unhashed")
}

// The scanner reads a folder's names by the folder, not every file.
func TestFileNamesPlanReadsOneFolder(t *testing.T) {
	lib := open(t)
	plan := planOf(t, lib, fileNamesQuery(lib.db.NewSelect().Model((*fileNameRow)(nil)), 3))
	if strings.Contains(plan, "SCAN f") {
		t.Errorf("the names are read by a scan of every file:\n%s", plan)
	}
	wantPlan(t, plan, "SEARCH f USING")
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
