package extensionmarket

import (
	"context"
	"errors"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/setting"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/pack"
)

// The sources as Settings shows and changes them (ADR 0076): the switch
// for reaching the marketplace, each source on or off, the owner's added
// with the key's fingerprint confirmed, and removed.

// State is the switch and every source; it asks nothing.
func (m *Market) State(ctx context.Context) (api.MarketState, error) {
	on, err := m.marketOn(ctx)
	if err != nil {
		return api.MarketState{}, storeError(err)
	}
	set, err := m.marketSettings(ctx)
	if err != nil {
		return api.MarketState{}, storeError(err)
	}
	views := []api.MarketSource{}
	for _, s := range m.sources(set) {
		views = append(views, m.sourceView(s, set))
	}
	return api.MarketState{Rev: m.reg.Rev(), On: on, Daily: m.dailyOn(ctx), Sources: views}, nil
}

// sourceView is s as Settings shows it.
func (m *Market) sourceView(s market.Source, set marketSettings) api.MarketSource {
	out := api.MarketSource{
		ID: s.ID, Name: s.Name, Kind: string(s.Kind), Base: s.Base, Status: s.Status(),
		On: !slices.Contains(set.Off, s.ID), Owner: s.Owner,
	}
	if f := s.Fingerprint(); f != "" {
		out.Fingerprint = pack.Grouped(f)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out.CheckedMs, out.Failed = base.Ms(m.checked[s.ID]), m.failed[s.ID]
	if r, ok := m.reads[s.ID]; ok {
		out.Items = len(r.Index.Items)
	}
	return out
}

// SourceName is the name of the source id, "" for none or one removed.
func (m *Market) SourceName(ctx context.Context, id string) string {
	if id == "" {
		return ""
	}
	set, err := m.marketSettings(ctx)
	if err != nil {
		return ""
	}
	s, _ := sourceOf(m.sources(set), id)
	return s.Name
}

// RenameSource names a source the owner added.
func (m *Market) RenameSource(ctx context.Context, id, name string) error {
	_, err := changeMarket(ctx, m, keyMarketSources, func(set *marketSettings) (bool, error) {
		return true, m.renameIn(set, id, strings.TrimSpace(name))
	})
	if err != nil {
		return err
	}
	logger.Info("a market source was renamed", "source", id)
	m.reg.Changed()
	return nil
}

// renameIn names the source id of set, one the owner added.
func (m *Market) renameIn(set *marketSettings, id, name string) error {
	i := slices.IndexFunc(set.Added, func(o market.Source) bool { return o.ID == id })
	switch {
	case i < 0 && slices.ContainsFunc(m.sources(*set), func(o market.Source) bool { return o.ID == id }):
		return errBuiltIn(id)
	case i < 0:
		return errSourceUnknown(id)
	case name == "":
		return apierr.New(api.APIInvalid, api.ReasonMarketSourceName, "A source needs a name", map[string]string{valSource: id})
	}
	set.Added[i].Name = name
	return nil
}

// SwitchMarket switches reaching the marketplace on or off.
func (m *Market) SwitchMarket(ctx context.Context, on bool) error {
	if err := setting.Write(ctx, m.store, KeyMarketOn, on); err != nil {
		return storeError(err)
	}
	logger.Info("the marketplace was switched", "on", on)
	m.reg.Changed()
	return nil
}

// SwitchSource switches the source id on or off.
func (m *Market) SwitchSource(ctx context.Context, id string, on bool) error {
	_, err := changeMarket(ctx, m, keyMarketSources, func(set *marketSettings) (bool, error) {
		if _, ok := sourceOf(m.sources(*set), id); !ok {
			return false, errSourceUnknown(id)
		}
		set.Off = slices.DeleteFunc(set.Off, func(s string) bool { return s == id })
		if !on {
			set.Off = append(set.Off, id)
		}
		return true, nil
	})
	if err != nil {
		return err
	}
	m.reg.Changed()
	return nil
}

// CheckSource reads an address and a key for AddSource.
func CheckSource(base, key string) (api.MarketSourceCheck, error) {
	b, err := market.CheckBase(base)
	if err != nil {
		return api.MarketSourceCheck{}, errSourceAddress(base)
	}
	f, err := market.KeyFingerprint(key)
	if err != nil {
		return api.MarketSourceCheck{}, errSourceKey()
	}
	return api.MarketSourceCheck{Base: b, Fingerprint: pack.Grouped(f)}, nil
}

// AddSource adds the owner's source, read as a static one.
func (m *Market) AddSource(ctx context.Context, name, base, key, fingerprint string) (api.MarketSource, error) {
	check, err := CheckSource(base, key)
	if err != nil {
		return api.MarketSource{}, err
	}
	s, err := market.OwnerSource(name, base, key, fingerprint)
	if errors.Is(err, market.ErrFingerprint) {
		return api.MarketSource{}, errFingerprint(check.Fingerprint)
	} else if err != nil {
		return api.MarketSource{}, errSourceKey()
	}
	set, err := changeMarket(ctx, m, keyMarketSources, func(set *marketSettings) (bool, error) {
		all := m.sources(*set)
		if i := slices.IndexFunc(all, func(o market.Source) bool { return o.Key == s.Key || o.Base == s.Base }); i >= 0 {
			return false, errSourceExists(all[i].ID)
		}
		set.Added = append(set.Added, s)
		return true, nil
	})
	if err != nil {
		return api.MarketSource{}, err
	}
	logger.Info("a market source was added", "source", s.ID, "base", s.Base)
	m.reg.Changed()
	return m.sourceView(s, set), nil
}

// RemoveSource removes a source the owner added; its extensions stay, and
// its revocations go: what one of them kept off that was on before is
// switched on again.
func (m *Market) RemoveSource(ctx context.Context, id string) error {
	dropped, err := m.unlist(ctx, id)
	if err != nil {
		return err
	}
	m.switchOnAgain(ctx, id, dropped)
	m.reg.Changed()
	return nil
}

// unlist takes the source id off the list with its read and its marks, and
// gives the marks. No read's outcome is kept meanwhile: one under way
// finds the source gone, or its marks go here.
func (m *Market) unlist(ctx context.Context, id string) (map[string]revokedMark, error) {
	m.applying.Lock()
	defer m.applying.Unlock()
	_, err := changeMarket(ctx, m, keyMarketSources, func(set *marketSettings) (bool, error) {
		s, ok := sourceOf(m.sources(*set), id)
		switch {
		case !ok:
			return false, errSourceUnknown(id)
		case !s.Owner:
			return false, errBuiltIn(id)
		}
		set.Added = slices.DeleteFunc(set.Added, func(o market.Source) bool { return o.ID == id })
		set.Off = slices.DeleteFunc(set.Off, func(o string) bool { return o == id })
		return true, nil
	})
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	delete(m.reads, id) // before its marks go: what it revoked holds no more
	delete(m.checked, id)
	delete(m.failed, id)
	m.mu.Unlock()
	return m.dropRevoked(ctx, id)
}

// reachable is the source id when it may be reached now: the marketplace
// on, the source known, on and ready, and a client to reach it with.
func (m *Market) reachable(ctx context.Context, id string) (market.Source, error) {
	on, err := m.marketOn(ctx)
	if err != nil {
		return market.Source{}, storeError(err)
	}
	if !on || m.client == nil {
		return market.Source{}, errMarketOff()
	}
	set, err := m.marketSettings(ctx)
	if err != nil {
		return market.Source{}, storeError(err)
	}
	s, ok := sourceOf(m.sources(set), id)
	switch {
	case !ok:
		return s, errSourceUnknown(id)
	case slices.Contains(set.Off, id):
		return s, apierr.New(api.APIUnavailable, api.ReasonMarketSourceOff, "The source "+id+" is off", map[string]string{valSource: id})
	case s.Status() != market.SourceReady:
		return s, apierr.New(api.APIUnavailable, api.ReasonMarketSourceClosed, "The source "+id+" cannot be reached: "+s.Status(),
			map[string]string{valSource: id, "status": s.Status()})
	}
	return s, nil
}

func errBuiltIn(id string) error {
	return apierr.New(api.APIInvalid, api.ReasonMarketBuiltIn, "A built-in source stays as it is", map[string]string{valSource: id})
}

func errMarketOff() error {
	return apierr.New(api.APIUnavailable, api.ReasonMarketOff, "Reaching the marketplace is off", nil)
}

func errSourceUnknown(id string) error {
	return apierr.New(api.APINotFound, api.ReasonMarketSourceUnknown, "No source "+id, map[string]string{valSource: id})
}

func errSourceAddress(base string) error {
	return apierr.New(api.APIInvalid, api.ReasonMarketSourceAddress, "Not an address a source is read from: "+base, map[string]string{"base": base})
}

func errSourceKey() error {
	return apierr.New(api.APIInvalid, api.ReasonMarketSourceKey, "Not a public key", nil)
}

func errFingerprint(f string) error {
	return apierr.New(api.APIInvalid, api.ReasonMarketFingerprint, "The key's fingerprint is "+f, map[string]string{"fingerprint": f})
}

func errSourceExists(id string) error {
	return apierr.New(api.APIInvalid, api.ReasonMarketSourceExists, "The source is listed as "+id, map[string]string{valSource: id})
}
