package app

import (
	"context"
	"errors"
	"maps"
	"math"
	"slices"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/conv"
	"reflib/internal/merge"

	c "reflib/internal/contracts"
)

// How each tag is scored (board 38) and "Find images for this tag" (board
// 27), as the tag manager calls them.

// What "Find images for this tag" ranked by (api.TagMatches.From).
const (
	matchFromExamples    = "examples"
	matchFromDescription = "description"
	matchFromFaces       = "faces"
)

// How many files "Find images for this tag" returns.
const (
	tagMatchLimit = 200
	tagMatchMax   = 1000
)

// dueAtMost is how many due tags Scoring reads: more than any library has.
const dueAtMost = 1 << 20

func errTagNotDescribed(tag c.TagID) error {
	return fail(api.APIUnavailable, api.ReasonTagNotDescribed,
		"The tag has no description and too few examples", map[string]string{api.ValueTag: strconv.FormatInt(int64(tag), 10)})
}

// Scoring says how each tag is scored by the classifier of the embedding
// model in use.
func (s *TagService) Scoring() (api.TagScoringState, error) {
	ctx := context.Background()
	out := api.TagScoringState{MinExamples: classify.MinPositives, Tags: []api.TagScoring{}}
	due, err := s.core.Lib.ClassifierDue(ctx, dueAtMost)
	if err != nil {
		return out, storeError(err, errNotBuilt())
	}
	marked := map[c.TagID]bool{}
	for _, d := range due {
		marked[d.Tag] = true
	}
	if out.Faces, err = s.core.faceScoring(ctx, marked); err != nil {
		return out, storeError(err, errNotBuilt())
	}
	model, err := s.core.Embedder(ctx)
	if err != nil || model == "" {
		return out, storeError(err, errNotBuilt())
	}
	out.Embedder = model
	rules, err := s.core.Lib.ClassifierRules(ctx, model)
	if err != nil {
		return out, storeError(err, errNotBuilt())
	}
	for _, r := range rules {
		out.Tags = append(out.Tags, tagScoring(r, marked[r.Tag]))
		delete(marked, r.Tag)
	}
	for tag := range marked { // due before a first rule
		out.Tags = append(out.Tags, api.TagScoring{Tag: int64(tag), Due: true})
	}
	return out, nil
}

// tagScoring is a rule as the tag manager shows it.
func tagScoring(r c.ClassifierRule, due bool) api.TagScoring {
	return api.TagScoring{
		Tag: int64(r.Tag), Rule: string(r.Kind), Positives: r.Positives, Negatives: r.Negatives,
		FittedMs: ms(r.FittedAt), SuggestsAt: suggestsAt(r.Kind), Due: due,
	}
}

// suggestsAt is the score from which a rule of the kind suggests its tag
// on its own: the merge's floor over the kind's trust, 1 when it never
// does (a description alone is at most "Not sure").
func suggestsAt(kind c.RuleKind) float64 {
	return min(1, merge.DefaultRules().Suggest/classify.Trust(kind))
}

// FindImages ranks the library's images for a tag (rankTag), without the
// files where it is confirmed or rejected.
func (s *TagService) FindImages(ctx context.Context, tag int64, limit int) (api.TagMatches, error) {
	if s.core.Classifier == nil {
		return api.TagMatches{}, errEmbedderNotInUse()
	}
	limit = pageLimit(limit, tagMatchLimit, tagMatchMax)
	answered, err := s.core.answeredFiles(ctx, c.TagID(tag))
	if err != nil {
		return api.TagMatches{}, storeError(err, errTagUnknown())
	}
	ranked, err := s.core.Classifier.rankTag(ctx, c.TagID(tag), limit+len(answered))
	if err != nil {
		return api.TagMatches{}, tagMatchError(err, c.TagID(tag))
	}
	return s.core.tagMatches(ctx, ranked, answered, limit)
}

// tagMatchError is what the UI is told of a failed ranking.
func tagMatchError(err error, tag c.TagID) error {
	switch {
	case errors.Is(err, errNoEmbedder):
		return errEmbedderNotInUse()
	case errors.Is(err, errNoDescription):
		return errTagNotDescribed(tag)
	}
	return storeError(err, errTagUnknown())
}

// answeredFiles are the files a tag's matches leave out: those where it is
// confirmed or rejected, and those hidden now.
func (k *Core) answeredFiles(ctx context.Context, tag c.TagID) (map[c.FileID]bool, error) {
	files, err := k.Lib.QueryIDs(ctx, c.Query{
		AllTags: []c.TagID{tag}, TagStates: []c.TagState{c.TagConfirmed, c.TagRejected}, ShowHidden: true,
	})
	out := make(map[c.FileID]bool, len(files))
	for _, f := range files {
		out[f] = true
	}
	if err != nil {
		return out, err
	}
	return k.WithHidden(ctx, out)
}

// tagMatches are the rows of the matches not answered, at most limit, with
// how much of the library the model has read, or the face models have.
func (k *Core) tagMatches(ctx context.Context, ranked tagRanking, answered map[c.FileID]bool, limit int) (api.TagMatches, error) {
	score := map[c.FileID]float64{}
	var ids []c.FileID
	for _, m := range ranked.matches {
		if !answered[m.File] && len(ids) < limit {
			ids = append(ids, m.File)
			score[m.File] = math.Max(0, math.Min(1, m.Cosine))
		}
	}
	rows, similarity, err := rowsWith(ctx, k, ids, score)
	if err != nil {
		return api.TagMatches{}, err
	}
	out := api.TagMatches{Files: rows, Similarity: similarity, From: ranked.from, Faces: []api.FaceBox{}}
	if ranked.from == matchFromFaces {
		out.Faces = conv.Map(rows, func(r api.FileRow) api.FaceBox { return api.FaceBox(ranked.boxes[c.FileID(r.ID)]) })
		out.Looking, err = k.photosLeftForFaces(ctx)
	} else {
		out.Embedded, out.Images, err = k.embeddedShare(ctx)
	}
	return out, storeError(err, errNotBuilt())
}

// embeddedShare is how many library images the model in use has read, of
// how many there are.
func (k *Core) embeddedShare(ctx context.Context) (embedded, images int, err error) {
	model, err := k.Embedder(ctx)
	if err != nil || model == "" {
		return 0, 0, err
	}
	if embedded, err = k.Lib.CountMarkers(ctx, model); err != nil {
		return 0, 0, err
	}
	images, err = k.Lib.CountQuery(ctx, c.Query{WholeLibrary: true, Kinds: []c.MediaKind{c.KindImage}, ShowHidden: k.ShowsHidden()})
	return embedded, images, err
}

// tagRanking is the images ranked for a tag, best first, and what by; for
// one ranked by faces, the box of each picture's face that matched.
type tagRanking struct {
	matches []classify.Match
	from    string
	boxes   map[c.FileID]c.FaceBox
}

// rankTag ranks the images for a tag, the n best: a person recognised by
// face by the faces in them, once the tag has a rule on faces (ADR 0065
// §7); any other tag, and a person before that, by the whole picture
// (RankForTag).
func (k *Classifier) rankTag(ctx context.Context, tag c.TagID, n int) (tagRanking, error) {
	if _, ok := k.Model(); !ok {
		return tagRanking{}, errNoEmbedder
	}
	if ranked, ok, err := k.Faces.rank(ctx, tag, n); ok || err != nil {
		return ranked, err
	}
	matches, from, err := k.RankForTag(ctx, tag, n)
	return tagRanking{matches: matches, from: from}, err
}

// RankForTag ranks the vectors held for a tag, best first: by its rule
// when it has one fitted on examples or its description (a medium by its
// share among the media's rules), else by its description's cosine. from says which: matchFromExamples or
// matchFromDescription.
func (k *Classifier) RankForTag(ctx context.Context, tag c.TagID, n int) ([]classify.Match, string, error) {
	m, ok := k.Model()
	if !ok {
		return nil, "", errNoEmbedder
	}
	model := m.Embedder.Info().ID
	tags, err := k.tagIndex(ctx)
	if err != nil {
		return nil, "", err
	}
	rules, err := k.rulesByTag(ctx, model, tags)
	if err != nil {
		return nil, "", err
	}
	rule, ok := rules[tag]
	if !ok {
		found, err := k.FindForTag(ctx, tag, n)
		return found, matchFromDescription, err
	}
	loaded, err := k.loader.Get(ctx, model)
	if err != nil {
		return nil, "", err
	}
	held := classify.Held(loaded)
	if tags[tag].Type != c.TagMedium {
		found, err := classify.RankRule(ctx, held, rule, n)
		return found, ruleSource(rule.Kind), err
	}
	found, err := classify.RankShare(ctx, held, mediaSet(rules, tags), tag, n)
	return found, ruleSource(rule.Kind), err
}

// mediaSet is the media's rules scored together: a medium's probability is
// its share of their softmax (ADR 0047 §8).
func mediaSet(rules map[c.TagID]c.ClassifierRule, tags map[c.TagID]c.Tag) classify.Set {
	var media []c.ClassifierRule
	for _, id := range slices.Sorted(maps.Keys(rules)) {
		if tags[id].Type == c.TagMedium {
			media = append(media, rules[id])
		}
	}
	return classify.NewSet(media, mediumOf(tags))
}

// ruleSource is what a rule of the kind ranks by.
func ruleSource(kind c.RuleKind) string {
	if slices.Contains(classify.WordKinds, kind) {
		return matchFromDescription
	}
	return matchFromExamples
}
