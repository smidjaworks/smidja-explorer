package browse

import (
	"context"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/job"
	"reflib/internal/app/scans"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

var (
	tctx   = apptest.Ctx
	must   = apptest.Must
	aRun   = apptest.ARun
	reason = apptest.Reason
)

// newBrowser is the browse over a base on lib and the fake platform, as
// the assembly makes it, handed no model that reads a sentence and a drop
// of the stored files that records them.
func newBrowser(t *testing.T, lib c.Library) (*Browser, *[]c.FileID) {
	t.Helper()
	plat := platformtest.NewFake()
	b := apptest.NewBase(lib, plat, plat)
	b.Scans, b.Jobs = scans.NewScans(b.Scan, plat, b.Run), job.NewJobBoard(lib)
	k := NewBrowser(b)
	var forgot []c.FileID
	k.ForgetStored = func(_ context.Context, files []c.FileID) { forgot = append(forgot, files...) }
	k.MeaningReady = func() bool { return false }
	k.ApplySentence = func(context.Context, string, *api.SentenceState) {}
	t.Cleanup(k.Walks.Close)
	return k, &forgot
}
