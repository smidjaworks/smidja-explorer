package app

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// A person searched by name (board 159): how each row on screen was found
// by the first person searched, read from the stored rows Review reads,
// never from a face model: the tag confirmed, the match by face's
// suggestion, and the face that gave it with its score and box. Go sends
// codes and numbers; the UI writes the words (ADR 0030).

// PersonMatches says how each of the rows on screen was found by the first
// person the text asks for by face; a row found neither way is left out,
// and none while no person is searched by face.
func (s *LibraryService) PersonMatches(fileIDs []int64, text string) ([]api.PersonMatch, error) {
	out, err := s.core.personMatches(context.Background(), conv.Typed[c.FileID](fileIDs), text)
	return out, storeError(err, errFileUnknown())
}

// personMatches is PersonMatches over the core.
func (k *Core) personMatches(ctx context.Context, files []c.FileID, text string) ([]api.PersonMatch, error) {
	out := []api.PersonMatch{}
	people, err := k.FacePeople(ctx, text)
	m, ok := k.faceModels()
	if err != nil || len(people) == 0 || len(files) == 0 || !ok {
		return out, err
	}
	if files, err = k.ShownFiles(ctx, files); err != nil {
		return out, err
	}
	found, err := k.personRows(ctx, files)
	if err != nil {
		return out, err
	}
	at := k.faceSuggestsAt()
	for _, file := range files {
		if pm, ok := found.match(file, people[0], m.Recogniser, at); ok {
			out = append(out, pm)
		}
	}
	return out, nil
}

// personRows are the rows a person's matches are read from, by file: the
// tags confirmed, those suggested, and the match by face's evidence.
type personRows struct {
	confirmed, suggested map[c.FileID][]c.TagID
	evidence             map[c.FileID][]c.Evidence
}

// personRows reads them for the files.
func (k *Core) personRows(ctx context.Context, files []c.FileID) (personRows, error) {
	var r personRows
	var err error
	if r.confirmed, err = k.Lib.TagsOf(ctx, files); err != nil {
		return r, err
	}
	if r.suggested, err = k.Lib.SuggestedTagsOf(ctx, files); err != nil {
		return r, err
	}
	r.evidence, err = k.Lib.EvidenceOf(ctx, c.ProducerFaceMatch, files)
	return r, err
}

// match is how a file was found by a person's tags: tagged when one is
// confirmed; by face when the match by face suggests one, or scores one
// confirmed at least as high as a face alone suggests (suggestsAt). The
// face is the best of the tags'.
func (r personRows) match(file c.FileID, tags []c.TagID, recogniser string, suggestsAt float64) (api.PersonMatch, bool) {
	pm := api.PersonMatch{ID: int64(file)}
	in := func(ids []c.TagID) bool {
		return slices.ContainsFunc(ids, func(t c.TagID) bool { return slices.Contains(tags, t) })
	}
	pm.Tagged = in(r.confirmed[file])
	faces := classify.MatchedFaces(r.evidence[file], recogniser)
	var best classify.MatchedFace
	for _, t := range tags {
		if f, ok := faces[t]; ok && f.P > best.P {
			best = f
		}
	}
	switch {
	case best.P == 0:
	case in(r.suggested[file]), pm.Tagged && best.P >= suggestsAt:
		pm.Face, pm.Score, pm.Box = true, best.P, api.FaceBox(best.Box)
	}
	return pm, pm.Tagged || pm.Face
}
