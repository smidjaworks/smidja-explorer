package extensions

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/pack"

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
	least, err := x.MinLevel(ctx)
	if err != nil {
		return out, err
	}
	for _, e := range rows {
		s, ok := sourceOf(sources, e.Source)
		if !ok {
			continue
		}
		if u, ok := x.updateOf(s, e, least); ok {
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

// updateOf is the update e's source s offers, from its last read, among
// the versions signed by a key that may update it (mayUpdate): the
// newest version this app runs, waiting when it is below the least level;
// else the newest that waits for a newer app.
func (x *Extensions) updateOf(s market.Source, e c.Extension, least string) (api.MarketUpdate, bool) {
	r, ok := x.readOf(s.ID)
	if !ok {
		return api.MarketUpdate{}, false
	}
	it, ok := market.Find(r.Index, fullName(e))
	if !ok {
		return api.MarketUpdate{}, false
	}
	it.Versions = slices.DeleteFunc(slices.Clone(it.Versions), func(v market.Version) bool { return !mayUpdate(s, e, v) })
	if v, ok := market.UpdateOf(it, e.Version, x.b.Version); ok {
		u := updateView(e, it, v)
		if below(string(v.Level), least) {
			u.Waits = api.MarketWaitsLevel
		}
		return u, true
	}
	if v, ok := market.Waiting(it, e.Version, x.b.Version); ok {
		u := updateView(e, it, v)
		u.Waits, u.Requires = api.MarketWaitsApp, v.Requires
		return u, true
	}
	return api.MarketUpdate{}, false
}

// updateView is the update of e to v, with what changes as the index
// says: the permissions it asks anew, and whether a new key signed it.
func updateView(e c.Extension, it market.Item, v market.Version) api.MarketUpdate {
	return api.MarketUpdate{
		ID: e.ID, Name: it.Name, Source: e.Source, Installed: e.Version, Version: v.Version, Level: string(v.Level),
		Title: orTexts(v.Title), AsksMore: strs(added(askedOf(e), attributesOf(v.Attributes).Permissions)),
		NewKey: e.Signer != "" && v.Key != e.Signer, Notes: notesSince(it, e.Version, v.Version),
	}
}

// notesSince are the release notes of the versions of it after installed
// up to to, highest first: those that have some.
func notesSince(it market.Item, installed, to string) []api.MarketNotes {
	out := []api.MarketNotes{}
	for _, v := range it.Versions {
		after, ok := pack.Older(installed, v.Version)
		beyond, ok2 := pack.Older(to, v.Version)
		if ok && ok2 && after && !beyond && v.Notes != "" {
			out = append(out, api.MarketNotes{Version: v.Version, Notes: v.Notes})
		}
	}
	return out
}
