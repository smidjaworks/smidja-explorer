package app

import (
	"context"
	"encoding/json"
	"log"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/merge"

	c "reflib/internal/contracts"
)

// The merge (ADR 0045 §6): in the background, each library file marked
// due (by a write of its evidence, a change of the vocabulary, an answer
// in review, new rules) has its evidence merged into suggestions and
// review items. It is light work, like the reading of sources: in chunks,
// held by the owner's pause and the governor.

// mergeChunk is how many files are merged between two looks at the pause;
// one transaction stores them.
const mergeChunk = 64

// mergePoll is how often the merge looks for files due when nothing woke
// it: a write of evidence it was not told of.
const mergePoll = 15 * time.Second

// mergeCountEvery is how often a pass says what it changed at most: the
// files whose suggestions or items changed (tags.changed) and the counts
// of the review (review.count). Each makes the UI read its tags and counts
// again, so a pass of many chunks says it once a second, not each chunk;
// a pass says it once more at its end.
const mergeCountEvery = time.Second

// settingMergeRules holds the version of the rules the library was merged
// with; another version merges every library file again.
const settingMergeRules = "merge.rules"

// Merge runs the merge. The zero value is not usable; call NewMerge.
type Merge struct {
	lib   c.Library
	rules merge.Rules
	// Held says whether background work is held; nil holds never. Set it before Start.
	Held func() bool
	// Changed is told the files whose suggestions or items changed, and
	// Counted the counts of the review after it, at most every
	// mergeCountEvery and at the end of a pass. nil calls nothing. Set
	// them before Start.
	Changed func(files []c.FileID)
	Counted func(ctx context.Context)
	// Line is the merge's line of the Queue. nil reports to no one.
	Line *JobLine

	wake  chan struct{}
	life  group
	every time.Duration // mergeCountEvery; tests shorten or lengthen it

	mu     sync.Mutex
	vocab  *merge.Vocabulary    // nil: read it again
	now    merge.Rules          // the rules: m.rules, with the models in roles
	labels map[string]c.TagType // the kinds of the counted models' labels
}

func NewMerge(lib c.Library) *Merge {
	r := merge.DefaultRules()
	return &Merge{lib: lib, rules: r, now: r, wake: make(chan struct{}, 1), every: mergeCountEvery}
}

// Start merges what is due, the whole library first when the rules are
// new, then waits for more.
func (m *Merge) Start() { m.life.Go(m.loop) }

// Stop ends the loop between two chunks and waits for it.
func (m *Merge) Stop() { m.life.Stop() }

// Kick says that files may be due.
func (m *Merge) Kick() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// VocabularyChanged has the vocabulary read again before the next chunk.
func (m *Merge) VocabularyChanged() {
	m.mu.Lock()
	m.vocab = nil
	m.mu.Unlock()
	m.Kick()
}

func (m *Merge) loop(ctx context.Context) {
	for {
		if err := m.checkRules(ctx); err != nil && ctx.Err() == nil {
			log.Printf("merge: the rules: %v", err)
		}
		err := m.pass(ctx)
		m.Line.End(err)
		if err != nil && ctx.Err() == nil {
			log.Printf("merge: %v", err)
		}
		timer := time.NewTimer(mergePoll)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-m.wake:
		case <-timer.C:
		}
		timer.Stop()
	}
}

// checkRules marks every library file due when the library was merged
// with other rules, and stores these.
func (m *Merge) checkRules(ctx context.Context) error {
	version := m.Rules().Version()
	raw, ok, err := m.lib.Setting(ctx, settingMergeRules)
	var stored string
	if err != nil || (ok && json.Unmarshal([]byte(raw), &stored) == nil && stored == version) {
		return err
	}
	if err := m.lib.MarkAllMergeDue(ctx); err != nil {
		return err
	}
	value, _ := json.Marshal(version)
	return m.lib.PutSetting(ctx, settingMergeRules, string(value))
}

// pass merges the files due, a chunk at a time, while the work may run.
func (m *Merge) pass(ctx context.Context) error {
	var told mergeTold
	due := m.lineStarts(ctx)
	defer func() {
		if ctx.Err() == nil {
			m.tell(ctx, &told)
		}
	}()
	for turn(ctx, m.Held) {
		n, changed, err := m.chunk(ctx)
		if err != nil || n == 0 {
			return err
		}
		due = m.merged(n, due)
		told.files = append(told.files, changed...)
		if len(told.files) > 0 && time.Since(told.at) >= m.every {
			m.tell(ctx, &told)
		}
	}
	return ctx.Err()
}

// mergeTold is what a pass has not said yet: the files changed since it
// last said so, and when that was.
type mergeTold struct {
	files []c.FileID
	at    time.Time
}

// tell says which files changed since the last time and sends the counts,
// if any did.
func (m *Merge) tell(ctx context.Context, told *mergeTold) {
	if len(told.files) == 0 {
		return
	}
	if m.Changed != nil {
		m.Changed(told.files)
	}
	if m.Counted != nil {
		m.Counted(ctx)
	}
	told.files, told.at = nil, time.Now()
}

// chunk merges up to mergeChunk files due; it returns how many and those
// whose suggestions or items changed.
func (m *Merge) chunk(ctx context.Context) (int, []c.FileID, error) {
	tickets, err := m.lib.MergeDue(ctx, mergeChunk)
	if err != nil || len(tickets) == 0 {
		return 0, nil, err
	}
	files := mapSlice(tickets, func(t c.MergeTicket) c.FileID { return t.File })
	inputs, err := m.lib.MergeInputs(ctx, files)
	if err != nil {
		return 0, nil, err
	}
	rules := m.Rules()
	v, err := m.hinted(ctx, inputs, rules)
	if err != nil {
		return 0, nil, err
	}
	byFile := keyed(inputs, func(in c.MergeInput) c.FileID { return in.File })
	out := make([]c.MergeOutput, 0, len(tickets))
	for _, t := range tickets {
		in, ok := byFile[t.File]
		if !ok {
			in = c.MergeInput{File: t.File}
		}
		out = append(out, c.MergeOutput{File: t.File, Mark: t.Mark, Result: merge.Merge(in, v, rules)})
	}
	changed, err := m.lib.SaveMerges(ctx, out)
	return len(tickets), changed, err
}

// hinted is the vocabulary with the hints a new name's kind is guessed
// from (ADR 0049 §5): the census's stated kinds of the chunk's names and
// the kinds of the counted models' labels.
func (m *Merge) hinted(ctx context.Context, inputs []c.MergeInput, rules merge.Rules) (*merge.Vocabulary, error) {
	v, err := m.vocabulary(ctx)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	labels := m.labels
	m.mu.Unlock()
	return withHints(ctx, m.lib, v, inputs, rules, labels)
}

// withHints is v with the census's stated kinds of the inputs' names and
// the labels' kinds.
func withHints(ctx context.Context, lib c.TagStore, v *merge.Vocabulary, inputs []c.MergeInput, rules merge.Rules, labels map[string]c.TagType) (*merge.Vocabulary, error) {
	var keys []string
	for _, in := range inputs {
		keys = append(keys, merge.Keys(in.Evidence, rules)...)
	}
	slices.Sort(keys)
	stated, err := lib.NameKinds(ctx, slices.Compact(keys))
	if err != nil {
		return nil, err
	}
	return v.With(merge.Hints{Stated: stated, Labels: labels}), nil
}

// hintedVocabulary is the vocabulary the merge would read these files
// with, for explaining what it made of them.
func (k *Core) hintedVocabulary(ctx context.Context, inputs []c.MergeInput) (*merge.Vocabulary, error) {
	if k.Merge != nil {
		return k.Merge.hinted(ctx, inputs, k.Merge.Rules())
	}
	v, err := readVocabulary(ctx, k.Lib)
	if err != nil {
		return nil, err
	}
	return withHints(ctx, k.Lib, v, inputs, merge.DefaultRules(), nil)
}

// vocabulary is the vocabulary the merge looks names up in, read once
// until it changes.
func (m *Merge) vocabulary(ctx context.Context) (*merge.Vocabulary, error) {
	m.mu.Lock()
	v := m.vocab
	m.mu.Unlock()
	if v != nil {
		return v, nil
	}
	v, err := readVocabulary(ctx, m.lib)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	m.vocab = v
	m.mu.Unlock()
	return v, nil
}

// readVocabulary reads the tags, the aliases and the ignored names, with
// the aliases under suspicion (ADR 0049 §7).
func readVocabulary(ctx context.Context, lib c.Library) (*merge.Vocabulary, error) {
	return vocabularyWith(ctx, lib, nil)
}

// vocabularyWith is readVocabulary with this alias put in place of the
// stored one of its text, if given: the vocabulary as it was before a
// split.
func vocabularyWith(ctx context.Context, lib c.Library, put *c.Alias) (*merge.Vocabulary, error) {
	tags, err := lib.Tags(ctx, "")
	if err != nil {
		return nil, err
	}
	aliases, err := lib.Aliases(ctx)
	if err != nil {
		return nil, err
	}
	if put != nil {
		aliases = append(slices.DeleteFunc(aliases, func(a c.Alias) bool { return a.Text == put.Text }), *put)
	}
	ignored, err := lib.IgnoredNames(ctx)
	if err != nil {
		return nil, err
	}
	checks, err := aliasChecks(ctx, lib, tags, aliases)
	if err != nil {
		return nil, err
	}
	v := merge.NewVocabulary(tags, aliases, ignored)
	v.Suspect(checks)
	return v, nil
}

// UseMerge has the library merged in the background: held with the
// backlog, woken by every read of sources and every probe, saying through
// tags.changed which files' suggestions changed and through review.count
// what waits. Call it after UseEvents, UseBacklog and UseSources.
func (k *Core) UseMerge(m *Merge) {
	k.Merge = m
	m.Line = k.Jobs.Line(api.JobMerge, "")
	if k.Backlog != nil {
		m.Held = k.Backlog.Held
	}
	m.Changed = func(files []c.FileID) { k.TagsChanged.Add(plain(files)...) }
	m.Counted = func(ctx context.Context) { k.sendReviewCount(ctx) }
	if k.Sources != nil {
		changed := k.Sources.Changed
		k.Sources.Changed = func() {
			if changed != nil {
				changed()
			}
			m.Kick()
		}
	}
}

// namesCounted has the merge read the vocabulary again, if there is a
// merge: the name census changed which aliases are under suspicion.
func (k *Core) namesCounted() {
	if k.Merge != nil {
		k.Merge.VocabularyChanged()
	}
}

// mergeDue wakes the merge, if there is one: a write of evidence or an
// answer marked files due.
func (k *Core) mergeDue() {
	if k.Merge != nil {
		k.Merge.Kick()
	}
}

// Rules are the rules the merge runs with now.
func (m *Merge) Rules() merge.Rules {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.now
}

// SetModels counts the evidence of these models, each at its trust
// (ADR 0047 §8). When that changes the version of the rules, every library
// file is merged again at the next pass.
func (m *Merge) SetModels(models []merge.ModelTrust) {
	labels := merge.LabelKinds(models)
	m.mu.Lock()
	m.now = m.rules
	m.now.Models = models
	m.labels = labels
	m.mu.Unlock()
	m.Kick()
}

// mergeRules are the merge's rules now, the default ones without a merge.
func (k *Core) mergeRules() merge.Rules {
	if k.Merge == nil {
		return merge.DefaultRules()
	}
	return k.Merge.Rules()
}
