package extensions

import (
	"context"
	"encoding/json"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/extensions/pack"

	c "reflib/internal/contracts"
)

// The registry and the marketplace (ADR 0076), a feature of its own
// (feature/extensionmarket): what the registry asks of it (Marketplace),
// and what it offers it for a package a source lists, which goes the way a
// file's does.

// Marketplace is what the registry asks of the marketplace's sources,
// handed in by the assembly; the zero value is no marketplace, which
// revoked nothing.
type Marketplace struct {
	// RevokedBy is what a source revoked of e, as it is or as it would be
	// installed.
	RevokedBy func(ctx context.Context, e c.Extension) (api.MarketRevoked, bool, error)
	// SourceName is the name of the source id, "" for none.
	SourceName func(ctx context.Context, id string) string
	// Start and Stop start and end its daily check with the extensions'
	// job.
	Start, Stop func()
}

// revokedBy is what a source revoked of e.
func (x *Extensions) revokedBy(ctx context.Context, e c.Extension) (api.MarketRevoked, bool, error) {
	if x.Market.RevokedBy == nil {
		return api.MarketRevoked{}, false, nil
	}
	return x.Market.RevokedBy(ctx, e)
}

// sourceName is the name of the source id, "" for none.
func (x *Extensions) sourceName(ctx context.Context, id string) string {
	if x.Market.SourceName == nil {
		return ""
	}
	return x.Market.SourceName(ctx, id)
}

// startMarket starts the marketplace's daily check, if there is one.
func (x *Extensions) startMarket() {
	if x.Market.Start != nil {
		x.Market.Start()
	}
}

// stopMarket ends the marketplace's daily check, if there is one.
func (x *Extensions) stopMarket() {
	if x.Market.Stop != nil {
		x.Market.Stop()
	}
}

// notRevoked refuses e, as it is or as it would be installed, when a
// source revoked it.
func (x *Extensions) notRevoked(ctx context.Context, e c.Extension) error {
	m, ok, err := x.revokedBy(ctx, e)
	if err != nil || !ok {
		return err
	}
	return apierr.New(api.APIInvalid, api.ReasonMarketRevoked, "The source revoked "+e.ID+": "+m.Reason,
		map[string]string{"id": e.ID, "reason": m.Reason})
}

// packageNotRevoked refuses the package v when a source revoked it.
func (x *Extensions) packageNotRevoked(ctx context.Context, v pack.Verdict) error {
	m := v.Manifest.Manifest
	raw, err := json.Marshal(m)
	if err != nil {
		return apierr.ExtensionRefused(string(v.Reason), "", err.Error())
	}
	return x.notRevoked(ctx, c.Extension{ID: m.ID, Version: m.Version, Signer: v.Key, Manifest: raw})
}

// ForgetListed drops the update of id waiting when it is the one reviewed
// from path: none, or another file's, stays as it is.
func (x *Extensions) ForgetListed(ctx context.Context, id, path string) error {
	var w *waiting
	x.with(id, func(h *held) { w = h.waiting })
	if w == nil || w.path != path {
		return nil
	}
	return x.Forget(ctx, id)
}

// HoldInstalls keeps every add, update, go back, agreement and removal
// waiting until release is called.
func (x *Extensions) HoldInstalls() (release func()) {
	x.installing.Lock()
	return x.installing.Unlock
}

// Changed tells the UI the extensions changed.
func (x *Extensions) Changed() { x.changed(nil) }

// Rev is the last change told to the UI.
func (x *Extensions) Rev() api.Rev { return x.revs.Last() }
