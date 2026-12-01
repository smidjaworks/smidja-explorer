package app

import (
	"context"
	"errors"
	"log"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/merge"
	"reflib/internal/tagcompare"

	c "reflib/internal/contracts"
)

// The comparison of the taggers (ADR 0047 §3, board 47): started only by
// the owner, it samples files with answers, has the active tagger and the
// candidate read them through the worker runner, a batch at a time, and
// merges each one's answers alone in memory, at its own floors and trust,
// to score what each would have suggested against the owner's answers.
// It writes nothing to the library: the report goes to a file in the data
// folder, replaced by the next one. Held like any GPU work (rule 7),
// cancellable, with compare.progress as it goes.

const (
	// compareHeldPoll is how often a held comparison looks again.
	compareHeldPoll = time.Second
	// compareRetries is how often a batch that failed as a whole is tried
	// again before the comparison fails.
	compareRetries = 3
)

// Comparison runs the comparison. The zero value is not usable; call
// NewComparison.
type Comparison struct {
	lib     c.Library
	roles   *ModelRoles
	rules   func() merge.Rules
	dataDir string // the data folder the report is kept in
	report  string // the report's file
	extract c.Extractor
	// Held says whether background work is held: the owner's pause, the
	// light hold. nil holds never.
	Held func() bool
	// Governor holds heavy work; nil never does.
	Governor c.Governor
	// Emit sends compare.progress. nil sends nothing.
	Emit Emit
	// Line is the comparison's line of the Queue; nil has none.
	Line *JobLine
	// Unload unloads a model from the worker: the candidate once the run
	// ends, unless it holds a role. nil unloads nothing.
	Unload func(ctx context.Context, model string) error

	life group
	revs sequence
	sent throttle
	busy atomic.Bool

	mu     sync.Mutex
	now    api.ComparisonProgress
	cancel context.CancelFunc
}

// NewComparison compares the taggers of roles over lib's files, at the
// merge's rules now, keeping its report in the data folder dataDir.
func NewComparison(lib c.Library, roles *ModelRoles, rules func() merge.Rules, dataDir string, files c.Files) *Comparison {
	return &Comparison{
		lib: lib, roles: roles, rules: rules, dataDir: dataDir, report: filepath.Join(dataDir, ComparisonFile), extract: imageExtractor{files: files},
		sent: throttle{every: progressEvery}, now: api.ComparisonProgress{State: api.ComparisonIdle},
	}
}

// Busy says a tagger is reading a batch of the comparison now.
func (k *Comparison) Busy() bool { return k.busy.Load() }

// Stop ends a comparison running and waits for it.
func (k *Comparison) Stop() { k.life.Stop() }

// State is how far the comparison is.
func (k *Comparison) State() api.ComparisonProgress {
	rev := k.revs.last() // before the state, which is then at least as new
	k.mu.Lock()
	st := k.now
	k.mu.Unlock()
	st.Rev = rev
	return st
}

// Cancel stops the comparison running, if one does; the last report stays.
func (k *Comparison) Cancel() {
	k.mu.Lock()
	cancel := k.cancel
	k.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// pair is the two taggers compared: the active one first.
type pair [2]c.Tagger

// Start checks what the comparison needs and starts it: the active
// tagger, the candidate installed and ready, and a kind with enough
// answers.
func (k *Comparison) Start(ctx context.Context, candidate string) error {
	k.mu.Lock()
	running := k.cancel != nil
	k.mu.Unlock()
	if running {
		return errCompareRunning()
	}
	taggers, err := k.taggers(ctx, candidate)
	if err != nil {
		return err
	}
	kinds, err := k.kinds(ctx)
	if err != nil {
		return err
	}
	return k.begin(taggers, kinds)
}

// taggers are the active tagger and the candidate.
func (k *Comparison) taggers(ctx context.Context, candidate string) (pair, error) {
	var active c.Tagger
	for _, role := range k.roles.Registry().Taggers(c.KindImage) {
		if role.Name == c.RoleTaggerImage {
			active = role.Tagger
		}
	}
	if active == nil {
		return pair{}, errCompareNoTagger()
	}
	if active.Info().ID == candidate {
		return pair{}, errCompareSame(candidate)
	}
	other, err := k.roles.Tagger(ctx, candidate)
	if errors.Is(err, c.ErrNoRow) {
		return pair{}, errModelNotReady(candidate, "")
	}
	return pair{active, other}, err
}

// kinds are the kinds with enough answered files.
func (k *Comparison) kinds(ctx context.Context) ([]c.TagType, error) {
	counts, err := k.lib.CountAnswered(ctx)
	if err != nil {
		return nil, err
	}
	kinds := tagcompare.Compared(counts)
	if len(kinds) == 0 {
		most := 0
		for _, kind := range tagcompare.Kinds {
			most = max(most, counts[kind])
		}
		return nil, errCompareFew(most, tagcompare.MinAnswered)
	}
	return kinds, nil
}

// begin starts the run, unless one started meanwhile.
func (k *Comparison) begin(taggers pair, kinds []c.TagType) error {
	k.mu.Lock()
	if k.cancel != nil {
		k.mu.Unlock()
		return errCompareRunning()
	}
	ctx, cancel := context.WithCancel(c.Acting(context.Background(), c.ByCompare, api.JobCompare))
	k.cancel = cancel
	k.now = api.ComparisonProgress{
		State: api.ComparisonRunning, Active: taggers[0].Info().ID, Candidate: taggers[1].Info().ID,
	}
	k.mu.Unlock()
	k.Line.Start(0)
	k.progress(true)
	started := k.life.Go(func(life context.Context) {
		stop := context.AfterFunc(life, cancel)
		defer stop()
		err := k.run(ctx, taggers, kinds)
		k.unload(taggers[1].Info().ID)
		k.finish(err)
	})
	if !started {
		cancel()
		k.finish(context.Canceled)
	}
	return nil
}

// finish ends a run: idle after a report or a cancel, failed otherwise.
func (k *Comparison) finish(err error) {
	st := api.ComparisonProgress{State: api.ComparisonIdle}
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Printf("the comparison of the taggers: %v", err)
		st = api.ComparisonProgress{State: api.ComparisonFailed, Reason: retryReason(err)}
	}
	k.change(true, func(now *api.ComparisonProgress) { *now = st })
	k.Line.End(err)
	k.mu.Lock()
	k.cancel = nil
	k.mu.Unlock()
}

// unload takes the candidate out of the worker's memory, unless a role
// runs it.
func (k *Comparison) unload(model string) {
	if k.Unload == nil {
		return
	}
	for _, role := range k.roles.Registry().Roles() {
		if role.Info().ID == model {
			return
		}
	}
	if err := k.Unload(context.Background(), model); err != nil {
		log.Printf("the comparison of the taggers: unloading %s: %v", model, err)
	}
}

// change edits the state and sends it, at most every progressEvery unless
// now is set.
func (k *Comparison) change(now bool, edit func(st *api.ComparisonProgress)) {
	k.mu.Lock()
	edit(&k.now)
	st := k.now
	k.mu.Unlock()
	k.follow(st)
	k.progress(now)
}

// progress sends compare.progress.
func (k *Comparison) progress(now bool) {
	if k.Emit == nil || !k.sent.due(now) {
		return
	}
	k.revs.send(k.Emit, api.EvComparisonProgress, func(rev api.Rev) (any, bool) {
		k.mu.Lock()
		st := k.now
		k.mu.Unlock()
		st.Rev = rev
		return st, true
	})
}

// held says why heavy work is held now, or "".
func (k *Comparison) held() string {
	if k.Held != nil && k.Held() {
		return api.ReasonUserPause
	}
	if k.Governor == nil {
		return ""
	}
	if a, why := k.Governor.Allow(c.WorkHeavy); a == c.AllowPaused {
		return why
	}
	return ""
}

// wait waits while the work is held, showing it held; false once ctx ends.
func (k *Comparison) wait(ctx context.Context) bool {
	for why := k.held(); why != ""; why = k.held() {
		k.change(true, func(st *api.ComparisonProgress) { st.State, st.Reason = api.ComparisonHeld, why })
		if !sleep(ctx, compareHeldPoll) {
			return false
		}
	}
	k.mu.Lock()
	wasHeld := k.now.State == api.ComparisonHeld
	k.mu.Unlock()
	if wasHeld {
		k.change(true, func(st *api.ComparisonProgress) { st.State, st.Reason = api.ComparisonRunning, "" })
	}
	return ctx.Err() == nil
}
