package meaning

import (
	"context"
	"errors"

	"reflib/internal/classify"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
	"reflib/internal/models"
)

// ImageSpace is the image-space source (ADR 0059 §4): an embedder whose
// text lands in the space of its images embeds the sentence once, and the
// vectors held for its images are scanned for it, as find similar scans
// them (ADR 0047 §5). Each file's score is the model's own estimate.
type ImageSpace struct {
	Embedder c.Embedder
	// Scale is the embedder's calibration, from its catalogue entry.
	Scale classify.Scale
	// Vectors are the vectors held for a model.
	Vectors func(ctx context.Context, model string) (*vectors.Loaded, error)
	// Remember keeps the sentences embedded; nil embeds every time.
	Remember *Sentences
}

var _ Source = ImageSpace{}

// ErrNotReadable is a sentence the embedder gives no vector for.
var ErrNotReadable = errors.New("meaning: the model gave no vector for the sentence")

// ReadsText says a model can serve as the image-space source: it reads
// images and text, so its text lands in its image space (the Embedder
// contract), and it gives its calibration (ADR 0059 §3).
func ReadsText(info c.ModelInfo, scale classify.Scale) bool {
	return info.Reads(c.ViewImage) && info.Reads(c.ViewText) && scale.Calibrated()
}

// Name is the source's name.
func (s ImageSpace) Name() string { return "image" }

// Rank embeds the sentence and scans the vectors held for the files the
// scope lets be found.
func (s ImageSpace) Rank(ctx context.Context, sentence string, scope Scope, limit int) ([]Scored, error) {
	return rankBy(ctx, byVectors{s.Embedder, s.Vectors, s.Remember, s.Scale.Estimate}, sentence, scope, limit)
}

// byVectors is a source that embeds the sentence and scans the vectors a
// model holds for it, each cosine made the source's estimate.
type byVectors struct {
	embedder c.Embedder
	vectors  func(ctx context.Context, model string) (*vectors.Loaded, error)
	remember *Sentences
	estimate func(cosine float64) float64
}

// rankBy is the files whose vectors are nearest the sentence's, at most
// limit, in the scope.
func rankBy(ctx context.Context, b byVectors, sentence string, scope Scope, limit int) ([]Scored, error) {
	query, err := embedSentence(ctx, b.embedder, b.remember, sentence)
	if err != nil {
		return nil, err
	}
	held, err := b.vectors(ctx, b.embedder.Info().ID)
	if err != nil {
		return nil, err
	}
	hits, err := held.Similar(ctx, query, limit, scope)
	if err != nil {
		return nil, err
	}
	out := make([]Scored, len(hits))
	for i, h := range hits {
		out[i] = Scored{File: h.File, Score: b.estimate(float64(h.Similarity))}
	}
	return out, nil
}

// embedSentence is the sentence's vector, of length one: the one
// remembered for the model, else the embedder's.
func embedSentence(ctx context.Context, e c.Embedder, remember *Sentences, sentence string) ([]float32, error) {
	model := e.Info().ID
	if remember != nil {
		if vec, ok := remember.Get(model, sentence); ok {
			return vec, nil
		}
	}
	vec, err := embedNow(ctx, e, sentence)
	if err == nil && remember != nil {
		remember.Put(model, sentence, vec)
	}
	return vec, err
}

// embedNow asks the embedder for the sentence's vector.
func embedNow(ctx context.Context, e c.Embedder, sentence string) ([]float32, error) {
	vecs, err := models.EmbedTexts(ctx, e, []string{sentence})
	var failed *models.TextFailed
	switch {
	case errors.Is(err, models.ErrNoAnswer):
		return nil, ErrNotReadable
	case errors.As(err, &failed):
		return nil, failed.Err
	case err != nil:
		return nil, err
	}
	vec, ok := vectors.Normalised(vecs[0])
	if !ok {
		return nil, ErrNotReadable
	}
	return vec, nil
}

// Fits says the model reads the whole sentence; false when its token limit
// cuts it.
func (s ImageSpace) Fits(ctx context.Context, sentence string) bool {
	return s.Embedder.TextFits(ctx, sentence)
}
