package extensions

import (
	"context"
	"encoding/json"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/runtime"
	"reflib/internal/platform/program"

	c "reflib/internal/contracts"
)

// The owner's consent to the command (docs/design/extensions.md §4.3):
// the command a tool starts with, as runtime.Shown writes it, is kept in
// the row's Command when Grant agrees to the manifest, beside the
// program's hash (ProgramSHA256). Before each start, and when it is
// switched on, the runtime is checked and both are compared with what
// they are now: a change turns the extension off until Grant agrees again.

// toolRun is a manifest's run as the runtimes take it, with the manifest's
// own and its idle time.
type toolRun struct {
	runtime.Run
	manifest    *extensions.Run
	idleMinutes int
}

// runOf is the run of e's manifest; false when the owner runs the tool.
func runOf(e c.Extension) (toolRun, bool) {
	var m extensions.Manifest
	if json.Unmarshal(e.Manifest, &m) != nil || m.Run == nil || e.Form == c.ExtensionAddress {
		return toolRun{}, false
	}
	r := m.Run
	out := toolRun{
		Run: runtime.Run{
			Runtime: r.Runtime, Requires: r.Requires, Command: r.Command, Image: r.Image, Port: r.Port, Args: r.Args,
		},
		manifest: r, idleMinutes: r.IdleAfterMinutes,
	}
	if r.Entry != nil {
		out.Entry, out.Entries = r.Entry.Path, r.Entry.ByPlatform
	}
	if out.idleMinutes <= 0 {
		out.idleMinutes = defaultIdleMinutes
	}
	return out, true
}

// where is what a check of e's runtime needs beside the manifest.
func where(e c.Extension) runtime.Where {
	return runtime.Where{Dir: e.Path, Target: program.Target()}
}

// checkRun checks the runtime of e's run now and holds what it found,
// with the command it would start with ("" when not ready).
func (x *Extensions) checkRun(ctx context.Context, e c.Extension, run toolRun) (runtime.Result, string) {
	res := runtime.Check(ctx, x.b.Plat, run.Run, where(e))
	shown := ""
	if res.OK() {
		shown, _ = runtime.Shown(run.Run, res, where(e), e.ID) // ready, so it builds
	}
	x.with(e.ID, func(h *held) { h.run, h.command = &res, shown })
	return res, shown
}

// shownOf is the command id's tool was last checked to start with.
func (x *Extensions) shownOf(id string) string {
	var shown string
	x.with(id, func(h *held) { shown = h.command })
	return shown
}

// consented checks e's runtime and compares its command and program with
// those agreed to: a runtime not ready is refused; a change turns e off
// until Grant agrees again.
func (x *Extensions) consented(ctx context.Context, e c.Extension, run toolRun) (runtime.Result, error) {
	res, shown := x.checkRun(ctx, e, run)
	if !res.OK() {
		x.with(e.ID, func(h *held) { h.reach = api.ExtensionNeedsRuntime })
		x.changed(nil)
		return res, errRuntime(e.ID, res)
	}
	sum, err := programSum(ctx, x.b.Files, e.Path, run.manifest)
	if err != nil {
		return res, errRefused(extensions.CodeFileMissing, e.Path, err.Error())
	}
	if shown == e.Command && sum == e.ProgramSHA256 {
		return res, nil
	}
	logger.Warn("an extension's command or program changed: off until agreed again", "extension", e.ID)
	if e.On {
		if err := x.store.SetExtensionOn(ctx, e.ID, false); err != nil {
			return res, storeError(err)
		}
	}
	x.with(e.ID, func(h *held) { h.changed = true })
	x.changed(nil)
	return res, errChanged(e.ID)
}

// agreeCommand sets the command e's tool starts with now as the one
// agreed to, when its runtime is ready; otherwise the one agreed stays.
func (x *Extensions) agreeCommand(ctx context.Context, e c.Extension) c.Extension {
	run, ok := runOf(e)
	if !ok {
		return e
	}
	if res, shown := x.checkRun(ctx, e, run); res.OK() {
		e.Command = shown
	}
	return e
}

// switchOnRun checks, before e is switched on, that its tool may start:
// its runtime ready, its command and program agreed to.
func (x *Extensions) switchOnRun(ctx context.Context, e c.Extension) error {
	run, ok := runOf(e)
	if !ok {
		return nil
	}
	_, err := x.consented(ctx, e, run)
	return err
}

// CheckRun checks the runtime of id's tool now and gives how the app
// starts it; the zero value for a tool the owner runs.
func (x *Extensions) CheckRun(ctx context.Context, id string) (api.ExtensionRun, error) {
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return api.ExtensionRun{}, storeError(err)
	}
	run, ok := runOf(e)
	if !ok {
		return api.ExtensionRun{}, nil
	}
	x.checkRun(ctx, e, run)
	var h held
	x.with(id, func(held *held) { h = *held })
	return x.runView(e, run, h), nil
}

// runView is how the app starts e's tool as Settings shows it.
func (x *Extensions) runView(e c.Extension, run toolRun, h held) api.ExtensionRun {
	v := api.ExtensionRun{
		Runtime: run.Runtime, Requires: run.Requires, Image: run.Image,
		Command: h.command, Agreed: e.Command, Running: x.toolRunning(e.ID), IdleMinutes: run.idleMinutes,
	}
	if rt, ok := runtime.Lookup(run.Runtime); ok {
		v.Download = rt.Download
	}
	if r := h.run; r != nil {
		v.Status, v.Program, v.Version, v.Engine, v.Pinned = string(r.Status), r.Program, r.Version, r.Engine, r.Pinned
	}
	return v
}
