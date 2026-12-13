package extensions

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/extensions/blocks"

	c "reflib/internal/contracts"
)

// The chooser of a view's folder and file fields (board 205; ADR 0072):
// the app's own dialog over the library, never the system's. Go checks
// that the field is a folder or file field, not disabled, of a view it
// keeps, of an extension that may be called; the rows are the assembly's
// (ChooserRows), held to the extension's folders as they are now, less
// what the never-send rules hold back and what the window hides. Nothing
// is sent to the tool: the value chosen goes with the next press, checked
// again then (checks.go).

// ChooserAsk is what a chooser asks of the library. Open is the first
// read: Folder (a folder field's value) or File (a file field's) is what
// the field holds, and the folder it lies in is listed with it picked;
// the top when it holds nothing the extension may see. Else Folder is the
// folder to list ("" the top), Query the words to find by below it, and
// After the rows had already.
type ChooserAsk struct {
	Pick   string // api.ChooserFolder or api.ChooserFile
	Open   bool
	Folder string
	File   c.FileID
	Query  string
	After  int
}

// ChooserRows answers a chooser's rows for an extension of scope. Set by
// the assembly; nil refuses.
type ChooserRows func(ctx context.Context, scope []c.DirID, ask ChooserAsk) (api.ExtensionChooserPage, error)

// ChooseIn opens the chooser of a folder or file field: the field's
// folder with its first page.
func (x *Extensions) ChooseIn(ctx context.Context, ask api.ExtensionChooseIn) (api.ExtensionChooserPage, error) {
	scope, pick, err := x.chooserOf(ctx, ask.Dialog, ask.Form, ask.Field)
	if err != nil {
		return api.ExtensionChooserPage{}, err
	}
	return x.ChooserRows(ctx, scope, ChooserAsk{Pick: pick, Open: true, Folder: ask.Folder, File: c.FileID(ask.File)})
}

// ChooserList is a page of a chooser's rows: a folder's, or those found
// by name below it.
func (x *Extensions) ChooserList(ctx context.Context, ask api.ExtensionChooserList) (api.ExtensionChooserPage, error) {
	scope, pick, err := x.chooserOf(ctx, ask.Dialog, ask.Form, ask.Field)
	if err != nil {
		return api.ExtensionChooserPage{}, err
	}
	return x.ChooserRows(ctx, scope, ChooserAsk{Pick: pick, Folder: ask.Folder, Query: ask.Query, After: ask.After})
}

// chooserOf is what the chooser of a field is held to: the extension's
// folders now, and what the field chooses. The view no longer kept, or
// without such a field, is the dialog gone.
func (x *Extensions) chooserOf(ctx context.Context, dialog, form, field string) ([]c.DirID, string, error) {
	d, ok := x.dialogs.get(dialog)
	if !ok || x.ChooserRows == nil {
		return nil, "", errDialogGone(dialog)
	}
	e, err := x.callable(ctx, d.ext)
	if err != nil {
		return nil, "", err
	}
	pick, ok := chooserPick(d.current(), form, field)
	if !ok {
		return nil, "", errDialogGone(dialog)
	}
	return ScopeOf(e.Scope).Folders, pick, nil
}

// chooserPick is what a field of a view's form chooses, a folder or a
// file; false for any other field, a disabled one, or none.
func chooserPick(v blocks.View, form, field string) (string, bool) {
	for _, f := range blocks.Forms(v.Blocks) {
		if f.ID != form {
			continue
		}
		for _, fd := range f.Fields {
			if fd.Name == field && !fd.Disabled && (fd.Kind == api.ChooserFolder || fd.Kind == api.ChooserFile) {
				return fd.Kind, true
			}
		}
	}
	return "", false
}
