package extensions

import (
	"context"

	"reflib/internal/extensions/conform"
)

// Test runs the conformance checks (internal/extensions/conform) against
// the tool of the extension id, on or off: with generated data only, never
// a file of the library. A tool the app starts must be running.
func (x *Extensions) Test(ctx context.Context, id string) ([]conform.Result, error) {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return nil, storeError(err)
	}
	address, err := x.address(ctx, e)
	if err != nil {
		return nil, err
	}
	return conform.Check(ctx, address, conform.Options{Key: e.CallKey, AppVersion: x.b.Version, Timeouts: x.Timeouts}), nil
}

// Reach makes the handshake of the extension id now: Try again. The
// error says why it did not match; what it found is in the list either
// way.
func (x *Extensions) Reach(ctx context.Context, id string) error {
	all, err := x.AllOn(ctx)
	if err != nil {
		return storeError(err)
	}
	if !all {
		return errAllOff()
	}
	return x.handshake(ctx, id)
}
