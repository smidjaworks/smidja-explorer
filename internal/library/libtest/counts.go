package libtest

import (
	"maps"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// testFileCountsAreDirect: FileCounts counts the files directly in each
// folder, not those below it; missing and deleted files are left out, hidden
// ones taken only when shown, and a folder with none is not in the map.
func testFileCountsAreDirect(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	hidden := entry("h.png", 5, t0.Add(3*time.Hour))
	hidden.Hidden = true
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a/deep"), []c.ScanEntry{entry("c.png", 20, t0.Add(2*time.Hour)), hidden}))
	empty, _ := l.EnsureDir(ctx, p("/lib/empty"))
	dirA, _ := l.EnsureDir(ctx, p("/lib/a"))
	deep, _ := l.EnsureDir(ctx, p("/lib/a/deep"))
	all := []c.DirID{dirA.ID, deep.ID, empty.ID, 9999}

	counts := func(showHidden bool) map[c.DirID]int {
		t.Helper()
		got, err := l.FileCounts(ctx, all, showHidden, false, c.NsfwAll)
		testkit.Must(t, err)
		return got
	}
	if got, want := counts(false), map[c.DirID]int{dirA.ID: 2, deep.ID: 1}; !maps.Equal(got, want) {
		t.Errorf("counts: %v, want %v", got, want)
	}
	if got := counts(true)[deep.ID]; got != 2 {
		t.Errorf("deep with hidden files shown: %d, want 2", got)
	}
	testkit.Must(t, l.MarkMissing(ctx, []c.FileID{a}))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{b}, t0))
	if got := counts(false); got[dirA.ID] != 0 || len(got) != 1 {
		t.Errorf("after a missing and a deleted file: %v", got)
	}
	if got, err := l.FileCounts(ctx, nil, false, false, c.NsfwAll); err != nil || len(got) != 0 {
		t.Errorf("no folders: %v, %v", got, err)
	}
}
