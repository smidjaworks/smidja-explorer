package models

import (
	"errors"
	"strings"

	c "reflib/internal/contracts"
)

// ReadyRule scores a tag before the owner taught it anything: words measured
// to work with the embedding model whose entry gives them (ADR 0085). It
// stands for the description the tag comes with: a tag the owner describes
// in other words is scored by those.
type ReadyRule struct {
	Kind        c.TagType `json:"kind"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"` // the description it stands for
	Phrases     []string  `json:"phrases"`               // what a picture of the tag looks like
	Against     []string  `json:"against,omitempty"`     // what it is told apart from
	// Slope and Bias turn the picture's cosine to the phrases' middle, less
	// that to the middle of those against, into log-odds.
	Slope float64 `json:"slope"`
	Bias  float64 `json:"bias"`
}

// errReadyRule is a ready-made rule that cannot score.
var errReadyRule = errors.New("a ready-made rule needs a kind, a name, phrases with words and a slope above 0")

// readyValid says whether every ready-made rule of the entry can score.
func (e CatalogueEntry) readyValid() error {
	blank := func(s string) bool { return strings.TrimSpace(s) == "" }
	for _, r := range e.ReadyRules {
		if r.Kind == "" || blank(r.Name) || len(r.Phrases) == 0 || r.Slope <= 0 {
			return errReadyRule
		}
		for _, p := range append(append([]string{}, r.Phrases...), r.Against...) {
			if blank(p) {
				return errReadyRule
			}
		}
	}
	return nil
}
