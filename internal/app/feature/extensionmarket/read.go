package extensionmarket

import (
	"context"
	"time"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/reach"
)

// A source read (ADR 0076, formats.md §4): its catalogue and index
// fetched and verified with its pinned key, the serials kept apart per
// source, and its revoked lists applied (revoked.go).

// Refresh reads the source id again, or every source on and ready for "".
// A read that fails says so in its source's Failed; the error is for a
// source that may not be reached.
func (m *Market) Refresh(ctx context.Context, id string) (api.MarketRead, error) {
	ids, err := m.toRead(ctx, id)
	if err != nil {
		return api.MarketRead{}, err
	}
	return m.readSources(ctx, ids)
}

// toRead are the sources Refresh reads: id when it may be reached, every
// source that may for "".
func (m *Market) toRead(ctx context.Context, id string) ([]market.Source, error) {
	if id != "" {
		s, err := m.reachable(ctx, id)
		return []market.Source{s}, err
	}
	on, err := m.marketOn(ctx)
	if err != nil {
		return nil, storeError(err)
	}
	if !on || m.client == nil {
		return nil, errMarketOff()
	}
	set, err := m.marketSettings(ctx)
	if err != nil {
		return nil, storeError(err)
	}
	var out []market.Source
	for _, s := range m.sources(set) {
		if r, err := m.reachable(ctx, s.ID); err == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

// readSources reads each source, one after the other.
func (m *Market) readSources(ctx context.Context, sources []market.Source) (api.MarketRead, error) {
	out := api.MarketRead{Sources: []api.MarketSource{}, Revoked: []api.MarketRevoked{}}
	for _, s := range sources {
		revoked, err := m.readSource(ctx, s)
		if err != nil {
			return out, err
		}
		out.Revoked = append(out.Revoked, revoked...)
	}
	set, err := m.marketSettings(ctx)
	if err != nil {
		return out, storeError(err)
	}
	for _, s := range sources {
		out.Sources = append(out.Sources, m.sourceView(s, set))
	}
	m.reg.Changed()
	return out, nil
}

// readSource reads s, keeps what passed and applies its revoked lists. A
// read that fails is kept as its source's failure, not an error.
func (m *Market) readSource(ctx context.Context, s market.Source) ([]api.MarketRevoked, error) {
	kept, err := m.serials(ctx)
	if err != nil {
		return nil, storeError(err) // without them a rollback would pass
	}
	m.reading.Lock()
	r, err := m.client.Read(ctx, s, kept[s.ID])
	m.reading.Unlock()
	if err != nil {
		code := reach.FailureCode(err)
		logger.Warn("a market source was not read", "source", s.ID, "code", code, "err", err)
		m.mu.Lock()
		m.failed[s.ID] = code
		m.mu.Unlock()
		return nil, nil
	}
	if err := m.keepSerials(ctx, s.ID, r.Serials); err != nil {
		return nil, err
	}
	m.mu.Lock()
	m.reads[s.ID], m.checked[s.ID] = r, time.Now()
	delete(m.failed, s.ID)
	m.mu.Unlock()
	logger.Info("a market source was read", "source", s.ID, "items", len(r.Index.Items), "serial", r.Serials.Index)
	return m.applyRevoked(ctx, s, r.Index)
}

// installedAs is e as the plans of an index of source read it: Own when it
// came from that source.
func installedAs(e c.Extension, source string) market.Installed {
	return market.Installed{ID: e.ID, Name: fullName(e), Version: e.Version, Signer: e.Signer, Own: source != "" && e.Source == source}
}

// fullName is the name an index lists e by: its publisher's ID and its
// own.
func fullName(e c.Extension) string {
	kept := manifestOf(e)
	if kept.Publisher == nil {
		return e.ID
	}
	return market.FullName(kept.Publisher.ID, e.ID)
}
