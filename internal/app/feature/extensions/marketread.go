package extensions

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/reach"
)

// A source read (ADR 0076, formats.md §4): its catalogue and index
// fetched and verified with its pinned key, the serials kept apart per
// source, and its revoked lists applied to the extensions it gave.

// Refresh reads the source id again, or every source on and ready for "".
// A read that fails says so in its source's Failed; the error is for a
// source that may not be reached.
func (x *Extensions) Refresh(ctx context.Context, id string) (api.MarketRead, error) {
	ids, err := x.toRead(ctx, id)
	if err != nil {
		return api.MarketRead{}, err
	}
	return x.readSources(ctx, ids)
}

// toRead are the sources Refresh reads: id when it may be reached, every
// source that may for "".
func (x *Extensions) toRead(ctx context.Context, id string) ([]market.Source, error) {
	if id != "" {
		s, err := x.reachable(ctx, id)
		return []market.Source{s}, err
	}
	on, err := x.marketOn(ctx)
	if err != nil {
		return nil, storeError(err)
	}
	if !on || x.market.client == nil {
		return nil, errMarketOff()
	}
	set, err := x.marketSettings(ctx)
	if err != nil {
		return nil, storeError(err)
	}
	var out []market.Source
	for _, s := range x.sources(set) {
		if r, err := x.reachable(ctx, s.ID); err == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

// readSources reads each source, one after the other.
func (x *Extensions) readSources(ctx context.Context, sources []market.Source) (api.MarketRead, error) {
	out := api.MarketRead{Sources: []api.MarketSource{}, Revoked: []api.MarketRevoked{}}
	for _, s := range sources {
		revoked, err := x.readSource(ctx, s)
		if err != nil {
			return out, err
		}
		out.Revoked = append(out.Revoked, revoked...)
	}
	set, err := x.marketSettings(ctx)
	if err != nil {
		return out, storeError(err)
	}
	for _, s := range sources {
		out.Sources = append(out.Sources, x.sourceView(s, set))
	}
	x.changed(nil)
	return out, nil
}

// readSource reads s, keeps what passed and applies its revoked lists. A
// read that fails is kept as its source's failure, not an error.
func (x *Extensions) readSource(ctx context.Context, s market.Source) ([]api.MarketRevoked, error) {
	m := &x.market
	m.reading.Lock()
	r, err := m.client.Read(ctx, s, x.serials(ctx)[s.ID])
	m.reading.Unlock()
	if err != nil {
		code := reach.FailureCode(err)
		logger.Warn("a market source was not read", "source", s.ID, "code", code, "err", err)
		m.mu.Lock()
		m.failed[s.ID] = code
		m.mu.Unlock()
		return nil, nil
	}
	if err := x.keepSerials(ctx, s.ID, r.Serials); err != nil {
		return nil, storeError(err)
	}
	m.mu.Lock()
	m.reads[s.ID], m.checked[s.ID] = r, x.now()
	delete(m.failed, s.ID)
	m.mu.Unlock()
	logger.Info("a market source was read", "source", s.ID, "items", len(r.Index.Items), "serial", r.Serials.Index)
	return x.applyRevoked(ctx, s.ID, r.Index)
}

// fromSource are the extensions installed from source, as the plans read
// them.
func (x *Extensions) fromSource(ctx context.Context, source string) ([]market.Installed, error) {
	rows, err := x.store.Extensions(ctx)
	if err != nil {
		return nil, err
	}
	rows = slices.DeleteFunc(rows, func(e cExtension) bool { return e.Source != source })
	out := make([]market.Installed, 0, len(rows))
	for _, e := range rows {
		out = append(out, market.Installed{ID: e.ID, Name: fullName(e), Version: e.Version, Signer: e.Signer})
	}
	return out, nil
}

// fullName is the name an index lists e by: its publisher's ID and its
// own.
func fullName(e cExtension) string {
	m, _ := agreedManifest(e) // the store keeps what was checked
	if m.Publisher == nil {
		return e.ID
	}
	return market.FullName(m.Publisher.ID, e.ID)
}
