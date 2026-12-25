package app

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"

	"reflib/internal/app/feature/palettes"
	"reflib/internal/conv"
	"reflib/internal/mcp"

	c "reflib/internal/contracts"
)

// The ways find_similar finds files.
const (
	similarByLook    = "look"
	similarByPalette = "palette"
	similarByLayout  = "layout"
)

// Similar is the files most like a file, by look, by palette or by layout,
// in what the assistant may see.
func (a *Assistant) Similar(ctx context.Context, args mcp.SimilarArgs) (mcp.SimilarAnswer, error) {
	by := args.By
	if by == "" {
		by = similarByLook
	}
	find, ok := map[string]similarFind{similarByLook: a.byLook, similarByPalette: a.byPalette, similarByLayout: a.byLayout}[by]
	if !ok {
		return mcp.SimilarAnswer{}, &mcp.Error{Code: mcp.CodeInvalid, Message: "by is look, palette or layout", Name: by}
	}
	s, err := a.scope(ctx)
	if err != nil {
		return mcp.SimilarAnswer{}, err
	}
	ref, err := a.fileOf(ctx, s, args.File)
	if err != nil {
		return mcp.SimilarAnswer{}, err
	}
	_, limit := a.page(0, cmp.Or(max(args.Limit, 0), mcp.PageDefault))
	order, likeness, err := find(ctx, s, c.FileID(ref.Ref), limit)
	if err != nil {
		return mcp.SimilarAnswer{}, err
	}
	return a.similarAnswer(ctx, s, by, order, likeness)
}

// similarAnswer names the files found, each checked again, with how alike.
func (a *Assistant) similarAnswer(ctx context.Context, s *assistantScope, by string, order []c.FileID, likeness map[c.FileID]float64) (mcp.SimilarAnswer, error) {
	refs, err := s.refs(ctx, order)
	if err != nil {
		return mcp.SimilarAnswer{}, err
	}
	out := mcp.SimilarAnswer{By: by, Files: []mcp.SimilarFile{}}
	for _, r := range refs {
		out.Files = append(out.Files, mcp.SimilarFile{File: r, Likeness: share(likeness[c.FileID(r.Ref)])})
	}
	return out, nil
}

// similarFind finds the files most like one, with how alike.
type similarFind func(ctx context.Context, s *assistantScope, id c.FileID, limit int) ([]c.FileID, map[c.FileID]float64, error)

// byLayout is the files whose layouts are nearest the file's.
func (a *Assistant) byLayout(ctx context.Context, s *assistantScope, id c.FileID, limit int) ([]c.FileID, map[c.FileID]float64, error) {
	if a.k.Vectors == nil {
		return nil, nil, mcp.Fail(mcp.CodeUnavailable, "no layout is read yet")
	}
	keep, _, err := a.k.KeepIn(ctx, s.base, []c.FileID{id})
	if err != nil {
		return nil, nil, err
	}
	hits, _, err := a.k.Lookalikes.LayoutHits(ctx, []c.FileID{id}, limit, keep)
	if err != nil {
		return nil, nil, err
	}
	return hitsOrder(hits)
}

// hitsOrder is hits in their order, with how alike each is.
func hitsOrder(hits []c.Hit) ([]c.FileID, map[c.FileID]float64, error) {
	like := map[c.FileID]float64{}
	order := make([]c.FileID, 0, len(hits))
	for _, h := range hits {
		order, like[h.File] = append(order, h.File), max(0, float64(h.Similarity))
	}
	return order, like, nil
}

// byLook is the files whose image vectors are nearest the file's.
func (a *Assistant) byLook(ctx context.Context, s *assistantScope, id c.FileID, limit int) ([]c.FileID, map[c.FileID]float64, error) {
	model, err := a.k.EmbedderOrFail(ctx)
	if err != nil {
		return nil, nil, err
	}
	query, err := a.k.SimilarQuery(ctx, model, []c.FileID{id})
	if err != nil {
		return nil, nil, err
	}
	keep, _, err := a.k.KeepIn(ctx, s.base, []c.FileID{id})
	if err != nil {
		return nil, nil, err
	}
	held, err := a.k.Held.Get(ctx, model)
	if err != nil {
		return nil, nil, err
	}
	hits, err := held.Similar(ctx, query, limit, keep)
	if err != nil {
		return nil, nil, err
	}
	return hitsOrder(hits)
}

// byPalette is the files whose palette is nearest the file's.
func (a *Assistant) byPalette(ctx context.Context, s *assistantScope, id c.FileID, limit int) ([]c.FileID, map[c.FileID]float64, error) {
	p, made, err := palettes.PaletteOf(ctx, a.k.Base, id)
	if err != nil {
		return nil, nil, err
	}
	if !made {
		return nil, nil, mcp.Fail(mcp.CodeUnavailable, "this file's palette is not read yet")
	}
	hits, err := a.k.Lib.PalettesLike(ctx, p, s.base, limit+1)
	if err != nil {
		return nil, nil, err
	}
	like := map[c.FileID]float64{}
	order := []c.FileID{}
	for _, h := range hits {
		if h.File != id && len(order) < limit {
			order, like[h.File] = append(order, h.File), 1-float64(min(h.Distance, 1000))/1000
		}
	}
	return order, like, nil
}

// Suggestions lists the pending suggestions, of one tag or on the files
// of a search line, a page at a time.
func (a *Assistant) Suggestions(ctx context.Context, args mcp.SuggestionArgs) (mcp.SuggestionPage, error) {
	empty := mcp.SuggestionPage{Suggestions: []mcp.Suggestion{}}
	s, err := a.scope(ctx)
	if err != nil {
		return empty, err
	}
	q, unknown, found, err := a.searched(ctx, s, args.Query)
	if err != nil || !found {
		empty.Unknown = unknown
		return empty, err
	}
	v, err := a.vocabIn(ctx, s, s.base)
	if err != nil {
		return empty, err
	}
	pairs, err := a.pending(ctx, q, v, args.Tag)
	if err != nil {
		return empty, err
	}
	offset, limit := a.page(args.Offset, args.Limit)
	out, err := a.suggestionsOf(ctx, s, v, conv.Window(pairs, offset, limit))
	return mcp.SuggestionPage{Total: len(pairs), Offset: offset, Suggestions: out}, err
}

// pendingPair is one suggested tag on one file.
type pendingPair struct {
	file c.FileID
	tag  c.TagID
}

// pending is every suggestion on the files of q, of one tag when one is
// named, in the files' order.
func (a *Assistant) pending(ctx context.Context, q c.Query, v vocabView, tagName string) ([]pendingPair, error) {
	var only c.TagID
	if tagName != "" {
		id, err := v.named(tagName)
		if err != nil {
			return nil, err
		}
		only, q.SuggestedTags = id, []c.TagID{id}
	} else {
		q.NeedsReview = true
	}
	files, err := a.k.Lib.QueryIDs(ctx, q)
	if err != nil {
		return nil, err
	}
	sugg, err := a.k.Lib.SuggestedTagsOf(ctx, files)
	if err != nil {
		return nil, err
	}
	out := []pendingPair{}
	for _, f := range files {
		for _, t := range slices.Sorted(slices.Values(sugg[f])) {
			if _, shown := v.byID[t]; shown && (only == 0 || t == only) {
				out = append(out, pendingPair{f, t})
			}
		}
	}
	return out, nil
}

// suggestionsOf are a page of suggestions with their files and confidence.
func (a *Assistant) suggestionsOf(ctx context.Context, s *assistantScope, v vocabView, pairs []pendingPair) ([]mcp.Suggestion, error) {
	files := conv.Distinct(conv.Map(pairs, func(p pendingPair) c.FileID { return p.file }))
	refs, err := s.refs(ctx, files)
	if err != nil {
		return nil, err
	}
	byFile := keyed(refs, func(r mcp.FileRef) c.FileID { return c.FileID(r.Ref) })
	confidence := map[pendingPair]float64{}
	for _, f := range files {
		as, err := a.k.Lib.Assignments(ctx, f)
		if err != nil {
			return nil, err
		}
		for _, x := range as {
			confidence[pendingPair{f, x.Tag}] = share(float64(x.Confidence))
		}
	}
	out := []mcp.Suggestion{}
	for _, p := range pairs {
		if ref, ok := byFile[p.file]; ok {
			t := v.byID[p.tag]
			out = append(out, mcp.Suggestion{File: ref, Tag: t.Name, Kind: string(t.Type), Confidence: confidence[p]})
		}
	}
	return out, nil
}

// The most files one write takes.
const writeMax = mcp.PageMax

// writeScope is the files and tags a write names, each one there for
// the assistant; an unknown tag is refused with the closest names.
func (a *Assistant) writeScope(ctx context.Context, names, tagNames []string) ([]int64, []int64, []string, error) {
	if !a.owner && len(names) > writeMax {
		return nil, nil, nil, mcp.Fail(mcp.CodeInvalid, "at most 100 files at a time")
	}
	s, err := a.scope(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	files, err := s.filesNamed(ctx, names)
	if err != nil {
		return nil, nil, nil, err
	}
	v, err := a.vocabIn(ctx, s, s.base)
	if err != nil {
		return nil, nil, nil, err
	}
	var tags []int64
	var shown []string
	for _, name := range tagNames {
		id, err := v.named(name)
		if err != nil {
			return nil, nil, nil, err
		}
		tags, shown = append(tags, int64(id)), append(shown, v.byID[id].Name)
	}
	if len(tags) == 0 {
		return nil, nil, nil, mcp.Fail(mcp.CodeInvalid, "no tags named")
	}
	return files, tags, shown, nil
}

// write runs a write of tags on files and says what it did. touches says
// whether it changes a file that has one of the tags confirmed, or
// suggested; it is asked before the write.
func (a *Assistant) write(ctx context.Context, names, tagNames []string, touches func(confirmed, suggested bool) bool, do func(files, tags []int64) error) (mcp.WriteAnswer, error) {
	files, tags, shown, err := a.writeScope(ctx, names, tagNames)
	if err != nil {
		return mcp.WriteAnswer{}, err
	}
	ids := conv.Typed[c.FileID](files)
	confirmed, err := a.k.Lib.TagsOf(ctx, ids)
	if err != nil {
		return mcp.WriteAnswer{}, err
	}
	suggested, err := a.k.Lib.SuggestedTagsOf(ctx, ids)
	if err != nil {
		return mcp.WriteAnswer{}, err
	}
	changed := 0
	for _, f := range ids {
		if slices.ContainsFunc(conv.Typed[c.TagID](tags), func(t c.TagID) bool {
			return touches(slices.Contains(confirmed[f], t), slices.Contains(suggested[f], t))
		}) {
			changed++
		}
	}
	if err := do(files, tags); err != nil {
		return mcp.WriteAnswer{}, err
	}
	return mcp.WriteAnswer{Files: len(files), Tags: conv.Distinct(shown), Changed: changed}, nil
}

// What a write changes: a file without the tag, one with it, and one with
// it or its suggestion.
func lacksTag(confirmed, _ bool) bool              { return !confirmed }
func hasTag(confirmed, _ bool) bool                { return confirmed }
func hasOrSuggests(confirmed, suggested bool) bool { return confirmed || suggested }

// AddTags puts tags the library has on files, as one step naming the
// client.
func (a *Assistant) AddTags(ctx context.Context, args mcp.TagWriteArgs) (mcp.WriteAnswer, error) {
	return a.write(ctx, args.Files, args.Tags, lacksTag, func(files, tags []int64) error {
		return a.k.addTags(ctx, files, tags)
	})
}

// RemoveTags takes confirmed tags off files, as one step naming the
// client.
func (a *Assistant) RemoveTags(ctx context.Context, args mcp.TagWriteArgs) (mcp.WriteAnswer, error) {
	return a.write(ctx, args.Files, args.Tags, hasTag, func(files, tags []int64) error {
		return a.k.takeOff(ctx, files, tags)
	})
}

// AnswerSuggestions accepts or rejects a suggested tag on files, as one
// step naming the client.
func (a *Assistant) AnswerSuggestions(ctx context.Context, args mcp.AnswerArgs) (mcp.WriteAnswer, error) {
	touches := hasOrSuggests
	if args.Accept {
		touches = lacksTag
	}
	return a.write(ctx, args.Files, []string{args.Tag}, touches, func(files, tags []int64) error {
		return a.k.settleSuggestion(ctx, files, tags[0], args.Accept)
	})
}

// RequestDescription puts files first in the description model's line,
// while one is in use.
func (a *Assistant) RequestDescription(ctx context.Context, args mcp.DescribeArgs) (mcp.DescribeAnswer, error) {
	if !a.owner && len(args.Files) > writeMax {
		return mcp.DescribeAnswer{}, mcp.Fail(mcp.CodeInvalid, "at most 100 files at a time")
	}
	s, err := a.scope(ctx)
	if err != nil {
		return mcp.DescribeAnswer{}, err
	}
	files, err := s.filesNamed(ctx, args.Files)
	if err != nil {
		return mcp.DescribeAnswer{}, err
	}
	if a.k.Describe == nil {
		return mcp.DescribeAnswer{}, mcp.Fail(mcp.CodeUnavailable, "no description model is in use")
	}
	n, err := a.k.Describe.Now(ctx, conv.Typed[c.FileID](files))
	if errors.Is(err, errNoCaptioner) {
		return mcp.DescribeAnswer{}, mcp.Fail(mcp.CodeUnavailable, "no description model is in use")
	}
	return mcp.DescribeAnswer{Queued: n}, err
}

// ProducerMCP is the sent list's producer of what an assistant was sent.
const ProducerMCP = "mcp"

// RecordSent notes in each file's sent list what an answer sent of it.
func (a *Assistant) RecordSent(ctx context.Context, client string, files []int64, what []string) error {
	rows := make([]c.SentRecord, 0, len(files))
	for _, f := range conv.Distinct(files) {
		rows = append(rows, c.SentRecord{File: c.FileID(f), Producer: ProducerMCP, Host: client, What: strings.Join(what, ",")})
	}
	return a.k.Lib.RecordSents(context.WithoutCancel(ctx), rows)
}
