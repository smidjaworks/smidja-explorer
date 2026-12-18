package browse

import (
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/search"
)

// unknownSources puts in the state the site and the sequences a search
// names that no file has: site:nowhere, sequence:"knight". The states
// sequence:any and none name none.
func (k *Browser) unknownSources(ctx context.Context, p search.Parsed, state *api.SearchState) error {
	if err := k.unknownSite(ctx, p.Site, state); err != nil {
		return err
	}
	names, err := k.sequenceNames(ctx, p.Sequences)
	if err != nil {
		return err
	}
	for _, term := range p.Sequences {
		if term.Name != "" && !slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, term.Name) }) {
			state.UnknownSequences = append(state.UnknownSequences, term.Name)
		}
	}
	return nil
}

// unknownSite puts the site in the state when no file comes from it.
func (k *Browser) unknownSite(ctx context.Context, site string, state *api.SearchState) error {
	if site == "" || site == c.SiteUnknown || k.Counts == nil {
		return nil
	}
	sites, err := k.Counts.Sites(ctx)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(sites, func(sc c.SiteCount) bool { return c.NameKey(sc.Site) == c.NameKey(site) }) {
		state.UnknownSites = append(state.UnknownSites, site)
	}
	return nil
}

// sequenceNames are the names of the sequences, confirmed and suggested,
// when the terms name one; nil otherwise, without a read.
func (k *Browser) sequenceNames(ctx context.Context, terms []c.SequenceTerm) ([]string, error) {
	if !slices.ContainsFunc(terms, func(t c.SequenceTerm) bool { return t.Name != "" }) {
		return nil, nil
	}
	confirmed, err := k.Lib.ConfirmedSequences(ctx)
	if err != nil {
		return nil, err
	}
	suggested, err := k.Lib.SuggestedSequences(ctx)
	return conv.Map(append(confirmed, suggested...), func(q c.Sequence) string { return q.Name }), err
}
