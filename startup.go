package main

import (
	"errors"
	"log"
	"os"
	"os/exec"

	"reflib/internal/app"
	"reflib/internal/library/sqlitelib"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// startupFirst shows the start-up window in place of the app when the data
// folder cannot be reached or is to be moved, and reports whether it did.
// The app has then ended, or started again in a new process.
func startupFirst(folder app.DataFolder) bool {
	err := folder.Check(sqlitelib.FileName)
	switch {
	case errors.Is(err, app.ErrDataUnreachable):
		runStartup(func(pick func(string) (string, error), restart, quit func()) *app.StartupService {
			return app.NewStartupService(folder.Default, folder.Path, sqlitelib.FileName, pick, restart, quit)
		})
		return true
	case err != nil:
		log.Fatal(err)
	case folder.MoveTo != "":
		sh := &shell{dataDir: folder.Path} // the move is written in the old folder's log
		sh.startLog()
		defer sh.closeLog()
		runStartup(func(_ func(string) (string, error), restart, quit func()) *app.StartupService {
			return app.NewMovingService(folder, sqlitelib.FileName, restart, quit)
		})
		return true
	}
	return false
}

// newStartup makes the service of the start-up window from the folder
// dialog and the ways to end the window.
type newStartup func(pick func(title string) (string, error), restart, quit func()) *app.StartupService

// runStartup shows the start-up window in place of the app. It returns when
// the window closes, after the owner quit or after the app was started
// again.
func runStartup(newService newStartup) {
	var wails *application.App
	pick := func(title string) (string, error) { return pickFolder(wails, title) }
	quit := func() { wails.Quit() }
	restart := func() {
		if err := startAgain(); err != nil {
			log.Printf("start-up: start the app again: %v", err)
		}
		wails.Quit()
	}
	svc := newService(pick, restart, quit)
	wails = application.New(application.Options{
		Name:     "Reference library",
		Assets:   application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Services: []application.Service{application.NewService(svc)},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "reflib-startup",
		},
	})
	wails.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Reference library",
		Width:            640,
		Height:           420,
		BackgroundColour: application.NewRGB(0xe7, 0xe7, 0xe7), // Paper "bg"
		URL:              "/?startup",
	})
	if err := wails.Run(); err != nil {
		log.Print(err)
	}
}

// pickFolder asks the owner for a folder with the dialog of the system; an
// empty answer means cancelled.
func pickFolder(wails *application.App, title string) (string, error) {
	return wails.Dialog.OpenFile().CanChooseDirectories(true).CanChooseFiles(false).
		SetTitle(title).PromptForSingleSelection()
}

// startAgainIfAsked starts a new copy of the app once this one has
// stopped, when the app asked for it (moving the data folder). When a part
// did not stop in time a database may still be open, so the app does not
// start again: the move waits for the next start.
func (sh *shell) startAgainIfAsked() {
	if !sh.restart.Load() {
		return
	}
	if !sh.stopped {
		log.Print("not started again: the app did not stop in time; the data folder moves at the next start")
		return
	}
	if err := startAgain(); err != nil {
		log.Printf("start the app again: %v", err)
	}
}

// startAgain starts a new copy of the app with the same arguments.
func startAgain() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(self, os.Args[1:]...)
	cmd.Env = os.Environ()
	return cmd.Start()
}
