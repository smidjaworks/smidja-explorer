package browse

import (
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
	p := NewPurger(k)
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

// A change the file log refused says so (ADR 0050).
func TestARenameTheFileLogRefusedSaysSo(t *testing.T) {
	t.Parallel()
	if err := renameError(c.ErrAuditUnwritten, "a.png"); reason(err) != api.ReasonAuditUnwritten {
		t.Errorf("rename: %v", err)
	}
}
