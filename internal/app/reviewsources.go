package app

import (
	"reflib/internal/api"
	c "reflib/internal/contracts"
)

// Sources are the models "Found from" lists by name (board 60): a line
// per tagger the merge counts, and the image model's two rules.
func (s *ReviewService) Sources() api.ReviewSourcesDTO {
	out := api.ReviewSourcesDTO{Taggers: []string{}}
	if s.core.Models == nil {
		return out
	}
	reg := s.core.Models.Registry()
	for _, info := range reg.CountedModels() {
		if info.Producer == c.ProducerTagger {
			out.Taggers = append(out.Taggers, info.ID)
		}
	}
	if e, ok := reg.Embedder(c.KindImage); ok {
		out.Embedder = e.Info().ID
	}
	return out
}
