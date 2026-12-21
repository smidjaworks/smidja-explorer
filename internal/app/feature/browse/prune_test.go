package browse

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/testkit"
)

// The pruner's first pass runs after the start: it takes the folder not
// opened for long, says so on the Queue's line, and stops.
func TestThePrunerRunsAfterTheStartAndStops(t *testing.T) {
	t.Parallel()
	lib := memlib.New()
	lib.SetClock(func() time.Time { return time.Now().Add(-2 * pruneAfter) })
	k, forgot := newBrowser(t, lib)
	ids := putFiles(t, lib, filepath.Join(t.TempDir(), "old"), "a.png")
	p := NewPruner(k.Prune, k.Jobs.Line(api.JobPrune, ""))
	p.First, p.Every = time.Millisecond, time.Hour
	p.Start()
	pass := testkit.WaitFor(t, testkit.Patience, "the first prune", func() (api.Activity, bool) {
		for _, a := range k.Jobs.Activity(5) {
			if a.Kind == api.JobPrune {
				return a, true
			}
		}
		return api.Activity{}, false
	})
	p.Stop()
	if pass.Result != api.ActivityDone || pass.Files != 1 {
		t.Errorf("the first prune: %+v, want done with the one file", pass)
	}
	if left, err := lib.ExistingFiles(tctx, ids); err != nil || len(left) != 0 {
		t.Errorf("rows left %v, %v; want none", left, err)
	}
	if !slices.Equal(*forgot, ids) {
		t.Errorf("stored things dropped for %v, want %v", *forgot, ids)
	}

	never := NewPruner(k.Prune, k.Jobs.Line(api.JobPrune, ""))
	never.Stop() // without a start it does not wait
	never.Start()
}
