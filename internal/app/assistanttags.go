package app

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/feature/outside"
	"reflib/internal/conv"
	"reflib/internal/mcp"
	"reflib/internal/search"
	"reflib/internal/shape"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// relatedShown is how many tags get_tag names as often on the same files.
const relatedShown = 10

// closestShown is how many near names a refused tag name comes with.
const closestShown = 5

// vocabView is the tags an assistant may see, with their other names and
// their uses over the files it may see.
type vocabView struct {
	tags    []c.Tag
	byID    map[c.TagID]c.Tag
	aliases map[c.TagID][]c.Alias
	uses    map[c.TagID]c.TagUse
}

// vocabIn is the tags that may be named, with their uses over the files
// of q.
func (a *Assistant) vocabIn(ctx context.Context, s *assistantScope, q c.Query) (vocabView, error) {
	tags, err := a.k.Lib.Tags(ctx, "")
	if err != nil {
		return vocabView{}, err
	}
	aliases, err := a.k.Lib.Aliases(ctx)
	if err != nil {
		return vocabView{}, err
	}
	uses, err := a.k.Lib.CountTagUsesIn(ctx, q)
	if err != nil {
		return vocabView{}, err
	}
	tags = slices.DeleteFunc(tags, func(t c.Tag) bool { return !s.tagShown(t.ID) })
	byID := keyed(tags, func(t c.Tag) c.TagID { return t.ID })
	return vocabView{tags: tags, byID: byID, aliases: aliasesByTag(aliases), uses: uses}, nil
}

// info is one tag as the lists give it.
func (v vocabView) info(t c.Tag) mcp.TagInfo {
	return mcp.TagInfo{
		Name: t.Name, Kind: string(t.Type), Description: t.Description, Uses: v.uses[t.ID].Confirmed,
		Aliases: conv.Map(v.aliases[t.ID], func(a c.Alias) string { return a.Text }),
	}
}

// Tags lists the vocabulary, the most used first.
func (a *Assistant) Tags(ctx context.Context, args mcp.ListTagsArgs) (mcp.TagPage, error) {
	s, err := a.scope(ctx)
	if err != nil {
		return mcp.TagPage{}, err
	}
	q, unknown, found, err := a.searched(ctx, s, args.Query)
	if err != nil || !found {
		return mcp.TagPage{Tags: []mcp.TagInfo{}, Unknown: unknown}, err
	}
	v, err := a.vocabIn(ctx, s, q)
	if err != nil {
		return mcp.TagPage{}, err
	}
	picked := slices.DeleteFunc(slices.Clone(v.tags), func(t c.Tag) bool { return !v.picks(t, args) })
	slices.SortFunc(picked, func(x, y c.Tag) int {
		return cmp.Or(cmp.Compare(v.uses[y.ID].Confirmed, v.uses[x.ID].Confirmed), strings.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name)))
	})
	offset, limit := a.page(args.Offset, args.Limit)
	return mcp.TagPage{Total: len(picked), Offset: offset, Tags: conv.Map(conv.Window(picked, offset, limit), v.info)}, nil
}

// picks says a tag is one list_tags asks for.
func (v vocabView) picks(t c.Tag, args mcp.ListTagsArgs) bool {
	switch {
	case args.Kind != "" && string(t.Type) != args.Kind:
		return false
	case args.Query != "" && v.uses[t.ID].Confirmed == 0:
		return false
	case args.Prefix == "":
		return true
	}
	prefix := tagkey.Alias(args.Prefix)
	if strings.HasPrefix(tagkey.Alias(t.Name), prefix) {
		return true
	}
	return slices.ContainsFunc(v.aliases[t.ID], func(a c.Alias) bool { return strings.HasPrefix(a.Text, prefix) })
}

// searched is the scope's query, kept to the files of a search line when
// one is given; found is false when the line names what the library lacks,
// which unknown says.
func (a *Assistant) searched(ctx context.Context, s *assistantScope, line string) (q c.Query, unknown shape.Unknown, found bool, err error) {
	if strings.TrimSpace(line) == "" {
		return s.base, unknown, true, nil
	}
	q, state, found, err := a.searchLine(ctx, s, api.Filter{Text: line, Scope: api.ScopeLibrary})
	if err != nil || !found {
		return q, unknownOf(state), false, err
	}
	q.Dirs, q.Recursive = nil, false
	q.Order = nil
	if outside.SentenceOf(api.Filter{Text: line}) != "" {
		return q, unknown, false, mcp.Fail(mcp.CodeInvalid, "a sentence (like:) only searches; it does not filter tags or suggestions")
	}
	return s.limited(q), unknown, true, nil
}

// Tag is one tag with its series, the tags most often on the same files,
// and its pending suggestions.
func (a *Assistant) Tag(ctx context.Context, args mcp.TagArgs) (mcp.TagAnswer, error) {
	s, err := a.scope(ctx)
	if err != nil {
		return mcp.TagAnswer{}, err
	}
	v, err := a.vocabIn(ctx, s, s.base)
	if err != nil {
		return mcp.TagAnswer{}, err
	}
	id, err := v.named(args.Name)
	if err != nil {
		return mcp.TagAnswer{}, err
	}
	t := v.byID[id]
	out := mcp.TagAnswer{Tag: v.info(t), Suggested: v.uses[id].Suggested}
	for _, sid := range t.Series {
		if st, ok := v.byID[sid]; ok {
			out.Series = append(out.Series, st.Name)
		}
	}
	links, err := a.k.Lib.TagLinks(ctx, []c.TagID{id})
	if err != nil {
		return mcp.TagAnswer{}, err
	}
	out.Links = conv.Map(links[id], func(l c.TagLink) mcp.TagLink { return mcp.TagLink{URL: l.URL, Title: l.Title} })
	out.Related, err = a.related(ctx, s, v, id)
	return out, err
}

// related are the tags most often confirmed on the files that carry a
// tag, counted over the files the assistant may see.
func (a *Assistant) related(ctx context.Context, s *assistantScope, v vocabView, id c.TagID) ([]mcp.Related, error) {
	q := s.base
	q.AllTags = []c.TagID{id}
	counts, err := a.k.Lib.CountTagsIn(ctx, q)
	if err != nil {
		return nil, err
	}
	out := []mcp.Related{}
	for other, n := range counts {
		if t, ok := v.byID[other]; ok && other != id && n > 0 {
			out = append(out, mcp.Related{Name: t.Name, Kind: string(t.Type), Both: n})
		}
	}
	slices.SortFunc(out, func(x, y mcp.Related) int {
		return cmp.Or(cmp.Compare(y.Both, x.Both), strings.Compare(x.Name, y.Name))
	})
	return out[:min(len(out), relatedShown)], nil
}

// named is the one tag a name or other name means, a kind prefix
// ("character:alice") choosing among several; an unknown name is refused
// with the closest names, a never-send tag being unknown.
func (v vocabView) named(text string) (c.TagID, error) {
	kind, name := search.SplitKind(text)
	key := tagkey.Alias(name)
	var ids []c.TagID
	add := func(t c.Tag) {
		if (kind == "" || t.Type == kind) && !slices.Contains(ids, t.ID) {
			ids = append(ids, t.ID)
		}
	}
	for _, t := range v.tags {
		if tagkey.Alias(t.Name) == key {
			add(t)
		}
		for _, al := range v.aliases[t.ID] {
			if al.Text == key {
				add(t)
			}
		}
	}
	switch len(ids) {
	case 0:
		return 0, &mcp.Error{Code: mcp.CodeUnknownTag, Message: "no tag of that name", Name: text, Closest: v.closest(key)}
	case 1:
		return ids[0], nil
	}
	return 0, &mcp.Error{Code: mcp.CodeInvalid, Message: "tags of several kinds have this name; put the kind first, as character:name", Name: text}
}

// closest are the names nearest a key, by their other names too.
func (v vocabView) closest(key string) []string {
	type near struct {
		name string
		d    int
	}
	var all []near
	for _, t := range v.tags {
		d := nameDistance(key, tagkey.Alias(t.Name))
		for _, al := range v.aliases[t.ID] {
			d = min(d, nameDistance(key, al.Text))
		}
		all = append(all, near{t.Name, d})
	}
	slices.SortFunc(all, func(x, y near) int { return cmp.Or(cmp.Compare(x.d, y.d), strings.Compare(x.name, y.name)) })
	out := []string{}
	for _, n := range all[:min(len(all), closestShown)] {
		if n.d <= max(3, len([]rune(key))/2) {
			out = append(out, n.name)
		}
	}
	return out
}

// nameDistance is the edits between two keys, a candidate that starts
// with the key counting as one.
func nameDistance(key, cand string) int {
	if key != "" && strings.HasPrefix(cand, key) {
		return 1
	}
	a, b := []rune(key), []rune(cand)
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := row[0]
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			prev, row[j] = row[j], min(row[j]+1, row[j-1]+1, prev+cost)
		}
	}
	return row[len(b)]
}
