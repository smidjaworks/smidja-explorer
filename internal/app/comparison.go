package app

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"time"

	"reflib/internal/api"
	"reflib/internal/merge"
	"reflib/internal/tags/tagcompare"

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

// comparisonStores are the stores the comparison reads: the owner's
// answers, the files they are on, and the vocabulary.
type comparisonStores interface {
	c.FileLookup
	c.TagAnswers
	vocabularyStores
}

// Comparison runs the comparison. The zero value is not usable; call
// NewComparison.
type Comparison struct {
	lib     comparisonStores
	roles   *ModelRoles
	rules   func() merge.Rules
	dataDir string // the data folder the report is kept in
	report  string // the report's file
	extract c.Extractor
	appRun  *c.Run // names the action of a comparison in the file log
	// Held (in jobParts) is the owner's pause, the light hold; the
	// governor's hold is read apart, for its reason.
	jobParts
	// Governor holds heavy work; nil never does.
	Governor c.Governor
	// Unload unloads a model from the worker: the candidate once the run
	// ends, unless it holds a role. nil unloads nothing.
	Unload func(ctx context.Context, model string) error

	life  group
	state runState[api.ComparisonProgress, *api.ComparisonProgress] // compare.progress
	busy  atomic.Bool
}

// NewComparison compares the taggers of roles over lib's files, at the
// merge's rules now, keeping its report in the data folder dataDir.
func NewComparison(lib comparisonStores, roles *ModelRoles, rules func() merge.Rules, dataDir string, files c.Files, run *c.Run) *Comparison {
	k := &Comparison{
		lib: lib, roles: roles, rules: rules, appRun: run, dataDir: dataDir, report: filepath.Join(dataDir, ComparisonFile), extract: imageExtractor{files: files},
	}
	k.state.Set(api.ComparisonProgress{State: api.ComparisonIdle})
	k.UseEmit(nil)
	return k
}

// UseEmit has compare.progress sent through emit; nil sends nothing.
func (k *Comparison) UseEmit(emit Emit) { k.state.Use(api.EvComparisonProgress, emit, progressEvery) }

// Busy says a tagger is reading a batch of the comparison now.
func (k *Comparison) Busy() bool { return k.busy.Load() }

// Stop ends a comparison running and waits for it.
func (k *Comparison) Stop() { k.life.Stop() }

// Halt ends a comparison running without waiting for it; Stop waits.
func (k *Comparison) Halt() { k.life.Halt() }

// State is how far the comparison is.
func (k *Comparison) State() api.ComparisonProgress { return k.state.Snapshot() }

// Cancel stops the comparison running, if one does; the last report stays.
func (k *Comparison) Cancel() { k.state.Run.Stop() }

// pair is the two taggers compared: the active one first.
type pair [2]c.Tagger

// Start checks what the comparison needs and starts it: the active
// tagger, the candidate installed and ready, and a kind with enough
// answers.
func (k *Comparison) Start(ctx context.Context, candidate string) error {
	if k.state.Run.Running() {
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
	started := k.state.Start(k.appRun.Acting(context.Background(), c.ByCompare, api.JobCompare), &k.life, runStart[api.ComparisonProgress]{
		Reset: func(now *api.ComparisonProgress) {
			*now = api.ComparisonProgress{State: api.ComparisonRunning, Active: taggers[0].Info().ID, Candidate: taggers[1].Info().ID}
		},
		Begun: func(api.ComparisonProgress) { k.Line.Start(0) },
		Work: func(ctx context.Context) error {
			err := k.run(ctx, taggers, kinds)
			k.unload(taggers[1].Info().ID)
			return err
		},
		Ended: func(err error, _ bool) { k.finish(err) },
	})
	if !started {
		return errCompareRunning()
	}
	return nil
}

// finish ends a run: idle after a report or a cancel, failed otherwise.
func (k *Comparison) finish(err error) {
	st := api.ComparisonProgress{State: api.ComparisonIdle}
	if err != nil && !errors.Is(err, context.Canceled) {
		logger.Error("the comparison of the taggers", "err", err)
		st = api.ComparisonProgress{State: api.ComparisonFailed, Reason: retryReason(err)}
	}
	k.change(true, func(now *api.ComparisonProgress) { *now = st })
	k.Line.End(err)
	k.state.Run.End()
}

// unload takes the candidate out of the worker's memory, unless a role
// runs it. Not as the app closes: the unload waits for a load under way, and
// the worker, stopped next, takes its models with it.
func (k *Comparison) unload(model string) {
	if k.Unload == nil || k.life.Ending() {
		return
	}
	for _, role := range k.roles.Registry().Roles() {
		if role.Info().ID == model {
			return
		}
	}
	if err := k.Unload(context.Background(), model); err != nil {
		logger.Error("the comparison of the taggers: unloading", "model", model, "err", err)
	}
}

// change edits the state and sends it, at most every progressEvery unless
// now is set.
func (k *Comparison) change(now bool, edit func(st *api.ComparisonProgress)) {
	k.follow(k.state.Update(edit))
	k.state.Send(now)
}

// held says why heavy work is held now, or "".
func (k *Comparison) held() string { return heavyHeld(k.Held, k.Governor) }

// wait waits while the work is held, showing it held; false once ctx ends.
func (k *Comparison) wait(ctx context.Context) bool {
	for why := k.held(); why != ""; why = k.held() {
		k.change(true, func(st *api.ComparisonProgress) { st.State, st.Reason = api.ComparisonHeld, why })
		if !sleep(ctx, compareHeldPoll) {
			return false
		}
	}
	if k.state.Get().State == api.ComparisonHeld {
		k.change(true, func(st *api.ComparisonProgress) { st.State, st.Reason = api.ComparisonRunning, "" })
	}
	return ctx.Err() == nil
}

func errCompareRunning() error {
	return fail(api.APIBusy, api.ReasonCompareRunning, "A comparison of the taggers runs already", nil)
}

func errCompareNoTagger() error {
	return fail(api.APIInvalid, api.ReasonCompareNoTagger, "No tagger is active", nil)
}

func errCompareSame(id string) error {
	return fail(api.APIInvalid, api.ReasonCompareSame, id+" is the active tagger", map[string]string{"id": id})
}

func errCompareFew(count, needed int) error {
	return fail(api.APIInvalid, api.ReasonCompareFew, "Too few files have answers to compare",
		map[string]string{api.ValueCount: strconv.Itoa(count), "needed": strconv.Itoa(needed)})
}
