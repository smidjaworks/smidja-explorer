package api

import (
	"context"
	"encoding/json"
)

// An extension's places (ADR 0072, step 4.6, board 198): the dialog a
// command's last reply opens with its view, and the presses of a view's
// controls sent back to the tool as actions, whose replies change it.

// The refusals of a place's actions.
const (
	// ReasonExtensionDialogGone: the dialog is no longer open in Go (closed,
	// or replaced by a later run of its command); values: dialog.
	ReasonExtensionDialogGone = "extension_dialog_gone"
	// ReasonExtensionNoAction: the extension does not take actions (its
	// manifest lacks the hook point action); values: id.
	ReasonExtensionNoAction = "extension_no_action"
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

// ExtensionAct is a press in a dialog: the dialog, the view's id as drawn,
// the action and its values (components §3, "What an action sends").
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
}

// ExtensionPlaceAPI is the places' part of ExtensionService (step 4.6).
type ExtensionPlaceAPI interface {
	// Dialog is the dialog a run's last reply opened; refused with
	// ReasonExtensionDialogGone when it is not kept.
	Dialog(dialog string) (ExtensionDialog, error)
	// Act sends a press of the dialog's view to its tool and gives how its
	// reply changes the dialog; the writes are made first.
	Act(ctx context.Context, act ExtensionAct) (ExtensionActReply, error)
	// CloseDialog forgets the dialog; an action waiting is dropped.
	CloseDialog(dialog string) error
}
