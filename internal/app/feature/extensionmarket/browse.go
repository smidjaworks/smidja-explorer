package extensionmarket

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/pack"

	c "reflib/internal/contracts"
)

// Browse and an item's page (ADR 0076): what the sources read in this run
// list, each item naming its source; nothing is asked.

// Browse is every item of the sources read in this run, at the version
// offered, by name, the marketplace's first when two sources list one.
func (m *Market) Browse(ctx context.Context) ([]api.MarketItem, error) {
	set, err := m.marketSettings(ctx)
	if err != nil {
		return nil, storeError(err)
	}
	installed, err := m.installedByID(ctx)
	if err != nil {
		return nil, storeError(err)
	}
	out := []api.MarketItem{}
	sources := m.sources(set)
	as, err := m.listedNow(ctx)
	if err != nil {
		return nil, err
	}
	for _, s := range sources {
		r, ok := m.readOf(s.ID)
		if !ok || slices.Contains(set.Off, s.ID) {
			continue
		}
		as.revoked = r.Index.Revoked
		for _, it := range r.Index.Items {
			if v, ok := market.Offered(it, m.b.Version); ok {
				out = append(out, m.itemView(s, it, v, installed, as))
			}
		}
	}
	order := func(id string) int {
		return slices.IndexFunc(sources, func(s market.Source) bool { return s.ID == id })
	}
	slices.SortStableFunc(out, func(a, b api.MarketItem) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(order(a.Source), order(b.Source)))
	})
	return out, nil
}

// Item is the item name of source: at the version offered, and every
// version listed.
func (m *Market) Item(ctx context.Context, source, name string) (api.MarketItemDetails, error) {
	s, it, err := m.listed(ctx, source, name)
	if err != nil {
		return api.MarketItemDetails{}, err
	}
	installed, err := m.installedByID(ctx)
	if err != nil {
		return api.MarketItemDetails{}, storeError(err)
	}
	v, ok := market.Offered(it, m.b.Version)
	if !ok && len(it.Versions) > 0 {
		v = it.Versions[0] // none fits this app: the page says so
	}
	r, _ := m.readOf(source)
	as, err := m.listedNow(ctx)
	if err != nil {
		return api.MarketItemDetails{}, err
	}
	as.revoked = r.Index.Revoked
	versions := conv.Map(it.Versions, func(v market.Version) api.MarketVersion { return m.versionView(it.Name, v, as) })
	return api.MarketItemDetails{MarketItem: m.itemView(s, it, v, installed, as), Versions: withRevoked(versions, it.Name, as.revoked)}, nil
}

// withRevoked is versions with the versions of the item name the revoked
// list names, which the index no longer lists: highest first.
func withRevoked(versions []api.MarketVersion, name string, revoked market.Revoked) []api.MarketVersion {
	for _, r := range revoked.Versions {
		if r.Name == name && !slices.ContainsFunc(versions, func(v api.MarketVersion) bool { return v.Version == r.Version }) {
			versions = append(versions, api.MarketVersion{Version: r.Version, Revoked: r.Reason, RevokedMs: base.Ms(r.At), Checks: []api.MarketCheck{}})
		}
	}
	slices.SortStableFunc(versions, func(a, b api.MarketVersion) int {
		if older, ok := pack.Older(a.Version, b.Version); ok && older {
			return 1
		} else if newer, ok := pack.Older(b.Version, a.Version); ok && newer {
			return -1
		}
		return 0
	})
	return versions
}

// listed is the item name of source as its last read lists it.
func (m *Market) listed(ctx context.Context, source, name string) (market.Source, market.Item, error) {
	set, err := m.marketSettings(ctx)
	if err != nil {
		return market.Source{}, market.Item{}, storeError(err)
	}
	s, ok := sourceOf(m.sources(set), source)
	if !ok {
		return s, market.Item{}, errSourceUnknown(source)
	}
	r, _ := m.readOf(source)
	it, ok := market.Find(r.Index, name)
	if !ok {
		return s, it, errItemUnknown(source, name, "")
	}
	return s, it, nil
}

// installedByID are the extensions installed, by the name an index lists
// each by.
func (m *Market) installedByID(ctx context.Context) (map[string]c.Extension, error) {
	rows, err := m.store.Extensions(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]c.Extension, len(rows))
	for _, e := range rows {
		out[fullName(e)] = e
	}
	return out, nil
}

// listedAs is what a version's view is read against: the least level to
// install, its source's revoked lists, and the revocations kept of those
// installed, by extension.
type listedAs struct {
	least   market.Level
	revoked market.Revoked
	marks   revokedMarks
}

// listedNow is listedAs as it is now, but a source's revoked lists.
func (m *Market) listedNow(ctx context.Context) (listedAs, error) {
	least, err := m.minLevel(ctx)
	if err != nil {
		return listedAs{}, err
	}
	marks, err := m.revokedMarks(ctx)
	if err != nil {
		return listedAs{}, storeError(err)
	}
	return listedAs{least: least, marks: marks}, nil
}

// itemView is it at v, from s, as Browse shows it.
func (m *Market) itemView(s market.Source, it market.Item, v market.Version, installed map[string]c.Extension, as listedAs) api.MarketItem {
	a := attributesOf(v.Attributes)
	out := api.MarketItem{
		Name: it.Name, Source: s.ID, SourceName: s.Name, SourceKind: string(s.Kind),
		Publisher:     api.ExtensionPublisher{ID: it.Publisher.ID, Name: it.Publisher.Name},
		Identities:    conv.Map(it.Publisher.Identities, func(i market.Identity) string { return i.Kind + ":" + i.Subject }),
		MarketVersion: m.versionView(it.Name, v, as), Title: orTexts(v.Title), About: orTexts(v.About), Icon: v.Icon,
		License: v.License, Repository: v.Repository, Homepage: v.Homepage,
		Permissions: conv.NotNil(a.Permissions), Hosts: conv.NotNil(a.Hosts), Hooks: conv.NotNil(a.Hooks), Runtime: a.Run.Runtime,
	}
	if e, ok := installed[it.Name]; ok {
		out.Installed, out.From = e.Version, e.Source
		out.Update = e.Source == s.ID && market.Later(v, e.Version)
		_, out.InstalledRevoked = as.marks.holding(installedAs(e, ""))
		out.TakeOver = takesOver(e, s.ID, it)
	}
	return out
}

// versionView is the version v of the item name as the pages show it.
func (m *Market) versionView(name string, v market.Version, as listedAs) api.MarketVersion {
	out := api.MarketVersion{
		Version: v.Version, Level: string(v.Level), PublishedMs: base.Ms(v.Published), Size: v.Size, Key: v.Key,
		Requires: v.Requires, Fits: market.Fits(v.Requires, m.b.Version), BelowLevel: market.Below(v.Level, as.least),
		Readme: v.ReadmeURL != "", Notes: v.Notes, Checks: checksView(v.Checks),
	}
	out.Revoked, out.RevokedKey, _ = as.revoked.Of(name, v)
	return out
}

// checksView are a version's checks as the UI reads them, never nil.
func checksView(cs []market.Check) []api.MarketCheck {
	return conv.Map(cs, func(c market.Check) api.MarketCheck { return api.MarketCheck{ID: c.ID, By: string(c.By)} })
}

// attributes are what an index says a version asks, for explorer.
type attributes struct {
	Hooks       []string `json:"hooks"`
	Permissions []string `json:"permissions"`
	Hosts       []string `json:"hosts"`
	Run         struct {
		Runtime string `json:"runtime"`
	} `json:"run"`
}

// attributesOf reads a version's attributes; none for what does not read.
func attributesOf(raw json.RawMessage) attributes {
	var a attributes
	_ = json.Unmarshal(raw, &a) // a source's words: none when unread
	return a
}

// orTexts is texts, never nil.
func orTexts(t map[string]string) map[string]string {
	if t == nil {
		return map[string]string{}
	}
	return t
}

func errItemUnknown(source, name, version string) error {
	return apierr.New(api.APINotFound, api.ReasonMarketItemUnknown, "The source "+source+" lists no "+name+" "+version,
		map[string]string{valSource: source, valName: name, "version": version})
}
