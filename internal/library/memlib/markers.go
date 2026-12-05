package memlib

import (
	"context"
	"slices"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The markers of what vectors.db holds, for its repair (ADR 0027, 0047
// §17): the embeddings', and the face models' (ADR 0065 §5).

// isMarker says whether a row is a marker, of model when it is not empty.
func isMarker(e c.Evidence, model string) bool {
	return slices.Contains(c.MarkerProducers, e.Producer) && e.Kind == c.EvidenceEmbedding && (model == "" || e.Model == model)
}

func (l *Library) MarkerModels(_ context.Context) ([]string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []string{}
	for _, e := range l.evidence {
		if isMarker(e, "") {
			out = append(out, e.Model)
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

func (l *Library) CountMarkers(_ context.Context, model string) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, e := range l.evidence {
		if isMarker(e, model) {
			n++
		}
	}
	return n, nil
}

func (l *Library) MarkedFiles(_ context.Context, model string, after c.FileID, limit int) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.FileID{}
	for _, e := range l.evidence {
		if isMarker(e, model) && e.File > after {
			out = append(out, e.File)
		}
	}
	slices.Sort(out)
	out = slices.Compact(out)
	return conv.First(out, limit), nil
}
