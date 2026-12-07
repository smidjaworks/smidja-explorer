package app

import (
	"context"
	"errors"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/search"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// Search (ADR 0045): the text of a filter is parsed in Go, its tags and
// batches looked up by name, and the query given its scope.

// filterQuery is the query of a filter: toQuery, with the search its text
// asks for. found is false when the text names a tag, a batch or a kind
// the library does not have, or a sentence no model can read: the search
// then finds nothing.
func (k *Core) filterQuery(ctx context.Context, f api.Filter) (q c.Query, state api.SearchState, found bool, err error) {
	q = k.toQuery(f)
	state = api.SearchState{
		UnknownTags: []string{}, UnknownBatches: []string{}, UnknownKinds: []string{}, UnknownColours: []string{},
		UnknownSizes: []api.BadSize{},
	}
	state.Sentence.Ready, state.Sentence.Sources = len(k.Sentences.MeaningSources()) > 0, []string{}
	if f.Semantic {
		return q, state, true, nil
	}
	q.Text = ""
	p := search.Parse(f.Text)
	if p.Empty() && f.Scope == "" {
		return q, state, true, nil
	}
	if err := k.applySearch(ctx, &q, p, &state); err != nil {
		return q, state, false, err
	}
	k.Sentences.ApplySentence(ctx, p.Like, &state.Sentence)
	state.Active, state.Words, state.Colours, state.Size.Asked = true, q.Ranked(), q.Coloured(), q.Sized()
	state.Scope = withScope(&q, f.Scope)
	unknown := len(state.UnknownTags) + len(state.UnknownBatches) + len(state.UnknownKinds) + len(state.UnknownColours) +
		len(state.UnknownSizes)
	return q, state, unknown == 0 && !noKinds(q, f, p) && state.Sentence.Reason == "", nil
}

// applySearch puts what the text asks for into the query and what it
// names that the library lacks into the state.
func (k *Core) applySearch(ctx context.Context, q *c.Query, p search.Parsed, state *api.SearchState) error {
	q.Words, q.Colours, q.Sizes, q.Sequences = p.Words, p.Colours, p.Sizes, p.Sequences
	state.UnknownKinds = append(state.UnknownKinds, p.BadKind...)
	for _, bad := range p.BadSizes {
		state.UnknownSizes = append(state.UnknownSizes, api.BadSize{Code: bad.Code, Value: bad.Value})
	}
	state.UnknownColours = append(state.UnknownColours, p.BadColours...)
	if len(p.Kinds) > 0 {
		q.Kinds = kindsWithin(q.Kinds, p.Kinds)
	}
	if p.Site != "" {
		q.Site = p.Site
	}
	if err := k.applyTags(ctx, q, p.Tags, state); err != nil {
		return err
	}
	if err := k.applyMedia(ctx, q, p.Media, state); err != nil {
		return err
	}
	if p.Batch == "" {
		return nil
	}
	batch, ok, err := k.batchLabelled(ctx, p.Batch)
	if !ok {
		state.UnknownBatches = append(state.UnknownBatches, p.Batch)
	}
	q.Batch = batch
	return err
}

// kindsWithin is the kinds the text names, within those the filter shows
// already when it shows some.
func kindsWithin(shown, named []c.MediaKind) []c.MediaKind {
	if len(shown) == 0 {
		return named
	}
	var out []c.MediaKind
	for _, k := range named {
		if slices.Contains(shown, k) {
			out = append(out, k)
		}
	}
	return out
}

// noKinds says the kinds the text names and those the filter shows have
// none in common.
func noKinds(q c.Query, f api.Filter, p search.Parsed) bool {
	return len(p.Kinds) > 0 && len(f.Kinds) > 0 && len(q.Kinds) == 0
}

// applyTags looks up each tag the text names, by name or alias and of the
// kind it asks for: a tag to have is one set of the query, every tag of
// that name a file may carry; a tag not to have, every one of them.
func (k *Core) applyTags(ctx context.Context, q *c.Query, terms []search.TagTerm, state *api.SearchState) error {
	if len(terms) == 0 {
		return nil
	}
	named, err := k.tagsByKey(ctx)
	if err != nil {
		return err
	}
	for _, term := range terms {
		ids := named.find(term)
		switch {
		case len(ids) == 0:
			state.UnknownTags = append(state.UnknownTags, term.Name)
		case term.Negated:
			q.NoTags = append(q.NoTags, ids...)
		default:
			q.TagSets = append(q.TagSets, ids)
		}
	}
	return nil
}

// tagKeys is every tag by the keys it is found by: its name and its
// aliases, normalised.
type tagKeys map[string][]c.Tag

// tagKey is the form a tag is looked up in: its alias key.
func tagKey(text string) string { return tagkey.Alias(text) }

func (k *Core) tagsByKey(ctx context.Context) (tagKeys, error) {
	byID, err := k.Vocabulary(ctx)
	if err != nil {
		return nil, err
	}
	aliases, err := k.Lib.Aliases(ctx)
	if err != nil {
		return nil, err
	}
	out := tagKeys{}
	for _, t := range byID {
		out[tagKey(t.Name)] = append(out[tagKey(t.Name)], t)
		for _, other := range search.OtherNames(t) {
			out[tagKey(other)] = append(out[tagKey(other)], t)
		}
	}
	for _, a := range aliases {
		if t, ok := byID[a.Tag]; ok {
			out[tagKey(a.Text)] = append(out[tagKey(a.Text)], t)
		}
	}
	return out, nil
}

// find is the tags a term names, of its kind when it gives one, by ID.
func (t tagKeys) find(term search.TagTerm) []c.TagID {
	var out []c.TagID
	for _, tag := range t[tagKey(term.Name)] {
		if (term.Type == "" || tag.Type == term.Type) && !slices.Contains(out, tag.ID) {
			out = append(out, tag.ID)
		}
	}
	slices.Sort(out)
	return out
}

// batchLabelled is the batch with this label, in any case; ok is false
// when no batch has it.
func (k *Core) batchLabelled(ctx context.Context, label string) (c.BatchID, bool, error) {
	batches, err := k.Lib.Batches(ctx)
	if err != nil {
		return 0, false, err
	}
	want := search.Fold(strings.TrimSpace(label))
	for _, b := range batches {
		if b.Label != "" && search.Fold(strings.TrimSpace(b.Label)) == want {
			return b.ID, true, nil
		}
	}
	return 0, false, nil
}

// withScope gives a search its scope (ADR 0045) and returns it: the open
// folder, it and everything below it (the default), or the whole library.
// A site or a batch lists its files across the library, as the sidebar
// does; the store keeps those to the library folders. A collection lists
// its own files wherever they are.
func withScope(q *c.Query, scope string) string {
	switch {
	case q.Collection != 0: // its own files, from every folder
		q.Dirs, q.Recursive, q.WholeLibrary = nil, false, false
		return api.ScopeLibrary
	case q.Site != "" || q.Batch != 0:
		q.Dirs, q.Recursive = nil, false
		return api.ScopeLibrary
	case scope == api.ScopeLibrary:
		q.Dirs, q.Recursive, q.WholeLibrary = nil, false, true
		return api.ScopeLibrary
	case scope == api.ScopeFolder:
		q.Recursive, q.InLibrary = false, false
		return api.ScopeFolder
	}
	q.Recursive, q.InLibrary = true, true
	return api.ScopeBelow
}

// Matches says where each row matched the words of a search's text. A
// library file is looked for in all its indexed text, a file outside the
// library in its name only, as the search does. A sentence without words
// (like:"…") gives the sentence of each file's description that fits it
// best, "From the description" (board 86).
func (s *LibraryService) Matches(fileIDs []int64, text string) ([]api.RowMatch, error) {
	p := search.Parse(text)
	find := func(doc search.Document) (search.Hit, bool) { return search.Where(doc, p.Words) }
	switch {
	case hasNameWord(p.Words):
	case p.Like != "":
		find = func(doc search.Document) (search.Hit, bool) { return search.Fitting(doc, p.Like) }
	default:
		return []api.RowMatch{}, nil
	}
	docs, err := s.core.documents(context.Background(), conv.Typed[c.FileID](fileIDs))
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	out := []api.RowMatch{}
	for _, id := range fileIDs {
		if doc, ok := docs[c.FileID(id)]; ok {
			if hit, ok := find(doc); ok {
				out = append(out, rowMatch(id, hit))
			}
		}
	}
	return out, nil
}

// hasNameWord says a word is not negated: it may match a name.
func hasNameWord(words []c.SearchWord) bool {
	return slices.ContainsFunc(words, func(w c.SearchWord) bool { return !w.Negated })
}

func rowMatch(id int64, hit search.Hit) api.RowMatch {
	marks := conv.Map(search.UTF16(hit.Excerpt, hit.Marks), func(s search.Span) api.TextSpan {
		return api.TextSpan{Start: s.Start, End: s.End}
	})

	return api.RowMatch{
		ID: id, Field: hit.Field, Excerpt: hit.Excerpt, CutStart: hit.CutStart, CutEnd: hit.CutEnd, Marks: marks,
	}
}

// documents is the text of files as the index holds it: all of it for a
// library file, the name alone for any other.
func (k *Core) documents(ctx context.Context, files []c.FileID) (map[c.FileID]search.Document, error) {
	rows, err := k.Lib.Files(ctx, files)
	if err != nil {
		return nil, err
	}
	inLib := map[c.DirID]bool{}
	var lib []c.FileID
	out := map[c.FileID]search.Document{}
	for _, f := range rows {
		on, seen := inLib[f.Dir]
		if !seen {
			d, err := k.Lib.Dir(ctx, f.Dir)
			if err != nil && !errors.Is(err, c.ErrNoRow) {
				return nil, err
			}
			on = err == nil && d.Library
			inLib[f.Dir] = on
		}
		if on {
			lib = append(lib, f.ID)
			continue
		}
		out[f.ID] = search.Document{{Column: search.ColName, Field: search.FieldName, Text: f.Name}}
	}
	docs, err := search.Documents(ctx, k.Lib, lib)
	for id, d := range docs {
		out[id] = d
	}
	return out, err
}

// SearchIndex is how much of the library the index covers.
func (s *LibraryService) SearchIndex() (api.SearchIndex, error) {
	ctx := context.Background()
	if s.core.Index != nil {
		status, err := s.core.Index.Status(ctx)
		return status, storeError(err, errFileUnknown())
	}
	cover, err := s.core.Lib.SearchCoverage(ctx)
	return api.SearchIndex{Files: cover.Files, Indexed: cover.Indexed}, storeError(err, errFileUnknown())
}
