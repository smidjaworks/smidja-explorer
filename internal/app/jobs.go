package app

import (
	"context"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/conv"
	"reflib/internal/platform/program"

	c "reflib/internal/contracts"
)

// JobService is the background work as the UI sees it: how far the
// thumbnail backlog is, and the one pause button of phase 1a (ADR 0026).
type JobService struct{ core *Core }

var _ api.JobAPI = (*JobService)(nil)

func NewJobService(core *Core) *JobService { return &JobService{core} }

// Status is every line of the Queue, as jobs.progress sends it.
func (s *JobService) Status() ([]api.JobStatus, error) {
	return s.core.JobStatus(context.Background())
}

// Activity is the last passes that ended in this run, newest first.
func (s *JobService) Activity(limit int) ([]api.Activity, error) {
	return s.core.Jobs.Activity(limit), nil
}

func (s *JobService) Background() (api.BackgroundState, error) {
	return s.core.Background(), nil
}

// Background is the state of the background work: the backlog's, or
// running with only the governor's holds when there is no backlog.
func (k *Core) Background() api.BackgroundState {
	if k.Backlog != nil {
		return k.Backlog.Background()
	}
	st := api.BackgroundState{Light: api.BackgroundRun, Heavy: api.BackgroundRun, PausedKinds: []string{}}
	if k.Governor != nil {
		k.Governor.Fill(&st)
	}
	return st
}

// Pause holds all background work for kind "", or one kind. What is on
// screen is made all the same. The models' kind, api.JobDescribe, is
// paused by the mode "Only when I say" (board 135).
func (s *JobService) Pause(kind string) error {
	if kind == api.JobDescribe {
		return s.core.PauseModels(context.Background(), true)
	}
	return s.paused(kind, func(b *thumbwork.Backlog) {
		if kind == "" {
			b.Pause(true)
		} else {
			b.PauseKind(kind, true)
		}
	})
}

// Resume lets all background work go on for kind "", every kind paused
// one by one with it; or one kind. The models' kind puts back the mode
// before "Only when I say".
func (s *JobService) Resume(kind string) error {
	if kind == api.JobDescribe {
		if err := s.core.PauseModels(context.Background(), false); err != nil {
			return storeError(err, errNotBuilt())
		}
	}
	return s.paused(kind, func(b *thumbwork.Backlog) {
		if kind == "" {
			b.ResumeAll()
		} else {
			b.ResumeKind(kind)
		}
	})
}

// ResumeNow ends the kind's pause ("" all) and a timed pause; with
// overrideHolds all work also runs past a full-screen program and the
// battery until the run-now limit (ADR 0021). Heavy work keeps its own
// holds: lifting them is "Run now".
func (s *JobService) ResumeNow(kind string, overrideHolds bool) error {
	if s.core.Governor == nil {
		return errNotBuilt()
	}
	if err := thumbwork.CheckKind(kind); err != nil {
		return err
	}
	if s.core.Backlog != nil {
		if err := s.Resume(kind); err != nil {
			return err // describe's resume writes the rules, which can fail
		}
	}
	log.Printf("jobs: resume %q now, past a full-screen program and the battery %v", kind, overrideHolds)
	s.core.Governor.ResumeNow(overrideHolds)
	return nil
}

// paused checks the kind and changes the backlog's pauses.
func (s *JobService) paused(kind string, set func(*thumbwork.Backlog)) error {
	if err := thumbwork.CheckKind(kind); err != nil {
		return err
	}
	if s.core.Backlog == nil {
		return errNotBuilt()
	}
	set(s.core.Backlog)
	return nil
}

// RestartWorker starts the worker again after it stopped for crashing
// repeatedly, with a clean count.
func (s *JobService) RestartWorker() error {
	if s.core.RestartWorker == nil {
		return errNotBuilt()
	}
	s.core.RestartWorker()
	return nil
}

// TryAgain lets the background work go on after a write failed.
func (s *JobService) TryAgain() error {
	if s.core.Backlog == nil {
		return errNotBuilt()
	}
	s.core.Backlog.TryAgain()
	return nil
}

// RunNow lets heavy work run for the minutes, at most the run-now limit;
// 0 ends it.
func (s *JobService) RunNow(minutes int) error {
	g := s.core.Governor
	if g == nil {
		return errNotBuilt()
	}
	if minutes <= 0 {
		g.EndRunNow()
		return nil
	}
	g.RunNow(time.Duration(minutes) * time.Minute) // held to the limit
	return nil
}

// RunNowPastHolds is "Run now" for the run-now limit, with all work also
// past a full-screen program and the battery until then.
func (s *JobService) RunNowPastHolds() error {
	g := s.core.Governor
	if g == nil {
		return errNotBuilt()
	}
	log.Printf("jobs: run now, past a full-screen program and the battery")
	g.RunNowPastHolds()
	return nil
}

// PauseFor holds all background work for the minutes; 0 ends the pause.
func (s *JobService) PauseFor(minutes int) error {
	g := s.core.Governor
	if g == nil {
		return errNotBuilt()
	}
	if minutes <= 0 {
		g.EndPause()
		return nil
	}
	g.PauseFor(time.Duration(minutes) * time.Minute)
	return nil
}

// GPU is the governor's last reading of the graphics card.
func (s *JobService) GPU() (api.GPUReading, error) {
	if s.core.Governor == nil {
		return api.GPUReading{OthersPct: -1, OthersEncPct: -1, MemFreeMB: -1, MemTotalMB: -1}, nil
	}
	return s.core.Governor.Reading(), nil
}

// RunningPrograms lists the programs running now, each once, sorted
// without regard to case.
func (s *JobService) RunningPrograms() ([]string, error) {
	if s.core.Plat == nil {
		return []string{}, nil
	}
	names, err := s.core.Plat.RunningPrograms()
	if err != nil {
		log.Printf("jobs: the running programs: %v", err)
		return nil, fail(api.APIInternal, "", "The running programs could not be listed", nil)
	}
	return programList(names), nil
}

// programList is the names of programs (on Windows what ends in ".exe"; not
// the system's own entries such as "[System Process]" or "Registry") each
// once, compared
// without case, sorted the same way.
func programList(names []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if k := strings.ToLower(n); program.Is(n) && !seen[k] {
			seen[k] = true
			out = append(out, n)
		}
	}
	slices.SortFunc(out, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return out
}

// Describe is how far each model's backlog is.
func (s *JobService) Describe() (api.DescribeProgress, error) {
	if s.core.Describe == nil {
		return api.DescribeProgress{Models: []api.ModelProgress{}}, nil
	}
	st, err := s.core.Describe.Status(context.Background())
	return st, storeError(err, errNotBuilt())
}

// Failures lists the files a job could not be done for, the latest first:
// of the thumbnails for "", of every kind for "all", of one model for
// "describe:<model>".
func (s *JobService) Failures(kind string, limit int) ([]api.JobFailure, error) {
	out, err := s.core.failures(context.Background(), kind, limit)
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	return out, nil
}

// RetryFailed puts every failed job of the kind back in the queue, as
// Failures names the kinds.
func (s *JobService) RetryFailed(kind string) error {
	n, err := s.core.retryFailed(context.Background(), kind)
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	log.Printf("jobs: %d failed %s jobs put back by the owner", n, kind)
	s.core.jobsPutBack()
	return nil
}

// RetryFiles puts the failed jobs of the files picked first in their
// lines, their tries counted again from none, in one write. No undo: it
// changes no file and no tag (board 108, D8).
func (s *JobService) RetryFiles(files []api.RetryFile) error {
	n, err := s.core.retryFiles(context.Background(), files)
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	log.Printf("jobs: %d failed jobs picked and put back by the owner", n)
	s.core.jobsPutBack()
	return nil
}

// SetAside sets aside the failed jobs of the kind whose reason is
// permanent (api.PermanentFailures): the Queue's "Don't try these again".
func (s *JobService) SetAside(kind string) (int, error) {
	n, err := s.core.setAside(context.Background(), kind)
	if err != nil {
		return n, storeError(err, errNotBuilt())
	}
	log.Printf("jobs: %d failed %s jobs set aside by the owner", n, kind)
	s.core.Jobs.Changed()
	return n, nil
}

// SetAsideCount is how many failed jobs of every kind are set aside.
func (s *JobService) SetAsideCount() (int, error) {
	n, err := s.core.setAsideCount(context.Background())
	return n, storeError(err, errNotBuilt())
}

// RetrySetAside brings every job set aside back and puts it in the queue.
func (s *JobService) RetrySetAside() (int, error) {
	n, err := s.core.retrySetAside(context.Background())
	if err != nil {
		return n, storeError(err, errNotBuilt())
	}
	log.Printf("jobs: %d jobs set aside put back by the owner", n)
	s.core.jobsPutBack()
	return n, nil
}

// jobsPutBack wakes the lines after failed jobs were put back.
func (k *Core) jobsPutBack() {
	if k.Backlog != nil {
		k.Backlog.Kick()
	}
	if k.Describe != nil {
		k.Describe.Kick()
	}
	k.Jobs.Changed()
}

// jobKind is the kind the UI names; "" is the thumbnails, all phase 1a has.
func jobKind(kind string) c.JobKind {
	if kind == "" {
		return c.JobThumbnail
	}
	return c.JobKind(kind)
}

// failureRows are failed jobs with the file and folder of each. A file
// that is no longer known is left out.
func (k *Core) failureRows(ctx context.Context, jobs []c.Job) ([]api.JobFailure, error) {
	files, err := k.Lib.Files(ctx, conv.Map(jobs, func(j c.Job) c.FileID { return j.File }))
	if err != nil {
		return nil, err
	}
	byID := keyed(files, func(f c.File) c.FileID { return f.ID })
	out := make([]api.JobFailure, 0, len(jobs))
	for _, j := range jobs {
		if f, ok := byID[j.File]; ok {
			out = append(out, k.failure(ctx, j, f))
		}
	}
	return out, nil
}

// failure is one row of the list; a folder whose path cannot be read shows none.
func (k *Core) failure(ctx context.Context, j c.Job, f c.File) api.JobFailure {
	row := api.JobFailure{
		File: int64(f.ID), Name: f.Name, Dir: int64(f.Dir), Kind: failureKind(j),
		Code: j.LastError, Attempts: j.Attempts,
	}
	if path, err := k.Lib.Path(ctx, f.ID); err == nil {
		row.DirPath = filepath.Dir(path)
	}
	return row
}

// JobStatus is every line of the Queue.
func (k *Core) JobStatus(ctx context.Context) ([]api.JobStatus, error) {
	st, err := k.Jobs.Status(ctx)
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	return st, nil
}
