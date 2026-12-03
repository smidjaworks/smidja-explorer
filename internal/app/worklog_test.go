package app

import (
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// clockedLog is a work log on a clock the test moves.
func clockedLog() (*WorkLog, *time.Time) {
	w := NewWorkLog(memlib.New())
	clock := time.Unix(1_800_000_000, 0)
	w.now = func() time.Time { return clock }
	return w, &clock
}

// laneFiles are files 1 to n, named by number.
func laneFiles(n int) []api.LaneFile {
	out := make([]api.LaneFile, n)
	for i := range out {
		out[i] = api.LaneFile{File: int64(i + 1), Name: string(rune('a' + i)), DirPath: `D:\Refs`}
	}
	return out
}

// tagTask is the tagger's batch work.
var tagTask = workTask{lane: "pixai", kind: api.JobDescribe, role: string(c.RoleTaggerImage), model: "pixai"}

// A model's batch is in hand whole; each file's time is the batch's
// shared out, marked with its size, and the last is kept.
func TestABatchIsInHandAndItsTimeSharedOut(t *testing.T) {
	w, clock := clockedLog()
	w.Took(tagTask, laneFiles(4))
	*clock = clock.Add(800 * time.Millisecond)
	for f := range 4 {
		w.Gave("pixai", c.FileID(f+1), done(3, 0))
	}
	page := w.Done(api.WorkQuery{}, 0, 10)
	if page.Total != 4 || page.Files != 4 || page.Rows[0].TookMs != 200 || page.Rows[0].Batch != 4 || page.Rows[0].Count != 3 {
		t.Fatalf("the batch done: %+v", page)
	}
	if page.Rows[0].Role != string(c.RoleTaggerImage) || page.Rows[0].Kind != api.JobDescribe || page.Rows[0].DirPath != `D:\Refs` {
		t.Errorf("a row: %+v", page.Rows[0])
	}
}

// A file a server answered alone took its own time.
func TestAnAnsweredFileTookItsOwnTime(t *testing.T) {
	w, clock := clockedLog()
	task := workTask{lane: "qwen", kind: api.JobDescribe, model: "qwen"}
	w.Took(task, laneFiles(2))
	*clock = clock.Add(time.Second)
	w.Answered("qwen", 1, 900*time.Millisecond)
	*clock = clock.Add(time.Second)
	w.Answered("qwen", 2, 1100*time.Millisecond)
	w.Gave("qwen", 1, done(0, 0))
	w.Gave("qwen", 2, failedFor(c.ErrCut))
	page := w.Done(api.WorkQuery{Sort: api.WorkByTook}, 0, 10)
	if len(page.Rows) != 2 || page.Rows[0].TookMs != 1100 || page.Rows[0].Batch != 0 || page.Failed != 1 {
		t.Fatalf("answered alone: %+v", page)
	}
	if only := w.Done(api.WorkQuery{FailedOnly: true}, 0, 10); only.Total != 1 || only.Files != 2 || only.Rows[0].Code != c.ErrCut {
		t.Errorf("only what failed: %+v", only)
	}
}

// The thumbnails show at most eight in hand, and are kept apart from the
// models' work; each lane keeps its last api.WorkKept.
func TestTheThumbnailsLaneKeepsItsLastFiles(t *testing.T) {
	w, _ := clockedLog()
	thumbs := workTask{lane: api.LaneThumbnail, kind: string(c.JobThumbnail)}
	for _, f := range laneFiles(12) {
		w.Took(thumbs, []api.LaneFile{f})
	}
	now := w.Now()
	if l := now.Lanes[0]; l.Key != api.LaneThumbnail || len(l.Files) != thumbsShown || l.Files[0].File != 5 {
		t.Fatalf("the thumbnails' lane: %+v", l)
	}
	for f := range 12 {
		w.Gave(api.LaneThumbnail, c.FileID(f+1), done(0, 0))
	}
	for range api.WorkKept {
		w.Took(thumbs, laneFiles(1))
		w.Gave(api.LaneThumbnail, 1, done(0, 0))
	}
	if page := w.Done(api.WorkQuery{Kind: api.LaneThumbnail}, 0, 1000); page.Total != api.WorkKept {
		t.Errorf("%d thumbnails kept, want %d", page.Total, api.WorkKept)
	}
	if page := w.Done(api.WorkQuery{}, 0, 1000); page.Total != 0 {
		t.Errorf("All model work lists the thumbnails: %d", page.Total)
	}
}

// Files back to the line leave no row; files the worker lost are the
// lane's Lost until it takes work again.
func TestDroppedAndLostFiles(t *testing.T) {
	w, _ := clockedLog()
	w.Took(tagTask, laneFiles(3))
	w.Dropped("pixai", []c.FileID{1})
	w.Lost("pixai", []c.FileID{2, 3})
	w.mu.Lock()
	lane := w.lanes["pixai"]
	lost, hand := len(lane.lost), len(lane.hand)
	w.mu.Unlock()
	if lost != 2 || hand != 2 {
		t.Errorf("lost %d, in hand %d; want 2 and 2", lost, hand)
	}
	if page := w.Done(api.WorkQuery{}, 0, 10); page.Total != 0 {
		t.Errorf("a dropped file has a row: %+v", page)
	}
	w.Took(tagTask, laneFiles(1))
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.lanes["pixai"].lost) != 0 {
		t.Error("the lost files stay after new work")
	}
}

// A description batch tells the log of each file: done, or failed with
// its code (board 95).
func TestADescriptionBatchTellsTheWorkLog(t *testing.T) {
	r := newModelRig(t, 3)
	r.describe.Work = NewWorkLog(r.lib)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	path, err := r.lib.Path(tctx, r.files[1])
	must(t, err)
	r.captioner.Fail[path] = &c.WorkerError{Code: c.ErrCut, Message: "cut"}
	running := r.describe.running()
	must(t, r.describe.fill(tctx, running))
	_, err = r.describe.turn(tctx, running)
	must(t, err)
	page := r.describe.Work.Done(api.WorkQuery{Kind: api.JobDescribe, Role: string(c.RoleCaptionerImage)}, 0, 10)
	if page.Total != 3 || page.Failed != 1 {
		t.Fatalf("the batch in the log: %+v", page)
	}
	for _, row := range page.Rows {
		if row.Name == "" || row.DirPath == "" || (row.File == int64(r.files[1])) != (row.Code == c.ErrCut) {
			t.Errorf("a row: %+v", row)
		}
	}
}
