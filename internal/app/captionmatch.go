package app

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/tags/tagtext"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// Tags from descriptions (ADR 0036, board 111): whenever the text model is
// in use, each tag of a describing kind is read by it (its passage: name,
// other names, description) and kept in textvectors.db; each picture's
// description is matched against the tags two ways, by its vector against
// theirs and by the tags' words in its text, and the matches are written
// as evidence of the producer caption_match, for the merge. A tag whose
// passage changed is read again and matched again over every description.
// It is heavy work, held by the governor's heavy class: the tags are read
// on the card.

const (
	// captionMatchBatch is how many files one step matches; tagReadBatch
	// how many tags the text model reads at once.
	captionMatchBatch = 256
	tagReadBatch      = 32
	// captionMatchKeep is how many of a description's best tags by the
	// vectors its row keeps: more than the merge counts
	// (c.CaptionMatchTop), so a tag read again can take a place.
	captionMatchKeep = 20
	// captionMatchPoll is how often the job looks for tags changed.
	captionMatchPoll = 30 * time.Second
)

// settingCaptionMatch keeps how far the matching has come.
const settingCaptionMatch = "captionmatch.state"

// settingCaptionWaiting is the lowest file whose description waits to be
// matched.
const settingCaptionWaiting = "captionmatch.waiting"

// CaptionModel is the text model in its role: its embedder, its
// calibration of a cosine (the catalogue's), and the instruction put
// before a tag's passage, which is asked of the descriptions as a
// sentence is.
type CaptionModel struct {
	Embedder c.Embedder
	Scale    classify.Scale
	Prefix   string
}

// estimate is the model's estimate of a cosine: calibrated when its entry
// says how, else the cosine kept to 0 to 1.
func (m CaptionModel) estimate(cosine float64) float64 {
	return m.Scale.Estimate(cosine)
}

// captionMatchStores are the stores the match reads and writes: the
// describing tags with the owner's answers, and the evidence.
type captionMatchStores interface {
	c.SettingsStore
	c.EvidenceStore
	c.TagAnswers
	c.TagNames
}

// CaptionMatch runs the matching. The zero value is not usable; call
// NewCaptionMatch.
type CaptionMatch struct {
	lib   captionMatchStores
	texts c.VectorStore
	// Model is the text model in its role now; false when there is none,
	// and nothing runs. Set it before Start.
	Model func() (CaptionModel, bool)
	// Texts are the files' descriptions as the text model reads them.
	// Set it before Start.
	Texts func(ctx context.Context, files []c.FileID) (map[c.FileID]string, error)

	jobParts
	jobLoop

	// clock is the time now, for the looks at the owner's answers.
	clock func() time.Time

	queued *scoreQueue

	mu        sync.Mutex
	fitLooked time.Time // the last look at the owner's answers
}

// NewCaptionMatch is the matching over the library and textvectors.db.
func NewCaptionMatch(lib captionMatchStores, texts c.VectorStore) *CaptionMatch {
	k := &CaptionMatch{
		lib: lib, texts: texts, clock: time.Now, queued: newScoreQueue(lib, settingCaptionWaiting),
		Model: func() (CaptionModel, bool) { return CaptionModel{}, false },
		Texts: func(context.Context, []c.FileID) (map[c.FileID]string, error) { return nil, nil },
	}
	k.jobLoop = newLoop(api.JobCaptionMatch, k.loop)
	return k
}

// Enqueue has the files matched soon: their descriptions were read again.
func (k *CaptionMatch) Enqueue(files []c.FileID) {
	k.queued.Push(files)
	k.Kick()
}

// loop matches what is due, then waits for more.
func (k *CaptionMatch) loop(ctx context.Context) {
	k.Polls(ctx, "tags from descriptions", k.Line, captionMatchPoll, captionMatchPoll, k.pass)
}

// captionState is how far the matching has come: the model and version it
// matched with, the scale fitted on the owner's answers it scored by (zero
// for none), each tag's passage as matched over the files, and the tags
// being matched again (every one with All) from after Cursor.
type captionState struct {
	Model   string             `json:"model"`
	Version int                `json:"version"`
	Fit     classify.Scale     `json:"fit"`
	Tags    map[c.TagID]uint32 `json:"tags"`
	Redo    []c.TagID          `json:"redo,omitempty"`
	All     bool               `json:"all,omitempty"`
	Cursor  c.FileID           `json:"cursor,omitempty"`
}

// redoing says whether files are being matched again.
func (s captionState) redoing() bool { return s.All || len(s.Redo) > 0 }

// redone is which tags a step matches again: nil for every one.
func (s captionState) redone() func(c.TagID) bool {
	if s.All {
		return nil
	}
	return func(t c.TagID) bool { return slices.Contains(s.Redo, t) }
}

// pass reads the tags changed, matches the files queued, then goes on
// with the files being matched again, a batch at a time while the work
// may run.
func (k *CaptionMatch) pass(ctx context.Context) error {
	m, ok := k.Model()
	if !ok {
		return nil
	}
	if err := k.lookAtAnswers(ctx, m.Embedder.Info().ID); err != nil && ctx.Err() == nil {
		logger.Warn("tags from descriptions: the owner's answers could not be read, the scale kept", "err", err)
	}
	m, fit, err := k.withFit(ctx, m)
	if err != nil {
		return err
	}
	st, err := k.state(ctx, m.Embedder.Info().ID, fit)
	if err != nil {
		return err
	}
	tags, err := k.readTags(ctx, m)
	if err != nil {
		return err
	}
	if err := k.noteChanged(ctx, &st, tags); err != nil {
		return err
	}
	if err := k.matchWaiting(ctx, m, tags, &st); err != nil {
		return err
	}
	for st.redoing() && turn(ctx, k.Held) {
		if err := k.redoStep(ctx, m, tags, &st); err != nil {
			return err
		}
	}
	return ctx.Err()
}

// state is the stored state, started again when the model, the version
// of the matching or the scale fitted on the owner's answers changed.
func (k *CaptionMatch) state(ctx context.Context, model string, fit classify.Scale) (captionState, error) {
	st, err := readSetting[captionState](ctx, k.lib, settingCaptionMatch)
	if err != nil {
		return st, err
	}
	if st.Model != model || st.Version != tagtext.Version || st.Fit != fit {
		st = captionState{Model: model, Version: tagtext.Version, Fit: fit, Tags: map[c.TagID]uint32{}, All: true}
	}
	if st.Tags == nil {
		st.Tags = map[c.TagID]uint32{}
	}
	return st, nil
}

// noteChanged has the tags whose passage changed since they were matched,
// or that came or went, matched again over every file.
func (k *CaptionMatch) noteChanged(ctx context.Context, st *captionState, tags *matchTags) error {
	var changed []c.TagID
	for tag, h := range tags.hashes {
		if was, ok := st.Tags[tag]; !ok || was != h {
			changed = append(changed, tag)
		}
	}
	for tag := range st.Tags {
		if _, ok := tags.hashes[tag]; !ok {
			changed = append(changed, tag)
		}
	}
	if len(changed) == 0 {
		return nil
	}
	for _, t := range changed {
		if !slices.Contains(st.Redo, t) {
			st.Redo = append(st.Redo, t)
		}
	}
	slices.Sort(st.Redo)
	st.Tags, st.Cursor = maps.Clone(tags.hashes), 0
	return writeSetting(ctx, k.lib, settingCaptionMatch, *st)
}

// matchWaiting matches the files queued while the work may run, after the
// files the last run of the app left, if any, were put among those being
// matched again.
func (k *CaptionMatch) matchWaiting(ctx context.Context, m CaptionModel, tags *matchTags, st *captionState) error {
	if err := k.queued.Resume(ctx, func(first c.FileID) error { return k.matchFrom(ctx, st, first) }); err != nil {
		return err
	}
	for turn(ctx, k.Held) {
		if n, err := k.matchQueued(ctx, m, tags); err != nil || n == 0 {
			return err
		}
	}
	return nil
}

// matchFrom has every tag matched again over the files from first on, which
// the last run of the app left unmatched.
func (k *CaptionMatch) matchFrom(ctx context.Context, st *captionState, first c.FileID) error {
	if !st.redoing() || st.Cursor >= first {
		st.Cursor = first - 1
	}
	st.All = true
	return writeSetting(ctx, k.lib, settingCaptionMatch, *st)
}

// matchQueued matches up to a batch of the files queued against every tag,
// and says how many it took.
func (k *CaptionMatch) matchQueued(ctx context.Context, m CaptionModel, tags *matchTags) (int, error) {
	return k.queued.Next(ctx, captionMatchBatch, func(files []c.FileID) error { return k.matchFiles(ctx, m, tags, files, nil) })
}

// redoStep matches the next batch of files with a description vector
// against the tags being matched again; past the last, the redo is over.
func (k *CaptionMatch) redoStep(ctx context.Context, m CaptionModel, tags *matchTags, st *captionState) error {
	model := m.Embedder.Info().ID
	files, err := k.texts.FilesOf(ctx, model, st.Cursor, captionMatchBatch)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		st.All, st.Redo, st.Cursor = false, nil, 0
		return writeSetting(ctx, k.lib, settingCaptionMatch, *st)
	}
	if err := k.matchFiles(ctx, m, tags, files, st.redone()); err != nil {
		return err
	}
	st.Cursor = files[len(files)-1]
	return writeSetting(ctx, k.lib, settingCaptionMatch, *st)
}

// matchFiles matches the files' descriptions against the tags redone
// (every tag for nil) and writes the evidence that changed; the store
// marks those files for the merge.
func (k *CaptionMatch) matchFiles(ctx context.Context, m CaptionModel, tags *matchTags, files []c.FileID, redone func(c.TagID) bool) error {
	k.Line.Start(0)
	defer k.Line.Add(len(files))
	model := m.Embedder.Info().ID
	vecs, err := k.texts.GetVectors(ctx, model, files)
	if err != nil {
		return err
	}
	texts, err := k.Texts(ctx, files)
	if err != nil {
		return err
	}
	have, err := k.lib.EvidenceOf(ctx, c.ProducerCaptionMatch, files)
	if err != nil {
		return err
	}
	pool := tags.pool(redone)
	var put []c.Evidence
	var drop []c.EvidenceDrop
	for _, f := range files {
		match := fileMatch{file: f, model: model, vec: firstVector(vecs[f]), text: texts[f]}
		p, d := match.rows(have[f], tags, pool, m, redone)
		put, drop = append(put, p...), append(drop, d...)
	}
	return k.lib.RewriteEvidence(ctx, put, drop)
}

// firstVector is a file's description vector, nil without one.
func firstVector(views []c.ViewVector) []float32 {
	if len(views) == 0 {
		return nil
	}
	return views[0].Vec
}

// LikeTags are the tags whose vectors are nearest a sentence's (board
// 111, "Tags like this sentence"): at most top, best first.
func (k *CaptionMatch) LikeTags(ctx context.Context, sentence string, top int) ([]tagtext.Scored, error) {
	m, ok := k.Model()
	if !ok {
		return nil, errNoEmbedder
	}
	m, _, err := k.withFit(ctx, m)
	if err != nil {
		return nil, err
	}
	vec, err := embedText(ctx, m.Embedder, m.Prefix+sentence)
	if err != nil {
		return nil, err
	}
	tags, err := k.texts.TagVectors(ctx, m.Embedder.Info().ID)
	if err != nil {
		return nil, err
	}
	return tagtext.Rank(vectors.Rounded(vec), tags, top, 0, m.estimate), nil
}
