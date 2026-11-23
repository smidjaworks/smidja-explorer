package thumbs

import (
	"testing"

	"reflib/internal/contracts"
	"reflib/internal/thumbs/thumbtest"
)

func TestConformance(t *testing.T) {
	thumbtest.Run(t, func(*testing.T) contracts.ThumbStore { return NewMemory() })
}
