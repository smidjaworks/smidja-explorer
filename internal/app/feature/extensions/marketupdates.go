package extensions

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/extensions/market"

	c "reflib/internal/contracts"
)

// Updates from the sources (ADR 0076): each source an extension came from
// read again, and of its index the later version of each of its own; the
// update is then reviewed and installed as Review and Install do, into the
// versions' flow (Go back keeps the one before).

// MarketUpdates reads every source an installed extension came from, that
// may be reached, and gives the updates each offers for its own.
func (x *Extensions) MarketUpdates(ctx context.Context) (api.MarketUpdates, error) {
	rows, err := x.store.Extensions(ctx)
	if err != nil {
		return api.MarketUpdates{}, storeError(err)
	}
	var sources []market.Source
	for _, id := range sourcesOf(rows) {
		if s, err := x.reachable(ctx, id); err == nil {
			sources = append(sources, s)
		} else if apiReason(err) == api.ReasonMarketOff {
			return api.MarketUpdates{}, err
		}
	}
	read, err := x.readSources(ctx, sources)
	if err != nil {
		return api.MarketUpdates{}, err
	}
	out := api.MarketUpdates{Updates: []api.MarketUpdate{}, Read: read}
	for _, e := range rows {
		if u, ok := x.updateOf(e); ok {
			out.Updates = append(out.Updates, u)
		}
	}
	return out, nil
}

// sourcesOf are the sources the extensions came from, each once.
func sourcesOf(rows []c.Extension) []string {
	var out []string
	for _, e := range rows {
		if e.Source != "" && !slices.Contains(out, e.Source) {
			out = append(out, e.Source)
		}
	}
	return out
}

// updateOf is the update e's source offers, from its last read.
func (x *Extensions) updateOf(e c.Extension) (api.MarketUpdate, bool) {
	if e.Source == "" {
		return api.MarketUpdate{}, false
	}
	r, ok := x.readOf(e.Source)
	if !ok {
		return api.MarketUpdate{}, false
	}
	it, ok := market.Find(r.Index, fullName(e))
	if !ok {
		return api.MarketUpdate{}, false
	}
	v, ok := market.UpdateOf(it, e.Version, x.b.Version)
	if !ok {
		return api.MarketUpdate{}, false
	}
	return api.MarketUpdate{ID: e.ID, Name: it.Name, Source: e.Source, Installed: e.Version, Version: v.Version, Level: string(v.Level), Title: orTexts(v.Title)}, true
}
