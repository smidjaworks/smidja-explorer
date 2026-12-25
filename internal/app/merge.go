package app

import (
	"context"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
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
// files whose suggestions or items changed (tags.changed). Each makes the
// UI read what it shows of those files again, so a pass of many chunks says
// it once a second, not each chunk; a pass says it once more at its end.
// The review counts follow the library's marks (ADR 0051).
const mergeCountEvery = time.Second

// settingMergeRules holds the version of the rules the library was merged
// with; another version merges every library file again.
const settingMergeRules = "merge.rules"

// mergeStores are the stores the merge reads and writes: what is due,
// its inputs and results, the vocabulary, and the owner's rules that put
// tags on.
type mergeStores interface {
	c.AutoTagStore
	c.FileLookup
	c.TagStore
	vocabularyStores
}

// vocabularyStores are the stores the vocabulary is read from: the tags and
// the aliases, the ignored names, and what the alias checks read beside
// them (the sources' authors, the counts the owner's answers keep).
type vocabularyStores interface {
	c.MergeStore
	c.SettingsStore
	c.SourceStore
	c.TagNames
}

// Merge runs the merge. The zero value is not usable; call NewMerge.
type Merge struct {
	lib   mergeStores
	rules merge.Rules
	// Changed is told the files whose suggestions or items changed, at most
	// every mergeCountEvery and at the end of a pass. nil calls nothing.
	// Set it before Start.
	Changed func(files []c.FileID)
	// Tagged is told the tags the owner's rules put on files, each once,
	// when Changed is told of those files. nil calls nothing. Set it before
	// Start.
	Tagged func(tags []c.TagID)
	// Leftovers is told the files whose merge changed and left a new name
	// the leftover resolver has not been asked about (ADR 0012 step 3).
	// nil tells no one. Set it before Start.
	Leftovers func(ctx context.Context, files []c.FileID)

	jobParts
	jobLoop
	every time.Duration // mergeCountEvery; tests shorten or lengthen it

	mu     sync.Mutex
	vocab  *merge.Vocabulary    // nil: read it again
	vocabN int                  // the changes of the vocabulary told: a read begun before one is not kept
	now    merge.Rules          // the rules: m.rules, with the models in roles
	labels map[string]c.TagType // the kinds of the counted models' labels
}

func NewMerge(lib mergeStores) *Merge {
	r := merge.DefaultRules()
	m := &Merge{lib: lib, rules: r, now: r, every: mergeCountEvery}
	m.jobLoop = newLoop(api.JobMerge, m.loop)
	return m
}

// VocabularyChanged has the vocabulary read again before the next chunk.
func (m *Merge) VocabularyChanged() {
	m.mu.Lock()
	m.vocab = nil
	m.vocabN++
	m.mu.Unlock()
	m.Kick()
}

func (m *Merge) loop(ctx context.Context) {
	m.Polls(ctx, "merge", m.Line, mergePoll, mergePoll, m.checkedPass)
}

// checkedPass is a pass after a look at the rules, whose failure is logged
// on its own.
func (m *Merge) checkedPass(ctx context.Context) error {
	if err := m.checkRules(ctx); err != nil && ctx.Err() == nil {
		logger.Error("merge: the rules", "err", err)
	}
	return m.pass(ctx)
}

// checkRules marks every library file due when the library was merged
// with other rules, and stores these.
func (m *Merge) checkRules(ctx context.Context) error {
	version := m.Rules().Version()
	if same, err := storedVersionIs(ctx, m.lib, settingMergeRules, version); err != nil || same {
		return err
	}
	if err := m.lib.MarkAllMergeDue(ctx); err != nil {
		return err
	}
	return writeSetting(ctx, m.lib, settingMergeRules, version)
}

// pass merges the files due, a chunk at a time, while the work may run.
func (m *Merge) pass(ctx context.Context) error {
	var told mergeTold
	// The run its automatic tags are of, in the milliseconds the UI names it by.
	began := time.UnixMilli(time.Now().UnixMilli())
	due := m.lineStarts(ctx)
	defer func() {
		if ctx.Err() == nil {
			m.tell(&told)
		}
	}()
	for turn(ctx, m.Held) {
		n, changed, err := m.chunk(ctx, began)
		told.add(changed) // of a chunk that failed, what its rules had put on
		if err != nil || n == 0 {
			return err
		}
		due = m.merged(n, due)
		if len(told.files) > 0 && time.Since(told.at) >= m.every {
			m.tell(&told)
		}
	}
	return ctx.Err()
}

// mergeChange is what a chunk changed: the files, and the tags the owner's
// rules put on them.
type mergeChange struct {
	files []c.FileID
	tags  []c.TagID
}

// mergeTold is what a pass has not said yet: what changed since it last
// said so, and when that was.
type mergeTold struct {
	mergeChange
	at time.Time
}

// add keeps a chunk's change until it is told.
func (t *mergeTold) add(ch mergeChange) {
	t.files = append(t.files, ch.files...)
	t.tags = conv.Distinct(append(t.tags, ch.tags...))
}

// tell says which files changed since the last time, if any did, and which
// tags the rules put on.
func (m *Merge) tell(told *mergeTold) {
	if len(told.files) == 0 {
		return
	}
	if m.Changed != nil {
		m.Changed(told.files)
	}
	if m.Tagged != nil && len(told.tags) > 0 {
		m.Tagged(told.tags)
	}
	*told = mergeTold{at: time.Now()}
}

// chunk merges up to mergeChunk files due; it returns how many, and what
// it changed: the files whose suggestions, items or tags did.
func (m *Merge) chunk(ctx context.Context, began time.Time) (int, mergeChange, error) {
	tickets, err := m.lib.MergeDue(ctx, mergeChunk)
	if err != nil || len(tickets) == 0 {
		return 0, mergeChange{}, err
	}
	files := conv.Map(tickets, func(t c.MergeTicket) c.FileID { return t.File })
	inputs, err := m.lib.MergeInputs(ctx, files)
	if err != nil {
		return 0, mergeChange{}, err
	}
	m.updating(ctx, inputs)
	rules := m.Rules()
	v, err := m.hinted(ctx, inputs, rules)
	if err != nil {
		return 0, mergeChange{}, err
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
	tagged, err := m.autoTag(ctx, began, inputs, v, rules)
	if err != nil {
		return len(tickets), mergeChange{}, err
	}
	changed, err := m.save(ctx, files, out)
	if err == nil {
		m.tellLeftovers(ctx, byFile, out, changed)
	}
	tagged.files = append(changed, tagged.files...)
	return len(tickets), tagged, err
}

// autoTag carries out the owner's rules on the files (ADR 0085), before
// their merges are saved: it marks each file it tags due again, so the next
// chunk takes away what the merge says of it now. It returns those files,
// and the tags put on them.
func (m *Merge) autoTag(ctx context.Context, began time.Time, inputs []c.MergeInput, v *merge.Vocabulary, rules merge.Rules) (mergeChange, error) {
	auto, err := m.lib.AutoRules(ctx)
	if err != nil || len(auto) == 0 {
		return mergeChange{}, err
	}
	var put []c.TagAssignment
	for _, in := range inputs {
		put = append(put, merge.Automatic(in, v, rules, auto)...)
	}
	if len(put) == 0 {
		return mergeChange{}, nil
	}
	files, err := m.lib.AutoTag(ctx, began, put)
	if err != nil {
		return mergeChange{}, err
	}
	on := conv.Set(files)
	var tags []c.TagID
	for _, a := range put {
		if on[a.File] {
			tags = append(tags, a.Tag)
		}
	}
	return mergeChange{files: files, tags: conv.Distinct(tags)}, nil
}

// tellLeftovers tells Leftovers of the changed files with a new name not
// asked about.
func (m *Merge) tellLeftovers(ctx context.Context, in map[c.FileID]c.MergeInput, out []c.MergeOutput, changed []c.FileID) {
	if m.Leftovers == nil || len(changed) == 0 {
		return
	}
	var due []c.FileID
	for _, o := range out {
		if slices.Contains(changed, o.File) && merge.Unanswered(in[o.File].Evidence, o.Result.Review) {
			due = append(due, o.File)
		}
	}
	if len(due) > 0 {
		m.Leftovers(ctx, due)
	}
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
func withHints(ctx context.Context, lib c.TagNames, v *merge.Vocabulary, inputs []c.MergeInput, rules merge.Rules, labels map[string]c.TagType) (*merge.Vocabulary, error) {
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
	v, n := m.vocab, m.vocabN
	m.mu.Unlock()
	if v != nil {
		return v, nil
	}
	v, err := readVocabulary(ctx, m.lib)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	if m.vocabN == n {
		m.vocab = v
	}
	m.mu.Unlock()
	return v, nil
}

// readVocabulary reads the tags, the aliases and the ignored names, with
// the aliases under suspicion (ADR 0049 §7).
func readVocabulary(ctx context.Context, lib vocabularyStores) (*merge.Vocabulary, error) {
	return vocabularyWith(ctx, lib, nil)
}

// vocabularyWith is readVocabulary with this alias put in place of the
// stored one of its text, if given: the vocabulary as it was before a
// split.
func vocabularyWith(ctx context.Context, lib vocabularyStores, put *c.Alias) (*merge.Vocabulary, error) {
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
// tags.changed which files' suggestions changed, and through nsfw.changed
// that a rule marked some; the review counts follow the library's marks.
// Call it after UseEvents.
func (k *Core) UseMerge(m *Merge) {
	k.Merge = m
	k.Runner.Add(m)
	k.OnMergeDue(m.Kick)
	m.Changed = func(files []c.FileID) { k.TagsChanged.Add(conv.Plain(files)...) }
	m.Tagged = func(tags []c.TagID) { k.nsfwTagged(context.Background(), tags...) }
}

// namesCounted has the merge read the vocabulary again, if there is a
// merge: the name census changed which aliases are under suspicion.
func (k *Core) namesCounted() {
	if k.Merge != nil {
		k.Merge.VocabularyChanged()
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
