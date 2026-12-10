package extensions

import (
	"context"

	"reflib/internal/api"
)

// The packages' versions as the UI calls them (board 192).

var _ api.ExtensionVersionAPI = (*ExtensionService)(nil)

// ReviewFile checks a .smidja-extension against the extension with its ID.
func (s *ExtensionService) ReviewFile(ctx context.Context, path string) (api.ExtensionReview, error) {
	return s.x.ReviewFile(ctx, path)
}

// PendingUpdate is the review of the update waiting.
func (s *ExtensionService) PendingUpdate(id string) (api.ExtensionReview, error) {
	return s.x.PendingUpdate(context.Background(), id)
}

// Update installs the update waiting, granting the new permissions ticked.
func (s *ExtensionService) Update(ctx context.Context, id string, ticked []string) error {
	return s.x.Update(ctx, id, ticked)
}

// Forget drops the update waiting.
func (s *ExtensionService) Forget(id string) error {
	return s.x.Forget(context.Background(), id)
}

// GoBack swaps the version in use and the previous one kept.
func (s *ExtensionService) GoBack(ctx context.Context, id string) error {
	return s.x.GoBack(ctx, id)
}
