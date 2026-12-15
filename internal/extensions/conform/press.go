package conform

import (
	"encoding/json"

	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
)

// dialog is a view a command's reply carried, with the refs the command
// was given: what an action may be pressed on, as in the app's dialog.
type dialog struct {
	view json.RawMessage
	refs []int64
}

// commands calls every command files.command runs, each with the request
// of its scope: a pass when each answers ok or a fair error. The first
// view a reply carries is kept for the action.
func (r *run) commands() Result {
	cmds := commandsRun(r.m)
	if len(cmds) == 0 {
		return Result{Check: CheckHook, Hook: extensions.HookFilesCommand, Status: Fail, Detail: errNothingToCall.Error()}
	}
	for _, c := range cmds {
		if res, ok := r.command(c); !ok {
			return res
		}
	}
	return Result{Check: CheckHook, Hook: extensions.HookFilesCommand, Status: Pass}
}

// command calls c; false with the failing result when it fails.
func (r *run) command(c extensions.Command) (Result, bool) {
	req := commandRequest(c)
	in := call.Call[extensions.FilesCommandRequest]{Hook: extensions.HookFilesCommand, Data: req}
	rep, err := call.Do[extensions.FilesCommandRequest, extensions.FilesCommandReply](r.ctx, r.c, in)
	if f := call.AsFailure(err); f != nil && !acceptable(f) {
		res := failed(CheckHook, extensions.HookFilesCommand, err)
		res.Detail = "command " + c.ID + " (" + c.Scope + "): " + res.Detail
		return res, false
	}
	if err == nil && len(rep.View) > 0 {
		r.views = append(r.views, returned{from: "the command " + c.ID, in: extensions.PlaceDialog, view: rep.View})
		if r.dialog == nil {
			r.dialog = &dialog{view: rep.View, refs: refsOf(req)}
		}
	}
	return Result{}, true
}

// pressDialog checks action on a manifest with no place: it presses the
// first action of the view a command returned, as the owner would in its
// dialog. With no such view, or none with an action, there is nothing to
// press, and the check is skipped, saying so.
func (r *run) pressDialog() Result {
	skip := func(why string) Result {
		return Result{Check: CheckHook, Hook: extensions.HookAction, Status: Skip, Detail: why}
	}
	if r.dialog == nil {
		return skip("no place, and no command's reply carried a view to act on")
	}
	var v struct {
		ID     string          `json:"id"`
		State  string          `json:"state"`
		Blocks json.RawMessage `json:"blocks"`
	}
	if json.Unmarshal(r.dialog.view, &v) != nil {
		return skip("the view a command returned could not be read")
	}
	action := firstAction(v.Blocks)
	if action == "" {
		return skip("the view a command returned has no action to press")
	}
	data := extensions.ActionRequest{Place: extensions.PlaceDialog, View: v.ID, Action: action, Refs: r.dialog.refs, State: v.State}
	_, err := call.Do[extensions.ActionRequest, json.RawMessage](r.ctx, r.c, call.Call[extensions.ActionRequest]{Hook: extensions.HookAction, Data: data})
	if f := call.AsFailure(err); f != nil && !acceptable(f) {
		return failed(CheckHook, extensions.HookAction, err)
	}
	return Result{Check: CheckHook, Hook: extensions.HookAction, Status: Pass, Detail: "pressed " + action + " in a command's view"}
}

// The keys of a block that name actions: one action item, or a list.
var (
	oneActionKeys   = []string{"submit", "cancel", "action"}
	actionListKeys  = []string{"actions", "menu"}
	actionsBlockKey = "items" // of an actions block only
)

// firstAction is the ID of the first action item in raw (blocks, a block
// or any part of one), or "": a button of an actions block, a form's
// submit, a card's or a row's action, a block's action by its ID.
func firstAction(raw json.RawMessage) string {
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) == nil {
		for _, x := range list {
			if id := firstAction(x); id != "" {
				return id
			}
		}
		return ""
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil {
		return ""
	}
	return actionIn(obj)
}

// actionIn is the first action in one object: its own keys first, then
// what it holds, key by key in order.
func actionIn(obj map[string]json.RawMessage) string {
	if string(obj["type"]) == `"actions"` {
		if id := firstItem(obj[actionsBlockKey]); id != "" {
			return id
		}
	}
	for _, k := range oneActionKeys {
		if id := itemID(obj[k]); id != "" {
			return id
		}
	}
	for _, k := range actionListKeys {
		if id := firstItem(obj[k]); id != "" {
			return id
		}
	}
	for _, k := range sortedKeys(obj) {
		if id := firstAction(obj[k]); id != "" {
			return id
		}
	}
	return ""
}

// firstItem is the ID of the first action item of a list.
func firstItem(raw json.RawMessage) string {
	var items []json.RawMessage
	_ = json.Unmarshal(raw, &items)
	for _, it := range items {
		if id := itemID(it); id != "" {
			return id
		}
	}
	return ""
}

// itemID is an action item's ID: an object's id, or the action named by
// its ID alone.
func itemID(raw json.RawMessage) string {
	var name string
	if json.Unmarshal(raw, &name) == nil {
		return name
	}
	var item struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &item)
	return item.ID
}
