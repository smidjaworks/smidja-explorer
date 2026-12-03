package app

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/conv"
	"reflib/internal/meaning"
	"reflib/internal/models"
	"reflib/internal/search"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// Search by a sentence (ADR 0059, board 73): like:"…" in the search line.
// The other terms and the scope narrow the files; the meaning sources
// order the best api.SentenceLimit of them, each with the model's own
// estimate that the sentence describes it.

// imageSpace is the image-space source: the embedder in its role, while it
// reads text in its image space and gives its calibration; false
// otherwise.
func (k *Core) imageSpace() (meaning.ImageSpace, bool) {
	if k.Models == nil || k.Held == nil {
		return meaning.ImageSpace{}, false
	}
	reg := k.Models.Registry()
	e, ok := reg.Embedder(c.KindImage)
	if !ok {
		return meaning.ImageSpace{}, false
	}
	scale := scaleOf(reg, e.Info().ID)
	if !meaning.ReadsText(e.Info(), scale) {
		return meaning.ImageSpace{}, false
	}
	return meaning.ImageSpace{Embedder: e, Scale: scale, Vectors: k.Held.Get, Remember: &k.sentences}, true
}

// descriptionsSource is the descriptions' source: the text model in its
// role and the descriptions' vectors held (ADR 0059 §4); false without
// them.
func (k *Core) descriptionsSource() (meaning.Descriptions, bool) {
	if k.Models == nil || k.TextHeld == nil {
		return meaning.Descriptions{}, false
	}
	reg := k.Models.Registry()
	role, ok := reg.TextEmbedder()
	if !ok || role.Pending || role.Embedder == nil {
		return meaning.Descriptions{}, false
	}
	src := meaning.Descriptions{
		Embedder: role.Embedder, Scale: scaleOf(reg, role.Info().ID),
		Vectors: k.TextHeld.Get, Remember: &k.sentences,
	}
	if p, ok := role.Embedder.(c.QueryPrefixer); ok {
		src.Prefix = p.QueryPrefix()
	}
	return src, true
}

// sentenceSource is a meaning source that says whether it reads a whole
// sentence, with the model and the vectors its counts are of.
type sentenceSource struct {
	meaning.Source
	fits    func(ctx context.Context, sentence string) bool
	model   string
	vectors func(ctx context.Context, model string) (*vectors.Loaded, error)
}

// meaningSources are the sources a sentence is searched with: the image
// space's, then the descriptions'; none when no model reads a sentence.
func (k *Core) meaningSources() []sentenceSource {
	var out []sentenceSource
	if src, ok := k.imageSpace(); ok {
		out = append(out, sentenceSource{src, src.Fits, src.Embedder.Info().ID, src.Vectors})
	}
	if src, ok := k.descriptionsSource(); ok {
		out = append(out, sentenceSource{src, src.Fits, src.Embedder.Info().ID, src.Vectors})
	}
	return out
}

// sentenceOf is the sentence a filter's text asks for; "" for none.
func sentenceOf(f api.Filter) string {
	if f.Semantic {
		return ""
	}
	return search.Parse(f.Text).Like
}

// applySentence says in the state what a sentence asks for and whether it
// can be searched: no model reads it, or it is longer than the model reads.
func (k *Core) applySentence(ctx context.Context, sentence string, st *api.SentenceState) {
	if sentence == "" {
		return
	}
	st.Asked = true
	srcs := k.meaningSources()
	if len(srcs) == 0 {
		st.Reason = api.ReasonNoEmbedder
		return
	}
	for _, src := range srcs {
		st.TooLong = st.TooLong || !src.fits(ctx, sentence)
		st.Sources = append(st.Sources, src.Name())
	}
}

// listedLike is the files a query matches that fit the sentence best, at
// most api.SentenceLimit, with each one's fit. With Best match first they
// are in the sentence's order, the view's keys breaking ties; otherwise in
// the view's order.
func (k *Core) listedLike(ctx context.Context, q c.Query, sentence string, st *api.SentenceState) (api.QueryResult, error) {
	srcs := k.meaningSources()
	if len(srcs) == 0 {
		return api.QueryResult{IDs: []int64{}, Times: []int64{}, Fit: []float64{}, FitBy: [][]api.SourceFit{}}, nil
	}
	best := len(q.Order) > 0 && q.Order[0].Key == c.SortMatch
	if best {
		q.Order = q.Order[1:]
	}
	all, err := k.listed(ctx, q)
	if err != nil {
		return api.QueryResult{}, err
	}
	pos := make(map[c.FileID]int, len(all.IDs))
	for i, id := range all.IDs {
		pos[c.FileID(id)] = i
	}
	keep := func(f c.FileID) bool { _, ok := pos[f]; return ok }
	if err := k.sentenceCounts(ctx, q, srcs, keep, st); err != nil {
		return api.QueryResult{}, err
	}
	sources := make([]meaning.Source, len(srcs))
	for i, src := range srcs {
		sources[i] = src.Source
	}
	found, err := meaning.Search(ctx, sources, sentence, keep, api.SentenceLimit)
	if err != nil {
		return api.QueryResult{}, err
	}
	sortByFit(found, pos, best)
	names := conv.Map(srcs, func(src sentenceSource) string { return src.Name() })
	return sentenceResult(all, pos, found, names), nil
}

// sentenceCounts puts in the state how many images the query allows and
// how many of them each source's model has read: the image similarity
// model's in Read, the text model's in Described (Read too without the
// first).
func (k *Core) sentenceCounts(ctx context.Context, q c.Query, srcs []sentenceSource, keep meaning.Scope, st *api.SentenceState) error {
	images := q
	images.Order = nil
	if images.Kinds = kindsWithin(q.Kinds, []c.MediaKind{c.KindImage}); len(images.Kinds) == 0 {
		return nil
	}
	in, err := k.Lib.QueryIDs(ctx, images)
	if err != nil {
		return err
	}
	st.Images = len(in)
	for i, src := range srcs {
		held, err := src.vectors(ctx, src.model)
		if err != nil {
			return err
		}
		n := readIn(held, keep)
		if src.Name() == api.FitCaption {
			st.Described = n
		}
		if i == 0 {
			st.Read = n
		}
	}
	return nil
}

// sortByFit orders the files found: by the sentence, ties by the view's
// order, or by the view's order alone.
func sortByFit(found []meaning.Fused, pos map[c.FileID]int, best bool) {
	slices.SortStableFunc(found, func(a, b meaning.Fused) int {
		if best {
			if by := cmp.Compare(b.Fused, a.Fused); by != 0 {
				return by
			}
		}
		return cmp.Compare(pos[a.File], pos[b.File])
	})
}

// sentenceResult is the files found as the UI gets them: their IDs, their
// dates when the view's first key is one, their fit, and each source's
// that found them, named as names gives the sources by their rankings.
func sentenceResult(all api.QueryResult, pos map[c.FileID]int, found []meaning.Fused, names []string) api.QueryResult {
	out := api.QueryResult{
		IDs: make([]int64, len(found)), Times: []int64{}, Fit: make([]float64, len(found)),
		FitBy: make([][]api.SourceFit, len(found)),
	}
	dated := len(all.Times) == len(all.IDs) && len(all.Times) > 0
	for i, f := range found {
		out.IDs[i], out.Fit[i] = int64(f.File), f.Estimate
		out.FitBy[i] = conv.Map(f.By, func(r meaning.Ranked) api.SourceFit {
			return api.SourceFit{Source: names[r.Ranking], Estimate: r.Score}
		})
		if dated {
			out.Times = append(out.Times, all.Times[pos[f.File]])
		}
	}
	return out
}

// shownOnly is the query kept to the files a sentence shows, the best
// api.SentenceLimit, so the counts beside them match the grid (ADR 0059
// §5); the query as it is without a sentence. none says the sentence shows
// no file.
func (k *Core) shownOnly(ctx context.Context, f api.Filter, q c.Query) (out c.Query, none bool, err error) {
	sentence := sentenceOf(f)
	if sentence == "" {
		return q, false, nil
	}
	var st api.SentenceState
	shown, err := k.listedLike(ctx, q, sentence, &st)
	if err != nil || len(shown.IDs) == 0 {
		return q, true, err
	}
	q.Only = make([]c.FileID, len(shown.IDs))
	for i, id := range shown.IDs {
		q.Only[i] = c.FileID(id)
	}
	return q, false, nil
}

// scaleOf is a model's calibrated scale as the classifier reads it.
func scaleOf(reg *models.Registry, model string) classify.Scale {
	s := reg.Scale(model)
	return classify.Scale{Logit: s.Logit, Bias: s.Bias}
}
