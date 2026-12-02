package meaning

import (
	"context"
	"errors"

	"reflib/internal/classify"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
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
	query, err := s.embed(ctx, sentence)
	if err != nil {
		return nil, err
	}
	held, err := s.Vectors(ctx, s.Embedder.Info().ID)
	if err != nil {
		return nil, err
	}
	hits, err := held.Similar(ctx, query, limit, scope)
	if err != nil {
		return nil, err
	}
	out := make([]Scored, len(hits))
	for i, h := range hits {
		out[i] = Scored{File: h.File, Score: s.Scale.Estimate(float64(h.Similarity))}
	}
	return out, nil
}

// embed is the sentence's vector, of length one: the one remembered for
// the model, else the embedder's.
func (s ImageSpace) embed(ctx context.Context, sentence string) ([]float32, error) {
	model := s.Embedder.Info().ID
	if s.Remember != nil {
		if vec, ok := s.Remember.Get(model, sentence); ok {
			return vec, nil
		}
	}
	vec, err := s.embedNow(ctx, sentence)
	if err == nil && s.Remember != nil {
		s.Remember.Put(model, sentence, vec)
	}
	return vec, err
}

// embedNow asks the embedder for the sentence's vector.
func (s ImageSpace) embedNow(ctx context.Context, sentence string) ([]float32, error) {
	in := []c.Input{{View: c.View{Ref: c.ViewRef{Kind: c.ViewText}, Text: sentence}}}
	res, err := s.Embedder.Embed(ctx, in)
	switch {
	case err != nil:
		return nil, err
	case len(res) != 1:
		return nil, ErrNotReadable
	case res[0].Err != nil:
		return nil, res[0].Err
	}
	vec, ok := vectors.Normalised(res[0].Vector)
	if !ok {
		return nil, ErrNotReadable
	}
	return vec, nil
}

// textLimit is an embedder that says whether it reads the whole of a text.
type textLimit interface {
	TextFits(text string) bool
}

// Fits says the model reads the whole sentence; false when its token limit
// cuts it. An embedder that cannot say is taken to read it all.
func (s ImageSpace) Fits(sentence string) bool {
	limit, ok := s.Embedder.(textLimit)
	return !ok || limit.TextFits(sentence)
}
