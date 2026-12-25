package contracts

import (
	"context"
	"time"
)

// Jobs (ADR 0005)

type JobKind string

const (
	JobThumbnail JobKind = "thumbnail" // worker: thumbnail, size, hashes, embedded metadata in one read
	JobOrigin    JobKind = "origin"    // app: read the recorded download origin
	JobExtract   JobKind = "extract"   // file -> views; trivial for images
	JobDescribe  JobKind = "describe"  // one model on one file, every view of it
	JobClassify  JobKind = "classify"  // categories and known characters from the embedding
	JobMerge     JobKind = "merge"
	JobResolve   JobKind = "resolve" // the leftover resolver, on the description model's server
	JobMatch     JobKind = "match"   // the matcher's check of described tags, on the same server
)

// WorkClass groups jobs by how much they may disturb the user (ADR 0021).
type WorkClass int

const (
	WorkInteractive WorkClass = iota // on screen or asked for by hand: always runs
	WorkLight                        // listing, origin, thumbnail backlog
	WorkHeavy                        // tagger, embeddings, captions
)

type Allowance int

const (
	AllowRun     Allowance = iota
	AllowReduced           // fewer requests in flight
	AllowPaused
)

// Governor decides whether background work may run now. The scheduler asks it
// before every Take. It is Go code in the app; the worker is not involved.
type Governor interface {
	Allow(c WorkClass) (a Allowance, reason string)
	// RunNow and PauseFor are the owner's overrides from the status pill (phase 4).
	RunNow(d time.Duration)
	PauseFor(d time.Duration)
	// OnChange is called when an allowance changes, so the scheduler can stop
	// handing out work. Heavy work held frees the card at once (ADR 0047 §12).
	OnChange(fn func(c WorkClass, a Allowance, reason string))
	// CanLoad says whether a model needing needMB of the card's memory may
	// load now: only with that and the headroom of the settings (1 GB at
	// first) more free. A card whose free memory is not known lets it load.
	// It is asked before a model's install check and before a model server
	// of the app starts; the worker's models load without it (ADR 0047 §12).
	CanLoad(needMB int) (ok bool, reason string)
}

type JobState string

const (
	JobPending JobState = "pending"
	JobRunning JobState = "running"
	JobFailed  JobState = "failed" // permanent; needs the owner or a changed file to retry
)

// Priority orders the queue. Higher runs first. What is on screen is not a
// stored priority: see JobQueue.SetVisible.
type Priority int

const (
	PriorityRefill  Priority = -10 // thumbnails made again after their settings changed (ADR 0026)
	PriorityBacklog Priority = 0
	PriorityNew     Priority = 10 // files that just appeared in the folder
	// PriorityAsked is a folder's or a tag's pictures the owner asked to
	// have described (board 97): after the picked ones, before the rest.
	PriorityAsked     Priority = 15
	PrioritySelection Priority = 20 // the owner asked for these
)

// The reasons a job keeps beside the worker's error codes (ErrDecodeFailed
// and the rest), so the queue screen can say them in words.
const (
	JobErrTimeout = "timeout"           // the worker took too long over the file and was stopped
	JobErrCrashed = "worker_crashed"    // the worker went down on the file
	JobErrOther   = "failed"            // anything else; the log has the detail
	JobErrAway    = "away"              // its library folder cannot be reached; tried again later
	JobErrNoRole  = "model_not_running" // its model holds no role that runs; tried again later
)

// MaxJobAttempts is how many times a job may be retried, or be the one in
// flight when the worker crashes, before it fails for good.
const MaxJobAttempts = 3

// Job is one unit of work. (File, Kind, Producer, Model) identifies it; there
// is at most one job per identity. Done jobs are deleted.
type Job struct {
	ID       JobID
	File     FileID
	Kind     JobKind
	Producer string // for JobDescribe: the model's producer
	Model    string
	Arg      string // an argument of the job; no kind uses it now
	Priority Priority
	// Rank orders one file's jobs of a kind, lowest first: for describe,
	// the embedding 0, then the taggers in role order (ADR 0047 §17).
	Rank      int
	State     JobState
	Attempts  int
	NotBefore time.Time // retry no earlier than this
	Suspect   bool      // was in flight when the worker crashed; must run alone
	LastError string
	// Aside is a failed job the owner set aside (SetAsideFailed): not
	// counted as Failed nor listed by FailedJobs.
	Aside bool
}

// JobQueue lives in the app, not in the worker. The app hands the worker a
// few jobs at a time, so reprioritising needs no cancel message.
type JobQueue interface {
	// Ensure creates each job if it does not exist and raises its priority
	// if it does. A failed job is left alone unless retryFailed is set. A
	// describe job of a file whose new-file claim has not settled (new, or
	// with an identity choice open; ADR 0043) is not made: it waits for the
	// claim, so a moved file is not described again (ADR 0047 §17).
	Ensure(ctx context.Context, jobs []Job, retryFailed bool) error

	// SetVisible replaces the set of files that are on screen. Their jobs run
	// before everything else, most recently requested first; files that leave
	// the set fall back to their stored priority. Held in memory only.
	SetVisible(files []FileID)

	// Take marks up to n runnable jobs of the given kinds as running and
	// returns them: visible files first, then priority, then newest file,
	// one file's jobs together by Rank. A suspect job is only ever returned
	// alone.
	Take(ctx context.Context, kinds []JobKind, n int) ([]Job, error)

	// Complete deletes the job.
	Complete(ctx context.Context, id JobID) error
	// Retry puts a job back to pending for a temporary failure (out of GPU
	// memory, model not ready, network) and counts an attempt.
	Retry(ctx context.Context, id JobID, notBefore time.Time, reason string) error
	// Postpone puts a running job back to pending until notBefore with its
	// reason and counts no attempt: what it waits for is not the file's
	// fault, as a library folder on a drive that is unplugged (JobErrAway).
	Postpone(ctx context.Context, id JobID, notBefore time.Time, reason string) error
	// Fail marks a job permanently failed (the file cannot be decoded).
	Fail(ctx context.Context, id JobID, reason string) error

	// RequeueAfterCrash handles a worker crash for running jobs of the given
	// kinds. A job that was alone in flight is the culprit: it gets an
	// attempt counted and fails for good after the limit. Jobs that shared
	// the flight are marked suspect and re-run one at a time, with no attempt
	// counted, so one bad file cannot fail its neighbours.
	RequeueAfterCrash(ctx context.Context, kinds []JobKind) error

	// ResetRunning returns every running job to pending without counting an
	// attempt. Called once at app start-up, after an unclean exit.
	ResetRunning(ctx context.Context) error
	// Release returns these running jobs to pending without counting an
	// attempt: they were taken but not started, as when a pause comes.
	Release(ctx context.Context, ids []JobID) error

	// CountJobs says how many jobs of a kind are in each state.
	CountJobs(ctx context.Context, kind JobKind) (JobCounts, error)
	// FailedJobs returns up to limit failed jobs of a kind, the latest
	// first (by ID, highest first); at most limit (Library: none for 0,
	// all for a negative limit).
	FailedJobs(ctx context.Context, kind JobKind, limit int) ([]Job, error)
	// FailedOf says which of these files have a job of a kind that failed
	// for good, each with the job's reason. The others are not in the map.
	FailedOf(ctx context.Context, kind JobKind, files []FileID) (map[FileID]string, error)
	// JobsFor lists every job of a kind on these files, in any state, by
	// ID: what the viewer says of a file's description (board 83).
	JobsFor(ctx context.Context, kind JobKind, files []FileID) ([]Job, error)
	// RetryFailed puts every failed job of a kind that is not set aside
	// back to pending, from nothing, as Ensure with retryFailed does, and
	// says how many.
	RetryFailed(ctx context.Context, kind JobKind) (int, error)
	// SetAsideFailed sets aside the failed jobs of a kind (of one model
	// when model is not "") whose reason is one of codes, and says how
	// many: they stay failed, but CountJobs counts them as Aside, not
	// Failed, and FailedJobs and RetryFailed leave them out. Ensure with
	// retryFailed, RetryFailedByExtension and RetrySetAside clear it.
	SetAsideFailed(ctx context.Context, kind JobKind, model string, codes []string) (int, error)
	// RetrySetAside puts every job of a kind set aside back to pending,
	// from nothing, and says how many.
	RetrySetAside(ctx context.Context, kind JobKind) (int, error)
	// RetryFailedByExtension has the files of these extensions (as
	// FileExt gives them) read again, when a stand-in adapter for them is
	// new or reads them better (ADR 0056): their failed thumbnail and
	// describe jobs go back to pending, from nothing, and they are marked
	// unread, so the backlog makes their probe and thumbnail again; the
	// probe's values stay until the new one replaces them. It says how
	// many jobs went back.
	RetryFailedByExtension(ctx context.Context, exts []string) (int, error)
}

// JobCounts is how many jobs of one kind are in each state.
type JobCounts struct {
	Pending int // suspect and waiting for a retry time included
	Running int
	Failed  int // set aside not included
	Aside   int // failed and set aside by the owner
}
