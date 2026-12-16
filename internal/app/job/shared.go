package job

import (
	"context"
	"errors"
	"time"

	"reflib/internal/api"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// What the jobs share: how long they wait, how a failure that may pass
// is kept, and which kinds the owner can pause one by one.

// Retry is how long a job that failed for a passing reason waits.
const Retry = time.Minute

// Idle is how long background work waits before it looks again
// after a passing error, or while the governor holds heavy work.
const Idle = time.Second

// ProgressEvery is the shortest time between two jobs.progress events.
const ProgressEvery = 250 * time.Millisecond

// PausableKinds are the kinds with a pause of their own: those that wait
// on the backlog's hold. Scans, the library check and the pruning are not
// held by a pause; the work started elsewhere has its own controls.
var PausableKinds = []string{
	api.JobThumbnail, api.JobSources, api.JobHash, api.JobPalette, api.JobLayout, api.JobDescribe, api.JobClassify,
	api.JobCaptionMatch, api.JobMerge, api.JobCensus, api.JobLookalike, api.JobDescriptionGroups, api.JobSequences, api.JobSearch, api.JobCleanup, api.JobCopy,
	api.JobCompare,
}

// RetryReason is the code a job keeps for a failure that may pass; the log
// has the error itself. A model's file that stopped the worker, even when
// sent again alone (models.runBatch), keeps the crash or the deadline as
// its reason, as a thumbnail's does.
func RetryReason(err error) string {
	var w *c.WorkerError
	switch {
	case errors.As(err, &w):
		return w.Code
	case errors.Is(err, worker.ErrHung), errors.Is(err, context.DeadlineExceeded):
		return c.JobErrTimeout
	case errors.Is(err, worker.ErrStopped):
		return c.JobErrCrashed
	}
	return c.JobErrOther
}
