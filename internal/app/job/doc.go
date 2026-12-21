// Package job holds the background jobs, below the features and the base
// (ADR 0069 §3, depguard app-job).
//
// Job (job.go) is a job's kind, start, stop and kick. A job embeds one of
// the loops, Loop or Periodic (background.go, with Group, the goroutines of
// one life that both run in), with the shared Passes and Polls and the hold and line they take (Parts, jobparts.go). The one
// JobRunner (jobrunner.go) gives each job its hold and its line of the Queue
// and starts and stops them in the order of the plan (jobplan.go: the start
// order, the stop stages, and what is not a job). A new job gets a row in
// the plan and passes the suite of internal/app's jobsuite_test.go.
//
// Also here: the Queue's board and lines (JobBoard, JobLine, jobboard.go,
// jobline.go; how a line settles, jobsettle.go; every pass that ends is
// counted in internal/metrics there, countPass); RunState and OneRun for
// single runs (published.go); Problems; the work log, the files in hand and
// the files processed (WorkLog, worklog.go; what the Queue reads of it,
// worklogread.go; WorkService stays in internal/app); the schedules the
// owner sets by an interval, Intervals and Due, and the pauses of a sweep
// (schedule.go); and what the jobs share (shared.go): Idle, Retry,
// ProgressEvery, RetryReason, PausableKinds, EndsWith.
// internal/app names them through forwards.go.
package job

import "reflib/internal/applog"

// logger is the log of the jobs.
var logger = applog.For("jobs")
