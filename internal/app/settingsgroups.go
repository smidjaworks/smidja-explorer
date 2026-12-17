package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/filegroups"

	c "reflib/internal/contracts"
)

// The settings of the file groups (ADR 0083, board 257): which are found by
// their names, and whether a group shows as one tile.

// grouperSwitch is the switch of one of filegroups.All, by the grouper's
// name.
type grouperSwitch struct {
	grouper string
	key     string
	start   bool // until the owner changes it
	of      func(s *api.Settings) *bool
}

var grouperSwitches = []grouperSwitch{
	{"subtitles", "groupSubtitles", true, func(s *api.Settings) *bool { return &s.GroupSubtitles }},
	{"sidecars", "groupSidecars", true, func(s *api.Settings) *bool { return &s.GroupSidecars }},
	{"rawpair", "groupRaws", false, func(s *api.Settings) *bool { return &s.GroupRaws }},
}

// groupingOut adds the groups' switches.
func (k *Core) groupingOut(ctx context.Context, s *api.Settings) error {
	var err error
	if s.FoldGroups, err = readSettingOr(ctx, k.Lib, keyFoldGroups, true); err != nil {
		return err
	}
	for _, sw := range grouperSwitches {
		if *sw.of(s), err = readSettingOr(ctx, k.Lib, sw.key, sw.start); err != nil {
			return err
		}
	}
	return nil
}

// LoadGrouping hands the stored switches to the browse and the scanner.
func (k *Core) LoadGrouping(ctx context.Context) error {
	var s api.Settings
	if err := k.groupingOut(ctx, &s); err != nil {
		return err
	}
	k.FoldGroups.Store(s.FoldGroups)
	k.Scan.SetGroupers(groupersOn(s))
	return nil
}

// groupersOn are the groupers the settings have on, in their order.
func groupersOn(s api.Settings) []c.FileGrouper {
	on := map[string]bool{}
	for _, sw := range grouperSwitches {
		on[sw.grouper] = *sw.of(&s)
	}
	out := []c.FileGrouper{}
	for _, g := range filegroups.All() {
		if on[g.Name()] {
			out = append(out, g)
		}
	}
	return out
}

// putGrouping stores the switches. When what is grouped changes, the
// library folders are walked again: the names decide the groups.
func (k *Core) putGrouping(ctx context.Context, next api.Settings) error {
	var now api.Settings
	if err := k.groupingOut(ctx, &now); err != nil {
		return err
	}
	if err := k.Put(ctx, keyFoldGroups, next.FoldGroups); err != nil {
		return err
	}
	k.FoldGroups.Store(next.FoldGroups)
	changed := false
	for _, sw := range grouperSwitches {
		on := *sw.of(&next)
		if err := k.Put(ctx, sw.key, on); err != nil {
			return err
		}
		changed = changed || on != *sw.of(&now)
	}
	if !changed {
		return nil
	}
	k.Scan.SetGroupers(groupersOn(next))
	return storeError(k.ScanLibrary(ctx), errFolderUnknown())
}
