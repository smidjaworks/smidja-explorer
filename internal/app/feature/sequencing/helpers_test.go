package sequencing

import (
	"testing"

	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/app/job"
	"reflib/internal/index"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// The shared test helpers, as the tests of internal/app name them.
var (
	tctx   = apptest.Ctx
	must   = apptest.Must
	aRun   = apptest.ARun
	reason = apptest.Reason
)

// newSequencing is the sequencing over a base on lib, as the assembly
// makes it: the fake platform, a job board and a runner holding nothing.
func newSequencing(lib c.Library) *Sequencing {
	plat := platformtest.NewFake()
	jobs := job.NewJobBoard(lib)
	b := &base.Base{
		Lib: lib, Plat: plat, Files: plat, Run: aRun(), Scan: &index.Scanner{Store: lib, Files: plat},
		Jobs: jobs, Runner: job.NewJobRunner(jobs, func() (func(string) func() bool, c.Governor) { return nil, nil }),
	}
	return NewSequencing(b)
}

// undoLast turns back the newest step in the library, as the undo's turn
// of a step of rows does (internal/app's UndoService).
func undoLast(t *testing.T, lib c.Library) {
	t.Helper()
	steps, err := lib.Steps(tctx, c.UndoKeep)
	must(t, err)
	if len(steps) == 0 {
		t.Fatal("no step to undo")
	}
	_, err = lib.UndoStep(tctx, steps[0].ID)
	must(t, err)
}
