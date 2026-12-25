package shell

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"reflib/internal/app"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/instance"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// startupFirst shows the start-up window in place of the app when the data
// folder cannot be reached or is to be moved, and reports whether it did.
// The app has then ended, or started again in a new process. A library on
// its way into its place when the last start was cut short is put there
// first, and one lost while a restore waits for this start is not missed:
// databasesFirst restores it.
func startupFirst(folder datafolder.DataFolder, sessions *datafolder.Sessions, lang *datafolder.LanguageService) bool {
	restore := datafolder.PendingRestore(folder.Path, filepath.Join(folder.Path, sqlitelib.FileName), sessions)
	err := folder.Prepare(sqlitelib.FileName)
	switch {
	case errors.Is(err, datafolder.ErrDataUnreachable) && restore != "":
		return false
	case errors.Is(err, datafolder.ErrDataUnreachable):
		runStartup(folder.Path, lang, func(pick func(string) (string, error), restart, quit func()) *datafolder.StartupService {
			return datafolder.NewStartupService(folder.Default, folder.Path, sqlitelib.FileName, newLibrary, pick, restart, quit)
		})
		return true
	case err != nil:
		fatal("", "start-up", err)
	case folder.MoveTo != "":
		sh := &shell{dataDir: folder.Path} // the move is written in the old folder's log
		sh.startLog()
		defer sh.closeLog()
		runStartup(folder.Path, lang, func(_ func(string) (string, error), restart, quit func()) *datafolder.StartupService {
			return datafolder.NewMovingService(folder, sqlitelib.FileName, restart, quit)
		})
		return true
	}
	return false
}

// newStartup makes the service of the start-up window from the folder
// dialog and the ways to end the window.
type newStartup func(pick func(title string) (string, error), restart, quit func()) *datafolder.StartupService

// runStartup shows the start-up window of the data folder dataDir in place
// of the app. It returns when the window closes, after the owner quit or
// after the app was started again. One start-up window per data folder:
// Wails keeps the lock until the process ends, and under `wails3 dev` a copy
// that started itself again stays (waitForNewCopy), so a lock shared by every
// folder would keep any other start-up window from opening.
func runStartup(dataDir string, lang *datafolder.LanguageService, newService newStartup) {
	runStartupSized(dataDir, lang, startupWindow, newService)
}

// windowSize is the size of the start-up window, in pixels.
type windowSize struct{ width, height int }

// startupWindow is the window of board "Start-up"; checkWindow is the
// taller one of board 44, which names a damaged file and the choices.
var (
	startupWindow = windowSize{640, 420}
	checkWindow   = windowSize{720, 640}
)

// runStartupSized is runStartup with a window of the given size. The
// window reads the language the owner chose through lang (ADR 0030). It
// does not close while a database is changed (datafolder.KeepsWindow).
func runStartupSized(dataDir string, lang *datafolder.LanguageService, size windowSize, newService newStartup) {
	var wails *application.App
	pick := func(title string) (string, error) { return pickFolder(wails, title) }
	quit := func() { wails.Quit() }
	restart := func() {
		if err := startAgain(); err != nil {
			logger.Error("start the app again", "err", err)
		}
		closeBeforeWaiting(wails)
		wails.Quit()
	}
	svc := newService(pick, restart, quit)
	opts := application.Options{
		Name:     appName,
		Assets:   application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Services: []application.Service{application.NewService(svc), application.NewService(lang)},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: instance.ID(dataDir) + "-startup",
		},
	}
	offlineWebView(&opts)
	backgroundApp(&opts, dataDir)
	wails = application.New(opts)
	win := application.WebviewWindowOptions{
		Title:            appName,
		Width:            size.width,
		Height:           size.height,
		BackgroundColour: application.NewRGB(0xe7, 0xe7, 0xe7), // Paper "bg"
		URL:              "/?startup",
	}
	backgroundWindow(&win)
	shown := wails.Window.NewWithOptions(win)
	shown.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if datafolder.KeepsWindow(svc) {
			logger.Info("the start-up window stays: a database is being changed")
			e.Cancel()
		}
	})
	shown.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) { backgroundDisabled(shown) })
	defer keepBehind(platform.NewDesktop())()
	if err := wails.Run(); err != nil {
		logger.Error("start-up", "err", err)
	}
}

// pickFolder asks the owner for a folder with the dialog of the system; an
// empty answer means cancelled.
func pickFolder(wails *application.App, title string) (string, error) {
	return wails.Dialog.OpenFile().CanChooseDirectories(true).CanChooseFiles(false).
		SetTitle(title).PromptForSingleSelection()
}

// pickFile asks the owner for a file with the dialog of the system,
// starting in d.Dir: an export to open, its filter named d.Name, or, with
// d.Save, where to write a file named d.Name. An empty answer means
// cancelled.
func pickFile(wails *application.App, d app.FileDialog) (string, error) {
	if d.Save {
		return wails.Dialog.SaveFile().SetMessage(d.Title).SetDirectory(d.Dir).SetFilename(d.Name).
			PromptForSingleSelection()
	}
	pattern := d.Pattern
	if pattern == "" {
		pattern = "*.jsonl"
	}
	return wails.Dialog.OpenFile().CanChooseFiles(true).CanChooseDirectories(false).SetDirectory(d.Dir).
		AddFilter(d.Name, pattern).SetTitle(d.Title).PromptForSingleSelection()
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
		logger.Warn("not started again: the app did not stop in time; the data folder moves at the next start")
		return
	}
	if err := startAgain(); err != nil {
		logger.Error("start the app again", "err", err)
	}
}

// newCopy is the copy of the app that startAgain started, if any.
var newCopy *exec.Cmd

// startAgain starts a new copy of the app with the same arguments. Under
// `wails3 dev` the copy writes to this one's console.
func startAgain() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(self, os.Args[1:]...)
	cmd.Env = os.Environ()
	if underDev() {
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	newCopy = cmd
	return nil
}

// underDev reports whether `wails3 dev` started the app: the UI then comes
// from its dev server.
func underDev() bool {
	return os.Getenv("FRONTEND_DEVSERVER_URL") != ""
}

// waitForNewCopy keeps this process until the copy it started ends, under
// `wails3 dev` only. The dev command watches the process it started: were
// this one to end, it would stop its dev server under the new copy, and a
// rebuild ends the whole tree, the new copy with it. Run when everything of
// this copy is closed.
func waitForNewCopy() {
	if newCopy == nil || !underDev() {
		return
	}
	if err := newCopy.Wait(); err != nil {
		logger.Warn("the new copy of the app ended", "err", err)
	}
}

// closeLimit is how long closeBeforeWaiting waits for the windows to go.
const closeLimit = 5 * time.Second

// closeBeforeWaiting closes every window of the app and waits until Wails
// has destroyed them, under `wails3 dev` only, where this process stays for
// waitForNewCopy. Wails' Quit closes the windows only by an event whose
// handler needs the message loop that Quit ends, so a window left to it
// stays on screen with no loop: "Not Responding". The tray icon goes within
// Quit itself. Called with the loop running and off its thread, before
// Quit; a built app exits right after Quit and needs none of this.
func closeBeforeWaiting(wails *application.App) {
	if !underDev() {
		return
	}
	if !closeAll(wails.Window.GetAll, closeLimit) {
		logger.Warn("a window was still open", "after", closeLimit)
	}
}

// closeAll closes each window that all lists and waits, at most limit,
// until all lists none; false when one stayed.
func closeAll[W interface{ Close() }](all func() []W, limit time.Duration) bool {
	for _, w := range all() {
		w.Close()
	}
	deadline := time.Now().Add(limit)
	for len(all()) > 0 {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	return true
}
