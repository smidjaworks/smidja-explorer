package job

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/event"
	"reflib/internal/app/setting"
	"reflib/internal/conv"
	"reflib/internal/metrics"

	c "reflib/internal/contracts"
)

// The Queue's board (board 6, ADR 0048): one line for each kind of
// background work, which each job keeps through its JobLine; the board
// adds what holds the work, sends every line with jobs.progress at most
// once a second, and keeps the passes that ended for Recent activity.

// jobsEvery is the shortest time between two jobs.progress events (rule 16).
const jobsEvery = time.Second

// keyJobsLast keeps when a pass of each line last finished, by line key,
// so "Last finished" outlives a restart.
const keyJobsLast = "jobs.last"

// boardKinds are the lines in the order of the Queue.
var boardKinds = []string{
	api.JobScan, api.JobThumbnail, api.JobSources, api.JobHash, api.JobPalette, api.JobLayout, api.JobDescribe,
	api.JobClassify, api.JobCaptionMatch, api.JobMerge, api.JobCensus, api.JobLookalike, api.JobDescriptionGroups, api.JobSequences,
	api.JobSearch, api.JobCleanup, api.JobCopy, api.JobCheck, api.JobPrune,
	api.JobExport, api.JobImport, api.JobMetadata, api.JobDownload, api.JobUpdate, api.JobTransfer, api.JobCompare,
	api.JobExtension, api.JobExtensionFind, api.JobExtensionPreview, api.JobPull,
}

// startedElsewhere are the kinds sent only while they run.
var startedElsewhere = map[string]bool{
	api.JobExport: true, api.JobImport: true, api.JobMetadata: true, api.JobDownload: true, api.JobUpdate: true, api.JobTransfer: true,
	api.JobCompare: true, api.JobExtension: true, api.JobExtensionFind: true, api.JobExtensionPreview: true, api.JobPull: true,
}

// heavyKinds are the lines the governor's hold of heavy work holds.
var heavyKinds = map[string]bool{
	api.JobDescribe: true, api.JobClassify: true, api.JobLookalike: true, api.JobCompare: true,
	api.JobMatch: true, api.JobResolve: true, api.JobCaptionMatch: true, api.JobDescriptionGroups: true,
}

// pauseKindOf is the kind whose pause holds a line: the description
// model's tasks have the models' one pause (board 93).
func pauseKindOf(kind string) string {
	if kind == api.JobMatch || kind == api.JobResolve {
		return api.JobDescribe
	}
	return kind
}

// waitsForEmbedder are the lines that wait while image similarity has work.
var waitsForEmbedder = map[string]bool{api.JobClassify: true, api.JobLookalike: true}

// JobBoard is every line of the Queue. The zero value is not usable; call
// NewJobBoard. Its methods may be called on nil, which does nothing.
type JobBoard struct {
	store c.SettingsStore
	// Models are the describe lines, one per model in a role, in role
	// order. nil has none.
	Models func(ctx context.Context) ([]api.JobStatus, error)
	// Hides says a path is of something hidden now: a line at work there
	// says it works, not where. nil hides none.
	Hides func(path string) bool
	// Every is the shortest time between two jobs.progress events.
	Every time.Duration

	revs   event.Sequence // of jobs.progress
	saving sync.Mutex     // one write of keyJobsLast at a time

	mu sync.Mutex
	// emit sends jobs.progress and jobs.activity; nil sends nothing.
	emit event.Emit
	// state is what holds the background work: the owner's pause, the
	// governor. nil holds nothing.
	state    func() api.BackgroundState
	lines    []*JobLine
	byKey    map[string]*JobLine
	activity []api.Activity   // newest first, ActivityKept at most
	last     map[string]int64 // keyJobsLast
	since    map[string]since // by line key: the state each line was last read in, and since when
	now      func() time.Time // the clock; tests replace it
	settle   SettleTimes      // how lines settle (jobsettle.go)
	Join     time.Duration    // how close the passes of a line Recent activity joins end; tests set 0
	sentAt   time.Time        // the last jobs.progress
	timer    *time.Timer      // the next jobs.progress, while one waits
	closed   bool
}

// NewJobBoard makes the board with a line for every kind that always has
// one; store keeps when each last finished.
func NewJobBoard(store c.SettingsStore, opts ...BoardOption) *JobBoard {
	b := &JobBoard{
		store: store, Every: jobsEvery, byKey: map[string]*JobLine{}, last: map[string]int64{},
		since: map[string]since{}, now: time.Now, settle: lineSettle, Join: joinWithin,
	}
	for _, o := range opts {
		o(b)
	}
	for _, kind := range boardKinds {
		if kind != api.JobDescribe && !startedElsewhere[kind] {
			b.Line(kind, "")
		}
	}
	return b
}

// jobKey names a line: its kind, and the model of a describe or download
// line.
func jobKey(kind, model string) string {
	if model == "" {
		return kind
	}
	return kind + ":" + model
}

// Line is the line of a kind, and of a model for describe and download
// lines, made the first time it is asked for.
func (b *JobBoard) Line(kind, model string) *JobLine {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	key := jobKey(kind, model)
	if l, ok := b.byKey[key]; ok {
		return l
	}
	l := &JobLine{b: b, st: api.JobStatus{Kind: kind, Model: model, State: api.JobIdle}}
	b.byKey[key] = l
	b.lines = append(b.lines, l)
	return l
}

// Load reads when each line last finished. Call it once at start.
func (b *JobBoard) Load(ctx context.Context) error {
	if b == nil {
		return nil
	}
	last, err := setting.ReadOr(ctx, b.store, keyJobsLast, map[string]int64{})
	if last == nil {
		last = map[string]int64{}
	}
	b.mu.Lock()
	b.last = last
	b.mu.Unlock()
	return err
}

// Close sends nothing more. Call it before the library closes.
func (b *JobBoard) Close() {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	if b.timer != nil {
		b.timer.Stop()
		b.timer = nil
	}
}

// UseEmit has the board send jobs.progress and jobs.activity through
// emit; nil sends nothing.
func (b *JobBoard) UseEmit(emit event.Emit) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.emit = emit
}

// UseState has the board ask state what holds the background work; nil
// holds nothing.
func (b *JobBoard) UseState(state func() api.BackgroundState) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.state = state
}

// emitter is what sends the board's events, nil for nothing.
func (b *JobBoard) emitter() event.Emit {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.emit
}

// background is what holds the background work now; nothing without a
// state.
func (b *JobBoard) background() api.BackgroundState {
	b.mu.Lock()
	state := b.state
	b.mu.Unlock()
	if state == nil {
		return api.BackgroundState{}
	}
	return state()
}

// Changed says a line changed: jobs.progress goes at once if the last one
// left a while ago, otherwise when Every has passed since it.
func (b *JobBoard) Changed() {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed || b.emit == nil || b.timer != nil {
		return
	}
	b.timer = time.AfterFunc(max(b.Every-time.Since(b.sentAt), 0), b.fire)
}

// fire sends the jobs.progress Changed asked for.
func (b *JobBoard) fire() {
	b.mu.Lock()
	b.timer, b.sentAt = nil, time.Now()
	closed := b.closed
	b.mu.Unlock()
	if !closed {
		b.send()
	}
}

// send sends jobs.progress with every line, read under the sequence's
// lock: the newest event always says the newest state. The board's lock
// is taken for the emitter before the sequence's.
func (b *JobBoard) send() {
	b.revs.Send(b.emitter(), api.EvJobsProgress, func(rev api.Rev) (any, bool) {
		jobs, err := b.Status(context.Background())
		if err != nil {
			logger.Error("the jobs' status", "err", err)
			return nil, false
		}
		return api.JobsProgress{Rev: rev, Jobs: jobs}, true
	})
}

// Status is every line of the Queue, in its order.
func (b *JobBoard) Status(ctx context.Context) ([]api.JobStatus, error) {
	out := []api.JobStatus{}
	if b == nil {
		return out, nil
	}
	for _, kind := range boardKinds {
		lines, err := b.linesOf(ctx, kind)
		if err != nil {
			return nil, err
		}
		out = append(out, lines...)
	}
	for i := range out {
		if path := out[i].Now.Path; path != "" && b.Hides != nil && b.Hides(path) {
			out[i].Now = api.JobNow{}
		}
	}
	b.overlay(out, b.background())
	return out, nil
}

// linesOf are the lines of one kind; one started elsewhere only while it
// runs.
func (b *JobBoard) linesOf(ctx context.Context, kind string) ([]api.JobStatus, error) {
	if kind == api.JobDescribe {
		if b.Models == nil {
			return nil, nil
		}
		return b.Models(ctx)
	}
	var out []api.JobStatus
	for _, l := range b.OfKind(kind) {
		st, err := l.read(ctx)
		if err != nil {
			return nil, err
		}
		if !startedElsewhere[kind] || st.State != api.JobIdle {
			out = append(out, st)
		}
	}
	return out, nil
}

// OfKind are the lines of a kind, in the order they were made.
func (b *JobBoard) OfKind(kind string) []*JobLine {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []*JobLine
	for _, l := range b.lines {
		if l.st.Kind == kind {
			out = append(out, l)
		}
	}
	return out
}

// overlay adds to each line when it last finished, the wait for image
// similarity, what holds it, and since when it is in that state.
func (b *JobBoard) overlay(lines []api.JobStatus, bg api.BackgroundState) {
	busy := EmbedderBusy(lines)
	b.mu.Lock()
	defer b.mu.Unlock()
	now, next := b.now().UnixMilli(), make(map[string]since, len(lines))
	for i := range lines {
		st := &lines[i]
		key := jobKey(st.Kind, st.Model)
		st.LastMs = b.last[key]
		st.Paused = bg.Light == api.BackgroundPaused || slices.Contains(bg.PausedKinds, pauseKindOf(st.Kind))
		st.Pausable = slices.Contains(PausableKinds, pauseKindOf(st.Kind))
		if busy && waitsForEmbedder[st.Kind] && st.State != api.JobWorking {
			st.State, st.Reason = api.JobWaiting, api.JobWaitsFor+api.JobDescribe
		}
		held(st, bg)
		st.SinceMs = dated(next, b.since[key], key, sinceState(st, bg), now)
	}
	b.since = next
}

// EmbedderBusy says image similarity has files to read.
func EmbedderBusy(lines []api.JobStatus) bool {
	for _, st := range lines {
		if st.Kind == api.JobDescribe && st.Role == string(c.RoleEmbedderImage) && st.Pending+st.Running > 0 {
			return true
		}
	}
	return false
}

// held turns a working line into a held or paused one when the work of
// its class is held: by the owner's pause, of all work or of its kind, it
// is paused, by anything else held, with the pill's reason.
func held(st *api.JobStatus, bg api.BackgroundState) {
	reason := holdOf(st.Kind, bg)
	if reason == "" || st.State != api.JobWorking {
		return
	}
	st.State, st.Reason = heldState(reason), reason
}

// holdOf is why the work of the kind is held now, the pill's reason; ""
// when nothing holds it.
func holdOf(kind string, bg api.BackgroundState) string {
	switch {
	case kind == api.JobUpdate: // a download of the app is never held (board 120, 5)
		return ""
	case bg.Light == api.BackgroundPaused:
		return bg.Reason
	case slices.Contains(bg.PausedKinds, pauseKindOf(kind)):
		return api.ReasonUserPause
	case heavyKinds[kind]:
		return bg.HeavyReason
	}
	return ""
}

// heldState is the state of a line held for the reason: paused by the
// owner's pause, held by anything else.
func heldState(reason string) string {
	if reason == api.ReasonUserPause {
		return api.JobPaused
	}
	return api.JobHeld
}

// since is the state a line was last read in, as sinceState names it,
// and when it was first read in it, in Unix milliseconds.
type since struct {
	state string
	ms    int64
}

// sinceState names the state a line's SinceMs dates: held or paused, with
// the reason; a paused line that has nothing to do is paused all the
// same; waiting, with what for. "" for working and idle, which are not
// dated. A held line that runs out of work stays in the same state, so
// its date holds.
func sinceState(st *api.JobStatus, bg api.BackgroundState) string {
	switch {
	case st.State == api.JobHeld || st.State == api.JobPaused:
		return st.State + "|" + st.Reason
	case st.Paused:
		reason := holdOf(st.Kind, bg)
		return heldState(reason) + "|" + reason
	case st.State == api.JobWaiting:
		return st.State + "|" + st.Reason
	}
	return ""
}

// dated is when the line entered the state: the date it had while the
// state lasts, now when the state is new, 0 for no state. next keeps it.
func dated(next map[string]since, was since, key, state string, now int64) int64 {
	if state == "" {
		return 0
	}
	if was.state != state {
		was = since{state: state, ms: now}
	}
	next[key] = was
	return was.ms
}

// HoldReason is why work of the class is held now, or "": what a pass
// that stops for it says.
func (b *JobBoard) HoldReason(heavy bool) string {
	if b == nil {
		return ""
	}
	bg := b.background()
	if bg.Light == api.BackgroundPaused {
		return bg.Reason
	}
	if heavy {
		return bg.HeavyReason
	}
	return ""
}

// Activity is the last passes that ended in this run, newest first, at
// most limit, ActivityKept for 0 or less.
func (b *JobBoard) Activity(limit int) []api.Activity {
	if b == nil {
		return []api.Activity{}
	}
	limit = conv.Limit(limit, api.ActivityKept, api.ActivityKept)
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]api.Activity, 0, min(limit, len(b.activity)))
	return append(out, b.activity[:min(limit, len(b.activity))]...)
}

// ended keeps a pass that ended: in Recent activity, in the log, through
// jobs.activity, and as the line's last finish when it was done.
func (b *JobBoard) ended(a api.Activity) {
	finished := a.Result == api.ActivityDone
	countPass(a)
	b.mu.Lock()
	a = b.keep(a)
	if finished {
		b.last[jobKey(a.Kind, a.Model)] = a.EndMs
	}
	emit := b.emit
	b.mu.Unlock()
	logPass(a)
	if finished {
		b.persist()
	}
	if emit != nil {
		emit(api.EvJobsActivity, a)
	}
	b.Changed()
}

// joinWithin is how close the passes of one line end for Recent activity
// to join them into one row (board 94, F3).
const joinWithin = time.Minute

// keep puts a pass first in Recent activity, joined into the newest row
// of its line when both were done and that ended less than joinWithin
// before it; it returns the row as kept. The caller holds the lock.
func (b *JobBoard) keep(a api.Activity) api.Activity {
	a.Passes = max(a.Passes, 1)
	rest := b.activity
	if at := b.joinsAt(a); at >= 0 {
		a = joined(rest[at], a)
		rest = slices.Delete(slices.Clone(rest), at, at+1)
	}
	b.activity = append([]api.Activity{a}, rest[:min(len(rest), api.ActivityKept-1)]...)
	return a
}

// joinsAt is where in Recent activity the row a pass joins is, -1 for
// none: the newest of its line, when both were done and it ended less
// than joinWithin before the pass.
func (b *JobBoard) joinsAt(a api.Activity) int {
	at := slices.IndexFunc(b.activity, func(o api.Activity) bool { return o.Kind == a.Kind && o.Model == a.Model })
	if at < 0 || a.Result != api.ActivityDone || b.activity[at].Result != api.ActivityDone ||
		a.EndMs-b.activity[at].EndMs >= b.Join.Milliseconds() {
		return -1
	}
	return at
}

// joined is a row with a pass added: its counts, its end and its passes.
func joined(row, a api.Activity) api.Activity {
	row.EndMs = a.EndMs
	row.Files += a.Files
	row.Failed += a.Failed
	row.Made += a.Made
	row.Later = a.Later
	row.Passes += a.Passes
	if a.Path != "" {
		row.Path = a.Path
	}
	return row
}

// persist writes when each line last finished; a failure is logged.
func (b *JobBoard) persist() {
	if b.store == nil {
		return
	}
	b.saving.Lock()
	defer b.saving.Unlock()
	b.mu.Lock()
	last := maps.Clone(b.last)
	b.mu.Unlock()
	if err := setting.Write(context.Background(), b.store, keyJobsLast, last); err != nil {
		logger.Error("keep the last finish", "err", err)
	}
}

// logPass writes a pass's record to the log.
func logPass(a api.Activity) {
	took := time.Duration(a.EndMs-a.StartMs) * time.Millisecond
	attrs := []any{"kind", a.Kind}
	attrs = appendSet(attrs, "model", a.Model)
	attrs = append(attrs, "outcome", a.Result, "took", took.Round(time.Millisecond),
		"files", a.Files, "failed", a.Failed, "later", a.Later, "made", a.Made)
	attrs = appendSet(attrs, "reason", a.Reason)
	attrs = appendSet(attrs, "path", a.Path)
	logger.Info("pass ended", attrs...)
}

// appendSet adds the field key=s to attrs, or nothing when s is empty.
func appendSet(attrs []any, key, s string) []any {
	if s == "" {
		return attrs
	}
	return append(attrs, key, s)
}

// Note follows the events the board has no job for: a model's download,
// from models.changed. It hands every event on to emit.
func (b *JobBoard) Note(emit event.Emit) event.Emit {
	return func(name string, data any) {
		if ev, ok := data.(api.ModelsChanged); ok && name == api.EvModelsChanged && ev.ID != "" {
			b.download(ev)
		}
		emit(name, data)
	}
}

// download follows one model's download: it works while the model
// downloads, with bytes done of its size, and ends when it stops.
func (b *JobBoard) download(ev api.ModelsChanged) {
	l := b.Line(api.JobDownload, ev.ID)
	switch {
	case ev.State == string(c.ModelDownloading):
		l.Start(0)
		l.Progress(int(ev.Done), int(ev.Total))
	case !l.Running():
	case ev.State == string(c.ModelFailed):
		l.End(errDownloadFailed)
	case ev.State == string(c.ModelPaused):
		l.Stop("")
	default:
		l.End(nil)
	}
}

// Running are the kinds among kinds with a line at work now.
func (b *JobBoard) Running(kinds ...string) []string {
	out := []string{}
	for _, kind := range kinds {
		for _, l := range b.OfKind(kind) {
			if l.Running() {
				out = append(out, kind)
				break
			}
		}
	}
	return out
}

// errDownloadFailed ends a model's download line as failed; the model's
// own screen says why.
var errDownloadFailed = errors.New("the download failed")

// countPass counts a pass that ended in the metrics (ADR 0075): how long
// it took and how many files it went through, under the job's kind.
func countPass(a api.Activity) {
	metrics.Default.Timing(metrics.JobPass, a.Kind).Observe(time.Duration(a.EndMs-a.StartMs) * time.Millisecond)
	metrics.Default.Counter(metrics.JobFiles, a.Kind).Add(int64(a.Files))
}
