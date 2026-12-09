package window

import (
	"context"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/event"
	"reflib/internal/app/setting"
	"reflib/internal/transfer"
)

// Lifetime is what the shell does with the window and the app, for the
// decisions made here: closing the window hides it, asks once, or quits;
// Quit asks while a copy or move runs (ADR 0040). The shell sets the
// functions; a nil one does nothing.
type Lifetime struct {
	Hide func() // hides the window; the app goes on in the tray
	Show func() // shows the window, built again when its webview was closed
	End  func() // runs the shutdown and ends the app

	reqs    event.Sequence // of app.request
	mu      sync.Mutex
	pending []string // what was asked while no UI listened; Boot hands it over
}

func (l *Lifetime) hide()       { call(l.Hide) }
func (l *Lifetime) ShowWindow() { call(l.Show) }
func (l *Lifetime) EndApp()     { call(l.End) }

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
func (k *Window) closeSettings(ctx context.Context) (action string, asked bool) {
	action, err := setting.ReadOffered(ctx, k.Lib, keyCloseAction, isCloseAction, closeActions[0])
	if err != nil {
		logger.Warn("reading the setting of closing", "err", err)
		return api.CloseToTray, true
	}
	asked, err = setting.Read[bool](ctx, k.Lib, keyCloseAsked)
	if err != nil {
		logger.Warn("reading the setting of closing", "err", err)
		return api.CloseToTray, true
	}
	return action, asked
}

// WindowClosing does what closing the window asks for: the window's close
// button, Alt+F4 or the taskbar's Close window. The shell has cancelled
// the close; the window is still there.
func (k *Window) WindowClosing(ctx context.Context) {
	action, asked := k.closeSettings(ctx)
	switch closeStepFor(action, asked, k.Gate.IsOpen()) {
	case closeHide:
		k.Lifetime.hide()
	case closeAsk:
		k.Request(api.AskClose)
	case closeQuit:
		k.RequestQuit()
	}
}

// RequestQuit ends the app, as Quit in the tray's menu or Ctrl+Q: at once,
// or, while a copy or move, an export, an addition from one or a writing of
// metadata files runs, after the UI has asked. The other background work
// needs no question: it goes on where it stopped next time.
func (k *Window) RequestQuit() {
	if k.transferRuns() || (k.Exchanging != nil && k.Exchanging()) {
		k.Lifetime.ShowWindow()
		k.Request(api.AskQuit)
		return
	}
	k.Lifetime.EndApp()
}

// ShowQueue opens the window on the queue: "Show what failed".
func (k *Window) ShowQueue() {
	k.Lifetime.ShowWindow()
	k.Request(api.ShowQueue)
}

// transferRuns says whether a copy or move has not ended.
func (k *Window) transferRuns() bool {
	if k.Transfers == nil {
		return false
	}
	return slices.ContainsFunc(k.Transfers.States(), func(s transfer.State) bool {
		return s.Phase != transfer.Finished && s.Phase != transfer.Cancelled
	})
}

// Request asks the UI for something: at once when one listens, otherwise
// at its Boot.
func (k *Window) Request(kind string) {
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

// TakeRequests hands over what was asked before the UI listened. Boot
// calls it once the gate is open.
func (k *Window) TakeRequests() []string {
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

// AnswerClose takes the answer to the first close. Quit instead ends the
// app this once; only with "Don't ask again" does closing quit from then on.
func (k *Window) AnswerClose(ctx context.Context, keep, dontAsk bool) error {
	if dontAsk {
		if err := k.Put(ctx, keyCloseAsked, true); err != nil {
			return err
		}
	}
	if keep {
		k.Lifetime.hide()
		return nil
	}
	if dontAsk {
		if err := k.Put(ctx, keyCloseAction, api.CloseQuits); err != nil {
			return err
		}
	}
	k.RequestQuit()
	return nil
}
