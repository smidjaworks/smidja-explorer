package extensions

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
	"reflib/internal/conv"
	"reflib/internal/extensions/market"
	"reflib/internal/extensions/pack"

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
func (m revokedMark) holds(e market.Installed) bool {
	return (m.Version != "" && m.Version == e.Version) || (m.Key != "" && m.Key == e.Signer)
}

// revokedMarks are the marks kept, by extension: one for each source that
// revoked it.
type revokedMarks map[string]markList

// markList is an extension's marks. An earlier version of the app kept
// one, not in a list, which reads too.
type markList []revokedMark

// UnmarshalJSON reads a list of marks, or the one of an earlier version.
func (l *markList) UnmarshalJSON(raw []byte) error {
	var one revokedMark
	if err := json.Unmarshal(raw, &one); err == nil {
		*l = markList{one}
		return nil
	}
	var all []revokedMark
	err := json.Unmarshal(raw, &all)
	*l = all
	return err
}

// holding is the first mark kept that holds for e; not ok for none.
func (ms revokedMarks) holding(e market.Installed) (revokedMark, bool) {
	i := slices.IndexFunc(ms[e.ID], func(m revokedMark) bool { return m.holds(e) })
	if i < 0 {
		return revokedMark{}, false
	}
	return ms[e.ID][i], true
}

// put keeps mark of the extension e, on or not, in place of its source's
// before: WasOn as the marks that hold say, else on. It says whether the
// marks changed.
func (ms revokedMarks) put(e market.Installed, mark revokedMark, on bool) bool {
	mark.WasOn = on
	if held, ok := ms.holding(e); ok {
		mark.WasOn = on || held.WasOn
	}
	i := slices.IndexFunc(ms[e.ID], func(m revokedMark) bool { return m.Source == mark.Source })
	switch {
	case i < 0:
		ms[e.ID] = append(ms[e.ID], mark)
	case ms[e.ID][i] == mark:
		return false
	default:
		ms[e.ID][i] = mark
	}
	return true
}

// revokedMarks are the marks kept, by extension.
func (x *Extensions) revokedMarks(ctx context.Context) (revokedMarks, error) {
	return setting.Read[revokedMarks](ctx, x.store, keyMarketRevoked)
}

// revokedBy is what a source revoked of e, as it is or as it would be
// installed: the mark kept that holds for it, else what the sources read
// in this run say. It is the one answer an add, an update, Go back and
// the switch go by.
func (x *Extensions) revokedBy(ctx context.Context, e c.Extension) (revokedMark, bool, error) {
	marks, err := x.revokedMarks(ctx)
	if err != nil {
		return revokedMark{}, false, storeError(err)
	}
	if m, ok := marks.holding(installedAs(e, "")); ok {
		return m, true, nil
	}
	set, err := x.marketSettings(ctx)
	if err != nil {
		return revokedMark{}, false, storeError(err)
	}
	for _, s := range x.sources(set) {
		if r, ok := x.readOf(s.ID); ok {
			if rs := revocationsOf(s, r.Index, []c.Extension{e}); len(rs) > 0 {
				return markOf(s, rs[0]), true, nil
			}
		}
	}
	return revokedMark{}, false, nil
}

// revocationsOf is what the index idx of s revokes of rows.
func revocationsOf(s market.Source, idx market.Index, rows []c.Extension) []market.Revocation {
	installed := conv.Map(rows, func(e c.Extension) market.Installed { return installedAs(e, s.ID) })
	return market.Revocations(installed, idx, s.Kind == market.KindMarketplace && !s.Owner)
}

// markOf is r, of the source s, as it is kept.
func markOf(s market.Source, r market.Revocation) revokedMark {
	return revokedMark{Source: s.ID, Version: r.Version, Key: r.Key, Reason: r.Reason, AtMs: msOf(r.At)}
}

// applyRevoked keeps a mark of each extension the index of s revokes, then
// switches each off, and gives those newly revoked or found on. The marks
// are written first: one whose switch-off fails is known as revoked, and
// switched off at the next read. No install runs meanwhile.
func (x *Extensions) applyRevoked(ctx context.Context, s market.Source, idx market.Index) ([]api.MarketRevoked, error) {
	x.installing.Lock()
	defer x.installing.Unlock()
	out := []api.MarketRevoked{}
	rows, err := x.store.Extensions(ctx)
	if err != nil {
		return out, storeError(err)
	}
	revoked := revocationsOf(s, idx, rows)
	if len(revoked) == 0 {
		return out, nil
	}
	_, err = changeMarket(ctx, x, keyMarketRevoked, func(marks *revokedMarks) (bool, error) {
		if *marks == nil {
			*marks = revokedMarks{}
		}
		changed := false
		for _, r := range revoked {
			e := rows[slices.IndexFunc(rows, func(e c.Extension) bool { return e.ID == r.ID })]
			mark := markOf(s, r)
			put := marks.put(installedAs(e, s.ID), mark, e.On)
			changed = changed || put
			if put || e.On {
				out = append(out, api.MarketRevoked{ID: r.ID, Source: s.ID, Version: r.Version, Key: r.Key, Reason: r.Reason, AtMs: mark.AtMs})
			}
		}
		return changed, nil
	})
	if err != nil {
		return nil, err
	}
	return out, x.switchOffRevoked(ctx, out)
}

// switchOffRevoked switches each of revoked off; one that fails leaves the
// others theirs, and is the error.
func (x *Extensions) switchOffRevoked(ctx context.Context, revoked []api.MarketRevoked) error {
	var failed error
	for _, r := range revoked {
		if err := x.Switch(ctx, r.ID, false); err != nil {
			failed = cmp.Or(failed, err)
			continue
		}
		logger.Warn("a market source revoked an extension; it is off", "extension", r.ID, "source", r.Source, "version", r.Version, "key", r.Key)
	}
	return failed
}

// dropRevoked drops the marks of the source, and switches on again each
// extension one of them kept off that was on before: the mark held for the
// version in use, and no other source revokes it.
func (x *Extensions) dropRevoked(ctx context.Context, source string) error {
	dropped := map[string]revokedMark{}
	_, err := changeMarket(ctx, x, keyMarketRevoked, func(marks *revokedMarks) (bool, error) {
		for id, list := range *marks {
			left := slices.DeleteFunc(slices.Clone(list), func(m revokedMark) bool {
				if m.Source == source {
					dropped[id] = m
				}
				return m.Source == source
			})
			(*marks)[id] = left
			if len(left) == 0 {
				delete(*marks, id)
			}
		}
		return len(dropped) > 0, nil
	})
	if err != nil {
		return err
	}
	for id, m := range dropped {
		e, err := x.store.Extension(ctx, id)
		if err != nil || !m.WasOn || !m.holds(installedAs(e, "")) {
			continue // removed, off before, or another version is in use: the owner's to switch
		}
		if err := x.Switch(ctx, id, true); err != nil {
			logger.Warn("an extension its removed source revoked stays off", "extension", id, "source", source, "err", err)
		}
	}
	return nil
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
		return errRefused(string(v.Reason), "", err.Error())
	}
	return x.notRevoked(ctx, c.Extension{ID: m.ID, Version: m.Version, Signer: v.Key, Manifest: raw})
}
