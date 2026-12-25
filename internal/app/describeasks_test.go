package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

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
	untilIdle(t, "the jobs", func() int { return r.turn(t, true) })
	r.describe.settleAsks(tctx)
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
	dir, err := r.lib.Dir(tctx, r.dir)
	must(t, err)
	asked, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir), Below: true}, dir.Path, r.files)
	must(t, err)
	again := NewDescribe(r.lib, r.vecs, r.roles.Registry, nil, aRun())
	must(t, again.loadAsks(tctx))
	kept := again.AsksNow()
	if len(kept) != 1 || kept[0].ID != asked.ID || kept[0].Total != 3 || !kept[0].Scope.Below || kept[0].Name != dir.Path {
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

// newFile scans one more image whose new-file claim has not settled.
func (r *modelRig) newFile(t *testing.T, name string) c.FileID {
	t.Helper()
	path, err := r.lib.Path(tctx, r.files[0])
	must(t, err)
	root := filepath.Dir(path)
	must(t, os.WriteFile(filepath.Join(root, name), []byte(name), 0o644))
	at := time.Unix(2_000, 0)
	must(t, r.lib.UpsertScan(tctx, root, []c.ScanEntry{{Name: name, Kind: c.KindImage, Size: 77, CreatedAt: at, ModifiedAt: at}}))
	ids, err := r.lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{r.dir}})
	must(t, err)
	return slices.Max(ids)
}

// settle claims a new file, and tells the scheduler as the core does.
func (r *modelRig) settle(t *testing.T, file c.FileID) {
	t.Helper()
	must(t, r.lib.SetProbe(tctx, file, c.ProbeInfo{Width: 4, Height: 4, MD5: "md5-new"}))
	_, err := r.lib.ClaimNew(tctx, file)
	must(t, err)
	must(t, r.describe.EnsureFiles(tctx, []c.FileID{file}))
}

// A picture whose new-file claim has not settled gets no job: it stays in
// its ask, which lets the next one by, and is described once it settles.
func TestANewPictureStaysInItsAskUntilItsClaimSettles(t *testing.T) {
	t.Parallel()
	r := offRig(t, 2)
	fresh := r.newFile(t, "fresh.png")
	_, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir)}, "d", []c.FileID{r.files[0], fresh})
	must(t, err)
	_, err = r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeTag, Tag: 1}, "next", r.files[1:2])
	must(t, err)
	r.drainAsks(t)
	r.drainAsks(t) // the next ask's turn
	asks := r.describe.AsksNow()
	if asks[0].State != api.AskWaiting || asks[0].Done != 1 || asks[1].State != api.AskDone {
		t.Errorf("the asks before the claim: %+v; want the first waiting with one done, the second done", asks)
	}
	r.settle(t, fresh)
	r.drainAsks(t)
	if got := r.described(); !slices.Contains(got, fresh) {
		t.Errorf("described %v; want the new picture %d too", got, fresh)
	}
	if a := r.describe.AsksNow()[0]; a.State != api.AskDone || a.Done != 2 || a.Total != 2 {
		t.Errorf("the ask in the end: %+v", a)
	}
}

// A followed folder's picture that was in the ask before its claim settled
// is in it once.
func TestAFollowedPictureIsCountedOnce(t *testing.T) {
	t.Parallel()
	r := offRig(t, 1)
	fresh := r.newFile(t, "fresh.png")
	_, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir), Follow: true}, "d", []c.FileID{r.files[0], fresh})
	must(t, err)
	r.settle(t, fresh)
	r.drainAsks(t)
	if a := r.describe.AsksNow()[0]; a.Total != 2 || a.Done != 2 {
		t.Errorf("the followed ask: %+v; want two of two", a)
	}
}

// "Describe now" past the holds ends though a picked picture has yet to
// settle.
func TestPickedNewPicturesDoNotKeepTheHoldsOff(t *testing.T) {
	t.Parallel()
	r := offRig(t, 1)
	fresh := r.newFile(t, "fresh.png")
	_, err := r.describe.Now(tctx, []c.FileID{r.files[0], fresh})
	must(t, err)
	ended := false
	r.describe.WhenPicked(func() { ended = true })
	r.drainAsks(t)
	if !ended {
		t.Error("the run past the holds never ended")
	}
	if a := r.describe.AsksNow()[0]; a.State == api.AskDone || a.Done != 1 {
		t.Errorf("the ask: %+v; want it open with one done", a)
	}
}

// Another description model takes the role in the middle of an ask: what
// is left is described by it.
func TestAnAskGoesOnWithTheNextModel(t *testing.T) {
	t.Parallel()
	r := offRig(t, 3)
	_, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir)}, "d", r.files[0:2])
	must(t, err)
	_, err = r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeFiles}, "", r.files[2:3])
	must(t, err)
	next := captionerInfo()
	next.ID = "test-captioner-v2"
	r.install(t, next, c.RoleCaptionerImage)
	r.drainAsks(t)
	for _, f := range r.files {
		if len(r.evidenceOf(t, f, next.ID)) != 1 {
			t.Errorf("file %d was not described by the model in use", f)
		}
	}
	for _, a := range r.describe.AsksNow() {
		if a.State != api.AskDone || a.Done != a.Total {
			t.Errorf("ask %+v not done", a)
		}
	}
}

// The same model back in its role after it left it: its jobs went with the
// role, so the ask is fed again.
func TestAnAskGoesOnWithTheModelBackInItsRole(t *testing.T) {
	t.Parallel()
	r := offRig(t, 2)
	_, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir)}, "d", r.files)
	must(t, err)
	must(t, r.lib.SetActive(tctx, c.RoleCaptionerImage, ""))
	must(t, r.roles.Rebuild(tctx))
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drainAsks(t)
	if got := r.described(); !sameFiles(got, r.files) {
		t.Errorf("described %v; want %v", got, r.files)
	}
}
