package main

import (
	"context"
	"log"
	"sync"

	"reflib/internal/app"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// newWindow opens the window where it was last. Wails learns the screens
// only when it runs, so whether that place is still on one is checked when
// the page first runs: a window left on a screen that is gone comes to the
// middle of one.
func (sh *shell) newWindow() {
	opts := application.WebviewWindowOptions{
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
		// Files dragged in from Explorer reach Go with the element they were
		// dropped on (board 23); the page marks the folders that take them.
		EnableFileDrop: true,
	}
	place, ok := app.LoadWindowPlace(sh.dataDir)
	if ok {
		b := place.Bounds
		opts.InitialPosition, opts.X, opts.Y, opts.Width, opts.Height = application.WindowXY, b.X, b.Y, b.Width, b.Height
		sh.place.set(place)
	}
	sh.window = sh.wails.Window.NewWithOptions(opts)
	sh.followWindow()
	// The clean-up of the thumbnails looks a while after the first screen.
	var ready sync.Once
	sh.window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		ready.Do(sh.core.Cleanup.Start)
	})
	sh.window.OnWindowEvent(events.Common.WindowFilesDropped, sh.dropped)
	if ok {
		// When the page first runs, the window and the screens are known.
		var once sync.Once
		sh.window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
			once.Do(func() { sh.settle(place) })
		})
	}
}

// settle checks the saved place against the screens, once they are known,
// and maximises a window that was: after the start, so its normal bounds
// are in place under it.
func (sh *shell) settle(place app.WindowPlace) {
	if !place.OnScreen(sh.workAreas()) {
		log.Print("window: its last place is on no screen; centred")
		sh.place.drop() // a move from here is kept; otherwise Windows places it next time
		sh.window.Center()
		return
	}
	if place.Maximised {
		sh.window.Maximise()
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
// maximised, as it moves and changes. A minimised window changes nothing.
func (sh *shell) followWindow() {
	note := func(*application.WindowEvent) {
		if sh.window.IsMinimised() {
			return
		}
		if sh.window.IsMaximised() {
			sh.place.note(nil, true)
			return
		}
		b := sh.window.Bounds()
		sh.place.note(&app.Area{X: b.X, Y: b.Y, Width: b.Width, Height: b.Height}, false)
	}
	for _, e := range []events.WindowEventType{
		events.Common.WindowDidMove, events.Common.WindowDidResize,
		events.Common.WindowMaximise, events.Common.WindowUnMaximise, events.Common.WindowRestore,
	} {
		sh.window.OnWindowEvent(e, note)
	}
}

// showWindow brings the window forward, for a second copy of the app.
func (sh *shell) showWindow() {
	if sh.window == nil {
		return
	}
	if sh.window.IsMinimised() {
		sh.window.Restore()
	}
	sh.window.Show()
	sh.window.Focus()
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
// pins them where the page marked the pins with data-drop-pin.
func (sh *shell) dropped(e *application.WindowEvent) {
	files := e.Context().DroppedFiles()
	target := e.Context().DropTargetDetails()
	if target == nil || len(files) == 0 || sh.core == nil {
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
