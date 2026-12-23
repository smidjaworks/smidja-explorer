package extensions

import (
	"context"

	"reflib/internal/extensions/conform"

	c "reflib/internal/contracts"
)

// Test runs the conformance checks (internal/extensions/conform) against
// the tool of the extension id, on or off, while the switch for all is
// on: with generated data only, never a file of the library. A tool the
// app starts is started for it, and counted as called while the checks
// run (the crash marker, its idle time).
func (x *Extensions) Test(ctx context.Context, id string) ([]conform.Result, error) {
	e, err := x.askable(ctx, id)
	if err != nil {
		return nil, err
	}
	address, err := x.address(ctx, e)
	if err != nil {
		return nil, err
	}
	x.calls.begin(id)
	x.touch(id)
	defer func() {
		x.touch(id)
		x.calls.end(id)
	}()
	return conform.Check(ctx, address, conform.Options{
		Key: e.CallKey, AppVersion: x.b.Version, Timeouts: x.Timeouts, InlineHTML: e.Form == c.ExtensionAddress,
	}), nil
}

// Reach makes the handshake of the extension id now: Try again. The
// error says why it did not match; what it found is in the list either
// way.
func (x *Extensions) Reach(ctx context.Context, id string) error {
	if _, err := x.askable(ctx, id); err != nil {
		return err
	}
	return x.handshake(ctx, id)
}

// askable is the extension id's row when the owner may have it asked, on or
// off: the switch for all on, and no source revoked it.
func (x *Extensions) askable(ctx context.Context, id string) (c.Extension, error) {
	all, err := x.AllOn(ctx)
	if err != nil {
		return c.Extension{}, storeError(err)
	}
	if !all {
		return c.Extension{}, errAllOff()
	}
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return c.Extension{}, storeError(err)
	}
	return e, x.notRevoked(ctx, e)
}
