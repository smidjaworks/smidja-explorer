package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/blocks"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/canvas"

	c "reflib/internal/contracts"
)

// The bridge of a canvas (stage 6, steps 6.2 and 6.3; core/canvas.md §3,
// hooks §4, the profile §8; board 199): what a component asks by message,
// the window hands here by the place's view as Go keeps it. Only a place
// whose view now holds a canvas may ask. Each call is checked at the
// moment of the call (the extension callable, its place granted, the
// operation one internal/capabilities gives the surface extension, its
// permission granted now) and written to the call log as bridge.<op>, a
// refusal too; at most canvas.MaxInFlight of one place run at once. A
// call ends when its caller gives up or the place is no longer kept.
//
// What an operation may reach is what the extension's tool is given, no
// more: a file inside its folders that the never-send rules do not hold
// back (Give), and for a picture or a detail also one the window shows
// the owner now, since the frame draws it there; what was handed is
// recorded in Sent. The reads go through the assistants' scope kept to
// the extension's folders (BridgeRead, the assembly's). A write is made
// as an action's reply's writes are (act.go): to a file the place was
// given, inside the folders as they are now, one step of undo.

// BridgeRead answers one of the bridge's reads (search, similar,
// tags.list) for an extension of scope: the answer, and the files it
// names, for Sent. A *BridgeFailure says how it failed in the bridge's
// codes. Set by the assembly.
type BridgeRead func(ctx context.Context, scope []c.DirID, op string, args json.RawMessage) (value any, files []int64, err error)

// BridgeFailure is a bridge call that failed, by the bridge's code
// (canvas.Code*), with a line for the component's author.
type BridgeFailure struct{ Code, Message string }

func (f *BridgeFailure) Error() string { return f.Code + ": " + f.Message }

// bridgeHook is the call log's hook point of a bridge operation.
func bridgeHook(op string) string { return "bridge." + op }

// fly takes one of the place's slots of calls under way; false when all
// canvas.MaxInFlight are taken. The func given gives it back.
func (d *dialog) fly() (func(), bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.flying >= canvas.MaxInFlight {
		return func() {}, false
	}
	d.flying++
	return func() {
		d.mu.Lock()
		d.flying--
		d.mu.Unlock()
	}, true
}

// canvasPlace is the place whose view is kept as shown, and its
// extension, when a component of it may ask: the view holds a canvas, the
// extension may be called and its place is granted still.
func (x *Extensions) canvasPlace(ctx context.Context, shown string) (*dialog, c.Extension, error) {
	d, ok := x.dialogs.get(shown)
	if !ok || d.closed() || len(blocks.Canvases(d.current().Blocks)) == 0 {
		return nil, c.Extension{}, errDialogGone(shown)
	}
	e, err := x.callable(ctx, d.ext)
	if err != nil {
		return nil, c.Extension{}, err
	}
	if need := extensions.PlacePermission(d.in); !extensions.Allowed(grantOf(e.Granted), need) {
		return nil, c.Extension{}, errDenied(e.ID, need)
	}
	return d, e, nil
}

// emptyReply is a bridge reply with nothing written.
func emptyReply() api.ExtensionBridgeReply {
	return api.ExtensionBridgeReply{Refused: []api.ExtensionRefusal{}, Written: api.ExtensionWritten{Made: []string{}}}
}

// Bridge runs one of the bridge's operations for a component of the
// place's view and logs it.
func (x *Extensions) Bridge(ctx context.Context, req api.ExtensionBridge) (api.ExtensionBridgeReply, error) {
	out := emptyReply()
	d, e, err := x.canvasPlace(ctx, req.Shown)
	if err != nil {
		return out, err
	}
	start, id := x.now(), call.NewID()
	files, err := x.bridge(ctx, d, e, id, req, &out)
	bridgeFailed(&out, err)
	x.logCall(Call{
		At: start, Extension: e.ID, Hook: bridgeHook(req.Op), ID: id, Files: files, Result: bridgeResult(out),
		Ms: x.now().Sub(start).Milliseconds(), Sent: int64(len(req.Args)), Got: int64(len(out.Value)),
	})
	return out, nil
}

// bridgeResult is the call log's result of a bridge call.
func bridgeResult(out api.ExtensionBridgeReply) string {
	if out.Error == "" {
		return resultOK
	}
	return out.Error
}

// bridgeFailed puts a bridge call's failure into out, by the bridge's
// codes: a call given up is cancelled, any failure without a code failed.
func bridgeFailed(out *api.ExtensionBridgeReply, err error) {
	var f *BridgeFailure
	switch {
	case err == nil:
	case errors.As(err, &f):
		out.Error, out.Message = f.Code, f.Message
	case errors.Is(err, context.Canceled):
		out.Error = canvas.CodeCancelled
	default:
		logger.Error("a bridge call failed", "err", err)
		out.Error = canvas.CodeFailed
	}
	if out.Error != "" {
		out.Value = nil
	}
}

// bridge checks a call and runs it: how many files it handed or wrote to.
func (x *Extensions) bridge(ctx context.Context, d *dialog, e c.Extension, id string, req api.ExtensionBridge, out *api.ExtensionBridgeReply) (int, error) {
	op, ok := canvas.OpOf(req.Op)
	if !ok {
		return 0, &BridgeFailure{canvas.CodeInvalid, "no operation " + req.Op}
	}
	if !extensions.Allowed(grantOf(e.Granted), op.Permission) {
		out.Permission = op.Permission
		return 0, &BridgeFailure{canvas.CodeDenied, "not granted " + op.Permission}
	}
	if len(req.Args) > canvas.MaxArgs {
		return 0, &BridgeFailure{canvas.CodeLimit, "the arguments are past 64 KiB"}
	}
	land, ok := d.fly()
	if !ok {
		return 0, &BridgeFailure{canvas.CodeLimit, "8 calls are under way"}
	}
	defer land()
	ctx, cancel := pressContext(ctx, d)
	defer cancel()
	switch op.Kind {
	case canvas.Picture, canvas.Detail:
		return x.bridgeFile(ctx, e, op, req.Args, out)
	case canvas.Read:
		return x.bridgeRead(ctx, e, op, req.Args, out)
	}
	return x.bridgeWrite(ctx, d, e, id, op, req.Args, out)
}

// refArg is a call's file: {"ref": n}, a whole number from 1.
func refArg(args json.RawMessage) (c.FileID, error) {
	var in struct {
		Ref json.Number `json:"ref"`
	}
	if err := json.Unmarshal(args, &in); err != nil {
		return 0, &BridgeFailure{canvas.CodeInvalid, "the arguments are an object with ref"}
	}
	n, err := in.Ref.Int64()
	if err != nil || n < 1 {
		return 0, &BridgeFailure{canvas.CodeInvalid, "ref is a file's ref"}
	}
	return c.FileID(n), nil
}

// bridgeFile answers a picture or a detail of one file: a file the window
// shows the owner, inside the extension's folders, that the never-send
// rules do not hold back; any other is not found, with no word of why.
// The picture is given under its own permission alone; the detail as the
// extension's grant gives a file, without pictures, path or bytes.
func (x *Extensions) bridgeFile(ctx context.Context, e c.Extension, op canvas.Op, args json.RawMessage, out *api.ExtensionBridgeReply) (int, error) {
	ref, err := refArg(args)
	if err != nil {
		return 0, err
	}
	scope := ScopeOf(e.Scope).Folders
	notFound := &BridgeFailure{canvas.CodeNotFound, "no such file for this extension"}
	if x.RefsIn == nil || x.Give == nil {
		return 0, notFound
	}
	shown, in, err := x.RefsIn(ctx, scope, []c.FileID{ref})
	if err != nil {
		return 0, err
	}
	if !shown[ref] || !in[ref] {
		return 0, notFound
	}
	given, err := x.Give(ctx, scope, bridgeGrant(grantOf(e.Granted), op), []c.FileID{ref})
	if err != nil {
		return 0, err
	}
	if len(given) != 1 || given[0].Held {
		return 0, notFound
	}
	value, err := fileValue(given[0], op)
	if err != nil {
		return 0, err
	}
	x.recordGiven(ctx, e.ID, given)
	out.Value = value
	return 1, nil
}

// bridgeGrant is what a file operation gives of the extension's grant:
// for a picture the facts and that picture alone; for a detail the grant
// without the pictures, the full path and the bytes.
func bridgeGrant(g extensions.Grant, op canvas.Op) extensions.Grant {
	if op.Kind == canvas.Picture {
		return extensions.Grant{extensions.PermFacts, op.Permission}
	}
	never := []string{extensions.PermThumbnail, extensions.PermPreview, extensions.PermPath, extensions.PermBytes}
	return slices.DeleteFunc(slices.Clone(g), func(p string) bool { return slices.Contains(never, p) })
}

// fileValue is a file operation's value: the picture as its type and
// bytes, or the file as given.
func fileValue(f extensions.GivenFile, op canvas.Op) (json.RawMessage, error) {
	if op.Kind == canvas.Detail {
		return json.Marshal(f)
	}
	pic := f.Thumbnail
	if op.Name == canvas.OpPreview {
		pic = f.Preview
	}
	if pic == nil || len(pic.Data) == 0 {
		return nil, &BridgeFailure{canvas.CodeNotFound, "no picture can be made of this file"}
	}
	return json.Marshal(struct {
		MIME string `json:"mime"`
		Data []byte `json:"data"`
	}{pic.MIME, pic.Data})
}

// bridgeRead answers a read through the assembly's scope of the
// extension's folders; the files it names go into Sent, as given facts.
func (x *Extensions) bridgeRead(ctx context.Context, e c.Extension, op canvas.Op, args json.RawMessage, out *api.ExtensionBridgeReply) (int, error) {
	if x.BridgeRead == nil {
		return 0, &BridgeFailure{canvas.CodeFailed, "the library is not ready"}
	}
	value, files, err := x.BridgeRead(ctx, ScopeOf(e.Scope).Folders, op.Name, args)
	if err != nil {
		return 0, err
	}
	b, err := json.Marshal(value)
	if err != nil {
		return 0, err
	}
	named := make([]extensions.GivenFile, len(files))
	for i, f := range files {
		named[i] = extensions.GivenFile{Ref: f}
	}
	x.recordGiven(ctx, e.ID, named)
	out.Value = b
	return len(files), nil
}

// writeArgs are a write's arguments as an action's reply would say them:
// {"refs", "names"} for tags.add and tags.remove, {"ref", "claims"} for
// sources.claim.
func writeArgs(op canvas.Op, args json.RawMessage) (extensions.ActionReply, error) {
	var rep extensions.ActionReply
	bad := &BridgeFailure{canvas.CodeInvalid, "the arguments do not fit " + op.Name}
	if op.Name == canvas.OpClaim {
		var cl extensions.RefClaims
		if json.Unmarshal(args, &cl) != nil || cl.Ref < 1 || len(cl.Claims) == 0 {
			return rep, bad
		}
		rep.Claims = &cl
		return rep, nil
	}
	var pair extensions.TagPairs
	if json.Unmarshal(args, &pair) != nil || len(pair.Refs) == 0 || len(pair.Names) == 0 {
		return rep, bad
	}
	if len(pair.Refs) > canvas.MaxRefs {
		return rep, &BridgeFailure{canvas.CodeLimit, fmt.Sprintf("at most %d files a write", canvas.MaxRefs)}
	}
	rep.Tags = &extensions.TagWrite{}
	if op.Name == canvas.OpTagsAdd {
		rep.Tags.Add = []extensions.TagPairs{pair}
	} else {
		rep.Tags.Remove = []extensions.TagPairs{pair}
	}
	return rep, nil
}

// bridgeWrite makes a write as an action's reply's are made: to the files
// the place was given (a write naming any other is not found, and nothing
// is written), inside the extension's folders now, one step of undo named
// after the extension and the operation. The value says how many files it
// changed, none for a tag they had already; what it refused is in the
// reply.
func (x *Extensions) bridgeWrite(ctx context.Context, d *dialog, e c.Extension, id string, op canvas.Op, args json.RawMessage, out *api.ExtensionBridgeReply) (int, error) {
	rep, err := writeArgs(op, args)
	if err != nil {
		return 0, err
	}
	if err := x.stillGiven(ctx, d, e); err != nil {
		return 0, &BridgeFailure{canvas.CodeNotFound, "the place's file is no longer given"}
	}
	if slices.ContainsFunc(writeRefs(rep), func(f c.FileID) bool { return !d.gave(f) }) {
		return 0, &BridgeFailure{canvas.CodeNotFound, "a write names only the files the place was given"}
	}
	w := x.actWrite(context.WithoutCancel(ctx), d, e, x.manifestOf(e), d.current(), op.Name, acted{call: id, rep: rep})
	out.Written, out.Refused = w.written(), w.refused
	n := out.Written.Files + out.Written.Claims
	if n == 0 && len(out.Refused) > 0 && out.Refused[0].Permission != "" {
		out.Permission = out.Refused[0].Permission
		return 0, &BridgeFailure{canvas.CodeDenied, "the write was refused: " + out.Refused[0].Why}
	}
	if n == 0 && slices.ContainsFunc(out.Refused, func(f api.ExtensionRefusal) bool { return f.Why == api.RefusedFailed }) {
		return 0, &BridgeFailure{canvas.CodeFailed, "the library could not make the write"}
	}
	out.Value, err = json.Marshal(map[string]int{"files": n})
	return n, err
}

// CanvasCall asks the extension's own tool (canvas.call) for a component
// of the place's view, with the place's files, and hands its reply back.
// The tool's error and a call that failed are the reply's error, with the
// tool's code as the message's start. A call refused before it leaves is
// in the call log with its code.
func (x *Extensions) CanvasCall(ctx context.Context, req api.ExtensionCanvasCall) (api.ExtensionBridgeReply, error) {
	out := emptyReply()
	d, e, err := x.canvasPlace(ctx, req.Shown)
	if err != nil {
		return out, err
	}
	refused := func(err error) (api.ExtensionBridgeReply, error) {
		bridgeFailed(&out, err)
		x.logCall(Call{At: x.now(), Extension: e.ID, Hook: extensions.HookCanvasCall, ID: call.NewID(), Result: bridgeResult(out), Sent: int64(len(req.Payload))})
		return out, nil
	}
	if err := x.canvasCallable(d, e, req); err != nil {
		return refused(err)
	}
	land, ok := d.fly()
	if !ok {
		return refused(&BridgeFailure{canvas.CodeLimit, "8 calls are under way"})
	}
	defer land()
	ctx, cancel := pressContext(ctx, d)
	defer cancel()
	if err := x.stillGiven(ctx, d, e); err != nil {
		return refused(&BridgeFailure{canvas.CodeNotFound, "the place's file is no longer given"})
	}
	refs := d.picked()
	data := extensions.CanvasCallRequest{Component: req.Component, Name: req.Name, Payload: req.Payload, Refs: refs}
	in := call.Call[extensions.CanvasCallRequest]{Hook: extensions.HookCanvasCall, Data: data}
	raw, err := Do[extensions.CanvasCallRequest, json.RawMessage](ctx, x, e.ID, in, len(refs))
	if err != nil {
		return out, toolFailed(&out, err)
	}
	out.Value = raw
	return out, nil
}

// canvasCallable checks a tool call before it leaves: the extension
// serves canvas.call, the component is one of the manifest's that the
// place's view shows, or "" for an inline canvas the view shows (of an
// extension added by address: canvas.call's request then names no
// component, and the call goes to that extension's own tool, as every
// canvas's does), the name is a name of at most canvas.MaxName characters
// and the payload within its limit.
func (x *Extensions) canvasCallable(d *dialog, e c.Extension, req api.ExtensionCanvasCall) error {
	if !slices.Contains(x.manifestOf(e).Hooks, extensions.HookCanvasCall) {
		return &BridgeFailure{canvas.CodeInvalid, "the extension does not serve canvas.call"}
	}
	shows := slices.ContainsFunc(blocks.Canvases(d.current().Blocks), func(b *blocks.Canvas) bool { return b.Component == req.Component })
	switch {
	case !shows:
		return &BridgeFailure{canvas.CodeInvalid, "no such component in this view"}
	case req.Name == "" || utf8.RuneCountInString(req.Name) > canvas.MaxName:
		return &BridgeFailure{canvas.CodeInvalid, "a call has a name of at most 60 characters"}
	case len(req.Payload) > canvas.MaxPayload:
		return &BridgeFailure{canvas.CodeLimit, "the payload is past 1 MiB"}
	}
	return nil
}

// toolFailed puts a tool call's failure into out: a refusal before the
// call (the extension off, its tool not started) is the error; the tool's
// own error keeps its code and message, a call given up is cancelled.
func toolFailed(out *api.ExtensionBridgeReply, err error) error {
	f, refusal := failureOf(err)
	if refusal != nil {
		return refusal
	}
	switch {
	case f.kind == string(call.KindCancelled):
		out.Error = canvas.CodeCancelled
	case f.code == string(extensions.CodeRateLimited):
		out.Error, out.Message = canvas.CodeLimit, f.message
	default:
		out.Error, out.Message = canvas.CodeFailed, f.message
		if f.code != "" {
			out.Message = f.code + ": " + f.message
		}
	}
	return nil
}

// CanvasOpens says whether a component of the place's view may open the
// file ref in the viewer: one the library shows the owner, inside the
// extension's folders now.
func (x *Extensions) CanvasOpens(ctx context.Context, shown string, ref int64) (bool, error) {
	_, e, err := x.canvasPlace(ctx, shown)
	if err != nil || ref < 1 || x.RefsIn == nil {
		return false, err
	}
	seen, in, err := x.RefsIn(ctx, ScopeOf(e.Scope).Folders, []c.FileID{c.FileID(ref)})
	if err != nil {
		return false, err
	}
	return seen[c.FileID(ref)] && in[c.FileID(ref)], nil
}

// CanvasGrew logs, once for a place's view, that one of its components
// asked for more height than the place gives; the window kept it at the
// limit, and the component scrolls in itself.
func (x *Extensions) CanvasGrew(ctx context.Context, shown string, height int) error {
	d, _, err := x.canvasPlace(ctx, shown)
	if err != nil {
		return err
	}
	if d.grown() {
		logger.Warn("an extension's component asked for more height than its place gives", "extension", d.ext, "place", d.in, "height", height)
	}
	return nil
}

// grown says whether this is the first time the view's component grew
// past its place's limit; a view shown whole starts anew.
func (d *dialog) grown() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	first := !d.grew
	d.grew = true
	return first
}
