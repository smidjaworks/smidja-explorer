package classify

import (
	"context"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// The held vectors follow the writes: a file embedded after the load is
// ranked, by its new vector when it was embedded again, and a deleted one
// is not.
func TestHeldViewsFollowTheWrites(t *testing.T) {
	ctx := context.Background()
	mem := vectors.NewMemory()
	loader := vectors.NewLoader(mem)
	store := loader.Watch(mem)
	view := c.ViewRef{Kind: c.ViewImage}
	put := func(f c.FileID, vec []float32) {
		if err := store.PutVector(ctx, "m", f, view, vec); err != nil {
			t.Fatal(err)
		}
	}
	put(1, []float32{0, 1})
	put(2, []float32{0.6, 0.8})
	if _, err := loader.Get(ctx, "m"); err != nil {
		t.Fatal(err)
	}
	put(1, []float32{1, 0}) // embedded again
	put(3, []float32{0.8, 0.6})
	if err := store.DeleteFileVectors(ctx, []c.FileID{2}); err != nil {
		t.Fatal(err)
	}
	held, err := loader.Get(ctx, "m")
	if err != nil {
		t.Fatal(err)
	}
	rule := c.ClassifierRule{Kind: c.RuleCentroid, Weights: []float32{1, 0}, CalibA: 10, CalibB: -5}
	got := rankRule(Held(held), rule, 10)
	if len(got) != 2 || got[0].File != 1 || got[0].Cosine < Score(rule, []float32{0.99, 0}) || got[1].File != 3 {
		t.Errorf("ranked %+v; want file 1 by its new vector, then 3, and not 2", got)
	}
}
