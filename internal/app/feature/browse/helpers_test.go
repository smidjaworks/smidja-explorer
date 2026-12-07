package browse

import (
	"context"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/app/job"
	"reflib/internal/app/scans"
	"reflib/internal/index"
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
	run := aRun()
	scan := &index.Scanner{Store: lib, Files: plat}
	b := &base.Base{
		Lib: lib, Plat: plat, Files: plat, Run: run, Scan: scan, Scans: scans.NewScans(scan, plat, run),
		Jobs: job.NewJobBoard(lib),
	}
	k := NewBrowser(b)
	var forgot []c.FileID
	k.ForgetStored = func(_ context.Context, files []c.FileID) { forgot = append(forgot, files...) }
	k.MeaningReady = func() bool { return false }
	k.ApplySentence = func(context.Context, string, *api.SentenceState) {}
	t.Cleanup(k.Walks.Close)
	return k, &forgot
}
