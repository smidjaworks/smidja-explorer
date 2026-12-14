package extensions

import "encoding/json"

// The place kind of a dialog: a command's reply's view, never declared in
// a manifest (core views §2), sent as an action's place.
const PlaceDialog = "dialog"

// PlacePermission is the permission a place of the kind in needs: a
// dialog is a command's (ui.command), any other ui.<kind>.
func PlacePermission(in string) string {
	if in == PlaceDialog {
		return PermCommand
	}
	return "ui." + in
}

// Point is where a clickable image was pressed outside its hotspots, in the
// image's own pixels.
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// ActionRequest is action's data (core views §5): where it was pressed,
// the action, what the press gave, the point of a press on a clickable
// image, the place's files and the view's state.
type ActionRequest struct {
	Place  string          `json:"place"`
	View   string          `json:"view"`
	Action string          `json:"action"`
	Values json.RawMessage `json:"values,omitempty"`
	Point  *Point          `json:"point,omitempty"`
	Refs   []int64         `json:"refs,omitempty"`
	State  string          `json:"state,omitempty"`
}

// ActionReply is action's ok (core views §6, profile §7): one of a view, a
// patch or close, the errors under the fields, a toast, and the profile's
// writes and openings. Run is taken in the viewer's part (source.find on
// its file); Data is handed to the place's canvases.
type ActionReply struct {
	View   json.RawMessage   `json:"view,omitempty"`
	Patch  []Patch           `json:"patch,omitempty"`
	Close  bool              `json:"close,omitempty"`
	Toast  *Toast            `json:"toast,omitempty"`
	Errors map[string]string `json:"errors,omitempty"`
	Tags   *TagWrite         `json:"tags,omitempty"`
	Claims *RefClaims        `json:"claims,omitempty"`
	Open   *Open             `json:"open,omitempty"`
	Data   json.RawMessage   `json:"data,omitempty"`
	Run    string            `json:"run,omitempty"`
}

// Patch replaces the block of a view whose id is ID with Block, whole.
type Patch struct {
	ID    string          `json:"id"`
	Block json.RawMessage `json:"block"`
}

// CanvasCallRequest is canvas.call's data (core hooks §4): the component
// that asks (none for an inline canvas, of an extension added by
// address), the name and the payload as it gave them, and the place's
// items.
type CanvasCallRequest struct {
	Component string          `json:"component,omitempty"`
	Name      string          `json:"name"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	Refs      []int64         `json:"refs,omitempty"`
}
