package app

import (
	"context"
	"log"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/transfer"
)

// Lifetime is what the shell does with the window and the app, for the
// decisions made here: closing the window hides it, asks once, or quits;
// Quit asks while a copy or move runs (ADR 0040). main.go sets the
// functions; a nil one does nothing.
type Lifetime struct {
	Hide func() // hides the window; the app goes on in the tray
	Show func() // shows the window, built again when its webview was closed
	End  func() // runs the shutdown and ends the app

	reqs    sequence // of app.request
	mu      sync.Mutex
	pending []string // what was asked while no UI listened; Boot hands it over
}

func (l *Lifetime) hide() { call(l.Hide) }
func (l *Lifetime) show() { call(l.Show) }
func (l *Lifetime) end()  { call(l.End) }

func call(fn func()) {
	if fn != nil {
		fn()
	}
}

// The keys of the settings of closing.
const (
	keyCloseAction = "closeAction" // api.CloseToTray or api.CloseQuits
	keyCloseAsked  = "closeAsked"  // the first close was answered with "Don't ask again"
)

// closeActions are what closing the window may do; the first is the default.
var closeActions = []string{api.CloseToTray, api.CloseQuits}

func isCloseAction(v string) bool { return slices.Contains(closeActions, v) }

// closeStep is what one close of the window does.
type closeStep int

const (
	closeHide closeStep = iota // hide the window; the app goes on in the tray
	closeAsk                   // ask first: keep running, or quit
	closeQuit                  // quit, as Quit in the tray's menu
)

// closeStepFor decides what closing the window does: the setting, and the
// question until it is answered with "Don't ask again". The question needs
// a UI to ask it in; without one the window is hidden.
func closeStepFor(action string, asked, uiUp bool) closeStep {
	switch {
	case action == api.CloseQuits:
		return closeQuit
	case !asked && uiUp:
		return closeAsk
	}
	return closeHide
}

// closeSettings are the setting of closing and whether the question was
// answered for good. A read that fails keeps the app running.
func (k *Core) closeSettings(ctx context.Context) (action string, asked bool) {
	action, err := readOffered(ctx, k.Lib, keyCloseAction, isCloseAction, closeActions[0])
	if err != nil {
		log.Print("the setting of closing: ", err)
		return api.CloseToTray, true
	}
	asked, err = readSetting[bool](ctx, k.Lib, keyCloseAsked)
	if err != nil {
		log.Print("the setting of closing: ", err)
		return api.CloseToTray, true
	}
	return action, asked
}

// WindowClosing does what closing the window asks for: the window's close
// button, Alt+F4 or the taskbar's Close window. The shell has cancelled
// the close; the window is still there.
func (k *Core) WindowClosing(ctx context.Context) {
	action, asked := k.closeSettings(ctx)
	switch closeStepFor(action, asked, k.Gate.IsOpen()) {
	case closeHide:
		k.Lifetime.hide()
	case closeAsk:
		k.request(api.AskClose)
	case closeQuit:
		k.RequestQuit()
	}
}

// RequestQuit ends the app, as Quit in the tray's menu or Ctrl+Q: at once,
// or, while a copy or move runs, after the UI has asked. Background work
// needs no question: it goes on where it stopped next time.
func (k *Core) RequestQuit() {
	if k.transferRuns() {
		k.Lifetime.show()
		k.request(api.AskQuit)
		return
	}
	k.Lifetime.end()
}

// ShowQueue opens the window on the queue: "Show what failed".
func (k *Core) ShowQueue() {
	k.Lifetime.show()
	k.request(api.ShowQueue)
}

// transferRuns says whether a copy or move has not ended.
func (k *Core) transferRuns() bool {
	if k.Transfers == nil {
		return false
	}
	return slices.ContainsFunc(k.Transfers.States(), func(s transfer.State) bool {
		return s.Phase != transfer.Finished && s.Phase != transfer.Cancelled
	})
}

// request asks the UI for something: at once when one listens, otherwise
// at its Boot.
func (k *Core) request(kind string) {
	l := &k.Lifetime
	l.mu.Lock()
	defer l.mu.Unlock()
	if !k.Gate.IsOpen() {
		if !slices.Contains(l.pending, kind) {
			l.pending = append(l.pending, kind)
		}
		return
	}
	l.reqs.Send(k.Gate.Emit, api.EvAppRequest, func(rev api.Rev) (any, bool) {
		return api.AppRequest{Rev: rev, Kind: kind}, true
	})
}

// takeRequests hands over what was asked before the UI listened. Boot
// calls it once the gate is open.
func (k *Core) takeRequests() []string {
	l := &k.Lifetime
	l.mu.Lock()
	defer l.mu.Unlock()
	out := l.pending
	l.pending = nil
	if out == nil {
		return []string{}
	}
	return out
}

// answerClose takes the answer to the first close.
func (k *Core) answerClose(ctx context.Context, keep, dontAsk bool) error {
	if dontAsk {
		if err := k.put(ctx, keyCloseAsked, true); err != nil {
			return err
		}
	}
	if keep {
		k.Lifetime.hide()
		return nil
	}
	if err := k.put(ctx, keyCloseAction, api.CloseQuits); err != nil {
		return err
	}
	k.RequestQuit()
	return nil
}
