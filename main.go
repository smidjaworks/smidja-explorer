// reflib is the desktop app: a Wails v3 window over the Go core.
//
// This file only wires things together: the embedded UI, the services, the
// event emitter and the worker's lifetime.
package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"reflib/internal/api"
	"reflib/internal/app"
	"reflib/internal/contracts"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform"
	"reflib/internal/thumbs/sqlitethumbs"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const version = "0.1.0"

// The built UI. frontend/dist holds a placeholder file in git so the module
// builds before the UI has been built once.
//
//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// Registered events get typed bindings on the UI side.
	application.RegisterEvent[api.WorkerState](api.EvWorkerState)
	application.RegisterEvent[api.ScanStatus](api.EvLibraryScan)
	application.RegisterEvent[api.IDsChanged](api.EvDirsChanged)
	application.RegisterEvent[api.FilesChanged](api.EvFilesChanged)
	application.RegisterEvent[api.JobsProgress](api.EvJobsProgress)
	application.RegisterEvent[api.BackgroundState](api.EvBackgroundState)
}

func main() {
	var wails *application.App
	emit := func(name string, data any) {
		if wails != nil {
			wails.Event.Emit(name, data)
		}
	}
	host := app.NewWorkerHost(emit, os.Stderr)
	plat := platform.New()
	dataDir, err := dataFolder(plat)
	if err != nil {
		log.Fatal(err) // the start-up dialog for this comes with the settings screen
	}
	lib, thumbs, err := openStores(context.Background(), dataDir)
	if err != nil {
		log.Fatal(err)
	}
	core := app.NewCore(lib, plat)
	core.DataDir = dataDir
	core.Scans.Emit = emit
	core.Pick = func(title string) (string, error) {
		return wails.Dialog.OpenFile().CanChooseDirectories(true).CanChooseFiles(false).
			SetTitle(title).PromptForSingleSelection()
	}
	core.Thumbs = app.NewThumbs(thumbs, host, lib)
	backlog := app.NewBacklog(lib, core.Thumbs, func() bool { return host.State().State == "ready" })
	backlog.Emit = emit
	core.UseBacklog(backlog)
	core.Clip = func(text string) bool { return wails != nil && wails.Clipboard.SetText(text) }
	svc := app.NewAppService(version, host, core)

	wails = application.New(application.Options{
		Name:        "Reference library",
		Description: "File explorer and reference-image library",
		Services:    services(svc, core),
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: core.Routes,
		},
		MarshalError: api.MarshalAPIError,
		OnShutdown: func() {
			core.Open.Stop() // the watches before the library closes under them
			core.Scans.Stop()
			backlog.Stop() // before the worker, so the jobs with it end well
			host.Stop()
			closeStores(lib, thumbs)
		},
	})
	newWindow(wails)

	go host.Start(context.Background())
	backlog.Start(context.Background())
	// Every library folder is walked again at each start.
	if err := core.ScanLibrary(context.Background()); err != nil {
		log.Print("listing the library folders: ", err)
	}

	if err := wails.Run(); err != nil {
		log.Fatal(err)
	}
}

// services are the types the UI calls (docs/wails.md).
func services(svc *app.AppService, core *app.Core) []application.Service {
	return []application.Service{
		application.NewService(svc),
		application.NewService(app.NewNavService(core)),
		application.NewService(app.NewLibraryService(core)),
		application.NewService(app.NewTagService(core)),
		application.NewService(app.NewSettingsService(core)),
		application.NewService(app.NewJobService(core)),
	}
}

func newWindow(wails *application.App) {
	wails.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Reference library",
		Width:            1280,
		Height:           800,
		MinWidth:         800,
		MinHeight:        500,
		BackgroundColour: application.NewRGB(0xe7, 0xe7, 0xe7), // Paper "bg"
		URL:              "/",
		// The tab strip is the title bar (ADR 0022). Composition hosting lets
		// the page mark the drag area and the window buttons, which Windows
		// then treats as its own: snap layouts, double-click, edge resizing.
		Frameless: true,
		Windows:   application.WindowsWindow{WebView2CompositionHosting: true},
	})
}

func closeStores(lib *sqlitelib.Library, thumbs *sqlitethumbs.Store) {
	if err := thumbs.Close(); err != nil {
		log.Print("closing the thumbnails: ", err)
	}
	if err := lib.Close(); err != nil {
		log.Print("closing the library: ", err)
	}
}

// dataFolder is the one REFLIB_DATA names, or the default of the system.
func dataFolder(plat contracts.Platform) (string, error) {
	if dir := os.Getenv("REFLIB_DATA"); dir != "" {
		return filepath.Abs(dir)
	}
	dir, err := plat.DataDir()
	if err != nil {
		return "", fmt.Errorf("find the data folder: %w", err)
	}
	return dir, nil
}

// openStores opens library.db and thumbs.db in the data folder.
func openStores(ctx context.Context, dir string) (*sqlitelib.Library, *sqlitethumbs.Store, error) {
	lib, err := openLibrary(ctx, dir)
	if err != nil {
		return nil, nil, err
	}
	thumbs, err := sqlitethumbs.Open(ctx, filepath.Join(dir, sqlitethumbs.FileName))
	if err != nil {
		_ = lib.Close()
		return nil, nil, fmt.Errorf("open the thumbnails in %s: %w", dir, err)
	}
	return lib, thumbs, nil
}

// openLibrary opens library.db. Jobs left running by an unclean exit go back
// in the queue.
func openLibrary(ctx context.Context, dir string) (*sqlitelib.Library, error) {
	lib, err := sqlitelib.Open(ctx, filepath.Join(dir, sqlitelib.FileName))
	if err != nil {
		return nil, fmt.Errorf("open the library in %s: %w", dir, err)
	}
	if err := lib.ResetRunning(ctx); err != nil {
		_ = lib.Close()
		return nil, err
	}
	return lib, nil
}
