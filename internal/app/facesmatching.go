package app

import (
	"context"
	"slices"
)

// matchingLimit is how many of the classifier's tickets Matching reads:
// more than a library has tags due but after a change of every tag.
const matchingLimit = 100000

// Matching lists the person tags recognised by face whose suggestions
// are being made again: those whose match is due, their fit by face
// running in the classifier's next pass, and those fitted whose new
// suggestions the groups of faces have not read yet (FaceGroups.Awaited).
// The People page says so on each one's row and above its list, and
// "Matching {name}'s faces" where a person has no suggestion yet (board
// 214, sections 2 and 6). None while a face model is missing: then nothing is
// matched.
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
	tags := s.core.FaceGroups.Awaited()
	for _, tk := range due {
		tags = append(tags, tk.Tag)
	}
	for _, tag := range tags {
		if byFace(vocab[tag]) {
			out = append(out, int64(tag))
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}
