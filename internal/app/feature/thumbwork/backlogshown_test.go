package thumbwork

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/job"

	c "reflib/internal/contracts"
)

// newShownWork is the video work with ffmpeg, a work log, the film's job in
// the queue and the screen's thumbnails told to the backlog. done gets one
// value after each the backlog was told of.
func newShownWork(t *testing.T) (w *videoWork, done chan struct{}) {
	t.Helper()
	w = newVideoWork(t)
	w.Backlog.Work = job.NewWorkLog(w.lib)
	done = make(chan struct{}, 1)
	w.Thumbs.Shown = func(ctx context.Context, id c.FileID, version string, asked time.Time) {
		w.Backlog.Shown(ctx, id, version, asked)
		done <- struct{}{}
	}
	must(t, w.UseVideoTool(tctx, &fakeVideos{}, api.VideoSupport{Source: "path", Version: "8"}))
	if n := len(w.jobs(t)); n != 1 {
		t.Fatalf("%d jobs of the film", n)
	}
	return w, done
}

// show has the screen ask for the film's thumbnail and waits for what the
// backlog does of it.
func (w *videoWork) show(t *testing.T, done chan struct{}) {
	t.Helper()
	if _, err := w.Thumbs.Get(tctx, w.file(t), filepath.Join(w.root, "film.mp4"), c.ThumbNormal); err != nil {
		t.Fatal(err)
	}
	<-done
}

// processed are the thumbnails among the Processed files.
func (w *videoWork) processed() []api.WorkDone {
	return w.Backlog.Work.Done(api.WorkQuery{Kind: api.LaneThumbnail}, 0, 10).Rows
}

func TestAThumbnailTheScreenMadeEndsItsJob(t *testing.T) {
	t.Parallel()
	w, done := newShownWork(t)
	w.Backlog.Pause(true) // the screen's work, which no pause holds
	w.show(t, done)
	if j := w.jobs(t); len(j) != 0 {
		t.Errorf("the job stays: %+v", j)
	}
	rows := w.processed()
	if len(rows) != 1 || rows[0].File != int64(w.film) || rows[0].Name != "film.mp4" || rows[0].Result != api.WorkDoneOK {
		t.Errorf("processed: %+v", rows)
	}
}

func TestAJobTheBacklogTookIsItsToEnd(t *testing.T) {
	t.Parallel()
	w, done := newShownWork(t)
	var film c.Job
	for film.File != w.film { // the picture's job may come first
		jobs, err := w.lib.Take(tctx, thumbJobs, 1)
		must(t, err)
		film = jobs[0]
	}
	w.show(t, done)
	if j := w.jobs(t); len(j) != 1 || j[0].State != c.JobRunning || len(w.processed()) != 0 {
		t.Fatalf("the job is %+v, processed %+v", j, w.processed())
	}
	must(t, w.Backlog.one(tctx, film))
	if n := len(w.jobs(t)); n != 0 || len(w.processed()) != 1 {
		t.Errorf("%d jobs after the backlog, processed %+v", n, w.processed())
	}
}

// A refill's job makes the large size again too, which the tile did not.
func TestAJobWithALargeSizeToRemakeStays(t *testing.T) {
	t.Parallel()
	w, done := newShownWork(t)
	must(t, w.Thumbs.Store.Put(tctx, w.film, c.ThumbLarge, "old", []byte("webp")))
	w.show(t, done)
	if j := w.jobs(t); len(j) != 1 || j[0].State != c.JobPending {
		t.Errorf("the job is %+v", j)
	}
}

// Both wait for one making: the backlog tells of it, once.
func TestAThumbnailBothWaitForIsToldOnce(t *testing.T) {
	t.Parallel()
	w, _ := newShownWork(t)
	told := false
	w.Thumbs.Shown = func(context.Context, c.FileID, string, time.Time) { told = true }
	key := thumbKey{w.film, c.ThumbNormal, "v"}
	call, _ := w.Thumbs.join(key, false)
	if joined, mine := w.Thumbs.join(key, true); mine || joined != call {
		t.Fatal("the backlog did not join the screen's call")
	}
	w.Thumbs.finish(tctx, key, call, "", nil, nil)
	w.Thumbs.shown(tctx, key, call, time.Now())
	if told {
		t.Error("the screen tells of it as well")
	}
}
