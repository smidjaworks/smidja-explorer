package sequences

import (
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/sequences/seqtest"
)

func TestRulesIsASequenceFinder(t *testing.T) {
	seqtest.Run(t, func(*testing.T) c.SequenceFinder { return Rules{} })
}
