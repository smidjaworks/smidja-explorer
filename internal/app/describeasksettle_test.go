package app

import (
	"context"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// What becomes of the pictures of an ask that have no job: a new picture
// that is a moved file, one that is gone, one whose job was lost.

// askDir asks for files as a folder's, by its name "d".
func (r *modelRig) askDir(t *testing.T, scope api.DescribeScope, files ...c.FileID) {
	t.Helper()
	scope.Kind, scope.Dir = api.ScopeDir, int64(r.dir)
	_, err := r.describe.AskOf(tctx, scope, "d", files)
	must(t, err)
}

// wantAsk fails unless the first ask is in the state with done of total.
func (r *modelRig) wantAsk(t *testing.T, state string, done, total int) {
	t.Helper()
	if a := r.describe.AsksNow()[0]; a.State != state || a.Done != done || a.Total != total {
		t.Errorf("the ask: %+v; want %s, %d of %d", a, state, done, total)
	}
}

// movedFile is a settled file gone missing, and the new file it is now,
// its claim not settled.
func (r *modelRig) movedFile(t *testing.T) (was, found c.FileID) {
	t.Helper()
	was = r.newFile(t, "before.png")
	r.settle(t, was)
	must(t, r.lib.MarkMissing(tctx, []c.FileID{was}))
	return was, r.newFile(t, "after.png")
}

// probed has the origins match a new file, as after the worker's read.
func (r *modelRig) probed(t *testing.T, file c.FileID) {
	t.Helper()
	must(t, r.lib.SetProbe(tctx, file, c.ProbeInfo{Width: 4, Height: 4, MD5: "md5-new"}))
	r.core.Origins.Probed(tctx, file)
}

func TestAMovedFileInAnAskIsDescribedAsTheRowItTookBack(t *testing.T) {
	t.Parallel()
	for name, wait := range map[string]bool{"the ask stands aside": true, "the ask is in the line": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := offRig(t, 1)
			was, found := r.movedFile(t)
			r.askDir(t, api.DescribeScope{}, r.files[0], found)
			if wait {
				r.drainAsks(t)
				r.wantAsk(t, api.AskWaiting, 1, 2)
			}
			r.probed(t, found)
			r.drainAsks(t)
			if got := r.described(); !sameFiles(got, []c.FileID{r.files[0], was}) {
				t.Errorf("described %v; want %d and the row kept, %d", got, r.files[0], was)
			}
			r.wantAsk(t, api.AskDone, 2, 2)
		})
	}
}

// A moved file the model described before keeps its description: it is
// done, in an ask of a folder followed too.
func TestAMovedFileDescribedBeforeIsDone(t *testing.T) {
	t.Parallel()
	for state, follow := range map[string]bool{api.AskDone: false, api.AskFollowing: true} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			r := offRig(t, 1)
			was := r.newFile(t, "before.png")
			r.settle(t, was)
			_, err := r.describe.Now(tctx, []c.FileID{was})
			must(t, err)
			r.drainAsks(t)
			r.describe.asks.all = nil
			must(t, r.lib.MarkMissing(tctx, []c.FileID{was}))
			found := r.newFile(t, "after.png")
			r.askDir(t, api.DescribeScope{Follow: follow}, found)
			r.drainAsks(t)
			r.probed(t, found)
			r.drainAsks(t)
			if got := r.described(); !slices.Equal(got, []c.FileID{was}) {
				t.Errorf("described %v; want %d once", got, was)
			}
			r.wantAsk(t, state, 1, 1)
		})
	}
}

// "Describe now" past the holds ends when a picked picture was a moved file.
func TestAPickedMovedFileDoesNotKeepTheHoldsOff(t *testing.T) {
	t.Parallel()
	r := offRig(t, 1)
	_, found := r.movedFile(t)
	_, err := r.describe.Now(tctx, []c.FileID{found})
	must(t, err)
	ended := false
	r.describe.WhenPicked(func() { ended = true })
	r.probed(t, found)
	r.drainAsks(t)
	if !ended {
		t.Error("the run past the holds never ended")
	}
	r.wantAsk(t, api.AskDone, 1, 1)
}

// A new picture that goes before its claim settled leaves its ask, whether
// its file went or its folder left the library.
func TestANewPictureThatGoesLeavesItsAsk(t *testing.T) {
	t.Parallel()
	goes := map[string]func(r *modelRig, file c.FileID) error{
		"the file":   func(r *modelRig, file c.FileID) error { return r.lib.MarkMissing(tctx, []c.FileID{file}) },
		"the folder": func(r *modelRig, _ c.FileID) error { return r.lib.SetLibrary(tctx, r.dir, false) },
	}
	for name, gone := range goes {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := offRig(t, 1)
			fresh := r.newFile(t, "fresh.png")
			r.askDir(t, api.DescribeScope{}, r.files[0], fresh)
			r.drainAsks(t)
			r.wantAsk(t, api.AskWaiting, 1, 2)
			must(t, gone(r, fresh))
			r.drainAsks(t)
			r.wantAsk(t, api.AskDone, 1, 1)
		})
	}
}

// A picture whose job went without an answer has it made once more; gone
// again, it counts as done, so the ask always ends.
func TestAPictureWhoseJobIsLostGetsItOnceMore(t *testing.T) {
	t.Parallel()
	r := offRig(t, 1)
	lose := func() {
		_, err := r.lib.CancelJobs(tctx, c.JobDescribe, c.ProducerCaptioner, captionerID, r.files)
		must(t, err)
		r.describe.settleAsks(tctx)
	}
	r.askDir(t, api.DescribeScope{}, r.files...)
	lose()
	r.wantAsk(t, api.AskWorking, 0, 1)
	if n := len(jobs(t, r.lib)); n != 1 {
		t.Fatalf("%d jobs after the first was lost; want it made again", n)
	}
	lose()
	r.wantAsk(t, api.AskDone, 1, 1)

	r.askDir(t, api.DescribeScope{}, r.files...)
	lose()
	r.drainAsks(t)
	if got := r.described(); !slices.Equal(got, r.files) {
		t.Errorf("described %v; want the picture whose job was made again", got)
	}
}

// hookLib calls a func before jobs are made and after a file took back its
// row, each once.
type hookLib struct {
	*memlib.Library
	ensuring, attached func()
}

// once calls the func, and forgets it first.
func once(f *func()) {
	if call := *f; call != nil {
		*f = nil
		call()
	}
}

func (l *hookLib) Ensure(ctx context.Context, jobs []c.Job, again bool) error {
	once(&l.ensuring)
	return l.Library.Ensure(ctx, jobs, again)
}

func (l *hookLib) AttachFile(ctx context.Context, found, missing c.FileID) error {
	err := l.Library.AttachFile(ctx, found, missing)
	once(&l.attached)
	return err
}

// The asks looked at while the jobs of one are being made: its pictures,
// described before, are not taken for done.
func TestAnAskBeingFedIsNotSettled(t *testing.T) {
	t.Parallel()
	r := offRig(t, 1)
	r.askDir(t, api.DescribeScope{}, r.files...)
	r.drainAsks(t)
	r.describe.asks.all = nil
	r.describe.lib = &hookLib{Library: r.lib, ensuring: func() { r.describe.settleAsks(tctx) }}
	r.askDir(t, api.DescribeScope{Again: true}, r.files...)
	r.wantAsk(t, api.AskWorking, 0, 1)
	r.drainAsks(t)
	if got := r.described(); len(got) != 2 {
		t.Errorf("described %v; want the picture twice", got)
	}
}

// The asks are not looked at between a file taking back its row and the
// row standing in them.
func TestTheAsksWaitWhileAClaimSettles(t *testing.T) {
	t.Parallel()
	r := offRig(t, 1)
	_, found := r.movedFile(t)
	r.askDir(t, api.DescribeScope{}, found)
	looked := false
	r.core.Lib = &hookLib{Library: r.lib, attached: func() {
		if looked = r.describe.asks.claims.TryLock(); looked {
			r.describe.asks.claims.Unlock()
		}
	}}
	r.probed(t, found)
	if looked {
		t.Error("the asks could be looked at with the claim half way")
	}
	if !r.describe.asks.claims.TryLock() {
		t.Error("the asks are kept waiting after the claim")
	}
}
