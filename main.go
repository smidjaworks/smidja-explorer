// reflib is the desktop app: a Wails v3 window over the Go core.
//
// This file only wires things together: the embedded UI, the data folder and
// its stores. shell.go holds what runs: the services, the worker, the
// window, the log and the shutdown.
package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"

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
	application.RegisterEvent[api.IDsChanged](api.EvThumbsReady)
	application.RegisterEvent[api.IDsChanged](api.EvTagsChanged)
	application.RegisterEvent[api.IDsChanged](api.EvSourcesChanged)
	application.RegisterEvent[api.FilesChanged](api.EvFilesChanged)
	application.RegisterEvent[api.JobsProgress](api.EvJobsProgress)
	application.RegisterEvent[api.BackgroundState](api.EvBackgroundState)
	application.RegisterEvent[api.Transfer](api.EvTransfer)
	application.RegisterEvent[api.ListingStatus](api.EvListingProgress)
	application.RegisterEvent[api.ThumbCleanup](api.EvThumbsCleanup)
	application.RegisterEvent[api.WalkStatus](api.EvWalkProgress)
	application.RegisterEvent[api.AppRequest](api.EvAppRequest)
	application.RegisterEvent[api.Rev](api.EvPinsChanged)
	application.RegisterEvent[api.Rev](api.EvViewsChanged)
	application.RegisterEvent[api.Rev](api.EvCollectionsChanged)
	application.RegisterEvent[api.Rev](api.EvUndoChanged)
	application.RegisterEvent[api.ReviewCount](api.EvReviewCount)
	application.RegisterEvent[api.SearchIndex](api.EvSearchIndex)
}

func main() {
	defer waitForNewCopy()
	plat, placed, err := placesFromEnv(platform.New())
	if err != nil {
		log.Fatal(err)
	}
	webView, ok := app.WebView(plat)
	if !ok {
		return
	}
	defaultDir, err := defaultFolder(plat)
	if err != nil {
		log.Fatal(err)
	}
	folder, err := app.FindDataFolder(defaultDir)
	if err != nil {
		log.Fatal(err)
	}
	if startupFirst(folder) || databasesFirst(folder) {
		return
	}
	dataDir := folder.Path
	sh := &shell{dataDir: dataDir, folder: folder, webView: webView}
	sh.wails = application.New(application.Options{
		Name:        "Reference library",
		Description: "File explorer and reference-image library",
		Logger:      sh.wailsLogger(),
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: sh.routes,
		},
		MarshalError: api.MarshalAPIError,
		// One copy of the app per data folder: a second one shows the first
		// window and exits inside New, before it opens a database. One that
		// Windows starts in the tray shows nothing.
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: instanceID(dataDir),
			OnSecondInstanceLaunch: func(d application.SecondInstanceData) {
				if !slices.Contains(d.Args, app.TrayArg) {
					go sh.showWindow()
				}
			},
		},
		// The app goes on in the tray with no window (ADR 0040).
		Windows:    application.WindowsOptions{DisableQuitOnLastWindowClosed: true},
		OnShutdown: sh.shutdown,
	})
	sh.startLog()
	log.Printf("web view %s", webView)
	if placed != "" {
		log.Printf("places from REFLIB_PLACES only: %s", placed)
	}
	if err := folder.Settle(); err != nil {
		log.Printf("data folder: forget the last move: %v", err)
	}
	if err := sh.build(plat); err != nil {
		log.Fatal(err)
	}
	sh.firstWindow(slices.Contains(os.Args[1:], app.TrayArg))
	sh.start()
	err = sh.wails.Run()
	sh.shutdown() // once more, in case Run ended another way than Quit
	if err != nil {
		log.Fatal(err)
	}
}

// defaultFolder is the one REFLIB_DATA names, or the default of the
// system. It holds the bootstrap file that may name another one.
func defaultFolder(plat contracts.Platform) (string, error) {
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
