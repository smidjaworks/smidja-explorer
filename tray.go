package main

import (
	"embed"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"reflib/internal/app"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// The tray's icons, one file per state and taskbar, each holding 16 to 32
// px; made by design/scripts/tray_ico.py from design/icons/tray/.
//
//go:embed build/tray/*.ico
var trayFiles embed.FS

// trayEvery is how often the tray follows the background work at most:
// the tooltip and the menu's state line.
const trayEvery = 500 * time.Millisecond

// trayIcon is the icon by the clock and its menu (ADR 0040, board 33). It
// is made once the UI's text is known, and changed as the state does.
type trayIcon struct {
	state *app.Tray   // what it shows; made by build
	due   atomic.Bool // a change waits for trayEvery

	// mu guards the rest. It may be held while Wails runs a call on its
	// main thread, so nothing on that thread takes it.
	mu    sync.Mutex
	tray  *application.SystemTray
	menu  *application.Menu
	items trayItems
	shown app.TrayView // what it shows now
}

// trayItems are the menu's items, whose labels change.
type trayItems struct {
	open, line, assistants, failed, pause, quit *application.MenuItem
}

// trayChanged follows a change of what the tray shows, at most every
// trayEvery.
func (sh *shell) trayChanged() {
	if sh.tray.due.CompareAndSwap(false, true) {
		time.AfterFunc(trayEvery, sh.showTray)
	}
}

// showTray makes the tray its view: the icon, the tooltip and the menu.
func (sh *shell) showTray() {
	t := &sh.tray
	t.due.Store(false)
	t.mu.Lock()
	defer t.mu.Unlock()
	v := t.state.View()
	if !v.Ready || sh.quitting.Load() || !wantsTray() {
		return
	}
	if t.tray == nil {
		sh.newTray()
	}
	if v.Icon != t.shown.Icon {
		t.tray.SetIcon(trayImage(v.Icon, "light")).SetDarkModeIcon(trayImage(v.Icon, "dark"))
	}
	if v.Tooltip != t.shown.Tooltip {
		t.tray.SetTooltip(v.Tooltip)
	}
	if menuChanged(t.shown, v) {
		t.items.label(v)
		t.menu.Update()
	}
	t.shown = v
}

// wantsTray says whether the icon by the clock is drawn: never in a run
// in the background, a check on test folders, so the owner sees no icon
// of a copy they did not start (docs/build.md).
func wantsTray() bool {
	return !inBackground()
}

// menuChanged says whether the menu shows something else in v.
func menuChanged(was, v app.TrayView) bool {
	return was.Line != v.Line || was.ShowFailed != v.ShowFailed || was.Paused != v.Paused || was.Text.Open != v.Text.Open ||
		was.Text.Quit != v.Text.Quit || was.Text.ShowFailed != v.Text.ShowFailed || was.Text.Pause != v.Text.Pause ||
		was.Text.Resume != v.Text.Resume || was.Assistants != v.Assistants
}

// newTray makes the icon and its menu. The caller holds the tray's lock.
func (sh *shell) newTray() {
	t := &sh.tray
	t.menu = application.NewMenu()
	t.items = trayItems{
		open:       t.menu.Add("").OnClick(func(*application.Context) { go sh.showWindow() }),
		line:       t.menu.Add("").SetEnabled(false),
		assistants: t.menu.Add("").OnClick(func(*application.Context) { go sh.core.ShowAssistants() }),
		failed:     t.menu.Add("").OnClick(func(*application.Context) { go sh.core.ShowQueue() }),
	}
	t.menu.AddSeparator()
	t.items.pause = t.menu.Add("").OnClick(func(*application.Context) { go sh.pauseFromTray() })
	t.menu.AddSeparator()
	t.items.quit = t.menu.Add("").OnClick(func(*application.Context) { go sh.core.RequestQuit() })
	t.tray = sh.wails.SystemTray.New()
	t.tray.SetMenu(t.menu)
	open := func() { go sh.showWindow() }
	t.tray.OnClick(open).OnDoubleClick(open).OnRightClick(t.tray.OpenMenu)
}

// label writes the view's text on the items.
func (it trayItems) label(v app.TrayView) {
	it.open.SetLabel(v.Text.Open)
	it.line.SetLabel(v.Line)
	it.assistants.SetLabel(v.Assistants).SetHidden(v.Assistants == "")
	it.failed.SetLabel(v.Text.ShowFailed).SetHidden(!v.ShowFailed)
	if v.Paused {
		it.pause.SetLabel(v.Text.Resume)
	} else {
		it.pause.SetLabel(v.Text.Pause)
	}
	it.quit.SetLabel(v.Text.Quit)
}

// pauseFromTray does what the status pill's button does: pauses the
// background work, or resumes it when the owner paused it.
func (sh *shell) pauseFromTray() {
	sh.core.Backlog.Pause(!sh.tray.state.View().Paused)
}

// trayImage is the icon of a state on a light or dark taskbar.
func trayImage(state, theme string) []byte {
	data, err := trayFiles.ReadFile("build/tray/tray-" + state + "-" + theme + ".ico")
	if err != nil {
		log.Print("tray: ", err) // the files are embedded; a missing one is a build error
	}
	return data
}
