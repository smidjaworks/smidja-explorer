package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/extensions"
	"reflib/internal/extensions/blocks"
	"reflib/internal/extensions/call"

	c "reflib/internal/contracts"
)

// A press in a dialog or a place shown (steps 4.6 and 4.7; core hooks §3,
// views §5 and §6, boards 196 to 198): its values checked by Go first
// (checks.go), then sent as an action with the place's files (a dialog's
// picked ones, the viewer's file) and the view's state; the reply's writes
// made first, under base.AsExtension, as one step of undo named after the
// extension and the action, as a command's replies are (replies.go); then
// its run (source.find on the viewer's file, then the place shown again),
// view, patch or close (a dialog's only) taken. A dialog's presses go one
// at a time, each on the view the one before left; one, waiting or sent,
// ends when its caller gives up or the dialog closes (the place is
// hidden), a reply then dropped; the writes, once begun, are made whole,
// each to a file inside the extension's folders as they are after the
// call. The extension's folders are read again for each press.

// Act sends a press of a dialog's or a place's view to its tool and gives
// how it changes.
func (x *Extensions) Act(ctx context.Context, req api.ExtensionAct) (api.ExtensionActReply, error) {
	out := api.ExtensionActReply{Refused: []api.ExtensionRefusal{}, Written: api.ExtensionWritten{Made: []string{}}}
	d, ok := x.dialogs.get(req.Dialog)
	if !ok {
		return out, errDialogGone(req.Dialog)
	}
	if err := d.takePress(ctx); err != nil {
		return out, actFailed(&out, err)
	}
	defer d.givePress()
	e, m, err := x.actable(ctx, d)
	if err != nil {
		return out, err
	}
	ctx, cancel := pressContext(ctx, d)
	defer cancel()
	scope, view := ScopeOf(e.Scope).Folders, d.current()
	checks, values := x.checkValues(ctx, d, scope, view, req)
	if len(checks) > 0 {
		out.Checks = checks
		return out, nil
	}
	if err := x.stillGiven(ctx, d, e); err != nil {
		return out, err
	}
	a, err := x.callAction(ctx, d, view, pressOf(view, req), values)
	if err != nil {
		return out, actFailed(&out, err)
	}
	if d.closed() {
		logger.Info("an action's reply came after its dialog closed; dropped", "extension", d.ext, "action", req.Action)
		return out, nil
	}
	w := x.actWrite(context.WithoutCancel(ctx), d, e, m, view, req.Action, a)
	out.Written, out.Refused = x.writtenOf(w)
	if a.rep.Run != "" && d.in != extensions.PlaceDialog {
		said(a.rep, &out)
		return out, x.runFromPlace(ctx, d, e, m, a.rep.Run, &out)
	}
	x.takeReply(ctx, d, scope, view, a.rep, &out)
	return out, nil
}

// pressContext is a press's context: it ends with ctx, the caller's, or
// when the dialog is no longer kept.
func pressContext(ctx context.Context, d *dialog) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(d.ctx, cancel)
	return ctx, func() {
		stop()
		cancel()
	}
}

// actable is the extension of a dialog or a place when it may take
// actions: callable, its place granted (ui.command for a dialog, a
// command's; ui.<kind> for a place), the hook point action served.
func (x *Extensions) actable(ctx context.Context, d *dialog) (c.Extension, extensions.Manifest, error) {
	id := d.ext
	e, err := x.callable(ctx, id)
	if err != nil {
		return c.Extension{}, extensions.Manifest{}, err
	}
	if need := extensions.PlacePermission(d.in); !extensions.Allowed(grantOf(e.Granted), need) {
		return c.Extension{}, extensions.Manifest{}, errDenied(id, need)
	}
	m := x.manifestOf(e)
	if !slices.Contains(m.Hooks, extensions.HookAction) {
		return c.Extension{}, extensions.Manifest{}, apierr.New(api.APIInvalid, api.ReasonExtensionNoAction,
			"The extension "+id+" takes no actions", map[string]string{"id": id})
	}
	return e, m, nil
}

// acted is an action's reply and the ID of its call.
type acted struct {
	call string
	rep  extensions.ActionReply
}

// press is what was pressed: the action, and the point of a press on a
// clickable image.
type press struct {
	action string
	point  *extensions.Point
}

// pressOf is the press of req in view: its point only when the view holds
// an image whose clickable is the action, and the point lies inside it.
func pressOf(view blocks.View, req api.ExtensionAct) press {
	return press{action: req.Action, point: pointIn(view.Blocks, req)}
}

// callAction sends the press with the values checked, under ctx.
func (x *Extensions) callAction(ctx context.Context, d *dialog, view blocks.View, p press, values map[string]any) (acted, error) {
	place := d.place.ID
	if d.in == extensions.PlaceDialog {
		place = extensions.PlaceDialog
	}
	refs := d.picked()
	data := extensions.ActionRequest{Place: place, View: view.ID, Action: p.action, Point: p.point, Refs: refs, State: view.State}
	if len(values) > 0 {
		b, err := json.Marshal(values)
		if err != nil {
			return acted{}, err
		}
		data.Values = b
	}
	in := call.Call[extensions.ActionRequest]{ID: call.NewID(), Hook: extensions.HookAction, Data: data}
	rep, err := Do[extensions.ActionRequest, extensions.ActionReply](ctx, x, d.ext, in, len(refs))
	return acted{call: in.ID, rep: rep}, err
}

// failure is a call's failure as the UI shows it.
type failure struct{ kind, code, message string }

// failureOf is how a call failed; a refusal before the call (the
// extension off, its tool not started) is the error instead.
func failureOf(err error) (failure, error) {
	var refusal *api.APIError
	if errors.As(err, &refusal) {
		return failure{}, err
	}
	return callFailure(err), nil
}

// callFailure is how a call failed, err not a refusal; none for nil.
func callFailure(err error) failure {
	f := call.AsFailure(err)
	switch {
	case err == nil:
		return failure{}
	case f != nil:
		return failure{kind: string(f.Kind), code: string(f.Code), message: f.Message}
	case errors.Is(err, context.Canceled):
		return failure{kind: string(call.KindCancelled)}
	}
	return failure{kind: string(call.KindInvalid), message: err.Error()}
}

// actFailed puts a call's failure into out; a refusal before the call is
// the error.
func actFailed(out *api.ExtensionActReply, err error) error {
	f, refusal := failureOf(err)
	out.Failure, out.Code, out.Message = f.kind, f.code, f.message
	return refusal
}

// actWrite makes the reply's writes under ctx: its tags and claims, each
// of a file the run gave and still inside the extension's folders, in a
// step of undo named after the extension and the action's label.
func (x *Extensions) actWrite(ctx context.Context, d *dialog, e c.Extension, m extensions.Manifest, view blocks.View, action string, a acted) *commandRun {
	en := map[string]string{extensions.English: labelOf(view, action)}
	r := runFor(ctx, e, m, extensions.HookAction)
	r.id, r.key, r.cmd = a.call, d.key, extensions.Command{ID: d.cmd.ID, Label: extensions.Localised{Text: en}}
	named := writeRefs(a.rep)
	given := x.inScopeNow(ctx, e.ID, slices.DeleteFunc(slices.Clone(named), func(f c.FileID) bool { return !d.gave(f) }))
	r.batches = [][]c.FileID{named}
	ctx = base.AsExtension(ctx, e.ID, a.call)
	if t := a.rep.Tags; t != nil {
		x.writePairs(ctx, r, given, t.Add, extensions.PermTagsAdd)
		x.writePairs(ctx, r, given, t.Remove, extensions.PermTagsRemove)
	}
	if cl := a.rep.Claims; cl != nil {
		x.keepClaims(ctx, r, given, []extensions.RefClaims{*cl})
	}
	x.readAgain(r)
	x.closeWrite(r)
	return r
}

// inScopeNow are those of files inside the extension's folders as its row
// says now, read again after the call: a scope set or a switch off during
// it leaves none of the old folders' files to write to. None when the
// extension is off or the files cannot be read.
func (x *Extensions) inScopeNow(ctx context.Context, id string, files []c.FileID) map[c.FileID]bool {
	if len(files) == 0 || x.RefsIn == nil {
		return map[c.FileID]bool{}
	}
	e, err := x.store.Extension(ctx, id)
	if err != nil || !e.On {
		logger.Info("an action's writes are not made: the extension is gone or off", "extension", id, "err", err)
		return map[c.FileID]bool{}
	}
	_, in, err := x.RefsIn(ctx, ScopeOf(e.Scope).Folders, files)
	if err != nil {
		logger.Error("read the files of an action's writes", "extension", id, "err", err)
		return map[c.FileID]bool{}
	}
	return in
}

// writeRefs are the files a reply's writes name, once each.
func writeRefs(rep extensions.ActionReply) []c.FileID {
	var refs []int64
	if t := rep.Tags; t != nil {
		for _, p := range slices.Concat(t.Add, t.Remove) {
			refs = append(refs, p.Refs...)
		}
	}
	if rep.Claims != nil {
		refs = append(refs, rep.Claims.Ref)
	}
	return conv.Distinct(conv.Typed[c.FileID](refs))
}

// writtenOf is what an action's replies wrote and refused, as a run's.
func (x *Extensions) writtenOf(r *commandRun) (api.ExtensionWritten, []api.ExtensionRefusal) {
	var ran api.ExtensionRan
	ran.Refused = []api.ExtensionRefusal{}
	x.written(r, &ran)
	return ran.Written, ran.Refused
}

// said puts what a reply says into out: its errors, its toast, what it
// opens.
func said(rep extensions.ActionReply, out *api.ExtensionActReply) {
	out.Errors = rep.Errors
	if rep.Toast != nil {
		out.Toast = rep.Toast.Text
	}
	if o := rep.Open; o != nil {
		out.OpenSearch, out.OpenFile = o.Search, o.File
	}
}

// takeReply takes the reply's view, patch or close, and what it says.
func (x *Extensions) takeReply(ctx context.Context, d *dialog, scope []c.DirID, view blocks.View, rep extensions.ActionReply, out *api.ExtensionActReply) {
	said(rep, out)
	out.Data = rep.Data // handed to the place's canvases (canvas.go)
	if rep.Run != "" || (rep.Close && d.in != extensions.PlaceDialog) {
		logger.Info("an action's reply asked for what its place does not take", "extension", d.ext, "place", d.in, "run", rep.Run)
	}
	switch {
	case rep.Close && d.in == extensions.PlaceDialog:
		x.dialogs.drop(d.id)
		out.Close = true
	case len(rep.View) > 0:
		x.newView(ctx, d, scope, rep.View, out)
	case len(rep.Patch) > 0:
		x.patchView(ctx, d, scope, view, rep.Patch, out)
	}
}

// newView checks and keeps a view that replaces the dialog's.
func (x *Extensions) newView(ctx context.Context, d *dialog, scope []c.DirID, raw json.RawMessage, out *api.ExtensionActReply) {
	b, err := x.checkedView(ctx, d, scope, raw)
	if err != nil {
		logger.Warn("an action's view is not drawn", "extension", d.ext, "err", err)
		out.Misfit = api.MisfitView
		return
	}
	out.View = b
}

// checkedView checks a view for d's place, against the extension's
// folders, scope, and keeps it there: the view as JSON for the UI (its
// images by their addresses, pictures.go), or why it is not drawn.
func (x *Extensions) checkedView(ctx context.Context, d *dialog, scope []c.DirID, raw json.RawMessage) (json.RawMessage, error) {
	p := x.placeEnv(ctx, d, scope)
	v, problems, err := blocks.Check(raw, p.env)
	logProblems(d.ext, problems)
	if err == nil {
		err = x.componentsThere(ctx, p, v.Blocks)
	}
	if err != nil {
		return nil, err
	}
	inline := placeCanvases(d.ext, p.m, v.Blocks)
	b, err := fitting(v)
	if err == nil {
		b, err = served(d, v, b)
	}
	if err != nil {
		return nil, err
	}
	d.showWhole(v, inline)
	return b, nil
}

// patchView checks a patch and puts it in place; one the app does not
// take leaves the view as it was.
func (x *Extensions) patchView(ctx context.Context, d *dialog, scope []c.DirID, view blocks.View, patches []extensions.Patch, out *api.ExtensionActReply) {
	in := conv.Map(patches, func(p extensions.Patch) blocks.PatchBlock { return blocks.PatchBlock{ID: p.ID, Block: p.Block} })
	p := x.placeEnv(ctx, d, scope)
	got, err := blocks.Patch(view, in, p.env)
	logProblems(d.ext, got.Problems)
	if err == nil {
		err = x.componentsThere(ctx, p, got.Blocks)
	}
	var inline map[string]string
	if err == nil {
		inline = placeCanvases(d.ext, p.m, got.Blocks)
		_, err = fitting(got.View)
	}
	if err != nil {
		logger.Warn("an action's patch is not taken", "extension", d.ext, "err", err)
		out.Misfit = api.MisfitPatch
		return
	}
	out.Patch = make([]api.ExtensionPatch, len(patches))
	for i, b := range got.Blocks {
		raw, err := json.Marshal(blocks.ServedBlock(b, pictureSrc(d)))
		if err != nil {
			out.Misfit, out.Patch = api.MisfitPatch, nil
			return
		}
		out.Patch[i] = api.ExtensionPatch{ID: patches[i].ID, Block: raw}
	}
	out.KnownTags = strs(got.KnownTags)
	d.showPatched(got.View, inline)
}
