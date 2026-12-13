package api

import (
	"context"
	"encoding/json"
)

// An extension's own component, the canvas, and its bridge (ADR 0072,
// stage 6; smidja-extensions' docs/core/canvas.md; board 199). A canvas
// block of a checked view carries src, where the app serves its document
// from: RouteExtension<id>/component/<component>/ for one of the
// manifest's components, RouteExtension<id>/canvas/<token>/ for an inline
// one. The frame is closed (sandbox="allow-scripts", an opaque origin);
// what its component asks by message the window checks and hands here.

// RouteExtension is where an extension's components are served from.
const RouteExtension = "/ext/"

// ExtensionBridge is a component's call of one of the bridge's
// operations: Shown is the place's view as Go keeps it (ExtensionShown.
// Shown, or a dialog's ID), Op the operation's name and Args its
// arguments, an object.
type ExtensionBridge struct {
	Shown string          `json:"shown"`
	Op    string          `json:"op"`
	Args  json.RawMessage `json:"args"`
}

// ExtensionCanvasCall is a component's call of its own tool
// (canvas.call): Shown as ExtensionBridge's, Component the component's ID
// ("" for an inline one), Name and Payload as the component gave them.
type ExtensionCanvasCall struct {
	Shown     string          `json:"shown"`
	Component string          `json:"component"`
	Name      string          `json:"name"`
	Payload   json.RawMessage `json:"payload"`
}

// ExtensionBridgeReply is how a bridge call ended: Value, any JSON (a
// picture as {"mime", "data"}, data in base64), or Error, a code of the
// bridge (denied, not_found, limit, invalid, failed, cancelled) with the
// Permission a denied call lacks and a Message for the component's
// author. Written and Refused are what a write wrote, as an action's
// reply says it.
type ExtensionBridgeReply struct {
	Value      json.RawMessage    `json:"value"`
	Error      string             `json:"error"`
	Permission string             `json:"permission"`
	Message    string             `json:"message"`
	Written    ExtensionWritten   `json:"written"`
	Refused    []ExtensionRefusal `json:"refused"`
}

// ExtensionCanvasAPI is the canvas's part of ExtensionService (stage 6).
// Each call is checked against the extension's grant at the moment of the
// call and written to the call log; a place no longer kept is refused
// with ReasonExtensionDialogGone, an extension not callable as every call
// is.
type ExtensionCanvasAPI interface {
	// Bridge runs one of the bridge's operations for a component of the
	// place's view.
	Bridge(ctx context.Context, call ExtensionBridge) (ExtensionBridgeReply, error)
	// CanvasCall asks the extension's own tool (canvas.call) and hands
	// its reply back.
	CanvasCall(ctx context.Context, call ExtensionCanvasCall) (ExtensionBridgeReply, error)
	// CanvasOpens says whether a component of the place's view may open
	// the file ref in the viewer: one the library shows the owner, inside
	// the extension's folders.
	CanvasOpens(ctx context.Context, shown string, ref int64) (bool, error)
	// CanvasGrew is told that a component of the place's view asked for
	// more height than its place gives (board 199, "Grown past the
	// limit"): logged once for the view.
	CanvasGrew(ctx context.Context, shown string, height int) error
}
