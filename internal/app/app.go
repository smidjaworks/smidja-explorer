// Package app holds the services registered with Wails. A service method is
// a few lines over the core; no logic lives here (see internal/api).
//
// Nothing in this package imports Wails. main.go registers the services and
// passes in the one thing they need from it, the function that emits events.
package app

import (
	"context"
	"path/filepath"

	"reflib/internal/api"
	c "reflib/internal/contracts"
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
// It opens the gate first, so that a state read here or in a call after it
// is never older than the events the UI is sent.
func (s *AppService) Boot() (api.BootInfo, error) {
	s.core.Gate.Open()
	ctx := context.Background()
	settings, err := s.core.settings(ctx)
	if err != nil {
		return api.BootInfo{}, storeError(err, errNotBuilt())
	}
	jobs, err := s.core.JobStatus(ctx)
	if err != nil {
		return api.BootInfo{}, err
	}
	return api.BootInfo{
		AppVersion: s.version,
		FirstRun:   len(settings.LibraryDirs) == 0,
		Settings:   settings,
		DataDrive:  filepath.VolumeName(s.core.DataDir),
		Worker:     s.worker.State(),
		Jobs:       jobs,
		Requests:   s.core.takeRequests(),
	}, nil
}

// ShowLog shows the log in the file manager, in its folder (board 29).
func (s *AppService) ShowLog() error {
	if err := s.core.Files.Reveal(s.core.owner(c.ByOpen), filepath.Join(LogDir(s.core.DataDir), LogName)); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the log", err)
	}
	return nil
}
