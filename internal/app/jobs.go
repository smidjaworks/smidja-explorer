package app

import (
	"context"
	"log"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// JobService is the background work as the UI sees it: how far the
// thumbnail backlog is, and the one pause button of phase 1a (ADR 0026).
type JobService struct{ core *Core }

var _ api.JobAPI = (*JobService)(nil)

func NewJobService(core *Core) *JobService { return &JobService{core} }

func (s *JobService) Status() ([]api.JobStatus, error) {
	return s.core.jobStatus(context.Background())
}

// Activity is the last passes that ended in this run, newest first.
func (s *JobService) Activity(int) ([]api.Activity, error) {
	return []api.Activity{}, nil // the reporter comes next
}

func (s *JobService) Background() (api.BackgroundState, error) {
	if s.core.Backlog != nil {
		return s.core.Backlog.Background(), nil
	}
	st := api.BackgroundState{Light: "run", Heavy: "run"}
	if s.core.Governor != nil {
		s.core.Governor.Fill(&st)
	}
	return st, nil
}

// Pause holds the backlog; kind is "" for all background work, the only
// pause there is in phase 1a. What is on screen is made all the same.
func (s *JobService) Pause(string) error { return s.pause(true) }

func (s *JobService) Resume(string) error { return s.pause(false) }

func (s *JobService) pause(on bool) error {
	if s.core.Backlog == nil {
		return errNotBuilt()
	}
	s.core.Backlog.Pause(on)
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

// RunNow lets heavy work run for the minutes, at most two hours; 0 ends it.
func (s *JobService) RunNow(minutes int) error {
	g := s.core.Governor
	if g == nil {
		return errNotBuilt()
	}
	if minutes <= 0 {
		g.EndRunNow()
		return nil
	}
	g.RunNow(time.Duration(min(minutes, api.RunNowAtMostMinutes)) * time.Minute)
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

// programList is the names of programs (".exe"; not the system's own
// entries such as "[System Process]" or "Registry") each once, compared
// without case, sorted the same way.
func programList(names []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, n := range names {
		n = strings.TrimSpace(n)
		if k := strings.ToLower(n); strings.HasSuffix(k, ".exe") && !seen[k] {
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

// Failures lists the files a job could not be done for, the latest first.
func (s *JobService) Failures(kind string, limit int) ([]api.JobFailure, error) {
	out, err := s.core.failures(context.Background(), jobKind(kind), limit)
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	return out, nil
}

// RetryFailed puts every failed job of the kind back in the queue.
func (s *JobService) RetryFailed(kind string) error {
	n, err := s.core.Lib.RetryFailed(context.Background(), jobKind(kind))
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	log.Printf("jobs: %d failed %s jobs put back by the owner", n, jobKind(kind))
	if s.core.Backlog != nil {
		s.core.Backlog.Kick()
		s.core.Backlog.progress(true)
	}
	return nil
}

// jobKind is the kind the UI names; "" is the thumbnails, all phase 1a has.
func jobKind(kind string) c.JobKind {
	if kind == "" {
		return c.JobThumbnail
	}
	return c.JobKind(kind)
}

// failures are the failed jobs of a kind with the file and folder of each.
// A file that is no longer known is left out.
func (k *Core) failures(ctx context.Context, kind c.JobKind, limit int) ([]api.JobFailure, error) {
	jobs, err := k.Lib.FailedJobs(ctx, kind, limit)
	if err != nil {
		return nil, err
	}
	files, err := k.Lib.Files(ctx, mapSlice(jobs, func(j c.Job) c.FileID { return j.File }))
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
		File: int64(f.ID), Name: f.Name, DirID: int64(f.Dir), Kind: string(j.Kind),
		Code: j.LastError, Attempts: j.Attempts,
	}
	if path, err := k.Lib.Path(ctx, f.ID); err == nil {
		row.Dir = filepath.Dir(path)
	}
	return row
}

// jobStatus is the status of each kind of job that runs: the thumbnails.
func (k *Core) jobStatus(ctx context.Context) ([]api.JobStatus, error) {
	if k.Backlog == nil {
		return []api.JobStatus{}, nil
	}
	st, err := k.Backlog.Status(ctx)
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	return []api.JobStatus{st}, nil
}
