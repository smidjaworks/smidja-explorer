package extensions

import (
	"context"

	"reflib/internal/api"
)

// ExtensionMarketService is the marketplace's sources as the UI calls them
// (ADR 0076; the boards from 206): Settings › Extensions › Marketplace,
// Browse, an item's page, Install and Updates.
type ExtensionMarketService struct {
	x *Extensions
}

var _ api.ExtensionMarketAPI = (*ExtensionMarketService)(nil)

// NewExtensionMarketService is the service over the extensions' market
// sources.
func NewExtensionMarketService(x *Extensions) *ExtensionMarketService {
	return &ExtensionMarketService{x: x}
}

// State is the switch and the sources; it asks nothing.
func (s *ExtensionMarketService) State(ctx context.Context) (api.MarketState, error) {
	return s.x.MarketState(ctx)
}

// SwitchMarket switches reaching the marketplace on or off.
func (s *ExtensionMarketService) SwitchMarket(ctx context.Context, on bool) error {
	return s.x.SwitchMarket(ctx, on)
}

// SwitchSource switches one source on or off.
func (s *ExtensionMarketService) SwitchSource(ctx context.Context, id string, on bool) error {
	return s.x.SwitchSource(ctx, id, on)
}

// CheckSource reads an address and a key for AddSource.
func (s *ExtensionMarketService) CheckSource(base, key string) (api.MarketSourceCheck, error) {
	return CheckSource(base, key)
}

// AddSource adds the owner's source, its key's fingerprint confirmed.
func (s *ExtensionMarketService) AddSource(ctx context.Context, name, base, key, fingerprint string) (api.MarketSource, error) {
	return s.x.AddSource(ctx, name, base, key, fingerprint)
}

// RemoveSource removes a source the owner added.
func (s *ExtensionMarketService) RemoveSource(ctx context.Context, id string) error {
	return s.x.RemoveSource(ctx, id)
}

// RenameSource names a source the owner added.
func (s *ExtensionMarketService) RenameSource(ctx context.Context, id, name string) error {
	return s.x.RenameSource(ctx, id, name)
}

// SetDailyCheck switches the daily check of updates on or off.
func (s *ExtensionMarketService) SetDailyCheck(ctx context.Context, on bool) error {
	return s.x.SetDailyCheck(ctx, on)
}

// Refresh reads a source again, or every one on for "".
func (s *ExtensionMarketService) Refresh(ctx context.Context, source string) (api.MarketRead, error) {
	return s.x.Refresh(ctx, source)
}

// Browse is every item the sources read in this run list.
func (s *ExtensionMarketService) Browse(ctx context.Context) ([]api.MarketItem, error) {
	return s.x.Browse(ctx)
}

// Item is an item's page.
func (s *ExtensionMarketService) Item(ctx context.Context, source, name string) (api.MarketItemDetails, error) {
	return s.x.Item(ctx, source, name)
}

// Readme reads the README of a version of an item, checked.
func (s *ExtensionMarketService) Readme(ctx context.Context, source, name, version string) (string, error) {
	return s.x.Readme(ctx, source, name, version)
}

// Review downloads a version and reviews it as a file.
func (s *ExtensionMarketService) Review(ctx context.Context, source, name, version string) (api.ExtensionReview, error) {
	return s.x.Review(ctx, source, name, version)
}

// Install installs what Review read.
func (s *ExtensionMarketService) Install(ctx context.Context, source, name string, ticked []string) (api.Extension, error) {
	e, err := s.x.Install(ctx, source, name, ticked)
	if err != nil {
		return api.Extension{}, err
	}
	return s.x.View(ctx, e), nil
}

// Cancel drops what Review read of an item.
func (s *ExtensionMarketService) Cancel(ctx context.Context, source, name string) error {
	return s.x.Cancel(ctx, source, name)
}

// TakeOver gets the updates of one installed from a file or another
// source from this one, signed by the same key.
func (s *ExtensionMarketService) TakeOver(ctx context.Context, source, name string) (api.Extension, error) {
	e, err := s.x.TakeOver(ctx, source, name)
	if err != nil {
		return api.Extension{}, err
	}
	return s.x.View(ctx, e), nil
}

// Updates reads the sources the extensions came from and gives the
// updates offered.
func (s *ExtensionMarketService) Updates(ctx context.Context) (api.MarketUpdates, error) {
	u, err := s.x.MarketUpdates(ctx)
	if err == nil {
		s.x.newUpdates(u.Updates) // seen: the daily check tells only what comes after
	}
	return u, err
}
