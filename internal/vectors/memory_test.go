package vectors_test

import (
	"testing"

	"reflib/internal/contracts"
	"reflib/internal/vectors"
	"reflib/internal/vectors/vectest"
)

func TestConformance(t *testing.T) {
	vectest.Run(t, func(*testing.T) contracts.VectorStore { return vectors.NewMemory() })
}
