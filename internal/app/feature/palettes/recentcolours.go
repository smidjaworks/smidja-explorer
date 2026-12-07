package palettes

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/setting"

	c "reflib/internal/contracts"
)

// The colours last searched by (board 78): the picker's Recent and the
// list under the field while color: is typed. Newest first, at most
// api.RecentColoursKept, each "#rrggbb" in lower case.

// KeyRecentColours is the setting that keeps them.
const KeyRecentColours = "recentColours"

// StoredRecentColours are the recent colours; none until a colour is
// searched by.
func StoredRecentColours(ctx context.Context, store c.SettingsStore) ([]string, error) {
	kept, err := setting.ReadOr(ctx, store, KeyRecentColours, []string{})
	if kept == nil {
		kept = []string{}
	}
	return kept, err
}

// NextRecentColours are the recent colours kept with code first: once
// each, at most api.RecentColoursKept.
func NextRecentColours(kept []string, code string) []string {
	next := append([]string{code}, slices.DeleteFunc(kept, func(h string) bool { return h == code })...)
	if len(next) > api.RecentColoursKept {
		next = next[:api.RecentColoursKept]
	}
	return next
}
