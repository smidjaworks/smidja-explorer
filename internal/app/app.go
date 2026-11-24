// Package app holds the services registered with Wails. A service method is
// a few lines over the core; no logic lives here (see internal/api).
//
// Nothing in this package imports Wails. main.go registers the services and
// passes in the one thing they need from it, the function that emits events.
package app

import (
	"context"

	"reflib/internal/api"
)

// Emit sends an event to the UI. main.go passes the Wails emitter.
type Emit func(name string, data any)

// AppService is api.AppAPI. Every exported method is callable from the UI.
type AppService struct {
	version string
	worker  *WorkerHost
	core    *Core
}

var _ api.AppAPI = (*AppService)(nil)

func NewAppService(version string, w *WorkerHost, core *Core) *AppService {
	return &AppService{version: version, worker: w, core: core}
}

// Boot is everything the UI needs to draw its first frame.
func (s *AppService) Boot() (api.BootInfo, error) {
	settings, err := s.core.settings(context.Background())
	if err != nil {
		return api.BootInfo{}, storeError(err, errNotBuilt())
	}
	return api.BootInfo{
		AppVersion: s.version,
		FirstRun:   len(settings.LibraryDirs) == 0,
		Settings:   settings,
		Worker:     s.worker.State(),
		Jobs:       []api.JobStatus{},
	}, nil
}

func (s *AppService) Diagnostics() (string, error) {
	w := s.worker.State()
	return "reflib " + s.version + "\nworker: " + w.State + " " + w.Message + "\n", nil
}
