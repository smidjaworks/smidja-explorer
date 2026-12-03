package app

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"reflib/internal/conv"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The files the Queue's jobs could not be done for (board 6, Could not be
// processed): by kind, every kind together ("all"), or one model's
// describe jobs ("describe:<model>"), or the description model's tag
// checks or new names ("match:<model>", "resolve:<model>", board 93).

// failedAll names the failures of every kind.
const failedAll = "all"

// failingKinds are the kinds of the job queue whose jobs fail for good.
var failingKinds = []c.JobKind{c.JobThumbnail, c.JobDescribe, c.JobMatch, c.JobResolve}

// perModel are the kinds whose failures the UI names per model.
var perModel = []c.JobKind{c.JobDescribe, c.JobMatch, c.JobResolve}

// modelKindOf is the kind and the model a kind of the UI names,
// "describe:<model>", "match:<model>" or "resolve:<model>".
func modelKindOf(kind string) (c.JobKind, string, bool) {
	for _, k := range perModel {
		if model, ok := strings.CutPrefix(kind, string(k)+":"); ok {
			return k, model, true
		}
	}
	return "", "", false
}

// kindsOf are the queue's kinds a kind of the UI names.
func kindsOf(kind string) []c.JobKind {
	if kind == failedAll {
		return failingKinds
	}
	return []c.JobKind{jobKind(kind)}
}

// failureKind is the kind a failure row says: a describe job's with its
// model, as Failures takes it.
func failureKind(j c.Job) string {
	if slices.Contains(perModel, j.Kind) && j.Model != "" {
		return string(j.Kind) + ":" + j.Model
	}
	return string(j.Kind)
}

// failures are the failed jobs the kind names, the latest first, at most
// limit, with the file and folder of each.
func (k *Core) failures(ctx context.Context, kind string, limit int) ([]api.JobFailure, error) {
	jobs, err := k.failedJobs(ctx, kind, limit)
	if err != nil {
		return nil, err
	}
	return k.failureRows(ctx, jobs)
}

// failedJobs are the failed jobs the kind names, the latest first (by ID),
// at most limit; a negative limit takes them all.
func (k *Core) failedJobs(ctx context.Context, kind string, limit int) ([]c.Job, error) {
	if kd, model, ok := modelKindOf(kind); ok {
		all, err := k.Lib.FailedJobs(ctx, kd, -1)
		mine := slices.DeleteFunc(all, func(j c.Job) bool { return j.Model != model })
		return conv.First(mine, limit), err
	}
	var out []c.Job
	for _, kd := range kindsOf(kind) {
		jobs, err := k.Lib.FailedJobs(ctx, kd, limit)
		if err != nil {
			return nil, err
		}
		out = append(out, jobs...)
	}
	slices.SortFunc(out, func(a, b c.Job) int { return cmp.Compare(b.ID, a.ID) })
	return conv.First(out, limit), nil
}

// retryFailed puts the failed jobs the kind names back in the queue, from
// nothing, and says how many.
func (k *Core) retryFailed(ctx context.Context, kind string) (int, error) {
	if _, _, ok := modelKindOf(kind); ok {
		jobs, err := k.failedJobs(ctx, kind, -1)
		if err != nil || len(jobs) == 0 {
			return 0, err
		}
		return len(jobs), k.Lib.Ensure(ctx, jobs, true)
	}
	n := 0
	for _, kd := range kindsOf(kind) {
		m, err := k.Lib.RetryFailed(ctx, kd)
		if err != nil {
			return n, err
		}
		n += m
	}
	return n, nil
}

// retryFiles puts the failed jobs of the files picked back in the queue,
// first in their lines, from nothing, in one call of the store; it says
// how many. A file whose job no longer failed is left alone.
func (k *Core) retryFiles(ctx context.Context, files []api.RetryFile) (int, error) {
	byKind := map[string]map[c.FileID]bool{}
	for _, f := range files {
		if byKind[f.Kind] == nil {
			byKind[f.Kind] = map[c.FileID]bool{}
		}
		byKind[f.Kind][c.FileID(f.File)] = true
	}
	var again []c.Job
	for kind, picked := range byKind {
		jobs, err := k.failedJobs(ctx, kind, -1)
		if err != nil {
			return 0, err
		}
		for _, j := range jobs {
			if picked[j.File] && failureKind(j) == kind {
				j.Priority = max(j.Priority, c.PrioritySelection)
				again = append(again, j)
			}
		}
	}
	if len(again) == 0 {
		return 0, nil
	}
	return len(again), k.Lib.Ensure(ctx, again, true)
}
