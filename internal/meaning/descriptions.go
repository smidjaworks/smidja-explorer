package meaning

import (
	"context"

	"reflib/internal/classify"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// Descriptions is the descriptions' source (ADR 0059 §4): the text model
// (role embedder:text) embeds the sentence once, and the vectors of the
// files' descriptions, made by the same model, are scanned for it. Where
// those vectors are kept is the app's business: Vectors hands them over,
// held in memory as find similar holds the images' (ADR 0047 §5).
type Descriptions struct {
	Embedder c.Embedder
	// Scale is the text model's calibration of a cosine, from its
	// catalogue entry; without one, the cosine itself is the estimate,
	// below 0 as 0.
	Scale classify.Scale
	// Vectors are the description vectors held for a model.
	Vectors func(ctx context.Context, model string) (*vectors.Loaded, error)
	// Remember keeps the sentences embedded; nil embeds every time.
	Remember *Sentences
	// Prefix goes before the sentence, never before a description: the
	// text model's instruction for queries, from its entry.
	Prefix string
}

var _ Source = Descriptions{}

// Name is the source's name.
func (s Descriptions) Name() string { return "caption" }

// Rank embeds the sentence and scans the description vectors of the
// files the scope lets be found.
func (s Descriptions) Rank(ctx context.Context, sentence string, scope Scope, limit int) ([]Scored, error) {
	return rankBy(ctx, byVectors{s.Embedder, s.Vectors, s.Remember, s.estimate}, s.Prefix+sentence, scope, limit)
}

// estimate is the text model's estimate of a cosine: calibrated when its
// entry says how, else the cosine kept to 0 to 1.
func (s Descriptions) estimate(cosine float64) float64 {
	if s.Scale.Calibrated() {
		return s.Scale.Estimate(cosine)
	}
	return min(max(cosine, 0), 1)
}

// Fits says the text model reads the whole sentence; false when its token
// limit cuts it.
func (s Descriptions) Fits(ctx context.Context, sentence string) bool {
	return s.Embedder.TextFits(ctx, s.Prefix+sentence)
}
