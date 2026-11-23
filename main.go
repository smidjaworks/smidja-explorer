// reflib is the desktop app: a Wails v3 window over the Go core.
//
// This file only wires things together: the embedded UI, the services, the
// event emitter and the worker's lifetime.
package main

import (
	"context"
	"embed"
	"log"
	"os"

	"reflib/internal/api"
	"reflib/internal/app"
	"reflib/internal/library/memlib"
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

	// The library is held in memory until the SQLite one exists: what was
	// listed is forgotten when the app closes.
	core := app.NewCore(memlib.New(), platform.New())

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
		OnShutdown:   host.Stop,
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
