package app

import (
	"slices"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The asks of the description model (board 97): with the whole-library
// switch off nothing is described on its own; what is asked is, picked
// pictures first, then folders and tags in the order asked; Cancel keeps
// what is done; the asks are kept across a restart; a followed folder
// takes its new pictures.

// offRig is a rig with the whole-library switch off, as a new library
// has it, and the description model installed.
func offRig(t *testing.T, n int) *modelRig {
	t.Helper()
	r := newModelRig(t, n)
	r.describe.describeAll.Store(false)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	return r
}

// drainAsks runs the line as the loop does: the asks fed first, then the
// backlog, then a turn; settled once the line is empty.
func (r *modelRig) drainAsks(t *testing.T) {
	t.Helper()
	for range 100 {
		running := r.describe.running()
		r.describe.feedAsks(tctx)
		must(t, r.describe.fill(tctx, running))
		n, err := r.describe.turn(tctx, running)
		must(t, err)
		if n == 0 {
			r.describe.settleAsks(tctx)
			return
		}
	}
	t.Fatal("the jobs never ended")
}

// sameFiles says two lists hold the same files, in any order.
func sameFiles(a, b []c.FileID) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

// described are the files the description model described, in order.
func (r *modelRig) described() []c.FileID {
	var out []c.FileID
	for _, b := range r.captioner.Batches() {
		for _, in := range b {
			out = append(out, in.File)
		}
	}
	return out
}

func TestWithTheSwitchOffNothingIsDescribedUnasked(t *testing.T) {
	t.Parallel()
	r := offRig(t, 4)
	r.drainAsks(t)
	if got := r.described(); len(got) != 0 {
		t.Errorf("described %v unasked", got)
	}
	lines, err := r.describe.Lines(tctx)
	must(t, err)
	if lines[0].Reason != api.JobNotAsked {
		t.Errorf("the idle line says %q, want not asked", lines[0].Reason)
	}
}

func TestPickedGoFirstThenFoldersAndTagsInTheOrderAsked(t *testing.T) {
	t.Parallel()
	r := offRig(t, 6)
	_, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir)}, "first", r.files[0:2])
	must(t, err)
	_, err = r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeTag, Tag: 1}, "second", r.files[2:4])
	must(t, err)
	_, err = r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeFiles}, "", r.files[4:5])
	must(t, err)
	r.drainAsks(t)
	got := r.described()
	if len(got) != 5 || got[0] != r.files[4] || !sameFiles(got[1:3], r.files[0:2]) || !sameFiles(got[3:5], r.files[2:4]) {
		t.Errorf("described %v: the picked, then the folder's, then the tag's", got)
	}
	for _, a := range r.describe.AsksNow() {
		if a.State != api.AskDone || a.Done != a.Total {
			t.Errorf("ask %+v not done", a)
		}
	}
}

func TestAlreadyDescribedAreLeftUnlessAskedAgain(t *testing.T) {
	t.Parallel()
	r := offRig(t, 3)
	_, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeFiles}, "", r.files)
	must(t, err)
	r.drainAsks(t)
	got, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir)}, "d", r.files)
	must(t, err)
	if got.ID != 0 || got.Queued != 0 || got.Already != 3 {
		t.Errorf("asked again without Again: %+v", got)
	}
	got, err = r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir), Again: true}, "d", r.files)
	must(t, err)
	if got.ID == 0 || got.Queued != 3 {
		t.Errorf("asked again with Again: %+v", got)
	}
}

func TestCancelDropsWhatIsLeftAndKeepsWhatIsDone(t *testing.T) {
	t.Parallel()
	r := offRig(t, 4)
	first, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeFiles}, "", r.files[0:2])
	must(t, err)
	second, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir)}, "d", r.files[2:4])
	must(t, err)
	ok, err := r.describe.CancelAsk(tctx, second.ID) // before its turn: the picked ones go first
	must(t, err)
	if !ok {
		t.Fatal("the folder's ask was not found")
	}
	r.drainAsks(t)
	if got := r.described(); !sameFiles(got, r.files[0:2]) {
		t.Errorf("described %v after Cancel, want the picked ones", got)
	}
	if ok, _ := r.describe.CancelAsk(tctx, second.ID); ok {
		t.Error("a cancelled ask was cancelled again")
	}
	if left := r.describe.AsksNow(); len(left) != 1 || left[0].ID != first.ID {
		t.Errorf("the asks after Cancel: %+v", left)
	}
}

func TestTheAsksAreKeptAcrossARestart(t *testing.T) {
	t.Parallel()
	r := offRig(t, 3)
	asked, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir), Below: true}, "D:\\Refs", r.files)
	must(t, err)
	again := NewDescribe(r.lib, r.vecs, r.roles.Registry, nil, aRun())
	must(t, again.loadAsks(tctx))
	kept := again.AsksNow()
	if len(kept) != 1 || kept[0].ID != asked.ID || kept[0].Total != 3 || !kept[0].Scope.Below || kept[0].Name != "D:\\Refs" {
		t.Errorf("kept %+v", kept)
	}
}

func TestAFollowedFolderTakesItsNewPictures(t *testing.T) {
	t.Parallel()
	r := offRig(t, 3)
	asked, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir), Follow: true}, "d", r.files[0:1])
	must(t, err)
	r.drainAsks(t)
	must(t, r.describe.followNew(tctx, r.files[1:3]))
	r.drainAsks(t)
	if got := r.described(); len(got) != 3 {
		t.Errorf("described %v, want the new pictures too", got)
	}
	asks := r.describe.AsksNow()
	if len(asks) != 1 || asks[0].ID != asked.ID || asks[0].State != api.AskFollowing || asks[0].Total != 3 {
		t.Errorf("the followed ask: %+v", asks)
	}
}

func TestTheSwitchIsKeptAndOffAtFirst(t *testing.T) {
	t.Parallel()
	r := offRig(t, 1)
	r.describe.loadDescribeAll(tctx)
	if r.describe.describeAll.Load() {
		t.Fatal("the switch is on at first")
	}
	must(t, r.describe.SetDescribeAll(tctx, true))
	again := NewDescribe(r.lib, r.vecs, r.roles.Registry, nil, aRun())
	again.loadDescribeAll(tctx)
	if !again.describeAll.Load() {
		t.Error("the switch was not kept")
	}
}
