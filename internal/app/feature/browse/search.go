package browse

import (
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/search"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// Search (ADR 0045): the text of a filter is parsed in Go, its tags and
// batches looked up by name, and the query given its scope.

// FilterQuery is the query of a filter: toQuery, with the search its text
// asks for. found is false when the text names a tag, a batch or a kind
// the library does not have, or a sentence no model can read: the search
// then finds nothing.
func (k *Browser) FilterQuery(ctx context.Context, f api.Filter) (q c.Query, state api.SearchState, found bool, err error) {
	return k.filterQuery(ctx, f, k.faceSearch(), k.Nsfw())
}

// TagFilterQuery is FilterQuery for the assistants and smidja: a person is
// found by the tag alone, as tag: finds it; no face match leaves the
// window (ADR 0065 §1, board 159). It leaves no file marked NSFW out: their
// own scope does, or does not (ADR 0079).
func (k *Browser) TagFilterQuery(ctx context.Context, f api.Filter) (q c.Query, state api.SearchState, found bool, err error) {
	return k.filterQuery(ctx, f, facesNever, c.NsfwAll)
}

// filterQuery is FilterQuery with people found by face as far as faces
// says, over the files nsfw takes.
func (k *Browser) filterQuery(ctx context.Context, f api.Filter, faces faceSearch, nsfw c.NsfwChoice) (q c.Query, state api.SearchState, found bool, err error) {
	q = k.toQuery(f)
	q.Nsfw = nsfw
	state = api.SearchState{
		UnknownTags: []string{}, UnknownBatches: []string{}, UnknownKinds: []string{}, UnknownColours: []string{},
		UnknownSizes: []api.BadSize{}, People: []api.PersonSearch{}, UnknownPeople: []string{},
		UnknownSites: []string{}, UnknownSequences: []string{}, NoMinus: []string{},
	}
	state.Sentence.Ready, state.Sentence.Sources = k.MeaningReady(), []string{}
	if f.Semantic {
		return q, state, true, nil
	}
	q.Text = ""
	p := search.Parse(f.Text)
	if p.Empty() && f.Scope == "" {
		return q, state, true, nil
	}
	if err := k.applySearch(ctx, &q, p, faces, &state); err != nil {
		return q, state, false, err
	}
	k.ApplySentence(ctx, p.Like, &state.Sentence)
	state.Active, state.Words, state.Colours, state.Size.Asked = true, q.Ranked(), q.Coloured(), q.Sized()
	state.Scope = withScope(&q, f.Scope)
	hidden := nsfw == c.NsfwHide && q.Nsfw == c.NsfwOnly // asked for what is hidden: nothing, without a read
	if hidden {
		q.Nsfw = c.NsfwHide
	}
	unknown := len(state.UnknownTags) + len(state.UnknownBatches) + len(state.UnknownKinds) + len(state.UnknownColours) +
		len(state.UnknownSizes) + len(state.UnknownPeople) + len(state.UnknownSites) + len(state.UnknownSequences) + len(state.NoMinus)
	return q, state, unknown == 0 && !hidden && !noKinds(q, f, p) && state.Sentence.Reason == "", nil
}

// applySearch puts what the text asks for into the query and what it
// names that the library lacks into the state.
func (k *Browser) applySearch(ctx context.Context, q *c.Query, p search.Parsed, faces faceSearch, state *api.SearchState) error {
	q.Words = wordsBesideNsfw(q, p.Words)
	q.Colours, q.Sizes, q.Sequences = p.Colours, p.Sizes, p.Sequences
	state.UnknownKinds = append(state.UnknownKinds, p.BadKind...)
	for _, bad := range p.BadSizes {
		state.UnknownSizes = append(state.UnknownSizes, api.BadSize{Code: bad.Code, Value: bad.Value})
	}
	state.UnknownColours = append(state.UnknownColours, p.BadColours...)
	state.NoMinus = append(state.NoMinus, p.NoMinus...)
	if len(p.Kinds) > 0 {
		q.Kinds = kindsWithin(q.Kinds, p.Kinds)
	}
	if p.Site != "" {
		q.Site = p.Site
	}
	if err := k.applyTags(ctx, q, p.Tags, faces, state); err != nil {
		return err
	}
	if err := k.applyMedia(ctx, q, p.Media, state); err != nil {
		return err
	}
	if err := k.unknownSources(ctx, p, state); err != nil {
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

// asksNsfw has the query take the files that count as NSFW alone, or leave
// them out: the word nsfw and the tag of that name mean the files of a
// marked folder too, which do not have the tag (ADR 0079).
func asksNsfw(q *c.Query, negated bool) {
	q.Nsfw = c.NsfwOnly
	if negated {
		q.Nsfw = c.NsfwHide
	}
}

// wordsBesideNsfw are the words searched, without the word nsfw, which
// asksNsfw takes.
func wordsBesideNsfw(q *c.Query, words []c.SearchWord) []c.SearchWord {
	var out []c.SearchWord
	for _, w := range words {
		if tagKey(w.Text) == c.NsfwKey && !w.Prefix {
			asksNsfw(q, w.Negated)
			continue
		}
		out = append(out, w)
	}
	return out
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
// that name a file may carry; a tag not to have, every one of them. A
// person is found by face too as far as faces allows (people.go).
func (k *Browser) applyTags(ctx context.Context, q *c.Query, terms []search.TagTerm, faces faceSearch, state *api.SearchState) error {
	if len(terms) == 0 {
		return nil
	}
	named, err := k.TagsByKey(ctx)
	if err != nil {
		return err
	}
	nsfw, err := k.Lib.NsfwTag(ctx)
	if err != nil {
		return err
	}
	for _, term := range terms {
		ids := named.find(term)
		switch {
		case slices.Contains(ids, nsfw):
			asksNsfw(q, term.Negated)
		case len(ids) == 0 && isPersonTerm(term) && faces != facesNever:
			state.UnknownPeople = append(state.UnknownPeople, term.Name)
		case len(ids) == 0:
			state.UnknownTags = append(state.UnknownTags, term.Name)
		case isPersonTerm(term):
			applyPerson(q, term, named.tags(term), faces, state)
		case term.Negated:
			q.NoTags = append(q.NoTags, ids...)
		default:
			q.TagSets = append(q.TagSets, ids)
		}
	}
	return nil
}

// TagKeys is every tag by the keys it is found by: its name and its
// aliases, normalised.
type TagKeys map[string][]c.Tag

// tagKey is the form a tag is looked up in: its alias key.
func tagKey(text string) string { return tagkey.Alias(text) }

func (k *Browser) TagsByKey(ctx context.Context) (TagKeys, error) {
	byID, err := k.Vocabulary(ctx)
	if err != nil {
		return nil, err
	}
	aliases, err := k.Lib.Aliases(ctx)
	if err != nil {
		return nil, err
	}
	out := TagKeys{}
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
func (t TagKeys) find(term search.TagTerm) []c.TagID {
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
func (k *Browser) batchLabelled(ctx context.Context, label string) (c.BatchID, bool, error) {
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
