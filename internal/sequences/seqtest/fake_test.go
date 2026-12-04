package seqtest

import (
	"testing"

	c "reflib/internal/contracts"
)

func TestTheFakeIsASequenceFinder(t *testing.T) {
	Run(t, func(*testing.T) c.SequenceFinder {
		return Fake{Called: "fake", At: 1, Signals: "fake", Sets: [][]c.FileID{{7, 6, 5}, {8, 9}, {5, 6}}}
	})
}
