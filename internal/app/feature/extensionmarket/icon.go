package extensionmarket

import (
	"context"

	"reflib/internal/extensions"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/market/reach"
)

// An item's own picture (boards 207, 225): asked of its source when a card
// or a page that names it is drawn, a request in Privacy › Sent, checked
// against the index's SHA-256 and as an installed extension's is, and kept
// for the run. The UI names it by that SHA-256 alone, and only one that a
// source read in this run lists is asked for.

// Icon is the picture whose SHA-256 is sum, of a version a source read in
// this run lists; an error when none does, or when it cannot be had.
func (m *Market) Icon(ctx context.Context, sum string) (extensions.IconPicture, error) {
	if pic, ok := m.keptIcon(sum); ok {
		if len(pic.Data) == 0 {
			return pic, errIconUnknown(sum)
		}
		return pic, nil
	}
	set, err := m.marketSettings(ctx)
	if err != nil {
		return extensions.IconPicture{}, storeError(err)
	}
	err = errIconUnknown(sum)
	for _, s := range m.sources(set) {
		r, _ := m.readOf(s.ID)
		v, ok := versionWithIcon(r.Index, sum)
		if !ok {
			continue
		}
		if _, off := m.reachable(ctx, s.ID); off != nil {
			err = off
			continue
		}
		pic, failed := m.client.Icon(ctx, s.ID, r.IndexURL, v)
		if failed == nil || reach.FailureCode(failed) == reach.FailedCheck {
			m.keepIcon(sum, pic)
		}
		if failed == nil {
			return pic, nil
		}
		err = errRead(s.ID, reach.FailureCode(failed))
	}
	return extensions.IconPicture{}, err
}

// versionWithIcon is a version idx lists whose picture has the SHA-256 sum.
func versionWithIcon(idx market.Index, sum string) (market.Version, bool) {
	for _, it := range idx.Items {
		for _, v := range it.Versions {
			if v.HasIcon() && v.IconSHA256 == sum {
				return v, true
			}
		}
	}
	return market.Version{}, false
}

// keptIcon is a picture asked for in this run, by its SHA-256; one without
// data was refused, and is not asked for again.
func (m *Market) keptIcon(sum string) (extensions.IconPicture, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	pic, ok := m.icons[sum]
	return pic, ok
}

func (m *Market) keepIcon(sum string, pic extensions.IconPicture) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.icons[sum] = pic
}

func errIconUnknown(sum string) error { return errItemUnknown("", "a picture "+sum, "") }
