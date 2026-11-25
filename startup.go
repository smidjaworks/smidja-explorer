package main

import (
	"log"
	"os"
	"os/exec"

	"reflib/internal/app"
	"reflib/internal/library/sqlitelib"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// runStartup shows the start-up window in place of the app: the data folder
// at path cannot be reached. It returns when the window closes, after the
// owner quit or after the app was started again with a data folder.
func runStartup(defaultDir, path string) {
	var wails *application.App
	pick := func(title string) (string, error) {
		return wails.Dialog.OpenFile().CanChooseDirectories(true).CanChooseFiles(false).
			SetTitle(title).PromptForSingleSelection()
	}
	quit := func() { wails.Quit() }
	restart := func() {
		if err := startAgain(); err != nil {
			log.Printf("start-up: start the app again: %v", err)
		}
		wails.Quit()
	}
	svc := app.NewStartupService(defaultDir, path, sqlitelib.FileName, pick, restart, quit)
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
