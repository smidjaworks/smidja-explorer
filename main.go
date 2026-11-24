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
}

func main() {
	var wails *application.App
	host := app.NewWorkerHost(func(name string, data any) {
		if wails != nil {
			wails.Event.Emit(name, data)
		}
	}, os.Stderr)
	plat := platform.New()
	lib, thumbs, err := openStores(context.Background(), plat)
	if err != nil {
		log.Fatal(err) // the start-up dialog for this comes with the settings screen
	}
	core := app.NewCore(lib, plat)
	core.Thumbs = app.NewThumbs(thumbs, host)
	core.Clip = func(text string) bool { return wails != nil && wails.Clipboard.SetText(text) }
	svc := app.NewAppService(version, host, core)

	wails = application.New(application.Options{
		Name:        "Reference library",
		Description: "File explorer and reference-image library",
		Services: []application.Service{
			application.NewService(svc),
			application.NewService(app.NewNavService(core)),
			application.NewService(app.NewLibraryService(core)),
			application.NewService(app.NewSettingsService(core)),
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: core.Routes,
		},
		MarshalError: api.MarshalAPIError,
		OnShutdown: func() {
			host.Stop()
			if err := thumbs.Close(); err != nil {
				log.Print("closing the thumbnails: ", err)
			}
			if err := lib.Close(); err != nil {
				log.Print("closing the library: ", err)
			}
		},
	})

	wails.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Reference library",
		Width:            1280,
		Height:           800,
		MinWidth:         800,
		MinHeight:        500,
		BackgroundColour: application.NewRGB(0xe7, 0xe7, 0xe7), // Paper "bg"
		URL:              "/",
	})

	go host.Start(context.Background())

	if err := wails.Run(); err != nil {
		log.Fatal(err)
	}
}

// openStores opens library.db and thumbs.db in the data folder: the one
// REFLIB_DATA names, or the system's default.
func openStores(ctx context.Context, plat contracts.Platform) (*sqlitelib.Library, *sqlitethumbs.Store, error) {
	dir := os.Getenv("REFLIB_DATA")
	if dir == "" {
		var err error
		if dir, err = plat.DataDir(); err != nil {
			return nil, nil, fmt.Errorf("find the data folder: %w", err)
		}
	}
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
