package extensionmarket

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
func (m *Market) Readme(ctx context.Context, source, name, version string) (string, error) {
	s, it, err := m.listed(ctx, source, name)
	if err != nil {
		return "", err
	}
	in, err := m.installedNow(ctx)
	if err != nil {
		return "", err
	}
	v, ok := market.VersionOf(it, version)
	if version == "" {
		v, ok = in.shown(s, it, m.b.Version)
	}
	if !ok {
		return "", errItemUnknown(source, name, version)
	}
	if v.ReadmeURL == "" {
		return "", nil
	}
	if text, ok := m.keptReadme(v.ReadmeSHA256); ok {
		return text, nil
	}
	if _, err := m.reachable(ctx, source); err != nil {
		return "", err
	}
	r, _ := m.readOf(source)
	text, err := m.client.Readme(ctx, source, r.IndexURL, v)
	if err != nil {
		return "", errRead(source, reach.FailureCode(err))
	}
	m.mu.Lock()
	m.readmes[v.ReadmeSHA256] = text
	m.mu.Unlock()
	return text, nil
}

// keptReadme is a README read in this run, by its SHA-256.
func (m *Market) keptReadme(sum string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	text, ok := m.readmes[sum]
	return text, ok
}
