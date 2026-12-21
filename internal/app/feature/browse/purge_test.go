package browse

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// The purger takes, by its own clock, the rows deleted in the app more than
// a month before, and drops what was stored for them.
func TestThePurgerTakesTheRowsByItsClock(t *testing.T) {
	t.Parallel()
	ctx := tctx
	lib := memlib.New()
	k, forgot := newBrowser(t, lib)
	ids := putFiles(t, lib, filepath.Join(t.TempDir(), "lib"), "old.png", "new.png")
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	must(t, lib.MarkDeleted(ctx, ids[:1], now.Add(-31*24*time.Hour)))
	must(t, lib.MarkDeleted(ctx, ids[1:], now.Add(-29*24*time.Hour)))
	p := NewPurger(k.Purge, k.Jobs.Line(api.JobPrune, ""))
	p.now = func() time.Time { return now }
	p.run(ctx)
	left, err := lib.ExistingFiles(ctx, ids)
	must(t, err)
	if !slices.Equal(left, ids[1:]) {
		t.Errorf("rows left %v, want %v", left, ids[1:])
	}
	if !slices.Equal(*forgot, ids[:1]) {
		t.Errorf("stored things dropped for %v, want %v", *forgot, ids[:1])
	}
}

// A purge during a prune leaves the line they share to the prune: its pass
// goes on, counts its own files only and ends by itself.
func TestAPurgeLeavesThePrunesPassAlone(t *testing.T) {
	t.Parallel()
	k, _ := newBrowser(t, memlib.New())
	line := k.Jobs.Line(api.JobPrune, "")
	purger := NewPurger(func(context.Context, time.Time) (int, error) { return 5, nil }, line)
	pruner := NewPruner(func(ctx context.Context, _ time.Time) (int, error) {
		purger.run(ctx)
		if !line.Running() || line.Snapshot().Done != 0 {
			t.Errorf("the prune's pass after the purge: %+v", line.Snapshot())
		}
		return 2, nil
	}, line)
	pruner.run(tctx)
	if got := k.Jobs.Activity(5); len(got) != 1 || got[0].Files != 2 {
		t.Errorf("the passes: %+v, want the prune's alone, of 2 files", got)
	}
	purger.run(tctx)
	if got := k.Jobs.Activity(5); len(got) != 1 || got[0].Passes != 2 || got[0].Files != 7 {
		t.Errorf("a purge with the line free: %+v, want its pass joined to the prune's", got)
	}
}

// A change the file log refused says so (ADR 0050).
func TestARenameTheFileLogRefusedSaysSo(t *testing.T) {
	t.Parallel()
	if err := renameError(c.ErrAuditUnwritten, "a.png"); reason(err) != api.ReasonAuditUnwritten {
		t.Errorf("rename: %v", err)
	}
}
