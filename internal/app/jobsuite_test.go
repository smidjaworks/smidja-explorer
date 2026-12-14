package app

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/app/feature/layouts"
	"reflib/internal/app/feature/lookalikes"
	"reflib/internal/app/feature/origins"
	"reflib/internal/app/feature/palettes"
	"reflib/internal/app/feature/sequencing"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/app/feature/updates"
	"reflib/internal/app/job"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"
	"reflib/internal/sequences"
	"reflib/internal/suite"
	"reflib/internal/thumbs"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The conformance suite of the background jobs: what the runner counts on
// of every Job, run over each job of the plan as the app registers it, on
// a core of its own on the fakes. It lives in the package's tests, not in
// a jobtest package: the jobs are made from the core's own parts, which a
// package apart could not reach without exporting them for it alone.

// jobUnderTest is one registered job on a core with every job made.
type jobUnderTest struct {
	core *Core
	job  Job
}

// everyJobCore is a core with every job of the plan registered, on the
// in-memory library and the fake platform: the model rig's merge,
// scheduler and census, and the rest made as the shell makes them.
func everyJobCore(t *testing.T) *Core {
	t.Helper()
	r := newModelRig(t, 2)
	k, dir := r.core, t.TempDir()
	k.DataDir = dir
	store := thumbs.NewMemory()
	k.Thumbs = thumbwork.NewThumbs(store, &fakeMaker{}, r.lib, k.Files)
	k.UseBacklog(thumbwork.NewBacklog(r.lib, k.Thumbs, func() bool { return true }, aRun()))
	k.UseGovernor(NewGovernor(platformtest.NewFake(), func() []int { return nil }, k.Backlog.Hold))
	k.UseSources(origins.NewSources(r.lib, k.Files, aRun()))
	k.UseSearchIndex(browse.NewSearchIndexer(r.lib))
	k.UsePalettes(palettes.NewPalettes(r.lib, store, thumbwork.ProbedExts()))
	k.UseLayouts(layouts.NewLayouts(r.lib, store, r.vecs))
	k.UseAnimationSweep(stillHeaders{})
	k.UseHasher(thumbwork.NewHasher(r.lib, k.Files, aRun()))
	k.UseCleanup(thumbwork.NewCleanup(r.lib, store, k.Backlog.HeldFor(api.JobCleanup)))
	k.UseCopies(everyJobCopies(t, r.lib, k.Backlog))
	k.UseSweeps()
	k.Held = vectors.NewLoader(r.vecs)
	k.Vectors, k.Texts = r.vecs, r.texts
	k.UseVectorRepair(thumbwork.NewVectorRepair(r.lib, r.vecs, k.Backlog.Held), thumbwork.NewVectorRepair(r.lib, r.texts, k.Backlog.Held))
	k.UseComparison()
	k.UseClassifier(NewClassifier(r.lib, r.vecs, k.Held))
	k.UseCaptionMatch(NewCaptionMatch(r.lib, r.texts))
	k.UseLookalikes(lookalikes.NewLookalikes(k.Base))
	k.UseDescriptionGroups(lookalikes.NewDescriptionGroups(k.Base, r.texts, vectors.NewLoader(r.texts)))
	k.UseFaceGroups()
	k.UseSequences(sequencing.NewSequences(k.Sequencing, sequences.Rules{}))
	k.UseIntegrity(datafolder.NewIntegrity(filepath.Join(dir, "library.db"), datafolder.OpenSessions(dir)))
	if err := k.UseUpdates(tctx, updates.UpdatesConfig{Version: "0.1.0", Quit: func(func()) {}}); err != nil {
		t.Fatal(err)
	}
	k.UseExtensions()
	t.Cleanup(k.Runner.StopAll)
	t.Cleanup(k.Scans.Stop)
	return k
}

// everyJobCopies are the copies of a library.db of a few bytes.
func everyJobCopies(t *testing.T, lib *memlib.Library, b *thumbwork.Backlog) *datafolder.Copies {
	t.Helper()
	path := filepath.Join(t.TempDir(), "library.db")
	if err := os.WriteFile(path, []byte("library"), 0o644); err != nil {
		t.Fatal(err)
	}
	made := func(context.Context, int) (string, error) { return path + ".copy", nil }
	return datafolder.NewCopies(lib, path, made, func(context.Context) error { return nil }, b.PausedFor(api.JobCopy))
}

// The core of the suite has a job for every kind of the plan: the suite
// runs over all of them, and a job added to the plan is added here.
func TestTheSuitesCoreMakesEveryJobOfThePlan(t *testing.T) {
	t.Parallel()
	if missing := everyJobCore(t).Runner.Missing(); len(missing) != 0 {
		t.Errorf("no job is made for %v", missing)
	}
}

// Every job of the plan passes the suite.
// The kinds run in parallel: the goroutines a test counts are the ones
// started under its label (suiteGoroutines), not every one of the process.
func TestEveryJobConforms(t *testing.T) {
	t.Parallel()
	for _, kind := range job.Kinds() {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			suite.RunInOrder(t, func(t *testing.T) jobUnderTest {
				pprof.SetGoroutineLabels(pprof.WithLabels(context.Background(), pprof.Labels(suiteLabel, t.Name())))
				k := everyJobCore(t)
				j, ok := k.Runner.Job(kind)
				if !ok {
					t.Fatalf("no job is registered as %s", kind)
				}
				return jobUnderTest{core: k, job: j}
			}, jobTests)
		})
	}
}

// jobLimit is how long a job may take over a start, a kick or a stop.
const jobLimit = 10 * time.Second

// jobDoes runs f and fails the test when it has not returned in time.
func jobDoes(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(jobLimit):
		t.Fatalf("%s did not return within %s", what, jobLimit)
	}
}

// jobTests are what every Job does.
var jobTests = suite.Tests[jobUnderTest]{
	"its kind is the one it registered under": func(t *testing.T, s jobUnderTest) {
		if !slices.Contains(job.Kinds(), s.job.Kind()) {
			t.Errorf("the kind %q is not in the plan", s.job.Kind())
		}
		if j, _ := s.core.Runner.Job(s.job.Kind()); j != s.job {
			t.Errorf("the runner has another job as %q", s.job.Kind())
		}
	},
	"it starts, takes a kick and stops": func(t *testing.T, s jobUnderTest) {
		jobDoes(t, "the start", s.job.Start)
		jobDoes(t, "a kick", s.job.Kick)
		jobDoes(t, "the stop", s.job.Stop)
	},
	"a second start starts nothing more": func(t *testing.T, s jobUnderTest) {
		jobDoes(t, "the start", s.job.Start)
		before := settledGoroutines(t)
		jobDoes(t, "the second start", s.job.Start)
		if after := settledGoroutines(t); after > before {
			t.Errorf("the second start left %d goroutines more", after-before)
		}
		jobDoes(t, "the stop", s.job.Stop)
	},
	"it stops before it started, and twice": func(t *testing.T, s jobUnderTest) {
		jobDoes(t, "a stop before the start", s.job.Stop)
		jobDoes(t, "a start after the stop", s.job.Start)
		jobDoes(t, "a second stop", s.job.Stop)
	},
	"it stops while held": func(t *testing.T, s jobUnderTest) {
		s.core.Backlog.Pause(true)
		jobDoes(t, "the start", s.job.Start)
		jobDoes(t, "a kick", s.job.Kick)
		time.Sleep(20 * time.Millisecond) // into its wait for the hold
		jobDoes(t, "the stop of a held job", s.job.Stop)
	},
	"a kick after the stop does not block": func(t *testing.T, s jobUnderTest) {
		jobDoes(t, "the start", s.job.Start)
		jobDoes(t, "the stop", s.job.Stop)
		jobDoes(t, "the kicks after the stop", func() {
			for range 3 {
				s.job.Kick()
			}
		})
	},
	"a halt ends it without waiting, and the stop waits": func(t *testing.T, s jobUnderTest) {
		jobDoes(t, "the start", s.job.Start)
		if h, ok := s.job.(interface{ Halt() }); ok {
			jobDoes(t, "the halt", h.Halt)
		}
		jobDoes(t, "the stop", s.job.Stop)
	},
	"it leaves no goroutine": func(t *testing.T, s jobUnderTest) {
		before := settledGoroutines(t)
		if before < 1 {
			t.Fatal("the count does not see the test's own goroutine")
		}
		jobDoes(t, "the start", s.job.Start)
		jobDoes(t, "a kick", s.job.Kick)
		jobDoes(t, "the stop", s.job.Stop)
		if after := goroutinesDownTo(t, before); after > before {
			buf := make([]byte, 1<<16)
			t.Errorf("%d goroutines before the start and %d after the stop:\n%s", before, after, buf[:runtime.Stack(buf, true)])
		}
	},
}

// suiteLabel is the label a test of the suite sets on its goroutine before
// it builds its core: every goroutine started from it, the core's and the
// job's, carries it on, so a test counts its own while others run beside
// it. A goroutine of time.AfterFunc carries none and is not counted.
const suiteLabel = "jobsuite"

// suiteGoroutines counts the goroutines that carry the label of t.
func suiteGoroutines(t *testing.T) int {
	t.Helper()
	var buf bytes.Buffer
	if err := pprof.Lookup("goroutine").WriteTo(&buf, 1); err != nil {
		t.Fatal(err)
	}
	mark := fmt.Sprintf("%q:%q", suiteLabel, t.Name())
	n, count := 0, 0
	for line := range strings.Lines(buf.String()) {
		if head, _, ok := strings.Cut(line, " @ "); ok {
			count, _ = strconv.Atoi(head)
			continue
		}
		if strings.HasPrefix(line, "# labels: ") && strings.Contains(line, mark) {
			n += count
		}
	}
	return n
}

// settledGoroutines is the count of t's goroutines once it no longer falls.
func settledGoroutines(t *testing.T) int {
	t.Helper()
	n := suiteGoroutines(t)
	for range 50 {
		time.Sleep(2 * time.Millisecond)
		m := suiteGoroutines(t)
		if m >= n {
			return m
		}
		n = m
	}
	return n
}

// goroutinesDownTo waits for the count of t's goroutines to fall to want,
// and gives the count it reached.
func goroutinesDownTo(t *testing.T, want int) int {
	t.Helper()
	n := suiteGoroutines(t)
	for deadline := time.Now().Add(5 * time.Second); n > want && time.Now().Before(deadline); n = suiteGoroutines(t) {
		time.Sleep(5 * time.Millisecond)
	}
	return n
}

// stillHeaders reads every file as a picture of one frame.
type stillHeaders struct{}

func (stillHeaders) Header(context.Context, c.HeaderParams) (c.HeaderResult, error) {
	return c.HeaderResult{Width: 4, Height: 3, SourceFormat: "gif", Frames: 1}, nil
}
