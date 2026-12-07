package app

import (
	"context"
	"maps"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The tags from descriptions scored by the owner's answers (board 134,
// ADR 0036): the match's suggestions the owner confirmed or rejected, each
// with the cosine of its description's vector and its tag's, fit the scale
// the match scores by, from classify.MinScaleAnswers; until then the text
// model's own scale, else the cosine. It is fitted again when the answers
// grew or shrank by a tenth, looked at every captionFitEvery at most, and
// a scale changed has every description matched again.

const (
	// settingCaptionFit keeps the fit.
	settingCaptionFit = "captionmatch.fit"
	// captionFitEvery is how often the answers are counted at most.
	captionFitEvery = 10 * time.Minute
	// captionFitBatch is how many files' vectors one read takes.
	captionFitBatch = 1024
)

// captionFit is the fit kept: the text model and the scale fitted for it
// (zero when none), the answers it was fitted on and when, and how many
// answers there were at the last look.
type captionFit struct {
	Model    string         `json:"model"`
	Scale    classify.Scale `json:"scale"`
	FittedOn int            `json:"fittedOn"`
	FittedMs int64          `json:"fittedMs"`
	Answers  int            `json:"answers"`
}

// fitted is the scale fitted for the model; false without one.
func (f captionFit) fitted(model string) (classify.Scale, bool) {
	return f.Scale, f.Model == model && f.Scale.Calibrated()
}

// due says whether n answers want a new fit: enough of them and none
// fitted for the model, or they moved by a tenth since the last fit; or
// too few, and the fit goes.
func (f captionFit) due(model string, n int) bool {
	_, fitted := f.fitted(model)
	switch {
	case n < classify.MinScaleAnswers:
		return fitted
	case !fitted:
		return true
	}
	return abs(n-f.FittedOn) >= max(1, f.FittedOn/10)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// withFit is the model with the scale it scores by: its fit on the
// owner's answers when there is one, else its own; and the fit's scale,
// zero for none.
func (k *CaptionMatch) withFit(ctx context.Context, m CaptionModel) (CaptionModel, classify.Scale, error) {
	fit, err := readSetting[captionFit](ctx, k.lib, settingCaptionFit)
	if err != nil {
		return m, classify.Scale{}, err
	}
	s, ok := fit.fitted(m.Embedder.Info().ID)
	if !ok {
		return m, classify.Scale{}, nil
	}
	m.Scale = s
	return m, s, nil
}

// lookAtAnswers counts the answers and fits the scale again when they call
// for it, once captionFitEvery has passed since the last look.
func (k *CaptionMatch) lookAtAnswers(ctx context.Context, model string) error {
	now := k.clock()
	k.mu.Lock()
	looked := k.fitLooked
	k.mu.Unlock()
	if !looked.IsZero() && now.Sub(looked) < captionFitEvery {
		return nil
	}
	fit, err := readSetting[captionFit](ctx, k.lib, settingCaptionFit)
	if err != nil {
		return err
	}
	answers, err := k.answers(ctx, model)
	if err != nil {
		return err
	}
	k.mu.Lock()
	k.fitLooked = now
	k.mu.Unlock()
	if next := refit(fit, model, answers, now); next != fit {
		return writeSetting(ctx, k.lib, settingCaptionFit, next)
	}
	return nil
}

// refit is the fit after a look that counted the answers.
func refit(fit captionFit, model string, answers []classify.Answer, now time.Time) captionFit {
	n := len(answers)
	if !fit.due(model, n) {
		fit.Answers = n
		return fit
	}
	next := captionFit{Model: model, Answers: n}
	if s, ok := classify.FitScale(answers); ok {
		next.Scale, next.FittedOn, next.FittedMs = s, n, now.UnixMilli()
	}
	return next
}

// answers are the owner's answers on the match's suggestions whose file
// has a description vector and whose tag has a vector, by the model.
func (k *CaptionMatch) answers(ctx context.Context, model string) ([]classify.Answer, error) {
	answered, err := k.lib.AnsweredBy(ctx, c.ProducerCaptionMatch)
	if err != nil || len(answered) == 0 {
		return nil, err
	}
	tagVecs, err := k.texts.TagVectors(ctx, model)
	if err != nil {
		return nil, err
	}
	tags := make(map[c.TagID][]float32, len(tagVecs))
	for _, t := range tagVecs {
		tags[t.Tag] = t.Vec
	}
	byFile := map[c.FileID][]c.TagAssignment{}
	for _, a := range answered {
		if tags[a.Tag] != nil {
			byFile[a.File] = append(byFile[a.File], a)
		}
	}
	files := slices.Sorted(maps.Keys(byFile))
	var out []classify.Answer
	for chunk := range slices.Chunk(files, captionFitBatch) {
		vecs, err := k.texts.GetVectors(ctx, model, chunk)
		if err != nil {
			return nil, err
		}
		for _, f := range chunk {
			out = appendAnswers(out, firstVector(vecs[f]), byFile[f], tags)
		}
	}
	return out, nil
}

// appendAnswers adds a file's answers, each with its cosine; none without
// a description vector.
func appendAnswers(out []classify.Answer, desc []float32, answered []c.TagAssignment, tags map[c.TagID][]float32) []classify.Answer {
	if desc == nil {
		return out
	}
	for _, a := range answered {
		cos := float64(vectors.Dot32(desc, tags[a.Tag]))
		out = append(out, classify.Answer{Cosine: cos, Yes: a.State == c.TagConfirmed})
	}
	return out
}

// Calibration says what the tags from descriptions are scored by now.
func (k *CaptionMatch) Calibration(ctx context.Context) (api.CaptionCalibration, error) {
	out := api.CaptionCalibration{Needed: classify.MinScaleAnswers}
	m, ok := k.Model()
	if !ok {
		return out, nil
	}
	fit, err := readSetting[captionFit](ctx, k.lib, settingCaptionFit)
	if err != nil {
		return out, err
	}
	model := m.Embedder.Info().ID
	if fit.Model == model {
		out.Answers = fit.Answers
	}
	switch _, fitted := fit.fitted(model); {
	case fitted:
		out.Using, out.FittedOn, out.FittedMs = api.CalibratedByAnswers, fit.FittedOn, fit.FittedMs
	case m.Scale.Calibrated():
		out.Using = api.CalibratedByModel
	default:
		out.Using = api.CalibratedByCosine
	}
	return out, nil
}

// CaptionCalibration says what the tags from descriptions are scored by
// (board 134); Using is "" while no text model is in use.
func (s *TagService) CaptionCalibration() (api.CaptionCalibration, error) {
	if s.core.CaptionMatch == nil {
		return api.CaptionCalibration{Needed: classify.MinScaleAnswers}, nil
	}
	out, err := s.core.CaptionMatch.Calibration(context.Background())
	return out, storeError(err, errNotBuilt())
}
