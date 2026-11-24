package app

import (
	"context"

	"reflib/internal/api"
)

// JobService is the background work as the UI sees it: how far the
// thumbnail backlog is, and the one pause button of phase 1a (ADR 0026).
type JobService struct{ core *Core }

var _ api.JobAPI = (*JobService)(nil)

func NewJobService(core *Core) *JobService { return &JobService{core} }

func (s *JobService) Status() ([]api.JobStatus, error) {
	return s.core.jobStatus(context.Background())
}

func (s *JobService) Background() (api.BackgroundState, error) {
	if s.core.Backlog == nil {
		return api.BackgroundState{Light: "run", Heavy: "run"}, nil
	}
	return s.core.Backlog.Background(), nil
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

func (s *JobService) RunNow(int) error         { return errLater }
func (s *JobService) PauseFor(int) error       { return errLater }
func (s *JobService) RetryFailed(string) error { return errLater }

func (s *JobService) Failures(string, int) ([]api.JobFailure, error) { return nil, errLater }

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
