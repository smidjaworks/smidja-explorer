package window

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
	"reflib/internal/instance"
)

// TrayArg is the argument the app starts with when Windows or smidja starts
// it: no window, as if just closed (ADR 0040, 0028).
const TrayArg = instance.TrayArg

// Autostart starts the app when the owner signs in, with TrayArg. The shell
// sets it from Wails, whose value under the Run key of the current user
// names the running program; tests fake it. A nil function means the app
// cannot start with the system.
type Autostart struct {
	Enable  func() error
	Disable func() error
	// Enabled says whether the app starts with the system, from where it is
	// now: a value naming the program in another folder does not count.
	Enabled func() (bool, error)
}

// startsWithSystem says whether the app starts with the system. A failed
// read says no; the log says why.
func (k *Window) startsWithSystem() bool {
	if k.Autostart.Enabled == nil {
		return false
	}
	on, err := k.Autostart.Enabled()
	if err != nil {
		logger.Warn("reading starting with Windows", "err", err)
	}
	return on && err == nil
}

// SetStartWithSystem turns starting with the system on or off.
func (k *Window) SetStartWithSystem(on bool) error {
	change := k.Autostart.Disable
	if on {
		change = k.Autostart.Enable
	}
	if change == nil {
		return apierr.NotBuilt()
	}
	if err := change(); err != nil {
		return apierr.WithDetail(api.APIInternal, api.ReasonAutostartFailed, "Could not change starting with Windows", err)
	}
	return nil
}

// ClosingOut adds what closing the window does and whether the app starts
// with the system to the settings.
func (k *Window) ClosingOut(ctx context.Context, s *api.Settings) error {
	action, err := setting.ReadOffered(ctx, k.Lib, keyCloseAction, isCloseAction, closeActions[0])
	s.CloseAction = action
	s.StartWithWindows = k.startsWithSystem()
	return err
}

// PutCloseAction stores what closing the window does; anything not
// offered stores the default.
func (k *Window) PutCloseAction(ctx context.Context, action string) error {
	if !isCloseAction(action) {
		action = closeActions[0]
	}
	return k.Put(ctx, keyCloseAction, action)
}
