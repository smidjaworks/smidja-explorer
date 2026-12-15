package api

import (
	"context"
	"encoding/json"
)

// An extension's places (ADR 0072, steps 4.6 and 4.7, boards 196 to 198):
// the dialog a command's last reply opens with its view, the places shown
// (a part of the viewer's panel, a tool tab, the extension's settings)
// whose view is asked of the tool, the presses of a view's controls sent
// back to the tool as actions, whose replies change it, and the chooser
// of a view's folder and file fields (board 205).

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
	CheckRequired   = "required"    // a required field is empty, or a value is not of its field's kind
	CheckNumber     = "number"      // a number field's value is no number
	CheckRange      = "range"       // a number below its min or above its max
	CheckStep       = "step"        // a number between its steps
	CheckLength     = "length"      // a text longer than its maxLength
	CheckOption     = "option"      // a value that is none of the options
	CheckTags       = "tags"        // more tags than the field takes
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

// ExtensionPoint is a place on an image block, in the image's own pixels.
type ExtensionPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// ExtensionAct is a press in a place: Dialog is the dialog's ID, or a
// place's shown (ExtensionShown.Shown); the view's id as drawn, the action
// and its values (components §3, "What an action sends"). Point is where a
// clickable image was pressed outside its hotspots, nil for any other
// press; Go sends it only for an image of the view whose clickable is the
// action, inside the picture.
type ExtensionAct struct {
	Dialog string          `json:"dialog"`
	View   string          `json:"view"`
	Action string          `json:"action"`
	Values map[string]any  `json:"values"`
	Point  *ExtensionPoint `json:"point"`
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

// What a chooser's rows are, and what its field chooses (board 205).
const (
	ChooserFolder = "folder"
	ChooserFile   = "file"
	// ChooserPageRows is how many rows a chooser is sent at a time.
	ChooserPageRows = 200
)

// ExtensionChooseIn opens the chooser of a folder or file field (board
// 205): Dialog is the dialog's ID, or a place's shown, Form and Field the
// field of its view as Go keeps it, and Folder or File the field's value
// now ("" and 0 for none), which the chooser opens on.
type ExtensionChooseIn struct {
	Dialog string `json:"dialog"`
	Form   string `json:"form"`
	Field  string `json:"field"`
	Folder string `json:"folder"`
	File   int64  `json:"file"`
}

// ExtensionChooserList asks a chooser's rows: the field as
// ExtensionChooseIn names it, the folder open (its library folder's name,
// then the folders below it; "" the top of what the extension may see),
// the words of the find field ("" lists the folder), and After, the rows
// had already (a page's After; 0 the first page).
type ExtensionChooserList struct {
	Dialog string `json:"dialog"`
	Form   string `json:"form"`
	Field  string `json:"field"`
	Folder string `json:"folder"`
	Query  string `json:"query"`
	After  int    `json:"after"`
}

// ExtensionChooserItem is a row of a chooser: Key names it among the rows
// (a folder's is its path as a folder field holds it); Count a folder's
// files the extension may see, directly in it; File and ThumbV a file's
// ID and its thumbnail's version; Detail a found row's folder below the
// open one; Path the whole path, for the tooltip.
type ExtensionChooserItem struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Kind   string `json:"kind"` // ChooserFolder or ChooserFile
	Count  int    `json:"count"`
	File   int64  `json:"file"`
	ThumbV string `json:"thumbV"`
	Detail string `json:"detail"`
	Path   string `json:"path"`
}

// ExtensionChooserPage is a page of a chooser's rows, folders first, each
// by name: only what the extension may see, less what the never-send
// rules hold back and what the window hides. Pick is what the field
// chooses; Scoped says the extension was given picked folders, which are
// the top; Held that never-send rules apply; Folder the folder open and
// Crumbs its names from the top down; Folders and Files how many rows of
// each there are in all; After what to ask the next page with, 0 at the
// end; Value the key of the field's value, on the page ChooseIn opens.
type ExtensionChooserPage struct {
	Pick    string                 `json:"pick"`
	Scoped  bool                   `json:"scoped"`
	Held    bool                   `json:"held"`
	Folder  string                 `json:"folder"`
	Crumbs  []string               `json:"crumbs"`
	Items   []ExtensionChooserItem `json:"items"`
	Folders int                    `json:"folders"`
	Files   int                    `json:"files"`
	After   int                    `json:"after"`
	Value   string                 `json:"value"`
}

// ExtensionPlaceAPI is the places' part of ExtensionService (steps 4.6
// and 4.7).
type ExtensionPlaceAPI interface {
	// ChooseIn opens the chooser of a folder or file field of a view Go
	// keeps (board 205): the field's folder with its first page, the top
	// when the field has no value the extension may see. Refused with
	// ReasonExtensionDialogGone when the view, or the field in it, is not
	// kept, and while the extension is not callable.
	ChooseIn(ctx context.Context, ask ExtensionChooseIn) (ExtensionChooserPage, error)
	// ChooserList is a page of a chooser's rows: a folder's, or those
	// found by name below it. Refused as ChooseIn, and with
	// ReasonFolderUnknown for a folder the extension may not see or the
	// library no longer has.
	ChooserList(ctx context.Context, ask ExtensionChooserList) (ExtensionChooserPage, error)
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
