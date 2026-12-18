package browse

import (
	"context"
	"slices"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/search"
)

// unknownSources puts in the state the site and the sequences a search
// names that no file of the library has: site:nowhere, sequence:"knight".
// Each is asked as the search asks it, so a site is known by the same
// sources the search finds files by. The states sequence:any, confirmed
// and suggested name none.
func (k *Browser) unknownSources(ctx context.Context, p search.Parsed, state *api.SearchState) error {
	all := c.Query{WholeLibrary: true, Nsfw: c.NsfwAll}
	if p.Site != "" && p.Site != c.SiteUnknown {
		q := all
		q.Site = p.Site
		if n, err := k.Lib.CountQuery(ctx, q); err != nil || n == 0 {
			state.UnknownSites = append(state.UnknownSites, p.Site)
			if err != nil {
				return err
			}
		}
	}
	for _, term := range p.Sequences {
		if term.Name == "" || slices.Contains(state.UnknownSequences, term.Name) {
			continue
		}
		q := all
		q.Sequences = []c.SequenceTerm{{Name: term.Name}}
		n, err := k.Lib.CountQuery(ctx, q)
		if err != nil {
			return err
		}
		if n == 0 {
			state.UnknownSequences = append(state.UnknownSequences, term.Name)
		}
	}
	return nil
}
