package vectors_test

import (
	"context"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// BenchmarkLoadingVectors reads 20,000 vectors of 1,152 numbers, a seventh
// of a large library, into memory.
func BenchmarkLoadingVectors(b *testing.B) {
	s := vectors.NewMemory()
	vec := make([]float32, 1152)
	for i := range vec {
		vec[i] = float32(i) / 1152
	}
	for f := c.FileID(1); f <= 20000; f++ {
		if err := s.PutVector(context.Background(), "m", f, c.ViewRef{Kind: c.ViewImage}, vec); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := vectors.NewLoader(s).Get(context.Background(), "m"); err != nil {
			b.Fatal(err)
		}
	}
}
