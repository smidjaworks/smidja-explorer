package libtest

import (
	"errors"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// turnOf reads the turn stored for a file.
func turnOf(t *testing.T, l Store, id c.FileID) int {
	t.Helper()
	files, err := l.Files(ctx, []c.FileID{id})
	testkit.Must(t, err)
	if len(files) != 1 {
		t.Fatalf("file %d: no row", id)
	}
	return files[0].Turn
}

func testTurnIsKeptPerFile(t *testing.T, l Store) {
	a, b, _ := fill(t, l)
	if got := turnOf(t, l, a); got != 0 {
		t.Fatalf("a new file is turned %d", got)
	}
	testkit.Must(t, l.SetTurn(ctx, a, 1))
	if got, other := turnOf(t, l, a), turnOf(t, l, b); got != 1 || other != 0 {
		t.Errorf("turned once: %d, the other file %d", got, other)
	}
	testkit.Must(t, l.SetTurn(ctx, a, -1))
	if got := turnOf(t, l, a); got != 3 {
		t.Errorf("a turn to the left is three to the right: %d", got)
	}
	testkit.Must(t, l.SetTurn(ctx, b, 6))
	if got := turnOf(t, l, b); got != 2 {
		t.Errorf("six quarter turns are two: %d", got)
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/a"), []c.ScanEntry{entry("a.png", 31, t0), entry("b.png", 10, t0.Add(time.Hour))}))
	if got := turnOf(t, l, a); got != 3 {
		t.Errorf("a scan, even of a changed file, took the turn: %d", got)
	}
	if err := l.SetTurn(ctx, 9999, 1); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
}

func testPruneKeepsATurnedFile(t *testing.T, l Store) {
	l.SetClock(func() time.Time { return t0 })
	testkit.Must(t, l.UpsertScan(ctx, p("/keep/turned"), []c.ScanEntry{entry("t.png", 1, t0)}))
	testkit.Must(t, l.UpsertScan(ctx, p("/drop/plain"), []c.ScanEntry{entry("p.png", 1, t0)}))
	ids := query(t, l, c.Query{Order: []c.SortBy{{Key: c.SortName, Ascending: true}}}) // p, t
	testkit.Must(t, l.SetTurn(ctx, ids[1], 2))
	removed, err := l.PruneVisited(ctx, t0.Add(24*time.Hour), nil)
	testkit.Must(t, err)
	testkit.Same(t, "removed", removed, []c.FileID{ids[0]})
	if got := turnOf(t, l, ids[1]); got != 2 {
		t.Errorf("the turned file after the prune: %d", got)
	}
}
