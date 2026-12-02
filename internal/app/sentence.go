package app

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/meaning"
	"reflib/internal/search"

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
	s := reg.Scale(e.Info().ID)
	scale := classify.Scale{Logit: s.Logit, Bias: s.Bias}
	if !meaning.ReadsText(e.Info(), scale) {
		return meaning.ImageSpace{}, false
	}
	return meaning.ImageSpace{Embedder: e, Scale: scale, Vectors: k.Held.Get, Remember: &k.sentences}, true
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
func (k *Core) applySentence(sentence string, st *api.SentenceState) {
	if sentence == "" {
		return
	}
	st.Asked = true
	src, ok := k.imageSpace()
	if !ok {
		st.Reason = api.ReasonNoEmbedder
		return
	}
	st.TooLong = !src.Fits(sentence)
}

// listedLike is the files a query matches that fit the sentence best, at
// most api.SentenceLimit, with each one's fit. With Best match first they
// are in the sentence's order, the view's keys breaking ties; otherwise in
// the view's order.
func (k *Core) listedLike(ctx context.Context, q c.Query, sentence string, st *api.SentenceState) (api.QueryResult, error) {
	src, ok := k.imageSpace()
	if !ok {
		return api.QueryResult{IDs: []int64{}, Times: []int64{}, Fit: []float64{}}, nil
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
	if err := k.sentenceCounts(ctx, q, src, keep, st); err != nil {
		return api.QueryResult{}, err
	}
	found, err := meaning.Search(ctx, []meaning.Source{src}, sentence, keep, api.SentenceLimit)
	if err != nil {
		return api.QueryResult{}, err
	}
	sortByFit(found, pos, best)
	return sentenceResult(all, pos, found), nil
}

// sentenceCounts puts in the state how many images the query allows and
// how many of them the model has read.
func (k *Core) sentenceCounts(ctx context.Context, q c.Query, src meaning.ImageSpace, keep meaning.Scope, st *api.SentenceState) error {
	images := q
	images.Order = nil
	if images.Kinds = kindsWithin(q.Kinds, []c.MediaKind{c.KindImage}); len(images.Kinds) == 0 {
		return nil
	}
	in, err := k.Lib.QueryIDs(ctx, images)
	if err != nil {
		return err
	}
	held, err := src.Vectors(ctx, src.Embedder.Info().ID)
	if err != nil {
		return err
	}
	st.Images, st.Read = len(in), readIn(held, keep)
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
// dates when the view's first key is one, and their fit.
func sentenceResult(all api.QueryResult, pos map[c.FileID]int, found []meaning.Fused) api.QueryResult {
	out := api.QueryResult{IDs: make([]int64, len(found)), Times: []int64{}, Fit: make([]float64, len(found))}
	dated := len(all.Times) == len(all.IDs) && len(all.Times) > 0
	for i, f := range found {
		out.IDs[i], out.Fit[i] = int64(f.File), f.Estimate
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
