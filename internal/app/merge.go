package app

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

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

// mergeCountEvery is how often the counts of the review are read at most
// while a pass runs; a pass reads them once more at its end.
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
	// Changed is told the files whose suggestions or items a chunk
	// changed; Counted the counts of the review after a chunk that changed
	// any, and at the end of a pass. nil calls nothing. Set them before Start.
	Changed func(files []c.FileID)
	Counted func(ctx context.Context)

	wake chan struct{}
	life group

	mu    sync.Mutex
	vocab *merge.Vocabulary // nil: read it again
}

func NewMerge(lib c.Library) *Merge {
	return &Merge{lib: lib, rules: merge.DefaultRules(), wake: make(chan struct{}, 1)}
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
	if err := m.checkRules(ctx); err != nil && ctx.Err() == nil {
		log.Printf("merge: the rules: %v", err)
	}
	for {
		if err := m.pass(ctx); err != nil && ctx.Err() == nil {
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
	version := m.rules.Version()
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
	counted := time.Time{}
	changedAny := false
	defer func() {
		if changedAny && m.Counted != nil && ctx.Err() == nil {
			m.Counted(ctx)
		}
	}()
	for turn(ctx, m.Held) {
		n, changed, err := m.chunk(ctx)
		if err != nil || n == 0 {
			return err
		}
		if len(changed) == 0 {
			continue
		}
		changedAny = true
		if m.Changed != nil {
			m.Changed(changed)
		}
		if m.Counted != nil && time.Since(counted) >= mergeCountEvery {
			m.Counted(ctx)
			counted, changedAny = time.Now(), false
		}
	}
	return ctx.Err()
}

// chunk merges up to mergeChunk files due; it returns how many and those
// whose suggestions or items changed.
func (m *Merge) chunk(ctx context.Context) (int, []c.FileID, error) {
	tickets, err := m.lib.MergeDue(ctx, mergeChunk)
	if err != nil || len(tickets) == 0 {
		return 0, nil, err
	}
	v, err := m.vocabulary(ctx)
	if err != nil {
		return 0, nil, err
	}
	files := mapSlice(tickets, func(t c.MergeTicket) c.FileID { return t.File })
	inputs, err := m.lib.MergeInputs(ctx, files)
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
		out = append(out, c.MergeOutput{File: t.File, Mark: t.Mark, Result: merge.Merge(in, v, m.rules)})
	}
	changed, err := m.lib.SaveMerges(ctx, out)
	return len(tickets), changed, err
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

// readVocabulary reads the tags, the aliases and the ignored names.
func readVocabulary(ctx context.Context, lib c.Library) (*merge.Vocabulary, error) {
	tags, err := lib.Tags(ctx, "")
	if err != nil {
		return nil, err
	}
	aliases, err := lib.Aliases(ctx)
	if err != nil {
		return nil, err
	}
	ignored, err := lib.IgnoredNames(ctx)
	if err != nil {
		return nil, err
	}
	return merge.NewVocabulary(tags, aliases, ignored), nil
}

// UseMerge has the library merged in the background: held with the
// backlog, woken by every read of sources and every probe, saying through
// tags.changed which files' suggestions changed and through review.count
// what waits. Call it after UseEvents, UseBacklog and UseSources.
func (k *Core) UseMerge(m *Merge) {
	k.Merge = m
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

// mergeDue wakes the merge, if there is one: a write of evidence or an
// answer marked files due.
func (k *Core) mergeDue() {
	if k.Merge != nil {
		k.Merge.Kick()
	}
}
