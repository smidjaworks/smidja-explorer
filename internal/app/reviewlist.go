package app

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/conv"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The review list's find, kind, site, "found from" and sort (board 50).
// The site and the source are filters of the store, in SQL; the find, the
// kind and the sort are done here over every group of the kind, read in
// one call: a kind has some thousands of groups at most (9,000 new names),
// and the find needs the tags' other names and the series proposed, which
// only Go has.

// foundFrom are the producers each "found from" code of a source without
// a model stands for.
var foundFrom = map[string][]string{
	api.FromSidecar:  {c.ProducerSidecar},
	api.FromKeyword:  {c.ProducerMetadata},
	api.FromFilename: {c.ProducerFilename},
	api.FromDownload: {c.ProducerOrigin, c.ProducerSourcePost},
	api.FromTagger:   {c.ProducerTagger},
	// the pictures' descriptions matched against the tags (board 111)
	api.FromCaptionMatch: {c.ProducerCaptionMatch},
	// a person's face (ADR 0065 §7)
	api.FromFace: {c.ProducerFaceMatch},
}

// modelFrom are the producers the codes of one model's "found from" start
// with: a tagger, and the description model's two ways (board 92).
var modelFrom = map[string]string{
	api.FromTaggerModel:   c.ProducerTagger,
	api.FromMatcherModel:  c.ProducerMatcher,
	api.FromResolverModel: c.ProducerResolver,
}

// The classifier's rules behind "description" and "your examples".
var (
	descriptionRules = classify.WordKinds
	exampleRules     = classify.ExampleKinds
)

// reviewFilter is the store's part of a query.
func reviewFilter(k c.ReviewKind, q api.ReviewQuery, nsfw c.NsfwChoice) c.ReviewFilter {
	f := c.ReviewFilter{FromSites: q.FromSites && k == c.ReviewUnresolved, Nsfw: nsfw}
	f.From, f.Models, f.Rules = fromFilter(q.From)
	if k != c.ReviewSuggested {
		f.Site = q.Site
	}
	return f
}

// fromFilter is what a "found from" code keeps: the producers, and for
// one tagger its model, for description or your examples their rules
// (board 60). An unknown code keeps everything.
func fromFilter(from string) ([]string, []string, []c.RuleKind) {
	for prefix, producer := range modelFrom {
		if model, ok := strings.CutPrefix(from, prefix); ok && model != "" {
			return []string{producer}, []string{model}, nil
		}
	}
	switch from {
	case api.FromDescription:
		return []string{c.ProducerClassifier}, nil, descriptionRules
	case api.FromExamples:
		return []string{c.ProducerClassifier}, nil, exampleRules
	}
	return foundFrom[from], nil, nil
}

// sortsHere says whether the query needs every group read: a find, a kind
// or a sort.
func sortsHere(q api.ReviewQuery) bool {
	return strings.TrimSpace(q.Find) != "" || q.Type != "" || q.Sort != ""
}

// reviewGroups is a page of the groups the query keeps, in its order, and
// how many it keeps.
func (s *ReviewService) reviewGroups(ctx context.Context, k c.ReviewKind, q api.ReviewQuery, offset, limit int) ([]c.ReviewGroup, int, error) {
	f := reviewFilter(k, q, s.core.Nsfw())
	if !sortsHere(q) {
		return s.core.Lib.ReviewGroups(ctx, k, f, offset, limit)
	}
	all, _, err := s.core.Lib.ReviewGroups(ctx, k, f, 0, -1)
	if err != nil {
		return nil, 0, err
	}
	named, err := s.core.groupNames(ctx, k)
	if err != nil {
		return nil, 0, err
	}
	all = filterGroups(all, q, named)
	sortGroups(all, k, q, named)
	return conv.Window(all, offset, limit), len(all), nil
}

// groupNamer gives the names a group is found by, folded, the first the
// one it is sorted by.
type groupNamer func(g c.ReviewGroup) []string

// groupNames reads what the find matches: the tags' names and other
// names, or a new name and the series proposed with it.
func (k *Core) groupNames(ctx context.Context, kind c.ReviewKind) (groupNamer, error) {
	if kind == c.ReviewUnresolved {
		series := k.seriesProposer()
		return func(g c.ReviewGroup) []string {
			return append([]string{tagkey.Fold(cmp.Or(g.Name, g.Key)), g.Key}, conv.Map(series(g.Key), tagkey.Fold)...)
		}, nil
	}
	vocab, err := k.Vocabulary(ctx)
	if err != nil {
		return nil, err
	}
	aliases, err := k.Lib.Aliases(ctx)
	if err != nil {
		return nil, err
	}
	other := map[c.TagID][]string{}
	for _, a := range aliases {
		other[a.Tag] = append(other[a.Tag], a.Text)
	}
	return func(g c.ReviewGroup) []string {
		var out []string
		for _, id := range c.ReviewKeyTags(g.Key) {
			out = append(out, tagkey.Fold(vocab[id].Name))
			out = append(out, other[id]...)
		}
		return append(out, tagkey.Fold(g.Name))
	}, nil
}

// filterGroups keeps the groups of the query's kind of tag with a name
// that holds the find text.
func filterGroups(groups []c.ReviewGroup, q api.ReviewQuery, named groupNamer) []c.ReviewGroup {
	find := tagkey.Fold(strings.TrimSpace(q.Find))
	return slices.DeleteFunc(groups, func(g c.ReviewGroup) bool {
		if q.Type != "" && string(g.Type) != q.Type {
			return true
		}
		return find != "" && !slices.ContainsFunc(named(g), func(n string) bool { return strings.Contains(n, find) })
	})
}

// sortGroups orders the groups by the query's key, ties by name; the
// kinds of tag first in the kind order, but for new names.
func sortGroups(groups []c.ReviewGroup, k c.ReviewKind, q api.ReviewQuery, named groupNamer) {
	name := func(g c.ReviewGroup) string { return named(g)[0] }
	slices.SortStableFunc(groups, func(a, b c.ReviewGroup) int {
		if k != c.ReviewUnresolved {
			if d := cmp.Compare(kindRank(a.Type), kindRank(b.Type)); d != 0 {
				return d
			}
		}
		d := byReviewKey(q.Sort, a, b, name)
		if q.Desc {
			d = -d
		}
		return cmp.Or(d, strings.Compare(name(a), name(b)), strings.Compare(a.Key, b.Key))
	})
}

// byReviewKey compares two groups by one sort key; 0 for "" (ties fall
// to the name).
func byReviewKey(key string, a, b c.ReviewGroup, name func(c.ReviewGroup) string) int {
	switch key {
	case api.ReviewSortName:
		return strings.Compare(name(a), name(b))
	case api.ReviewSortType:
		return cmp.Compare(kindRank(a.Type), kindRank(b.Type))
	case api.ReviewSortScore:
		return cmp.Compare(a.Score, b.Score)
	case api.ReviewSortFiles:
		return cmp.Compare(a.Files, b.Files)
	case api.ReviewSortSite:
		return strings.Compare(siteName(a.Site), siteName(b.Site))
	}
	return 0
}

// kindRank is where a kind comes in the kind order; an unknown one last.
func kindRank(t c.TagType) int {
	at := slices.Index(c.TagKinds, t)
	if at < 0 {
		return len(c.TagKinds)
	}
	return at
}
