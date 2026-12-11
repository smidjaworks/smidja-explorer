package extensions

import (
	"context"

	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/reach"
)

// An item's README (board 208; the marketplace's decision 0015): read
// apart from the package when its page opens, a request in Privacy › Sent,
// checked against the index's size and SHA-256, and kept for the run so
// the page opened again asks nothing.

// Readme is the README the source lists for version of the item name ("" the
// one offered); "" when it lists none.
func (x *Extensions) Readme(ctx context.Context, source, name, version string) (string, error) {
	_, it, err := x.listed(ctx, source, name)
	if err != nil {
		return "", err
	}
	v, ok := versionOf(it, version, x.b.Version)
	if !ok {
		return "", errItemUnknown(source, name, version)
	}
	if v.ReadmeURL == "" {
		return "", nil
	}
	if text, ok := x.keptReadme(v.ReadmeSHA256); ok {
		return text, nil
	}
	if _, err := x.reachable(ctx, source); err != nil {
		return "", err
	}
	r, _ := x.readOf(source)
	text, err := x.market.client.Readme(ctx, source, r.IndexURL, v)
	if err != nil {
		return "", errRead(source, reach.FailureCode(err))
	}
	x.market.mu.Lock()
	x.market.readmes[v.ReadmeSHA256] = text
	x.market.mu.Unlock()
	return text, nil
}

// versionOf is the version of it named, or for "" the one offered to an
// app at appVersion (the newest when none fits).
func versionOf(it market.Item, version, appVersion string) (market.Version, bool) {
	if version == "" {
		if v, ok := market.Offered(it, appVersion); ok {
			return v, true
		}
		if len(it.Versions) > 0 {
			return it.Versions[0], true
		}
		return market.Version{}, false
	}
	for _, v := range it.Versions {
		if v.Version == version {
			return v, true
		}
	}
	return market.Version{}, false
}

// keptReadme is a README read in this run, by its SHA-256.
func (x *Extensions) keptReadme(sum string) (string, bool) {
	x.market.mu.Lock()
	defer x.market.mu.Unlock()
	text, ok := x.market.readmes[sum]
	return text, ok
}
