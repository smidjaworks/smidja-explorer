// Package app is the assembly of the services, the jobs and the features
// (ADR 0069): Core, what the services registered with Wails share; the
// services that stay here (LibraryService, WorkService, SettingsService and
// more; their call surface is internal/api); the wiring of each feature in
// its ...use.go; and the logic no feature took yet, among it the
// describing, the classifier, the merge, the faces, the assistants' and
// smidja's answers, the model servers and the worker's host. AGENTS.md
// lists the files by topic, and says what the packages below this one hold.
//
// Nothing in this package imports Wails. The shell registers the services and
// passes in the one thing they need from it, the function that emits events.
package app

import (
	"context"
	"path/filepath"

	"reflib/internal/app/feature/datafolder"

	"reflib/internal/api"
	"reflib/internal/applog"
	c "reflib/internal/contracts"
)

// The logs of this package, by topic (ADR 0075).
var (
	logger      = applog.For("app")
	censusLog   = applog.For("census")
	describeLog = applog.For("describe")
	facesLog    = applog.For("faces")
	governorLog = applog.For("governor")
	jobsLog     = applog.For("jobs")
	serversLog  = applog.For("servers")
	workerLog   = applog.For("worker")
)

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
	s.core.SetUnsaved(false) // a page that starts holds no text yet
	s.core.Gate.Open()
	ctx := context.Background()
	settings, err := s.core.settings(ctx)
	if err != nil {
		return api.BootInfo{}, storeError(err, errNotBuilt())
	}
	libraries, err := s.core.LibraryPaths(ctx) // one hidden now is there: no first start
	if err != nil {
		return api.BootInfo{}, storeError(err, errNotBuilt())
	}
	jobs, err := s.core.JobStatus(ctx)
	if err != nil {
		return api.BootInfo{}, err
	}
	return api.BootInfo{
		AppVersion: s.version,
		FirstRun:   len(libraries) == 0,
		Settings:   settings,
		DataDrive:  filepath.VolumeName(s.core.DataDir),
		Worker:     s.worker.State(),
		Jobs:       jobs,
		Requests:   s.core.TakeRequests(),

		PathSep:       string(filepath.Separator),
		NamesFoldCase: c.NamesFoldCase(),
		System:        s.core.About.System,
	}, nil
}

// ShowLog shows the log in the file manager, in its folder (board 29).
func (s *AppService) ShowLog() error {
	if err := s.core.Files.Reveal(s.core.Owner(c.ByOpen), filepath.Join(datafolder.LogDir(s.core.DataDir), datafolder.LogName)); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the log", err)
	}
	return nil
}
