package app

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/palette"
)

// The colours last searched by (board 78): the picker's Recent and the
// list under the field while color: is typed. Newest first, at most
// api.RecentColoursKept, each "#rrggbb" in lower case.

const keyRecentColours = "recentColours"

// storedRecentColours are the recent colours; none until a colour is searched by.
func (k *Core) storedRecentColours(ctx context.Context) ([]string, error) {
	kept, err := readSettingOr(ctx, k.Lib, keyRecentColours, []string{})
	if kept == nil {
		kept = []string{}
	}
	return kept, err
}

// SaveRecentColour puts a colour first among the recent ones, with a call
// of its own like the folds, and returns them.
func (s *SettingsService) SaveRecentColour(hex string) ([]string, error) {
	code, ok := palette.HexCode(hex)
	if !ok {
		return nil, fail(api.APIInvalid, api.ReasonNotColour, "Not a colour", map[string]string{"value": hex})
	}
	ctx := context.Background()
	s.lists.Lock()
	defer s.lists.Unlock()
	kept, err := s.core.storedRecentColours(ctx)
	if err != nil {
		return nil, err
	}
	next := append([]string{code}, slices.DeleteFunc(kept, func(h string) bool { return h == code })...)
	if len(next) > api.RecentColoursKept {
		next = next[:api.RecentColoursKept]
	}
	return next, s.core.put(ctx, keyRecentColours, next)
}
