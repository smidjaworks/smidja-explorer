package vectors_test

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// counted is a store that counts the passes over its vectors.
type counted struct {
	*vectors.Memory
	reads atomic.Int32
}

func (s *counted) EachVector(ctx context.Context, model string, fn func(c.FileID, c.ViewRef, []float32) error) error {
	s.reads.Add(1)
	return s.Memory.EachVector(ctx, model, fn)
}

func filled(t *testing.T) *counted {
	t.Helper()
	s := &counted{Memory: vectors.NewMemory()}
	for f := c.FileID(1); f <= 3; f++ {
		if err := s.PutVector(context.Background(), "a", f, c.ViewRef{Kind: c.ViewImage}, []float32{float32(f), 0.1}); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.PutVector(context.Background(), "b", 9, c.ViewRef{Kind: c.ViewImage}, []float32{1, 0, 0}); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestTheVectorsAreReadOnFirstUseOnly(t *testing.T) {
	s := filled(t)
	l := vectors.NewLoader(s)
	if l.Holds("a") || s.reads.Load() != 0 {
		t.Fatalf("read before first use: %d passes", s.reads.Load())
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := l.Get(context.Background(), "a"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := s.reads.Load(); n != 1 || !l.Holds("a") {
		t.Errorf("%d passes over the store for 8 calls at once; want 1", n)
	}
	got, err := l.Get(context.Background(), "a")
	if err != nil || got.Len() != 3 || got.Dim != 2 {
		t.Fatalf("held: %+v, %v", got, err)
	}
	for i := range got.Len() {
		want := vectors.Rounded([]float32{float32(got.Files[i]), 0.1})
		if !slices.Equal(got.Vector(i), want) || got.Views[i].Kind != c.ViewImage {
			t.Errorf("vector %d of file %d: %v, want %v", i, got.Files[i], got.Vector(i), want)
		}
	}
}

func TestReleasedVectorsAreReadAgain(t *testing.T) {
	s := filled(t)
	l := vectors.NewLoader(s)
	held, _ := l.Get(context.Background(), "a")
	l.Release()
	if l.Holds("a") {
		t.Errorf("still held after Release")
	}
	if held.Len() != 3 {
		t.Errorf("what a caller was given went with the release")
	}
	if _, err := l.Get(context.Background(), "a"); err != nil || s.reads.Load() != 2 {
		t.Errorf("%d passes, %v; want a second pass after Release", s.reads.Load(), err)
	}
}

func TestAnotherModelTakesThePlace(t *testing.T) {
	s := filled(t)
	l := vectors.NewLoader(s)
	if _, err := l.Get(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
	b, err := l.Get(context.Background(), "b")
	if err != nil || b.Len() != 1 || b.Dim != 3 || l.Holds("a") || !l.Holds("b") {
		t.Errorf("after asking for b: %+v, %v; a held %v", b, err, l.Holds("a"))
	}
}

func TestVectorsOfMixedLengthsAreAnError(t *testing.T) {
	s := filled(t)
	if err := s.PutVector(context.Background(), "a", 4, c.ViewRef{Kind: c.ViewImage}, []float32{1}); err != nil {
		t.Fatal(err)
	}
	l := vectors.NewLoader(s)
	if _, err := l.Get(context.Background(), "a"); err == nil || l.Holds("a") {
		t.Errorf("a model with vectors of two lengths was loaded")
	}
}

// The arrays are made as long as the store's count first, with a fiftieth
// more for the vectors embedded next, not grown: the halves of 150,000
// vectors are 346 MB. Three vectors leave no room over.
func TestTheVectorsAreReadIntoArraysOfTheirLength(t *testing.T) {
	got, err := vectors.NewLoader(filled(t)).Get(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if cap(got.Halves) != 3*2 || cap(got.Files) != 3 || cap(got.Views) != 3 {
		t.Errorf("capacities %d, %d, %d; want 6, 3, 3", cap(got.Halves), cap(got.Files), cap(got.Views))
	}
}
