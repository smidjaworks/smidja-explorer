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

// A press in a dialog (step 4.6; core hooks §3, views §5 and §6, board
// 198): its values checked by Go first (checks.go), then sent as an action
// with the dialog's files and the view's state; the reply's writes made
// first, under base.AsExtension, as one step of undo named after the
// extension and the action, as a command's replies are (replies.go); then
// its view, patch or close taken. A reply after the dialog closed is
// dropped.

// Act sends a press of a dialog's view to its tool and gives how the
// dialog changes.
func (x *Extensions) Act(ctx context.Context, req api.ExtensionAct) (api.ExtensionActReply, error) {
	out := api.ExtensionActReply{Refused: []api.ExtensionRefusal{}, Written: api.ExtensionWritten{Made: []string{}}}
	d, ok := x.dialogs.get(req.Dialog)
	if !ok {
		return out, errDialogGone(req.Dialog)
	}
	e, m, err := x.actable(ctx, d.ext)
	if err != nil {
		return out, err
	}
	view := d.current()
	if checks := x.checkValues(ctx, d, view, req); len(checks) > 0 {
		out.Checks = checks
		return out, nil
	}
	a, err := x.callAction(d, view, req)
	if err != nil {
		return out, actFailed(&out, err)
	}
	if d.closed() {
		logger.Info("an action's reply came after its dialog closed; dropped", "extension", d.ext, "action", req.Action)
		return out, nil
	}
	w := x.actWrite(d, e, m, view, req.Action, a)
	x.takeReply(ctx, d, view, a.rep, &out)
	out.Written, out.Refused = writtenOf(x, w)
	return out, nil
}

// actable is the extension of a dialog when it may take actions: callable,
// ui.command granted (a dialog is a command's), the hook point action
// served.
func (x *Extensions) actable(ctx context.Context, id string) (c.Extension, extensions.Manifest, error) {
	e, err := x.runnable(ctx, id)
	if err != nil {
		return c.Extension{}, extensions.Manifest{}, err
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

// callAction sends the press; it is dropped when the dialog closes.
func (x *Extensions) callAction(d *dialog, view blocks.View, req api.ExtensionAct) (acted, error) {
	data := extensions.ActionRequest{Place: extensions.PlaceDialog, View: view.ID, Action: req.Action, Refs: d.refs, State: view.State}
	if len(req.Values) > 0 {
		values, err := json.Marshal(req.Values)
		if err != nil {
			return acted{}, err
		}
		data.Values = values
	}
	in := call.Call[extensions.ActionRequest]{ID: call.NewID(), Hook: extensions.HookAction, Data: data}
	rep, err := Do[extensions.ActionRequest, extensions.ActionReply](d.ctx, x, d.ext, in, len(d.refs))
	return acted{call: in.ID, rep: rep}, err
}

// actFailed puts a call's failure into out; a refusal before the call
// (the extension off, its tool not started) is the error.
func actFailed(out *api.ExtensionActReply, err error) error {
	f := call.AsFailure(err)
	var refusal *api.APIError
	switch {
	case errors.As(err, &refusal):
		return err
	case f != nil:
		out.Failure, out.Code, out.Message = string(f.Kind), string(f.Code), f.Message
	case errors.Is(err, context.Canceled):
		out.Failure = string(call.KindCancelled)
	default:
		out.Failure, out.Message = string(call.KindInvalid), err.Error()
	}
	return nil
}

// actWrite makes the reply's writes: its tags and claims, each of a file
// the run gave, in a step of undo named after the extension and the
// action's label.
func (x *Extensions) actWrite(d *dialog, e c.Extension, m extensions.Manifest, view blocks.View, action string, a acted) *commandRun {
	en := map[string]string{extensions.English: labelOf(view, action)}
	r := &commandRun{
		id: a.call, key: d.key, ext: e, m: m, cmd: extensions.Command{ID: d.cmd.ID, Label: extensions.Localised{Text: en}},
		grant: grantOf(e.Granted), scope: d.scope, hook: extensions.HookAction, ctx: context.Background(),
	}
	given := map[c.FileID]bool{}
	named := writeRefs(a.rep)
	for _, f := range named {
		if d.gave(f) {
			given[f] = true
		}
	}
	r.batches = [][]c.FileID{named}
	ctx := base.AsExtension(context.Background(), e.ID, a.call)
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
func writtenOf(x *Extensions, r *commandRun) (api.ExtensionWritten, []api.ExtensionRefusal) {
	var ran api.ExtensionRan
	ran.Refused = []api.ExtensionRefusal{}
	x.written(r, &ran)
	return ran.Written, ran.Refused
}

// takeReply takes the reply's view, patch or close, and what it says.
func (x *Extensions) takeReply(ctx context.Context, d *dialog, view blocks.View, rep extensions.ActionReply, out *api.ExtensionActReply) {
	out.Errors = rep.Errors
	if rep.Toast != nil {
		out.Toast = rep.Toast.Text
	}
	if o := rep.Open; o != nil {
		out.OpenSearch, out.OpenFile = o.Search, o.File
	}
	if rep.Data != nil || rep.Run != "" {
		logger.Info("an action's reply asked for what a dialog does not take", "extension", d.ext, "run", rep.Run)
	}
	switch {
	case rep.Close:
		x.dialogs.drop(d.id)
		out.Close = true
	case len(rep.View) > 0:
		x.newView(ctx, d, rep.View, out)
	case len(rep.Patch) > 0:
		x.patchView(ctx, d, view, rep.Patch, out)
	}
}

// newView checks and keeps a view that replaces the dialog's.
func (x *Extensions) newView(ctx context.Context, d *dialog, raw json.RawMessage, out *api.ExtensionActReply) {
	v, problems, err := blocks.Check(raw, x.viewEnv(ctx, d.scope))
	logProblems(d.ext, problems)
	if err == nil && !fits(v) {
		err = errors.New("the view is past " + itoa(maxDialogView) + " bytes")
	}
	var b []byte
	if err == nil {
		b, err = json.Marshal(v)
	}
	if err != nil {
		logger.Warn("an action's view is not drawn", "extension", d.ext, "err", err)
		out.Misfit = api.MisfitView
		return
	}
	d.show(v)
	out.View = b
}

// patchView checks a patch and puts it in place; one the app does not
// take leaves the view as it was.
func (x *Extensions) patchView(ctx context.Context, d *dialog, view blocks.View, patches []extensions.Patch, out *api.ExtensionActReply) {
	in := conv.Map(patches, func(p extensions.Patch) blocks.PatchBlock { return blocks.PatchBlock{ID: p.ID, Block: p.Block} })
	got, err := blocks.Patch(view, in, x.viewEnv(ctx, d.scope))
	logProblems(d.ext, got.Problems)
	if err == nil && !fits(got.View) {
		err = errors.New("the view is past " + itoa(maxDialogView) + " bytes")
	}
	if err != nil {
		logger.Warn("an action's patch is not taken", "extension", d.ext, "err", err)
		out.Misfit = api.MisfitPatch
		return
	}
	out.Patch = make([]api.ExtensionPatch, len(patches))
	for i, b := range got.Blocks {
		raw, err := json.Marshal(b)
		if err != nil {
			out.Misfit, out.Patch = api.MisfitPatch, nil
			return
		}
		out.Patch[i] = api.ExtensionPatch{ID: patches[i].ID, Block: raw}
	}
	out.KnownTags = strs(got.KnownTags)
	d.show(got.View)
}
