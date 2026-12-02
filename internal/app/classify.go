package app

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"maps"
	"slices"
	"strconv"
	"sync"
	"time"

	"reflib/internal/classify"
	"reflib/internal/tagkey"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The classifier (ADR 0044, 0047 §8): in the background, each tag due
// (an answer in review, a tag set or taken off by hand, a changed
// description) has its rule fitted again on the stored vectors and every
// vector scored against it; the files whose evidence changed get it
// written and are marked for the merge. New vectors are scored against
// every rule as they come. It is heavy work, held by the governor's heavy
// class, though it runs in Go: it reads every vector, and a phrase rule
// embeds its text on the card.

// classifyFitBatch is how many due tags are fitted before one scan scores
// them all; classifyNewBatch how many new files are scored at once.
const (
	classifyFitBatch = 32
	classifyNewBatch = 256
	// classifyWriteBatch is how many files' evidence one transaction
	// writes.
	classifyWriteBatch = 256
	// conditionChunk is how many condition scores one write stores.
	conditionChunk = 1000
)

// classifyPoll is how often the classifier looks for work nobody told it
// of.
const classifyPoll = 30 * time.Second

// The settings the classifier keeps: the embedding model and fitting
// version its rules were fitted for, and how far its scoring of new
// vectors has come.
const (
	settingClassifyFitted = "classify.fitted"
	settingClassifyCursor = "classify.cursor"
)

// errNoEmbedder is a call that needs an embedding model when none holds
// the role; errNoDescription "Find images for this tag" on a tag without
// one.
var (
	errNoEmbedder    = errors.New("no embedding model is in its role")
	errNoDescription = errors.New("the tag has no description")
)

// ClassifierModel is the embedding model in its role: its embedder, which
// embeds a description's text, and its scale (the catalogue's
// logit_scale and logit_bias).
type ClassifierModel struct {
	Embedder c.Embedder
	Scale    classify.Scale
}

// Classifier runs the classifier. The zero value is not usable; call
// NewClassifier.
type Classifier struct {
	lib    c.Library
	vecs   c.VectorStore
	loader *vectors.Loader
	// Model is the embedding model in its role now; false when there is
	// none, and nothing runs. Set it before Start.
	Model func() (ClassifierModel, bool)
	// Held says whether heavy work is held; nil holds never.
	Held func() bool
	// Watched are the tags a role's condition names (ADR 0047 §3): each
	// file's score for them is kept in condition_scores, low ones too, the
	// mark the photo tagger's routing reads. Only the kind and name count.
	Watched []c.RoleCondition
	// Conditioned is told the files whose condition scores were written:
	// the scheduler looks at their conditional roles again at once. nil
	// tells no one. Set it before Start.
	Conditioned func(files []c.FileID)
	// Line is the classifier's line of the Queue. nil reports to no one.
	Line *JobLine

	clock func() time.Time
	wake  chan struct{}
	life  group

	mu     sync.Mutex
	queued []c.FileID
	held   heldRules
}

// heldRules are one model's rules as read after the library's write
// sequence seq marked the rules last (ADR 0051): read again only when a
// rule was written since.
type heldRules struct {
	model string
	seq   uint64
	rules []c.ClassifierRule
	ok    bool
}

// NewClassifier is the classifier over the library and the vectors, held
// by the governor's heavy class; nil gov holds never.
func NewClassifier(lib c.Library, vecs c.VectorStore, loader *vectors.Loader, gov c.Governor) *Classifier {
	k := &Classifier{
		lib: lib, vecs: vecs, loader: loader, clock: time.Now, wake: make(chan struct{}, 1),
		Model:   func() (ClassifierModel, bool) { return ClassifierModel{}, false },
		Watched: []c.RoleCondition{{TagType: c.TagMedium, TagName: "photo"}},
	}
	if gov != nil {
		k.Held = func() bool { a, _ := gov.Allow(c.WorkHeavy); return a == c.AllowPaused }
	}
	return k
}

// Start fits and scores what is due, then waits for more.
func (k *Classifier) Start() { k.life.Go(k.loop) }

// Stop ends the loop between two batches and waits for it.
func (k *Classifier) Stop() { k.life.Stop() }

// Kick says that tags may be due or vectors new.
func (k *Classifier) Kick() {
	select {
	case k.wake <- struct{}{}:
	default:
	}
}

// Enqueue has files scored against every rule soon: files whose vectors
// were written again, or "Suggest tags" putting them first (ADR 0047 §8).
func (k *Classifier) Enqueue(files []c.FileID) {
	k.mu.Lock()
	k.queued = append(k.queued, files...)
	k.mu.Unlock()
	k.Kick()
}

func (k *Classifier) loop(ctx context.Context) {
	for {
		err := k.pass(ctx)
		k.Line.End(err)
		if err != nil && ctx.Err() == nil {
			log.Printf("classifier: %v", err)
		}
		if !k.wait(ctx) {
			return
		}
	}
}

// wait waits for a kick or the poll; false once ctx ends.
func (k *Classifier) wait(ctx context.Context) bool {
	timer := time.NewTimer(classifyPoll)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-k.wake:
	case <-timer.C:
	}
	return true
}

// pass fits the tags due, then scores the new vectors, a batch at a time
// while the work may run.
func (k *Classifier) pass(ctx context.Context) error {
	m, ok := k.Model()
	if !ok {
		return nil
	}
	model := m.Embedder.Info().ID
	if err := k.checkFitted(ctx, model); err != nil {
		return err
	}
	for _, step := range []func(context.Context, ClassifierModel) (int, error){k.refitDue, k.scoreNew} {
		for turn(ctx, k.Held) {
			n, err := step(ctx, m)
			if err != nil || n == 0 {
				if err != nil {
					return err
				}
				break
			}
		}
	}
	return ctx.Err()
}

// checkFitted marks every tag due, and starts the scoring of new vectors
// from the first, when the rules were fitted for another embedding model
// or by another version of the fitting.
func (k *Classifier) checkFitted(ctx context.Context, model string) error {
	want := model + "|" + strconv.Itoa(classify.Version)
	var stored string
	if ok, err := k.setting(ctx, settingClassifyFitted, &stored); err != nil || (ok && stored == want) {
		return err
	}
	tags, err := k.lib.Tags(ctx, "")
	if err != nil {
		return err
	}
	ids := make([]c.TagID, len(tags))
	for i, t := range tags {
		ids[i] = t.ID
	}
	if err := k.lib.MarkClassifierDue(ctx, ids); err != nil {
		return err
	}
	if err := k.putSetting(ctx, settingClassifyCursor, classifyCursor{Model: model}); err != nil {
		return err
	}
	return k.putSetting(ctx, settingClassifyFitted, want)
}

// classifyCursor is how far the scoring of new vectors has come.
type classifyCursor struct {
	Model string   `json:"model"`
	After c.FileID `json:"after"`
}

// setting reads a JSON setting into v; ok is false when it was never
// written or does not read.
func (k *Classifier) setting(ctx context.Context, key string, v any) (bool, error) {
	raw, ok, err := k.lib.Setting(ctx, key)
	if err != nil || !ok {
		return false, err
	}
	return json.Unmarshal([]byte(raw), v) == nil, nil
}

func (k *Classifier) putSetting(ctx context.Context, key string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return k.lib.PutSetting(ctx, key, string(raw))
}

// tagIndex is every tag by ID.
func (k *Classifier) tagIndex(ctx context.Context) (map[c.TagID]c.Tag, error) {
	tags, err := k.lib.Tags(ctx, "")
	if err != nil {
		return nil, err
	}
	out := make(map[c.TagID]c.Tag, len(tags))
	for _, t := range tags {
		out[t.ID] = t
	}
	return out, nil
}

// watchedTags are the IDs of the tags the conditions name.
func (k *Classifier) watchedTags(tags map[c.TagID]c.Tag) []c.TagID {
	var out []c.TagID
	for _, w := range k.Watched {
		for _, t := range tags {
			if t.Type == w.TagType && tagkey.Fold(t.Name) == tagkey.Fold(w.TagName) {
				out = append(out, t.ID)
			}
		}
	}
	return out
}

// mediumOf says which of the tags are media.
func mediumOf(tags map[c.TagID]c.Tag) func(c.TagID) bool {
	return func(id c.TagID) bool { return tags[id].Type == c.TagMedium }
}

// refitDue fits up to classifyFitBatch tags due and scores the library
// against the rules that changed; it returns how many tickets it took.
func (k *Classifier) refitDue(ctx context.Context, m ClassifierModel) (int, error) {
	tickets, err := k.lib.ClassifierDue(ctx, classifyFitBatch)
	if err != nil || len(tickets) == 0 {
		return 0, err
	}
	k.fitting(ctx, len(tickets))
	model := m.Embedder.Info().ID
	loaded, err := k.loader.Get(ctx, model)
	if err != nil {
		return 0, err
	}
	tags, err := k.tagIndex(ctx)
	if err != nil {
		return 0, err
	}
	old, err := k.rulesByTag(ctx, model, tags)
	if err != nil {
		return 0, err
	}
	next, redone, err := k.refit(ctx, m, loaded, tags, old, tickets)
	if err != nil {
		return 0, err
	}
	if err := k.rescore(ctx, model, loaded, tags, old, next, redone); err != nil {
		return 0, err
	}
	for _, tk := range tickets {
		if err := k.lib.ClearClassifierDue(ctx, tk); err != nil {
			return 0, err
		}
	}
	k.Line.Made(len(tickets))
	return len(tickets), nil
}

// rulesByTag is the model's rules of the tags, by tag.
func (k *Classifier) rulesByTag(ctx context.Context, model string, tags map[c.TagID]c.Tag) (map[c.TagID]c.ClassifierRule, error) {
	rules, err := k.rules(ctx, model, tags)
	out := make(map[c.TagID]c.ClassifierRule, len(rules))
	for _, r := range rules {
		out[r.Tag] = r
	}
	return out, err
}

// rules is the model's rules of the tags, from those held unless a rule
// was written since they were read. A tag deleted takes its rule with it
// without a mark of the rules, so the rules are those of the tags given.
func (k *Classifier) rules(ctx context.Context, model string, tags map[c.TagID]c.Tag) ([]c.ClassifierRule, error) {
	seq := k.lib.LastMarked(c.AreaRules)
	k.mu.Lock()
	held := k.held
	k.mu.Unlock()
	if !held.ok || held.model != model || held.seq != seq {
		rules, err := k.lib.ClassifierRules(ctx, model)
		if err != nil {
			return nil, err
		}
		held = heldRules{model: model, seq: seq, rules: rules, ok: true}
		k.mu.Lock()
		k.held = held
		k.mu.Unlock()
	}
	out := make([]c.ClassifierRule, 0, len(held.rules))
	for _, r := range held.rules {
		if _, ok := tags[r.Tag]; ok {
			out = append(out, r)
		}
	}
	return out, nil
}

// refit fits the tickets' tags and stores their rules: next is the rules
// after, redone the tags whose scores are to be made again, every medium
// when one of them changed, as they compete.
func (k *Classifier) refit(ctx context.Context, m ClassifierModel, loaded *vectors.Loaded, tags map[c.TagID]c.Tag,
	old map[c.TagID]c.ClassifierRule, tickets []c.ClassifierTicket,
) (map[c.TagID]c.ClassifierRule, map[c.TagID]bool, error) {
	next, redone := maps.Clone(old), map[c.TagID]bool{}
	for _, tk := range tickets {
		tag, ok := tags[tk.Tag]
		if !ok {
			continue // deleted: its rule went with it
		}
		rule, ok, err := k.fit(ctx, m, loaded, tags, tag)
		if err != nil {
			return nil, nil, err
		}
		if err := k.storeRule(ctx, tag.ID, loaded.Model, rule, ok, old); err != nil {
			return nil, nil, err
		}
		delete(next, tag.ID)
		if ok {
			next[tag.ID] = rule
		}
		redone[tag.ID] = true
		if tag.Type == c.TagMedium {
			for id, t := range tags {
				redone[id] = redone[id] || t.Type == c.TagMedium
			}
		}
	}
	return next, redone, nil
}

// storeRule writes a tag's new rule, or deletes the one it had.
func (k *Classifier) storeRule(ctx context.Context, tag c.TagID, model string, rule c.ClassifierRule, ok bool, old map[c.TagID]c.ClassifierRule) error {
	if ok {
		return k.lib.PutClassifierRule(ctx, rule)
	}
	if _, had := old[tag]; had {
		return k.lib.DeleteClassifierRule(ctx, tag, model)
	}
	return nil
}

// fit fits a tag's rule from its examples, its description and the
// library's background, a medium's among the media's phrases; ok is false
// when it gets none.
func (k *Classifier) fit(ctx context.Context, m ClassifierModel, loaded *vectors.Loaded, tags map[c.TagID]c.Tag, tag c.Tag) (c.ClassifierRule, bool, error) {
	pos, err := k.examples(ctx, loaded.Model, tag.ID, c.TagConfirmed)
	if err != nil {
		return c.ClassifierRule{}, false, err
	}
	neg, err := k.examples(ctx, loaded.Model, tag.ID, c.TagRejected)
	if err != nil {
		return c.ClassifierRule{}, false, err
	}
	ex := classify.Examples{Negatives: flatten(neg)}
	ex.Positives = flatten(pos)
	switch {
	case len(ex.Positives) >= classify.MinPositives:
		ex.Background = background(loaded, pos, uint64(tag.ID))
		if tag.Type == c.TagMedium {
			ex.Rivals, err = k.mediaPhrases(ctx, m, loaded.Model, tags)
		}
	case tag.Description != "":
		if ex.Phrase, err = embedText(ctx, m.Embedder, tag.Description); err != nil {
			return c.ClassifierRule{}, false, err
		}
	}
	if err != nil {
		return c.ClassifierRule{}, false, err
	}
	f := classify.Fitting{Tag: tag.ID, Model: loaded.Model, Scale: m.Scale, At: k.clock()}
	rule, ok := classify.Fit(f, ex)
	return rule, ok, nil
}

// mediaPhrases are the phrase rules of the media with a description, from
// their texts embedded at once: what a medium's example rule is fitted
// among (Examples.Rivals). Never nil, so a medium is fitted as one.
func (k *Classifier) mediaPhrases(ctx context.Context, m ClassifierModel, model string, tags map[c.TagID]c.Tag) ([]c.ClassifierRule, error) {
	var media []c.Tag
	for _, id := range slices.Sorted(maps.Keys(tags)) {
		if t := tags[id]; t.Type == c.TagMedium && t.Description != "" {
			media = append(media, t)
		}
	}
	texts := make([]string, len(media))
	for i, t := range media {
		texts[i] = t.Description
	}
	vecs, err := embedTexts(ctx, m.Embedder, texts)
	if err != nil {
		return nil, err
	}
	out := []c.ClassifierRule{}
	for i, t := range media {
		f := classify.Fitting{Tag: t.ID, Model: model, Scale: m.Scale, At: k.clock()}
		if rule, ok := classify.Fit(f, classify.Examples{Phrase: vecs[i]}); ok {
			out = append(out, rule)
		}
	}
	return out, nil
}

// examples are the vectors of the files where the tag is in the state.
func (k *Classifier) examples(ctx context.Context, model string, tag c.TagID, state c.TagState) (map[c.FileID][]c.ViewVector, error) {
	files, err := k.lib.QueryIDs(ctx, c.Query{AllTags: []c.TagID{tag}, TagStates: []c.TagState{state}, ShowHidden: true})
	if err != nil || len(files) == 0 {
		return nil, err
	}
	return k.vecs.GetVectors(ctx, model, files)
}

// flatten is every view's vector, by file.
func flatten(m map[c.FileID][]c.ViewVector) [][]float32 {
	var out [][]float32
	for _, file := range slices.Sorted(maps.Keys(m)) {
		for _, vv := range m[file] {
			out = append(out, vv.Vec)
		}
	}
	return out
}

// background is the tag's weak negatives: library vectors of files not
// confirmed for it, picked by a seed of the tag.
func background(loaded *vectors.Loaded, pos map[c.FileID][]c.ViewVector, seed uint64) [][]float32 {
	skip := func(i int) bool { _, ok := pos[loaded.Files[i]]; return ok || !loaded.Alive(i) }
	picked := classify.Background(loaded.Len(), classify.BackgroundSize, skip, seed)
	out := make([][]float32, len(picked))
	for j, i := range picked {
		out[j] = loaded.Vector(i)
	}
	return out
}

// embedText is a text's vector.
func embedText(ctx context.Context, e c.Embedder, text string) ([]float32, error) {
	vecs, err := embedTexts(ctx, e, []string{text})
	if err != nil {
		return nil, err
	}
	return vecs[0], nil
}

// embedTexts are the texts' vectors, in order, embedded in one call.
func embedTexts(ctx context.Context, e c.Embedder, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	in := make([]c.Input, len(texts))
	for i, text := range texts {
		in[i] = c.Input{View: c.View{Ref: c.ViewRef{Kind: c.ViewText}, Text: text}}
	}
	res, err := e.Embed(ctx, in)
	switch {
	case err != nil:
		return nil, err
	case len(res) != len(texts):
		return nil, errors.New("embed: no answer for every text")
	}
	out := make([][]float32, len(res))
	for i, r := range res {
		if r.Err != nil {
			return nil, r.Err
		}
		out[i] = r.Vector
	}
	return out, nil
}

// rescore scores every held vector with the redone tags' rules before and
// after, writes the evidence of the files whose hits changed, and the
// condition scores of the watched tags among them.
func (k *Classifier) rescore(ctx context.Context, model string, loaded *vectors.Loaded, tags map[c.TagID]c.Tag,
	old, next map[c.TagID]c.ClassifierRule, redone map[c.TagID]bool,
) error {
	pick := func(rules map[c.TagID]c.ClassifierRule) classify.Set {
		var out []c.ClassifierRule
		for _, id := range slices.Sorted(maps.Keys(rules)) {
			if redone[id] {
				out = append(out, rules[id])
			}
		}
		return classify.NewSet(out, mediumOf(tags))
	}
	before := classify.Scan(classify.Held(loaded), pick(old), nil)
	after := classify.Scan(classify.Held(loaded), pick(next), k.watchedTags(tags))
	isRedone := func(id c.TagID) bool { return redone[id] }
	if err := k.writeHits(ctx, model, classify.Changed(before.Hits, after.Hits), after.Hits, isRedone); err != nil {
		return err
	}
	return k.putConditions(ctx, model, after.Watched)
}

// writeHits rewrites the files' classifier evidence for the tags scored
// again, classifyWriteBatch files a transaction; the store marks the files
// for the merge.
func (k *Classifier) writeHits(ctx context.Context, model string, files []c.FileID, hits map[c.FileID][]classify.Hit, redone func(c.TagID) bool) error {
	for chunk := range slices.Chunk(files, classifyWriteBatch) {
		have, err := k.lib.EvidenceOf(ctx, c.ProducerClassifier, chunk)
		if err != nil {
			return err
		}
		var put []c.Evidence
		var drop []c.EvidenceDrop
		for _, file := range chunk {
			rw := classify.Update(have[file], file, model, hits[file], redone)
			put = append(put, rw.Put...)
			for _, m := range rw.Drop {
				drop = append(drop, c.EvidenceDrop{File: file, Producer: c.ProducerClassifier, Model: m})
			}
		}
		if err := k.lib.RewriteEvidence(ctx, put, drop); err != nil {
			return err
		}
	}
	return nil
}

// putConditions stores the watched tags' scores, a chunk at a time, and
// tells Conditioned the files scored.
func (k *Classifier) putConditions(ctx context.Context, model string, watched map[c.TagID]map[c.FileID]float32) error {
	scored := map[c.FileID]bool{}
	for tag, scores := range watched {
		files := slices.Sorted(maps.Keys(scores))
		for chunk := range slices.Chunk(files, conditionChunk) {
			part := make(map[c.FileID]float32, len(chunk))
			for _, f := range chunk {
				part[f] = scores[f]
				scored[f] = true
			}
			if err := k.lib.PutConditionScores(ctx, tag, model, part); err != nil {
				return err
			}
		}
	}
	if k.Conditioned != nil && len(scored) > 0 {
		k.Conditioned(slices.Sorted(maps.Keys(scored)))
	}
	return nil
}

// scoreNew scores up to classifyNewBatch files against every rule: those
// queued first, then those with a vector past the cursor. It returns how
// many files it took.
func (k *Classifier) scoreNew(ctx context.Context, m ClassifierModel) (int, error) {
	model := m.Embedder.Info().ID
	files, cursor, err := k.nextFiles(ctx, model)
	if err != nil || len(files) == 0 {
		return 0, err
	}
	k.Line.Start(0)
	defer k.Line.Add(len(files))
	vecs, err := k.vecs.GetVectors(ctx, model, files)
	if err != nil {
		return 0, err
	}
	tags, err := k.tagIndex(ctx)
	if err != nil {
		return 0, err
	}
	rules, err := k.rules(ctx, model, tags)
	if err != nil {
		return 0, err
	}
	res := classify.Scan(classify.Given(vecs), classify.NewSet(rules, mediumOf(tags)), k.watchedTags(tags))
	if err := k.writeHits(ctx, model, slices.Sorted(maps.Keys(vecs)), res.Hits, nil); err != nil {
		return 0, err
	}
	if err := k.putConditions(ctx, model, res.Watched); err != nil {
		return 0, err
	}
	if cursor != nil {
		err = k.putSetting(ctx, settingClassifyCursor, *cursor)
	}
	return len(files), err
}

// nextFiles are the queued files, or else the next files with a vector
// past the cursor, with the cursor after them.
func (k *Classifier) nextFiles(ctx context.Context, model string) ([]c.FileID, *classifyCursor, error) {
	k.mu.Lock()
	n := min(len(k.queued), classifyNewBatch)
	files := slices.Clone(k.queued[:n])
	k.queued = k.queued[n:]
	k.mu.Unlock()
	if len(files) > 0 {
		return files, nil, nil
	}
	var cur classifyCursor
	if _, err := k.setting(ctx, settingClassifyCursor, &cur); err != nil {
		return nil, nil, err
	}
	if cur.Model != model {
		cur = classifyCursor{Model: model}
	}
	files, err := k.vecs.FilesOf(ctx, model, cur.After, classifyNewBatch)
	if err != nil || len(files) == 0 {
		return nil, nil, err
	}
	cur.After = files[len(files)-1]
	return files, &cur, nil
}

// FindForTag ranks the library by its images' cosine to the tag's
// description ("Find images for this tag", ADR 0036 step 1, 0047 §8): the
// best n files, nearest first, each with the model's own estimate in
// Cosine's place. It writes nothing.
func (k *Classifier) FindForTag(ctx context.Context, tag c.TagID, n int) ([]classify.Match, error) {
	m, ok := k.Model()
	if !ok {
		return nil, errNoEmbedder
	}
	tags, err := k.tagIndex(ctx)
	if err != nil {
		return nil, err
	}
	t, ok := tags[tag]
	if !ok {
		return nil, c.ErrNoRow
	}
	if t.Description == "" {
		return nil, errNoDescription
	}
	vec, err := embedText(ctx, m.Embedder, t.Description)
	if err != nil {
		return nil, err
	}
	loaded, err := k.loader.Get(ctx, m.Embedder.Info().ID)
	if err != nil {
		return nil, err
	}
	found := classify.Rank(classify.Held(loaded), vec, n)
	for i := range found { // shown as the model's own estimate, as a sentence's fit is (ADR 0059 §5)
		found[i].Cosine = m.Scale.Estimate(found[i].Cosine)
	}
	return found, nil
}
