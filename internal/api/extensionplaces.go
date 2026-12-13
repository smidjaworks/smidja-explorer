package api

import (
	"context"
	"encoding/json"
)

// An extension's places (ADR 0072, steps 4.6 and 4.7, boards 196 to 198):
// the dialog a command's last reply opens with its view, the places shown
// (a part of the viewer's panel, a tool tab, the extension's settings)
// whose view is asked of the tool, and the presses of a view's controls
// sent back to the tool as actions, whose replies change it.

// The refusals of a place's actions.
const (
	// ReasonExtensionDialogGone: the dialog is no longer open in Go (closed,
	// or replaced by a later run of its command); values: dialog.
	ReasonExtensionDialogGone = "extension_dialog_gone"
	// ReasonExtensionNoAction: the extension does not take actions (its
	// manifest lacks the hook point action); values: id.
	ReasonExtensionNoAction = "extension_no_action"
	// ReasonExtensionNoPlace: the extension has no place of that id (its
	// manifest as it serves it now); values: id, place.
	ReasonExtensionNoPlace = "extension_no_place"
)

// What an action's reply did not fit (ExtensionActReply.Misfit): the
// view stays as it was.
const (
	MisfitView  = "view"  // a view the app does not draw
	MisfitPatch = "patch" // a patch naming an id the view lacks, or a block left out
)

// Go's own checks of a press's values, by "<form>.<field>"
// (ExtensionActReply.Checks); the words are the UI's.
const (
	CheckRequired   = "required"    // a required field is empty
	CheckPattern    = "pattern"     // a text does not match its pattern
	CheckUnknownTag = "unknown_tag" // a tag field names a tag the library lacks (without create)
	CheckOutside    = "outside"     // a folder or a file outside the extension's folders
)

// ExtensionDialog is a dialog a command's last reply opened: Dialog its
// ID (the run's), the extension and the command, and the view as the app
// checked it (the blocks of internal/extensions/blocks, JSON).
type ExtensionDialog struct {
	Dialog    string          `json:"dialog"`
	Extension string          `json:"extension"`
	Command   string          `json:"command"`
	View      json.RawMessage `json:"view"`
}

// ExtensionAct is a press in a place: Dialog is the dialog's ID, or a
// place's shown (ExtensionShown.Shown); the view's id as drawn, the action
// and its values (components §3, "What an action sends").
type ExtensionAct struct {
	Dialog string         `json:"dialog"`
	View   string         `json:"view"`
	Action string         `json:"action"`
	Values map[string]any `json:"values"`
}

// ExtensionPatch is a block of a patch reply, checked: Block replaces the
// block whose id is ID.
type ExtensionPatch struct {
	ID    string          `json:"id"`
	Block json.RawMessage `json:"block"`
}

// ExtensionActReply is how an action ended. Checks are Go's own refusals
// of the values (nothing was sent then); a Failure (a call's failure kind)
// with Code and Message is the tool not answering; Misfit a reply the app
// did not take. Else at most one of View (checked, JSON), Patch and Close,
// with the tool's Errors by "<form>.<field>", its Toast, what to open,
// KnownTags (the names of a patch's blocks the library has), and what the
// reply wrote and refused, as a command's run says it.
type ExtensionActReply struct {
	Checks     map[string]string  `json:"checks"`
	Failure    string             `json:"failure"`
	Code       string             `json:"code"`
	Message    string             `json:"message"`
	Misfit     string             `json:"misfit"`
	View       json.RawMessage    `json:"view"`
	Patch      []ExtensionPatch   `json:"patch"`
	Close      bool               `json:"close"`
	Errors     map[string]string  `json:"errors"`
	Toast      string             `json:"toast"`
	OpenSearch string             `json:"openSearch"`
	OpenFile   int64              `json:"openFile"`
	KnownTags  []string           `json:"knownTags"`
	Written    ExtensionWritten   `json:"written"`
	Refused    []ExtensionRefusal `json:"refused"`
	// Data is the reply's data, any JSON, for the place's canvases
	// (ExtensionCanvasAPI); null for none.
	Data json.RawMessage `json:"data"`
}

// ExtensionShowPlace asks for a place's view (step 4.7, core hooks §2):
// the extension and the place's id in its manifest, the viewer's file
// (0 for another place), a tab's aim, why (shown, refresh, again, file),
// the place's width in CSS pixels and the theme (light, dark).
type ExtensionShowPlace struct {
	Extension string `json:"extension"`
	Place     string `json:"place"`
	File      int64  `json:"file"`
	Aim       string `json:"aim"`
	Why       string `json:"why"`
	Width     int    `json:"width"`
	Theme     string `json:"theme"`
}

// ExtensionShown is a place's view as Go keeps it: Shown its ID, which a
// press names (ExtensionAct.Dialog) and CloseDialog forgets, and View the
// view as the app checked it (JSON). Held says the never-send rules hold
// the viewer's file back and Outside that it lies outside the extension's
// folders: the tool was not called. A call's failure is Failure (its
// kind), Code and Message, and Misfit a view the app does not draw; View
// is then null and the place keeps its last view.
type ExtensionShown struct {
	Shown   string          `json:"shown"`
	View    json.RawMessage `json:"view"`
	Held    bool            `json:"held"`
	Outside bool            `json:"outside"`
	Failure string          `json:"failure"`
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Misfit  bool            `json:"misfit"`
	// MissingComponent and MissingEntry say why with Misfit, when the
	// view names a canvas component whose entry is not in the
	// extension's folder (board 199): the component's ID and its entry's
	// path there; "" otherwise.
	MissingComponent string `json:"missingComponent"`
	MissingEntry     string `json:"missingEntry"`
}

// ExtensionPlaceAPI is the places' part of ExtensionService (steps 4.6
// and 4.7).
type ExtensionPlaceAPI interface {
	// Dialog is the dialog a run's last reply opened; refused with
	// ReasonExtensionDialogGone when it is not kept.
	Dialog(dialog string) (ExtensionDialog, error)
	// ShowPlace asks the tool for a place's view and keeps it for the
	// place's presses; a view asked for the same place before it answered
	// is dropped. Refused while the extension is not callable, without
	// ui.<kind> granted, and with ReasonExtensionNoPlace.
	ShowPlace(ctx context.Context, ask ExtensionShowPlace) (ExtensionShown, error)
	// Act sends a press of a dialog's or a place's view to its tool and
	// gives how its reply changes it; the writes are made first.
	Act(ctx context.Context, act ExtensionAct) (ExtensionActReply, error)
	// CloseDialog forgets the dialog, or the place shown (it was hidden);
	// an action waiting is dropped.
	CloseDialog(dialog string) error
}
