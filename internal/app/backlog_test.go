package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/thumbs"

	c "reflib/internal/contracts"
)

// backlogTest is the test folder with thumbnails and a backlog, not yet
// started: a.png, b.tif and sub/c.jpg are images, notes.txt is not.
type backlogTest struct {
	core  *Core
	b     *thumbwork.Backlog
	maker *fakeMaker
	lib   *memlib.Library
	plat  *platformtest.Fake
	root  string
	ev    *events
}

func newBacklogTest(t *testing.T) *backlogTest {
	t.Helper()
	core, plat, root := newCore(t)
	lib, ok := core.Lib.(*memlib.Library)
	if !ok {
		t.Fatal("the test core is not on memlib")
	}
	maker := &fakeMaker{}
	core.Thumbs = thumbwork.NewThumbs(thumbs.NewMemory(), maker, lib, core.Files)
	b := thumbwork.NewBacklog(lib, core.Thumbs, func() bool { return !maker.Gone.Load() }, aRun())
	ev := &events{}
	core.Jobs.Every = 5 * time.Millisecond
	core.Jobs.UseEmit(ev.Add)
	core.UseBacklog(b)
	b.Emit = ev.Add
	t.Cleanup(core.Scans.Stop)
	return &backlogTest{core: core, b: b, maker: maker, lib: lib, plat: plat, root: root, ev: ev}
}

// addLibrary marks the folder and waits for its walk.
func (bt *backlogTest) addLibrary(t *testing.T) {
	t.Helper()
	if err := NewSettingsService(bt.core).AddLibraryDir(bt.root); err != nil {
		t.Fatal(err)
	}
	bt.core.Scans.Wait()
}

func (bt *backlogTest) start(t *testing.T) {
	bt.b.Start()
	t.Cleanup(bt.b.Stop)
}

// startHeld starts the backlog, held, and returns once its loop has looked
// at its turn and waits: what it did before that is all it will do.
func (bt *backlogTest) startHeld(t *testing.T) {
	t.Helper()
	waits := make(chan struct{})
	var once sync.Once
	bt.b.Waits = func() { once.Do(func() { close(waits) }) }
	bt.start(t)
	select {
	case <-waits:
	case <-time.After(10 * time.Second):
		t.Fatal("the backlog never looked at its turn")
	}
}

func (bt *backlogTest) counts(t *testing.T) c.JobCounts {
	t.Helper()
	n, err := bt.lib.CountJobs(tctx, c.JobThumbnail)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func (bt *backlogTest) idle(t *testing.T) bool {
	n := bt.counts(t)
	return n.Pending+n.Running == 0
}

// files are the rows of the test folder, by name.
func (bt *backlogTest) files(t *testing.T) map[string]c.File {
	t.Helper()
	ctx := tctx
	d, err := bt.lib.EnsureDir(ctx, bt.root)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := bt.lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, Recursive: true})
	if err != nil {
		t.Fatal(err)
	}
	files, err := bt.lib.Files(ctx, ids)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]c.File{}
	for _, f := range files {
		out[f.Name] = f
	}
	return out
}

func TestTheBacklogMakesTheThumbnailsOfALibraryFolder(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	if got := bt.counts(t); got.Pending != 3 {
		t.Fatalf("jobs after the walk: %+v, want one for each of the 3 images", got)
	}
	bt.start(t)
	eventually(t, "the queue is worked through", func() bool { return bt.idle(t) })

	if got := bt.counts(t); got.Failed != 1 {
		t.Errorf("failed: %+v, want the .tif", got)
	}
	files := bt.files(t)
	for _, name := range []string{"a.png", "c.jpg"} {
		if f := files[name]; !f.Probed || f.MD5 == "" || f.Format != "png" {
			t.Errorf("%s was not probed: %+v", name, f)
		}
	}
	if files["notes.txt"].Probed || files["b.tif"].Probed {
		t.Errorf("a file with no thumbnail was probed")
	}
	bt.checkMetadata(t, files)
	if p, ok := bt.maker.Last.Load().(c.ThumbnailParams); !ok || !p.Probe || p.Size != thumbwork.DefaultThumbSettings.Size {
		t.Errorf("the worker was asked for %+v", bt.maker.Last.Load())
	}
	eventually(t, "the last jobs.progress says so", func() bool {
		last, _ := bt.ev.Last(api.EvJobsProgress).(api.JobsProgress)
		st, ok := lineIn(last.Jobs, api.JobThumbnail)
		return ok && st.Pending == 0 && st.Failed == 1
	})
}

func TestThePauseHoldsTheBacklog(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	jobs := NewJobService(bt.core)
	if err := jobs.Pause(""); err != nil {
		t.Fatal(err)
	}
	bt.startHeld(t)
	if bt.maker.Calls.Load() != 0 || bt.counts(t).Pending != 3 {
		t.Fatalf("work was done while paused: %d calls, %+v", bt.maker.Calls.Load(), bt.counts(t))
	}
	if bg, _ := jobs.Background(); bg.Light != "paused" || bg.Reason != api.ReasonUserPause {
		t.Errorf("background while paused: %+v", bg)
	}
	if got, ok := bt.ev.Last(api.EvBackgroundState).(api.BackgroundState); !ok || got.Reason != api.ReasonUserPause {
		t.Errorf("background.state: %+v", bt.ev.Last(api.EvBackgroundState))
	}
	lines, _ := jobs.Status()
	if st, ok := lineIn(lines, api.JobThumbnail); !ok || !st.Paused || st.State != api.JobPaused {
		t.Errorf("status while paused: %+v", st)
	}
	if err := jobs.Resume(""); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the queue is worked through after resume", func() bool { return bt.idle(t) })
}

func TestAWorkerThatGoesAwayFailsNoJob(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.addLibrary(t)
	bt.maker.Hold = make(chan struct{})
	bt.start(t)
	eventually(t, "a job is with the worker", func() bool { return bt.maker.Calls.Load() > 0 })
	bt.maker.Gone.Store(true)
	close(bt.maker.Hold)
	eventually(t, "the jobs are back in the queue", func() bool { return bt.counts(t).Running == 0 })
	if got := bt.counts(t); got.Failed != 0 || got.Pending != 3 {
		t.Errorf("after the worker went: %+v, want all 3 waiting", got)
	}
}

func TestTheRouteProbesAFileItDrawsFirst(t *testing.T) {
	t.Parallel()
	ctx := tctx
	bt := newBacklogTest(t)
	if _, err := browse.NewNavService(bt.core.Browser).Open(ctx, bt.root); err != nil {
		t.Fatal(err)
	}
	a := bt.files(t)["a.png"]
	if _, err := bt.core.Thumbs.Get(ctx, a, filepath.Join(bt.root, "a.png"), c.ThumbNormal); err != nil {
		t.Fatal(err)
	}
	if f := bt.files(t)["a.png"]; !f.Probed || f.MD5 == "" {
		t.Errorf("a file drawn for the screen was not probed: %+v", f)
	}
}

func TestANewFileFromTheWatcherJoinsTheBacklogFirst(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.core.Scans.Settle = 10 * time.Millisecond
	bt.addLibrary(t)
	if err := os.WriteFile(filepath.Join(bt.root, "new.png"), []byte("n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !bt.plat.Change(bt.root, c.FolderChange{Dir: bt.root}) {
		t.Fatal("no watch of the library folder")
	}
	eventually(t, "a job for the new file", func() bool { return bt.counts(t).Pending == 4 })
	jobs, err := bt.lib.Jobs(tctx)
	if err != nil {
		t.Fatal(err)
	}
	newID := bt.files(t)["new.png"].ID
	for _, j := range jobs {
		if j.File == newID && j.Priority != c.PriorityNew {
			t.Errorf("the new file's job has priority %d, want %d", j.Priority, c.PriorityNew)
		}
	}
}

// checkMetadata: the probe of c.jpg read metadata, kept as its evidence;
// a.png had none, and gets no row.
func (bt *backlogTest) checkMetadata(t *testing.T, files map[string]c.File) {
	t.Helper()
	ctx := tctx
	got, err := bt.lib.EvidenceFor(ctx, files["c.jpg"].ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Producer != c.ProducerMetadata || got[0].Kind != c.EvidenceMetadata {
		t.Fatalf("evidence of c.jpg: %+v", got)
	}
	var meta map[string]string
	if err := json.Unmarshal(got[0].Payload, &meta); err != nil || meta["exif.Make"] != "Canon" {
		t.Errorf("metadata of c.jpg: %s (%v)", got[0].Payload, err)
	}
	if none, err := bt.lib.EvidenceFor(ctx, files["a.png"].ID); err != nil || len(none) != 0 {
		t.Errorf("evidence of a.png, which has no metadata: %+v (%v)", none, err)
	}
}

func TestADamagedLibraryPausesTheBacklogAndTryAgainDoesNotEndIt(t *testing.T) {
	t.Parallel()
	bt := newBacklogTest(t)
	bt.b.Damaged()
	bt.b.TryAgain()
	if st := bt.b.Background(); st.Reason != api.ReasonLibraryDamaged || st.Light != "paused" || !bt.b.Held() {
		t.Errorf("background %+v, held %v", st, bt.b.Held())
	}
}
