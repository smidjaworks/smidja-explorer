package extensions

import (
	"context"
	"errors"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/extensions/market"

	c "reflib/internal/contracts"
)

// Taking over the updates (ADR 0076, board 208): an extension installed
// from a file, a folder, an address or another source, that a source
// lists signed by the same key, gets its updates from that source once
// the owner confirms. Only the same key; never on its own.

// takesOver says whether source may take over e's updates: e came from
// elsewhere, is signed, and source lists a version of it signed by e's key.
func takesOver(e c.Extension, source string, it market.Item) bool {
	if e.Source == source || e.Signer == "" {
		return false
	}
	return slices.ContainsFunc(it.Versions, func(v market.Version) bool { return v.Key == e.Signer })
}

// TakeOver records source as where the extension the item name of source
// names gets its updates: refused unless takesOver. When the source lists
// the version installed, its level becomes the one listed. Nothing is
// asked of the source; its last read is the one read.
func (x *Extensions) TakeOver(ctx context.Context, source, name string) (c.Extension, error) {
	if _, err := x.reachable(ctx, source); err != nil {
		return c.Extension{}, err
	}
	_, it, err := x.listed(ctx, source, name)
	if err != nil {
		return c.Extension{}, err
	}
	if r, _ := x.readOf(source); x.expired(r) {
		return c.Extension{}, errRead(source, market.RefusedExpired)
	}
	id := market.IDOf(it)
	x.installing.Lock()
	defer x.installing.Unlock()
	e, err := x.store.Extension(ctx, id)
	switch {
	case errors.Is(err, c.ErrNoRow):
		return e, errTakeOver(source, name)
	case err != nil:
		return e, storeError(err)
	case fullName(e) != it.Name || !takesOver(e, source, it):
		return e, errTakeOver(source, name)
	}
	if err := x.store.SetExtensionSource(ctx, id, source, true); err != nil {
		return e, storeError(err)
	}
	if v, ok := market.VersionOf(it, e.Version); ok && v.Key == e.Signer {
		if err := x.store.SetExtensionLevel(ctx, id, string(v.Level)); err != nil {
			return e, storeError(err)
		}
	}
	x.changed(nil)
	logger.Info("an extension's updates come from a market source now", "extension", id, "source", source, "was", e.Source)
	return x.store.Extension(ctx, id)
}

func errTakeOver(source, name string) error {
	return apierr.New(api.APIInvalid, api.ReasonMarketTakeOver, "The source "+source+" cannot give the updates of "+name,
		map[string]string{valSource: source, valName: name})
}
