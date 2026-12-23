package extensions

import (
	"context"
	"errors"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"
	"reflib/internal/extensions"
	"reflib/internal/extensions/runtime"
	"reflib/internal/platform/program"

	c "reflib/internal/contracts"
)

// The owner's consent to the command (docs/design/extensions.md §4.3):
// the command a tool starts with, as runtime.Shown writes it, is kept in
// the row's Command when Agree agrees to the manifest, beside the
// program's hash (ProgramSHA256). Before each start, and when it is
// switched on, the runtime is checked and both are compared with what
// they are now: a change turns the extension off until Agree agrees again.
// A package's program in another of its versions' folders is the same
// command (runtime.Agreed): an update and Go back move it there.

// toolRun is a manifest's run as the runtimes take it, with the manifest's
// own and its idle time.
type toolRun struct {
	runtime.Run
	manifest    *extensions.Run
	idleMinutes int
}

// runOf is the run of e's manifest; false when the owner runs the tool.
func runOf(e c.Extension) (toolRun, bool) {
	m, err := agreedManifest(e)
	if err != nil || m.Run == nil || e.Form == c.ExtensionAddress {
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
// with the command it would start with ("" when not ready). One given up
// (ctx ended) is an error and holds nothing: it says nothing of the
// runtime.
func (x *Extensions) checkRun(ctx context.Context, e c.Extension, run toolRun) (runtime.Result, string, error) {
	res := runtime.Check(ctx, x.b.Plat, run.Run, where(e))
	if err := ctx.Err(); err != nil {
		return res, "", err
	}
	shown := ""
	if res.OK() {
		shown, _ = runtime.Shown(run.Run, res, where(e), e.ID) // ready, so it builds
	}
	x.with(e.ID, func(h *held) { h.run, h.command = &res, shown })
	return res, shown, nil
}

// shownOf is the command id's tool was last checked to start with.
func (x *Extensions) shownOf(id string) string {
	var shown string
	x.with(id, func(h *held) { shown = h.command })
	return shown
}

// consented checks e's runtime and compares its command and program with
// those agreed to: a runtime not ready, or a program it needs that is not
// there, is refused; a change turns e off
// until Agree agrees again.
func (x *Extensions) consented(ctx context.Context, e c.Extension, run toolRun) (runtime.Result, error) {
	res, _, err := x.checkRun(ctx, e, run)
	if err != nil {
		return res, err
	}
	if !res.OK() {
		x.with(e.ID, func(h *held) { h.reach = api.ExtensionNeedsRuntime })
		x.changed(nil)
		return res, errRuntime(e.ID, res)
	}
	if err := x.programsThere(e); err != nil {
		return res, err
	}
	sum, err := programSum(ctx, x.b.Files, e.Path, run.manifest)
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	if err != nil {
		return res, apierr.ExtensionRefused(extensions.CodeFileMissing, e.Path, err.Error())
	}
	if commandAgreed(e, run, res) && sum == e.ProgramSHA256 {
		return res, nil
	}
	logger.Warn("an extension's command or program changed: off until agreed again", "extension", e.ID)
	if err := x.turnOff(ctx, e.ID); err != nil {
		return res, storeError(err)
	}
	x.with(e.ID, func(h *held) { h.changed = true })
	x.changed(nil)
	return res, errChanged(e.ID)
}

// commandAgreed says whether the command agreed to, as e's row keeps it, is
// the one e's tool starts with by the check res.
func commandAgreed(e c.Extension, run toolRun, res runtime.Result) bool {
	var version func(name string) bool
	if e.Form == c.ExtensionArchive {
		version = versionFolder
	}
	return runtime.Agreed(e.Command, run.Run, res, where(e), e.ID, version)
}

// agreedShown is the command agreed to as the UI compares it with the one
// now (held as h.command): the one now while the two are the same command,
// however the row wrote it.
func agreedShown(e c.Extension, run toolRun, h held) string {
	if h.command != "" && h.run != nil && commandAgreed(e, run, *h.run) {
		return h.command
	}
	return e.Command
}

// programsThere refuses e when a program its manifest needs
// (needs.programs) is not on PATH; none is run. What is missing is shown
// as what a tool says it lacks.
func (x *Extensions) programsThere(e c.Extension) error {
	m, err := agreedManifest(e)
	if err != nil {
		return storeError(err)
	}
	if m.Needs == nil {
		return nil
	}
	missing := runtime.MissingPrograms(x.b.Plat, m.Needs.Programs)
	if len(missing) == 0 {
		return nil
	}
	x.with(e.ID, func(h *held) {
		h.reach = api.ExtensionUnavailable
		h.needs = conv.Map(missing, func(p string) extensions.Need { return extensions.Need{What: p} })
	})
	x.changed(nil)
	return errStart(e.ID, whyNeeds, errors.New("not on PATH: "+strings.Join(missing, ", ")))
}

// agreeCommand sets the command e's tool starts with now as the one
// agreed to, when its runtime is ready; otherwise the one agreed stays.
func (x *Extensions) agreeCommand(ctx context.Context, e c.Extension) c.Extension {
	run, ok := runOf(e)
	if !ok {
		return e
	}
	if res, shown, err := x.checkRun(ctx, e, run); err == nil && res.OK() {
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

// runView is how the app starts e's tool as Settings shows it.
func (x *Extensions) runView(e c.Extension, run toolRun, h held) api.ExtensionRun {
	v := api.ExtensionRun{
		Runtime: run.Runtime, Requires: run.Requires, Image: run.Image,
		Command: h.command, Agreed: agreedShown(e, run, h), Running: x.toolRunning(e.ID), IdleMinutes: run.idleMinutes,
	}
	if rt, ok := runtime.Lookup(run.Runtime); ok {
		v.Download = rt.Download
	}
	if r := h.run; r != nil {
		v.Status, v.Program, v.Version, v.Engine, v.Pinned = string(r.Status), r.Program, r.Version, r.Engine, r.Pinned
	}
	return v
}
