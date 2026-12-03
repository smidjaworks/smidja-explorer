package main

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/app"
	"reflib/internal/platform"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// webviewIdle is how long the window stays hidden before its webview is
// closed, to keep the app light in the tray (ADR 0040). Opening the window
// builds it again from the saved tabs.
const webviewIdle = 5 * time.Minute

// appWindow is the window with what the shell keeps of it.
type appWindow struct {
	*application.WebviewWindow
	letGo atomic.Bool // its webview is being closed: the close goes through
}

// openWindow builds the window where it was last, shown, and makes it the
// window. Wails learns the screens only when it runs, so whether that place
// is still on one is checked when the page first runs: a window left on a
// screen that is gone comes to the middle of one. The caller holds winMu.
func (sh *shell) openWindow() {
	opts := windowOptions()
	place, ok := sh.place.get()
	if backgroundWindow(&opts) {
		ok = false // the saved place is the owner's, not a check's
	} else if ok {
		b := place.Bounds
		opts.InitialPosition, opts.X, opts.Y, opts.Width, opts.Height = application.WindowXY, b.X, b.Y, b.Width, b.Height
	}
	win := &appWindow{WebviewWindow: sh.wails.Window.NewWithOptions(opts)}
	sh.window = win
	sh.followWindow(win)
	sh.guardClose(win)
	sh.hookWindow(win)
	if ok {
		// When the page first runs, the window and the screens are known.
		var once sync.Once
		win.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
			once.Do(func() { sh.settle(win, place) })
		})
	}
}

// windowOptions are the window's at its size of first use.
func windowOptions() application.WebviewWindowOptions {
	return application.WebviewWindowOptions{
		Title:            appName,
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
		// Files dragged in from Explorer reach Go with the element they were
		// dropped on (board 23); the page marks the folders that take them.
		EnableFileDrop: true,
	}
}

// hookWindow has the window start the clean-up, own the system's
// questions, and take the files dropped on it.
func (sh *shell) hookWindow(win *appWindow) {
	// The clean-up of the thumbnails looks a while after the first screen.
	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) { sh.startCleanup() })
	// The system's questions while files go to the recycle bin open in front of it.
	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		platform.SetOwnerWindow(uintptr(win.NativeWindow()))
	})
	win.OnWindowEvent(events.Common.WindowFilesDropped, sh.dropped)
}

// startCleanup starts the clean-up of the thumbnails and the embeddings,
// and the repair of vectors.db, once.
func (sh *shell) startCleanup() {
	sh.cleanup.Do(func() {
		sh.core.Cleanup.Start()
		if sh.repair != nil {
			sh.repair.Start()
		}
	})
}

// guardClose keeps the window from closing: its close button, Alt+F4 and
// the taskbar's Close window ask the core what closing does (ADR 0040).
// The close of its webview, and of every window while the app ends, goes
// through.
func (sh *shell) guardClose(win *appWindow) {
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if win.letGo.Load() || sh.quitting.Load() {
			return
		}
		e.Cancel()
		go sh.core.WindowClosing(context.Background())
	})
}

// settle checks the saved place against the screens, once they are known,
// and maximises a window that was: after the start, so its normal bounds
// are in place under it.
func (sh *shell) settle(win *appWindow, place app.WindowPlace) {
	if !place.OnScreen(sh.workAreas()) {
		log.Print("window: its last place is on no screen; centred")
		sh.place.drop() // a move from here is kept; otherwise Windows places it next time
		win.Center()
		return
	}
	if place.Maximised {
		win.Maximise()
	}
}

// workAreas are the screens' areas a window can be in, without the taskbar.
func (sh *shell) workAreas() []app.Area {
	var areas []app.Area
	for _, s := range sh.wails.Screen.GetAll() {
		a := s.WorkArea
		areas = append(areas, app.Area{X: a.X, Y: a.Y, Width: a.Width, Height: a.Height})
	}
	return areas
}

// followWindow keeps the window's normal bounds, and whether it is
// maximised, as it moves and changes. A minimised or hidden window changes
// nothing.
func (sh *shell) followWindow(win *appWindow) {
	note := func(*application.WindowEvent) {
		if win.IsMinimised() || !win.IsVisible() {
			return
		}
		if win.IsMaximised() {
			sh.place.note(nil, true)
			return
		}
		b := win.Bounds()
		sh.place.note(&app.Area{X: b.X, Y: b.Y, Width: b.Width, Height: b.Height}, false)
	}
	for _, e := range []events.WindowEventType{
		events.Common.WindowDidMove, events.Common.WindowDidResize,
		events.Common.WindowMaximise, events.Common.WindowUnMaximise, events.Common.WindowRestore,
	} {
		win.OnWindowEvent(e, note)
	}
}

// showWindow opens the window and brings it to the front: a click on the
// tray icon, Open in its menu, a second launch of the app, or a question
// to ask. A window whose webview was closed is built again.
func (sh *shell) showWindow() {
	sh.winMu.Lock()
	defer sh.winMu.Unlock()
	if sh.quitting.Load() {
		return
	}
	sh.stopIdle()
	if sh.window == nil {
		sh.openWindow()
		return
	}
	win := sh.window
	if win.IsMinimised() {
		win.Restore()
	}
	win.Show()
	if !inBackground() {
		win.Focus()
	}
}

// hideWindow hides the window; the app goes on in the tray. After
// webviewIdle hidden, its webview is closed.
func (sh *shell) hideWindow() {
	sh.winMu.Lock()
	defer sh.winMu.Unlock()
	if sh.window == nil {
		return
	}
	sh.window.Hide()
	sh.stopIdle()
	sh.idle = time.AfterFunc(webviewIdle, sh.closeWebview)
}

// stopIdle stops the timer that closes the webview. The caller holds winMu.
func (sh *shell) stopIdle() {
	if sh.idle != nil {
		sh.idle.Stop()
		sh.idle = nil
	}
}

// closeWebview closes the hidden window with its webview, whose processes
// go with it. The gate is shut first: the next window's page boots anew.
// Wails v3 closes a window for good and builds a new one with the same
// options, so nothing of the old one is kept but its place.
func (sh *shell) closeWebview() {
	sh.winMu.Lock()
	defer sh.winMu.Unlock()
	win := sh.window
	if win == nil || win.IsVisible() || sh.quitting.Load() {
		return
	}
	sh.idle = nil
	sh.gate.Shut()
	sh.window = nil
	win.letGo.Store(true)
	platform.SetOwnerWindow(0)
	win.Close()
	sh.core.Held.Release()     // the vectors in memory go with it (ADR 0047 §5)
	sh.core.TextHeld.Release() // and the descriptions' (ADR 0059 §4)
	log.Print("window: hidden for ", webviewIdle, "; its webview is closed")
}

// placeKeeper is where the window is, kept as it changes and saved at the
// end. Nothing is saved for a window whose normal bounds were never known.
type placeKeeper struct {
	mu    sync.Mutex
	place app.WindowPlace
	known bool
}

func (k *placeKeeper) set(p app.WindowPlace) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.place, k.known = p, true
}

// get is the place to open the window at; false when there is none.
func (k *placeKeeper) get() (app.WindowPlace, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.place, k.place.Bounds.Width > 0 && k.place.Bounds.Height > 0
}

// drop forgets the place. An empty one is saved, which reads as none.
func (k *placeKeeper) drop() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.place, k.known = app.WindowPlace{}, true
}

// note records a change. bounds is nil while the window is maximised: its
// normal bounds stay as they were.
func (k *placeKeeper) note(bounds *app.Area, maximised bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if bounds != nil && bounds.Width > 0 && bounds.Height > 0 {
		k.place.Bounds = *bounds
		k.known = true
	}
	k.place.Maximised = maximised
}

func (k *placeKeeper) save(dataDir string) error {
	k.mu.Lock()
	p, known := k.place, k.known
	k.mu.Unlock()
	if !known {
		return nil
	}
	return p.Save(dataDir)
}

// dropped starts the copy, or the move, of files dragged in from Explorer
// onto a folder the page marked with data-drop-dir or data-drop-path, or
// pins them where the page marked the pins with data-drop-pin, or searches
// with them where it marked the search with data-drop-similar (board 72).
func (sh *shell) dropped(e *application.WindowEvent) {
	files := e.Context().DroppedFiles()
	target := e.Context().DropTargetDetails()
	if target == nil || len(files) == 0 || sh.core == nil {
		return
	}
	if target.Attributes["data-drop-similar"] == "1" && sh.core.Outside != nil {
		sh.core.Outside.Dropped(context.Background(), files) // search with them (board 72)
		return
	}
	at := app.DropTarget{
		Dir:  target.Attributes["data-drop-dir"],
		Path: target.Attributes["data-drop-path"],
		Move: target.Attributes["data-drop-move"] == "1",
		Pin:  target.Attributes["data-drop-pin"],
	}
	if _, err := sh.core.Dropped(context.Background(), files, at); err != nil {
		log.Printf("drop: %v", err)
	}
}

// firstWindow opens the window at the start, where it was last. With the
// tray argument (Windows starts the app so) it opens none, as if just
// closed, when the tray has the text of its menu from an earlier start.
func (sh *shell) firstWindow(inTray bool) {
	if place, ok := app.LoadWindowPlace(sh.dataDir); ok {
		sh.place.set(place)
	}
	if err := sh.core.LoadTrayText(context.Background()); err != nil {
		log.Print("the tray's text: ", err)
	}
	if inTray && sh.tray.state.View().Ready {
		log.Print("started in the tray")
		sh.startCleanup()
		return
	}
	sh.winMu.Lock()
	defer sh.winMu.Unlock()
	sh.openWindow()
}
