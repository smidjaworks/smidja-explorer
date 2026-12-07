package app

import (
	"context"
	"log"

	"reflib/internal/api"
)

// The governor's limits as the settings store them and the UI changes
// them (ADR 0021).

// loadLimits hands the stored limits to the governor.
func (k *Core) loadLimits(ctx context.Context) error {
	l, err := storedLimits(ctx, k.Lib)
	if k.Governor != nil {
		k.Governor.SetLimits(l)
	}
	return err
}

// PutLimits checks and stores the limits and hands them to the governor,
// which follows them at once.
func (k *Core) PutLimits(ctx context.Context, l api.BackgroundLimits) error {
	if err := checkLimits(l); err != nil {
		return err
	}
	if err := k.Put(ctx, keyLimits, l); err != nil {
		return err
	}
	if k.Governor != nil && k.Governor.SetLimits(l) {
		log.Printf("governor: limits %+v", l)
	}
	return nil
}

// BackgroundLimits are the limits stored, their defaults and bounds.
func (s *SettingsService) BackgroundLimits() (api.BackgroundLimitsState, error) {
	l, err := storedLimits(context.Background(), s.core.Lib)
	if err != nil {
		return api.BackgroundLimitsState{}, storeError(err, errNotBuilt())
	}
	return api.BackgroundLimitsState{Values: l, Defaults: DefaultLimits, Min: limitsMin, Max: limitsMax}, nil
}

// SetBackgroundLimits stores the limits; one out of its bounds refuses all.
func (s *SettingsService) SetBackgroundLimits(l api.BackgroundLimits) error {
	return s.core.PutLimits(context.Background(), l)
}

// ResetBackgroundLimits goes back to the defaults and returns them.
func (s *SettingsService) ResetBackgroundLimits() (api.BackgroundLimits, error) {
	if err := s.core.PutLimits(context.Background(), DefaultLimits); err != nil {
		return api.BackgroundLimits{}, err
	}
	return DefaultLimits, nil
}
