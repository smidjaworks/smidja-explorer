package extensionmarket

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/setting"
	"reflib/internal/conv"
	"reflib/internal/extensions/market"

	c "reflib/internal/contracts"
)

// Revocation (formats.md §4 step 4; board 211, rule 6 and L3): a version
// a source revoked switches the extension off however it was installed (a
// source, a file); a key it revoked, when the extension came from it or it
// lists its item, or anywhere for the smidja marketplace. Off with the
// source's reason, it stays off until another version is in use (an
// update, Go back) or it is removed, or the source the owner added is
// removed: its marks go with it, and an extension it switched off that
// was on is switched on again (review 2026-12-11). The marks are kept in
// the settings, by extension. The version kept for Go back gets a mark too,
// as a restart forgets the lists read, but switches nothing off.

// revokedMark is what a source revoked of an extension.
type revokedMark struct {
	Source string `json:"source"`
	// Name is the item whose version is revoked, by its publisher's ID and
	// its own: another publisher's extension may have the same ID. "" when
	// the key is, and in a mark of an earlier version of the app, which
	// holds for any.
	Name    string `json:"name,omitempty"`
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
	return (m.Version != "" && m.Version == e.Version && m.of(e.Name)) || (m.Key != "" && m.Key == e.Signer)
}

// of says whether the mark is of the item name, or does not say of which.
func (m revokedMark) of(name string) bool { return m.Name == "" || m.Name == name }

// view is the mark of the extension id as the UI and the registry read it.
func (m revokedMark) view(id string) api.MarketRevoked {
	return api.MarketRevoked{ID: id, Source: m.Source, Version: m.Version, Key: m.Key, Reason: m.Reason, AtMs: m.AtMs}
}

// revokedMarks are the marks kept, by extension: one for each version or
// key of it a source revoked, so the mark of a later version never frees an
// earlier one.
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

// index is where the mark of the same source, item, version and key is kept
// of the extension id; below 0 for none.
func (ms revokedMarks) index(id string, mark revokedMark) int {
	return slices.IndexFunc(ms[id], func(m revokedMark) bool {
		return m.Source == mark.Source && m.Version == mark.Version && m.Key == mark.Key && m.of(mark.Name)
	})
}

// keep keeps mark of the extension id, of a version not in use, unless it
// is kept already; it says whether the marks changed.
func (ms revokedMarks) keep(id string, mark revokedMark) bool {
	if i := ms.index(id, mark); i >= 0 {
		unnamed := ms[id][i].Name != mark.Name
		ms[id][i].Name = mark.Name
		return unnamed
	}
	ms[id] = append(ms[id], mark)
	return true
}

// put keeps mark of the extension e, on or not, in place of the same one
// before: WasOn as the marks that hold say, else on. It says whether the
// marks changed.
func (ms revokedMarks) put(e market.Installed, mark revokedMark, on bool) bool {
	mark.WasOn = on
	if held, ok := ms.holding(e); ok {
		mark.WasOn = on || held.WasOn
	}
	i := ms.index(e.ID, mark)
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

// revokedMarks are the marks kept, by extension, but those of a source the
// owner added that is no longer listed: they went with it, and one an
// earlier version of the app left behind says nothing.
func (m *Market) revokedMarks(ctx context.Context) (revokedMarks, error) {
	marks, err := setting.Read[revokedMarks](ctx, m.store, keyMarketRevoked)
	if err != nil || len(marks) == 0 {
		return marks, err
	}
	set, err := m.marketSettings(ctx)
	if err != nil {
		return nil, err
	}
	gone := func(mark revokedMark) bool {
		_, listed := sourceOf(set.Added, mark.Source)
		return market.IsOwnerID(mark.Source) && !listed
	}
	for id, list := range marks {
		marks[id] = slices.DeleteFunc(list, gone)
	}
	return marks, nil
}

// RevokedBy is what a source revoked of e, as it is or as it would be
// installed: the mark kept that holds for it, else what the sources read
// in this run say. It is the one answer an add, an update, Go back and
// the switch go by, handed to the registry by the assembly.
func (m *Market) RevokedBy(ctx context.Context, e c.Extension) (api.MarketRevoked, bool, error) {
	marks, err := m.revokedMarks(ctx)
	if err != nil {
		return api.MarketRevoked{}, false, storeError(err)
	}
	if mark, ok := marks.holding(installedAs(e, "")); ok {
		return mark.view(e.ID), true, nil
	}
	set, err := m.marketSettings(ctx)
	if err != nil {
		return api.MarketRevoked{}, false, storeError(err)
	}
	for _, s := range m.sources(set) {
		if r, ok := m.readOf(s.ID); ok {
			if rs := revocationsOf(s, r.Index, []c.Extension{e}); len(rs) > 0 {
				return markOf(s, rs[0]).view(e.ID), true, nil
			}
		}
	}
	return api.MarketRevoked{}, false, nil
}

// revocationsOf is what the index idx of s revokes of rows.
func revocationsOf(s market.Source, idx market.Index, rows []c.Extension) []market.Revocation {
	installed := conv.Map(rows, func(e c.Extension) market.Installed { return installedAs(e, s.ID) })
	return market.Revocations(installed, idx, s.Kind == market.KindMarketplace && !s.Owner)
}

// markOf is r, of the source s, as it is kept.
func markOf(s market.Source, r market.Revocation) revokedMark {
	return revokedMark{Source: s.ID, Name: r.Name, Version: r.Version, Key: r.Key, Reason: r.Reason, AtMs: base.Ms(r.At)}
}

// applyRevoked keeps a mark of each extension the index of s revokes, and
// of each version kept for Go back it does, then switches each of the first
// off, and gives those newly revoked or found on. The marks are written
// first: one whose switch-off fails is known as revoked, and switched off
// at the next read. No install runs meanwhile.
func (m *Market) applyRevoked(ctx context.Context, s market.Source, idx market.Index) ([]api.MarketRevoked, error) {
	defer m.reg.HoldInstalls()()
	out := []api.MarketRevoked{}
	rows, err := m.store.Extensions(ctx)
	if err != nil {
		return out, storeError(err)
	}
	revoked := revocationsOf(s, idx, rows)
	previous := revocationsOf(s, idx, m.previousOf(ctx, rows))
	if len(revoked) == 0 && len(previous) == 0 {
		return out, nil
	}
	_, err = changeMarket(ctx, m, keyMarketRevoked, func(marks *revokedMarks) (bool, error) {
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
				out = append(out, mark.view(r.ID))
			}
		}
		for _, r := range previous {
			kept := marks.keep(r.ID, markOf(s, r))
			changed = changed || kept
		}
		return changed, nil
	})
	if err != nil {
		return nil, err
	}
	return out, m.switchOffRevoked(ctx, out)
}

// previousOf are rows as Go back would leave them, those with a version
// kept for it.
func (m *Market) previousOf(ctx context.Context, rows []c.Extension) []c.Extension {
	var out []c.Extension
	for _, e := range rows {
		if prev, ok := m.reg.Previous(ctx, e); ok {
			out = append(out, prev)
		}
	}
	return out
}

// switchOffRevoked switches each of revoked off; one that fails leaves the
// others theirs, and is the error.
func (m *Market) switchOffRevoked(ctx context.Context, revoked []api.MarketRevoked) error {
	var failed error
	for _, r := range revoked {
		if err := m.reg.Switch(ctx, r.ID, false); err != nil {
			failed = cmp.Or(failed, err)
			continue
		}
		logger.Warn("a market source revoked an extension; it is off", "extension", r.ID, "source", r.Source, "version", r.Version, "key", r.Key)
	}
	return failed
}

// dropRevoked drops the marks of the source and gives them, by extension.
func (m *Market) dropRevoked(ctx context.Context, source string) (revokedMarks, error) {
	dropped := revokedMarks{}
	_, err := changeMarket(ctx, m, keyMarketRevoked, func(marks *revokedMarks) (bool, error) {
		for id, list := range *marks {
			left := slices.DeleteFunc(slices.Clone(list), func(m revokedMark) bool {
				if m.Source == source {
					dropped[id] = append(dropped[id], m)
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
	return dropped, err
}

// switchOnAgain switches on each extension a dropped mark of the source
// kept off that was on before: the mark held for the version in use, and no
// other source revokes it.
func (m *Market) switchOnAgain(ctx context.Context, source string, dropped revokedMarks) {
	for id := range dropped {
		e, err := m.store.Extension(ctx, id)
		if err != nil {
			continue // removed
		}
		if mark, ok := dropped.holding(installedAs(e, "")); !ok || !mark.WasOn {
			continue // off before, or another version is in use: the owner's to switch
		}
		if err := m.reg.Switch(ctx, id, true); err != nil {
			logger.Warn("an extension its removed source revoked stays off", "extension", id, "source", source, "err", err)
		}
	}
}
