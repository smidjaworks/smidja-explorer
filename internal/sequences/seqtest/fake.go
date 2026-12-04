package seqtest

import (
	"cmp"
	"context"
	"slices"
	"strconv"

	c "reflib/internal/contracts"
)

// Fake is a finder that finds the sets it is given: each set whose
// pictures are all given, none apart and none in a set found before it, its steps in the set's order,
// named after its first picture, sure of each. For the tests of what
// runs finders.
type Fake struct {
	Called  string // its name
	At      int    // its version
	Signals string // FoundBy of what it finds
	Sets    [][]c.FileID
}

func (f Fake) Name() string { return f.Called }

func (f Fake) Version() int { return f.At }

func (f Fake) Find(ctx context.Context, pics []c.SequencePicture, not func(a, b c.FileID) bool) ([]c.FoundSequence, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	given := map[c.FileID]bool{}
	for _, p := range pics {
		given[p.ID] = true
	}
	out := []c.FoundSequence{}
	for _, set := range f.Sets {
		if fits(set, given, not) {
			out = append(out, found(set, f.Signals))
			for _, id := range set {
				given[id] = false
			}
		}
	}
	slices.SortFunc(out, func(a, b c.FoundSequence) int { return cmp.Compare(a.Steps[0].File, b.Steps[0].File) })
	return out, nil
}

// fits says whether a set is 2 to MaxSequenceSteps pictures, all given,
// no two apart.
func fits(set []c.FileID, given map[c.FileID]bool, not func(a, b c.FileID) bool) bool {
	if len(set) < 2 || len(set) > c.MaxSequenceSteps {
		return false
	}
	for i, a := range set {
		if !given[a] {
			return false
		}
		for _, b := range set[i+1:] {
			if not(a, b) {
				return false
			}
		}
	}
	return true
}

// found is a set as found.
func found(set []c.FileID, signals string) c.FoundSequence {
	steps := make([]c.SequenceStep, len(set))
	for i, id := range set {
		steps[i] = c.SequenceStep{File: id}
	}
	return c.FoundSequence{Name: "set " + strconv.FormatInt(int64(set[0]), 10), FoundBy: signals, Confidence: 1, Steps: steps}
}
