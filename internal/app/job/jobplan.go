package job

import (
	"reflib/internal/api"
)

// The plan of the background jobs: every job the app runs, the order they
// start in and the order they stop in. The two orders are not each
// other's reverse, so both are written down here, in one place, and a
// test holds them to the same kinds. A job registers with the runner
// under its kind (JobRunner.Add) and takes its place from the plan; a
// kind the plan does not know is refused.
//
// Not in the plan, for they are not background jobs in this sense: the
// worker host and the model servers (child processes, started on demand
// and stopped together after every job that asks them); the model
// manager (downloads the owner starts, of internal/models); the scans,
// the walks and the open folder's watch (started per folder, by a call of
// the UI or a watch, and stopped as one after the readers they wake); the
// copies and moves (the owner's, of internal/transfer); the thumbnails
// being made for the screen. The shell stops each in its place between
// the stages below (internal/shell/quit.go).

// jobStart is one job's place at the start.
type jobStart struct {
	kind string
	// heavy has the governor's hold of heavy work hold the job besides
	// the hold of its kind: it runs on the card.
	heavy bool
	// shown starts the job once the first screen is ready (StartShown),
	// not with the app.
	shown bool
	// inTurn keeps the job out of the halt at the app's end: its stop
	// comes in its turn, and it works until then. The governor,
	// which holds the others, and the owner's runs are kept so; a loop that
	// reads the library in the background is halted.
	inTurn bool
}

// jobStarts are the jobs in the order they start.
var jobStarts = []jobStart{
	{kind: KindCounts}, // every count once, in the background (ADR 0051)
	{kind: api.JobCheck},
	{kind: KindGovernor, inTurn: true}, // it holds the others until its stop
	{kind: api.JobPrune},
	{kind: api.JobHash},
	{kind: api.JobPalette},
	{kind: api.JobLayout},
	{kind: api.JobSequences},
	{kind: KindPurge},
	{kind: api.JobThumbnail},
	{kind: KindAnimSweep}, // once, then nothing
	{kind: api.JobSources},
	{kind: api.JobMerge},
	{kind: api.JobCensus},
	{kind: api.JobDescribe}, // the governor is read apart, for its reason
	{kind: api.JobClassify, heavy: true},
	{kind: api.JobCaptionMatch, heavy: true},
	{kind: api.JobLookalike, heavy: true},
	{kind: api.JobDescriptionGroups, heavy: true},
	{kind: KindFaceGroups, heavy: true}, // after Reading faces, a minute after its last write
	{kind: KindVectorFix},
	{kind: KindTextFix},
	{kind: api.JobSearch},
	{kind: KindUpdateLook}, // the daily check, while the setting says so
	{kind: KindExtensions}, // the handshakes, at the start and every ten minutes; the background lines, one per extension
	// Started by the owner alone: nothing starts with the app. An export
	// or import on the core works until its stop, as before the runner.
	{kind: KindOwnerRuns, inTurn: true},
	{kind: api.JobCompare}, // the governor is read apart, for its reason
	// Once the first screen is ready.
	{kind: api.JobCleanup, shown: true},
	{kind: api.JobCopy, shown: true},
}

// StopStage is a stage of the app's end: the shell stops the jobs of one
// stage, in the stage's order, between the parts that are not jobs
// (internal/shell/quit.go).
type StopStage int

// The stages, in the order they stop: each job before what it uses.
const (
	// StopFirst is before the assistants and everything else: the updates'
	// daily check and download, and the extensions' handshakes and call
	// log, before the library closes.
	StopFirst StopStage = iota
	// StopGovernor is the governor, once no call of an assistant reads it.
	StopGovernor
	// StopReaders are the jobs that read the library in the background,
	// before the scans and the hubs: what they read is told on through
	// sources.changed, tags.changed, counts.changed and the scans' events,
	// and what the scans find wakes them.
	StopReaders
	// StopSweeps are the pruner and the purger, after the scans and the
	// walks.
	StopSweeps
	// StopCore is the core's own work: the counts and the refills it
	// queues, before the backlog they feed.
	StopCore
	// StopModelWork is what runs on the worker or beside it, before the
	// worker stops, and what sweeps and copies the databases.
	StopModelWork
	// StopLast is after the worker and the stand-ins: the library check on
	// its read connection, before the library closes.
	StopLast
	stopStages // how many there are
)

// jobStops are the jobs of each stage in the order they stop.
var jobStops = [stopStages][]string{
	StopFirst:    {KindUpdateLook, KindExtensions},
	StopGovernor: {KindGovernor},
	StopReaders: {
		api.JobSources,           // between two files; it needs only the library
		api.JobMerge,             // between two chunks; before the indexer: it changes indexed tags
		api.JobCensus,            // between two pages; it needs only the library
		api.JobClassify,          // between two batches, before the worker and the vector files
		api.JobCaptionMatch,      // the same: both score stored vectors
		api.JobLookalike,         // between two steps, before vectors.db
		api.JobDescriptionGroups, // the same, before textvectors.db
		KindFaceGroups,           // between two steps, before vectors.db
		api.JobSequences,         // between two folders, before vectors.db
		api.JobHash,              // within a chunk of the file it reads; it needs only the library
		api.JobPalette,           // between two files, before thumbs.db closes
		api.JobLayout,            // between two files, before thumbs.db and vectors.db close
		api.JobSearch,            // between two chunks; it needs only the library
	},
	StopSweeps: {api.JobPrune, KindPurge},
	StopCore:   {KindCounts, KindOwnerRuns},
	StopModelWork: {
		api.JobDescribe,  // its batch dropped, before the worker, llama-server and vectors.db
		api.JobCompare,   // its batch dropped, before the worker
		KindAnimSweep,    // between two files, before the worker
		api.JobThumbnail, // before the worker, so the jobs with it end well
		api.JobCleanup,
		api.JobCopy,   // a copy under way, before the library closes
		KindVectorFix, // between two pages, before vectors.db closes
		KindTextFix,   // the same for textvectors.db
	},
	StopLast: {api.JobCheck},
}

// Kinds are the kinds of the plan, in the order they start.
func Kinds() []string {
	out := make([]string, len(jobStarts))
	for i, p := range jobStarts {
		out[i] = p.kind
	}
	return out
}

// planOf is a kind's place at the start; ok is false for a kind the plan
// does not know.
func planOf(kind string) (place jobStart, ok bool) {
	for _, p := range jobStarts {
		if p.kind == kind {
			return p, true
		}
	}
	return jobStart{}, false
}
