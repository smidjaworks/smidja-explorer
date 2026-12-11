package extensions

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
	"reflib/internal/extensions/market"

	c "reflib/internal/contracts"
)

// cExtension is a row of the store, named for the market's files.
type cExtension = c.Extension

// Revocation (formats.md §4 step 4; board 211, rule 6 and L3): a version
// a source revoked switches the extension off however it was installed (a
// source, a file); a key it revoked, when the extension came from it or it
// lists its item, or anywhere for the smidja marketplace. Off with the
// source's reason, it stays off until another version is in use (an
// update, Go back) or it is removed, or the source the owner added is
// removed: its marks go with it, and an extension it switched off that
// was on is switched on again (review 2026-12-11). The marks are kept in
// the settings, by extension.

// revokedMark is what a source revoked of an extension.
type revokedMark struct {
	Source  string `json:"source"`
	Version string `json:"version,omitempty"` // the version revoked; "" when its key is
	Key     string `json:"key,omitempty"`     // the key revoked
	Reason  string `json:"reason"`
	AtMs    int64  `json:"atMs"`
	// WasOn says the extension was on before the first revocation of
	// those kept; one the owner had switched off stays off when the mark
	// goes with its source.
	WasOn bool `json:"wasOn,omitempty"`
}

// holds says whether the mark still holds for e: its version or its key
// the one revoked.
func (m revokedMark) holds(e c.Extension) bool {
	return (m.Version != "" && m.Version == e.Version) || (m.Key != "" && m.Key == e.Signer)
}

// revokedMarks are the marks kept, by extension.
func (x *Extensions) revokedMarks(ctx context.Context) map[string]revokedMark {
	marks, err := setting.Read[map[string]revokedMark](ctx, x.store, keyMarketRevoked)
	if err != nil || marks == nil {
		return map[string]revokedMark{}
	}
	return marks
}

// revokedOf is the mark that holds for e; not ok for none.
func (x *Extensions) revokedOf(ctx context.Context, e c.Extension) (revokedMark, bool) {
	m, ok := x.revokedMarks(ctx)[e.ID]
	return m, ok && m.holds(e)
}

// applyRevoked switches off each extension the index of s revokes, keeps
// the marks, and gives those newly revoked.
func (x *Extensions) applyRevoked(ctx context.Context, s market.Source, idx market.Index) ([]api.MarketRevoked, error) {
	source := s.ID
	installed, err := x.installedFor(ctx, source)
	if err != nil {
		return nil, storeError(err)
	}
	marks := x.revokedMarks(ctx)
	out := []api.MarketRevoked{}
	for _, r := range market.Revocations(installed, idx, s.Kind == market.KindMarketplace && !s.Owner) {
		mark := revokedMark{Source: source, Version: r.Version, Key: r.Key, Reason: r.Reason, AtMs: msOf(r.At)}
		mark.WasOn = x.wasOn(ctx, marks, r.ID)
		if marks[r.ID] == mark {
			continue
		}
		marks[r.ID] = mark
		if err := x.Switch(ctx, r.ID, false); err != nil {
			return out, err
		}
		logger.Warn("a market source revoked an extension; it is off", "extension", r.ID, "source", source, "version", r.Version, "key", r.Key)
		out = append(out, api.MarketRevoked{ID: r.ID, Source: source, Version: r.Version, Key: r.Key, Reason: r.Reason, AtMs: mark.AtMs})
	}
	if len(out) == 0 {
		return out, nil
	}
	return out, storeErrorOr(setting.Write(ctx, x.store, keyMarketRevoked, marks))
}

// wasOn says whether the extension id was on before the marks: as the
// mark kept for it says while that holds, else as it is now.
func (x *Extensions) wasOn(ctx context.Context, marks map[string]revokedMark, id string) bool {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return false
	}
	if m, ok := marks[id]; ok && m.holds(e) {
		return m.WasOn
	}
	return e.On
}

// dropRevoked drops the marks of the source, and switches on again each
// extension one of them switched off that was on before.
func (x *Extensions) dropRevoked(ctx context.Context, source string) error {
	marks := x.revokedMarks(ctx)
	dropped, on := false, []string{}
	for id, m := range marks {
		if m.Source != source {
			continue
		}
		delete(marks, id)
		dropped = true
		if m.WasOn {
			on = append(on, id)
		}
	}
	if !dropped {
		return nil
	}
	if err := setting.Write(ctx, x.store, keyMarketRevoked, marks); err != nil {
		return storeError(err)
	}
	for _, id := range on {
		if err := x.Switch(ctx, id, true); err != nil {
			logger.Warn("an extension its removed source revoked stays off", "extension", id, "source", source, "err", err)
		}
	}
	return nil
}

// storeErrorOr is a store's error as the UI gets it; nil for none.
func storeErrorOr(err error) error {
	if err == nil {
		return nil
	}
	return storeError(err)
}

// notRevoked refuses to switch e on while a mark holds for it.
func (x *Extensions) notRevoked(ctx context.Context, e c.Extension) error {
	m, ok := x.revokedOf(ctx, e)
	if !ok {
		return nil
	}
	return apierr.New(api.APIInvalid, api.ReasonMarketRevoked, "The source revoked "+e.ID+": "+m.Reason,
		map[string]string{"id": e.ID, "reason": m.Reason})
}
