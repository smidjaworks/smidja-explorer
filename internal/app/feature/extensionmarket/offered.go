package extensionmarket

import (
	"context"
	"slices"

	"reflib/internal/extensions/market"

	c "reflib/internal/contracts"
)

// The version of an item offered against what is installed: the one answer
// Browse, an item's page, its README, Review and Updates go by, so a card
// never offers an update its review would refuse.

// installed are the extensions installed, by their ID: one stands for each
// ID, whoever published it.
type installed map[string]c.Extension

// installedNow are the extensions installed now.
func (m *Market) installedNow(ctx context.Context) (installed, error) {
	rows, err := m.store.Extensions(ctx)
	if err != nil {
		return nil, storeError(err)
	}
	out := make(installed, len(rows))
	for _, e := range rows {
		out[e.ID] = e
	}
	return out, nil
}

// of is the extension installed that it is; not ok for none.
func (in installed) of(it market.Item) (c.Extension, bool) {
	e, ok := in[market.IDOf(it)]
	return e, ok && fullName(e) == it.Name
}

// inPlaceOf is the name of the extension installed under the ID of it that
// is another publisher's, or says no publisher; "" for none. It cannot be
// installed beside it, nor may take its place.
func (in installed) inPlaceOf(it market.Item) string {
	e, ok := in[market.IDOf(it)]
	if !ok || fullName(e) == it.Name {
		return ""
	}
	return fullName(e)
}

// offered is the version of it that s offers an app at appVersion: for one
// installed from s, among those a key may update it to (mayTake); the one
// anybody is offered when that leaves none. Not ok when none fits the app.
func (in installed) offered(s market.Source, it market.Item, appVersion string) (market.Version, bool) {
	if e, ok := in.of(it); ok && e.Source == s.ID {
		if v, ok := market.Offered(mayTake(s, it, e), appVersion); ok {
			return v, true
		}
	}
	return market.Offered(it, appVersion)
}

// shown is the version a page of it shows: the one offered, or the newest
// when none fits the app, which the page says.
func (in installed) shown(s market.Source, it market.Item, appVersion string) (market.Version, bool) {
	if v, ok := in.offered(s, it, appVersion); ok {
		return v, true
	}
	if len(it.Versions) == 0 {
		return market.Version{}, false
	}
	return it.Versions[0], true
}

// mayTake is it with only the versions s may update e to (mayUpdate).
func mayTake(s market.Source, it market.Item, e c.Extension) market.Item {
	it.Versions = slices.DeleteFunc(slices.Clone(it.Versions), func(v market.Version) bool { return !mayUpdate(s, e, v) })
	return it
}

// updates says whether v, of s, is an update of e: later, from where e
// came, and signed by a key that may update it.
func updates(s market.Source, e c.Extension, v market.Version) bool {
	return e.Source == s.ID && market.Later(v, e.Version) && mayUpdate(s, e, v)
}
