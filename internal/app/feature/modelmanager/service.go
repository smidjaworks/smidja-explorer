package modelmanager

import (
	"context"

	"reflib/internal/api"
	c "reflib/internal/contracts"
)

// Service is the model manager's call surface for the UI (api.ModelAPI),
// registered with Wails; every method is a few lines over the Manager. What
// the screens need beside it (api.ModelScreenAPI) is in screen.go.
type Service struct {
	m *Manager
}

var _ api.ModelAPI = (*Service)(nil)

// NewService serves the manager to the UI.
func NewService(m *Manager) *Service { return &Service{m: m} }

func (s *Service) ctx() context.Context { return context.Background() }

// Models is the manager's screen. Opening it looks for new models in the
// background, at most once a day, when updates are on.
func (s *Service) Models() (api.ModelsState, error) {
	s.m.CheckIfDue()
	return s.m.State(s.ctx())
}

// LicenceText is the full text of one part of an entry's licences.
func (s *Service) LicenceText(id, part string) (api.LicenceText, error) {
	return s.m.LicenceText(s.ctx(), id, part)
}

// Download accepts the licences shown, by their key, and downloads.
func (s *Service) Download(id, licenceKey string) error {
	return s.m.Download(s.ctx(), id, licenceKey)
}

// Pause stops a download, keeping what came.
func (s *Service) Pause(id string) error { return s.m.Pause(s.ctx(), id) }

// Resume goes on with a paused download.
func (s *Service) Resume(id string) error { return s.m.Resume(s.ctx(), id) }

// Retry is "Try again" or "Download again".
func (s *Service) Retry(id string) error { return s.m.Retry(s.ctx(), id) }

// Remove takes a model or the pack out of the app.
func (s *Service) Remove(id string) (api.ModelRemoval, error) { return s.m.Remove(s.ctx(), id) }

// VideoPack is the ffmpeg the app fetches for the videos, with its state
// (board 255); Download, Retry and Remove take its ID.
func (s *Service) VideoPack() (api.VideoDownload, error) { return s.m.VideoPack(s.ctx()) }

// CancelVideoPack gives up its download.
func (s *Service) CancelVideoPack() error { return s.m.CancelVideoPack(s.ctx()) }

// Select puts a ready model in a role.
func (s *Service) Select(role, id string) error { return s.m.Select(s.ctx(), c.ModelRole(role), id) }

// CheckMove refuses a folder the models cannot move to, before the move is
// asked about (board 160).
func (s *Service) CheckMove(path string) error { return s.m.CheckMove(s.ctx(), path) }

// MoveFolder makes path the models folder, taking the models along.
func (s *Service) MoveFolder(path string) (api.ModelsMove, error) {
	return s.m.MoveFolder(s.ctx(), path)
}

// CheckForModels is "Check for new models": the catalogue's updates,
// fetched at most once a day; off while there is no address.
func (s *Service) CheckForModels() (api.CatalogueCheck, error) { return s.m.CheckForModels(s.ctx()) }

// SetCatalogueAddress is the advanced setting of where the catalogue's
// updates come from; "" for the app's address.
func (s *Service) SetCatalogueAddress(url string) error {
	return s.m.SetCatalogueAddress(s.ctx(), url)
}

// DownloadedLicences are About › Licences' rows of what was downloaded.
func (s *Service) DownloadedLicences() ([]api.DownloadedLicence, error) {
	return s.m.DownloadedLicences(s.ctx())
}
