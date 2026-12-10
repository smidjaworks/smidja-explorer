package extensions

import (
	"context"

	"reflib/internal/api"
)

// The packages' versions as the UI calls them (board 192).

var _ api.ExtensionVersionAPI = (*ExtensionService)(nil)

// ReviewFile checks a .smidja-extension against the extension with its ID.
func (s *ExtensionService) ReviewFile(path string) (api.ExtensionReview, error) {
	return s.x.ReviewFile(context.Background(), path)
}

// PendingUpdate is the review of the update waiting.
func (s *ExtensionService) PendingUpdate(id string) (api.ExtensionReview, error) {
	return s.x.PendingUpdate(context.Background(), id)
}

// Update installs the update waiting, granting the new permissions ticked.
func (s *ExtensionService) Update(id string, ticked []string) error {
	return s.x.Update(context.Background(), id, ticked)
}

// Forget drops the update waiting.
func (s *ExtensionService) Forget(id string) error {
	return s.x.Forget(context.Background(), id)
}

// GoBack swaps the version in use and the previous one kept.
func (s *ExtensionService) GoBack(id string) error {
	return s.x.GoBack(context.Background(), id)
}
