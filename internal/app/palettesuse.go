package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/feature/palettes"
	"reflib/internal/palette"
)

// The palettes' ties to the rest of the app (ADR 0069 step 14): their
// wiring beside the thumbnails, and the Settings service's save of a
// recent colour.

// UsePalettes has the palettes made as the thumbnails are and filled in
// the background: held with the backlog, on its line of the Queue. Call it
// after StartThumbWork and UseBacklog.
func (k *Core) UsePalettes(p *palettes.Palettes) {
	k.Palettes = p
	k.Runner.Add(p)
	if k.Thumbs != nil {
		k.Thumbs.Coloured = p.Made
	}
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
	kept, err := palettes.StoredRecentColours(ctx, s.core.Lib)
	if err != nil {
		return nil, err
	}
	next := palettes.NextRecentColours(kept, code)
	return next, s.core.Put(ctx, palettes.KeyRecentColours, next)
}
