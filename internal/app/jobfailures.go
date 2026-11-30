package app

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The files the Queue's jobs could not be done for (board 6, Could not be
// processed): by kind, every kind together ("all"), or one model's
// describe jobs ("describe:<model>").

// failedAll names the failures of every kind.
const failedAll = "all"

// failingKinds are the kinds of the job queue whose jobs fail for good.
var failingKinds = []c.JobKind{c.JobThumbnail, c.JobDescribe}

// describeOf is the model a kind of the UI names, "describe:<model>".
func describeOf(kind string) (string, bool) {
	return strings.CutPrefix(kind, api.JobDescribe+":")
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
	if j.Kind == c.JobDescribe && j.Model != "" {
		return api.JobDescribe + ":" + j.Model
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
	if model, ok := describeOf(kind); ok {
		all, err := k.Lib.FailedJobs(ctx, c.JobDescribe, -1)
		mine := slices.DeleteFunc(all, func(j c.Job) bool { return j.Model != model })
		return firstOf(mine, limit), err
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
	return firstOf(out, limit), nil
}

// firstOf is the first limit of the jobs; all of them for a negative limit.
func firstOf(jobs []c.Job, limit int) []c.Job {
	if limit >= 0 && len(jobs) > limit {
		return jobs[:limit]
	}
	return jobs
}

// retryFailed puts the failed jobs the kind names back in the queue, from
// nothing, and says how many.
func (k *Core) retryFailed(ctx context.Context, kind string) (int, error) {
	if _, ok := describeOf(kind); ok {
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
