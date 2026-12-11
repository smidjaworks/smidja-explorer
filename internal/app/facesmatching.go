package app

import (
	"context"
	"slices"
)

// matchingLimit is how many of the classifier's tickets Matching reads:
// more than a library has tags due but after a change of every tag.
const matchingLimit = 100000

// Matching lists the person tags recognised by face whose match is due:
// their fit by face runs in the classifier's next pass, and the People
// page says "Matching {name}'s faces" until it ran (board 214). None
// while a face model is missing: then nothing is matched.
func (s *FacesService) Matching() ([]int64, error) {
	ctx := context.Background()
	out := []int64{}
	if _, ok := s.core.faceModels(); !ok {
		return out, nil
	}
	due, err := s.core.Lib.ClassifierDue(ctx, matchingLimit)
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	vocab, err := s.core.Vocabulary(ctx)
	if err != nil {
		return nil, tagError(err)
	}
	for _, tk := range due {
		if byFace(vocab[tk.Tag]) {
			out = append(out, int64(tk.Tag))
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}
