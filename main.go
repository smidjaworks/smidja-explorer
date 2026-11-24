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
	svc := app.NewAppService(version, host)

	plat := platform.New()
	lib, err := openLibrary(context.Background(), plat)
	if err != nil {
		log.Fatal(err) // the start-up dialog for this comes with the settings screen
	}
	core := app.NewCore(lib, plat)
	core.Clip = func(text string) bool { return wails != nil && wails.Clipboard.SetText(text) }

	wails = application.New(application.Options{
		Name:        "Reference library",
		Description: "File explorer and reference-image library",
		Services: []application.Service{
			application.NewService(svc),
			application.NewService(app.NewNavService(core)),
			application.NewService(app.NewLibraryService(core)),
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: core.Routes,
		},
		MarshalError: api.MarshalAPIError,
		OnShutdown: func() {
			host.Stop()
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

// openLibrary opens library.db in the data folder: the one REFLIB_DATA
// names, or the system's default. Jobs left running by an unclean exit go
// back in the queue.
func openLibrary(ctx context.Context, plat contracts.Platform) (*sqlitelib.Library, error) {
	dir := os.Getenv("REFLIB_DATA")
	if dir == "" {
		var err error
		if dir, err = plat.DataDir(); err != nil {
			return nil, fmt.Errorf("find the data folder: %w", err)
		}
	}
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
