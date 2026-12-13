package extensions

import (
	"context"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// chooserView is a dialog's view with a folder field, a file field, a text
// field and a folder field turned off.
const chooserView = `{"view":{"id":"new-rule","title":"New rule","blocks":[` +
	`{"type":"form","id":"rule","fields":[` +
	`{"name":"folder","kind":"folder","label":"Folder"},` +
	`{"name":"like","kind":"file","label":"Like this picture"},` +
	`{"name":"name","kind":"text","label":"Name"},` +
	`{"name":"off","kind":"folder","label":"Off","disabled":true}]}]}}`

// asked keeps what the chooser asked of the library.
type asked struct {
	scope []c.DirID
	ask   ChooserAsk
}

// The chooser asks the rows for a folder or a file field of a view Go
// keeps, with the extension's folders; any other field, a field turned
// off, a view no longer kept and an extension switched off are refused, and nothing is asked of the library.
func TestAChooserGoesByTheFieldOfAViewKept(t *testing.T) {
	t.Parallel()
	r, _, run := openDialog(t, chooserView)
	var got []asked
	r.x.ChooserRows = func(_ context.Context, scope []c.DirID, ask ChooserAsk) (api.ExtensionChooserPage, error) {
		got = append(got, asked{scope, ask})
		return api.ExtensionChooserPage{Pick: ask.Pick, Folder: ask.Folder}, nil
	}
	page, err := r.x.ChooseIn(tctx, api.ExtensionChooseIn{Dialog: run, Form: "rule", Field: "folder", Folder: "Refs/hands"})
	must(t, err)
	if page.Pick != api.ChooserFolder || len(got) != 1 || !got[0].ask.Open || got[0].ask.Folder != "Refs/hands" || len(got[0].scope) != 0 {
		t.Fatalf("a folder field opened: %+v %+v", page, got)
	}
	page, err = r.x.ChooserList(tctx, api.ExtensionChooserList{Dialog: run, Form: "rule", Field: "like", Folder: "Refs", Query: "hand", After: 200})
	must(t, err)
	want := ChooserAsk{Pick: api.ChooserFile, Folder: "Refs", Query: "hand", After: 200}
	if page.Pick != api.ChooserFile || len(got) != 2 || got[1].ask != want {
		t.Fatalf("a file field listed: %+v %+v", page, got)
	}
	if _, err := r.x.ChooseIn(tctx, api.ExtensionChooseIn{Dialog: run, Form: "rule", Field: "like", File: 7}); err != nil || got[2].ask.File != 7 || got[2].ask.Pick != api.ChooserFile {
		t.Fatalf("a file field opened: %v %+v", err, got)
	}
	for _, at := range [][3]string{{run, "rule", "name"}, {run, "rule", "off"}, {run, "rule", "none"}, {run, "other", "folder"}, {"gone", "rule", "folder"}} {
		_, err := r.x.ChooserList(tctx, api.ExtensionChooserList{Dialog: at[0], Form: at[1], Field: at[2]})
		if reason(err) != api.ReasonExtensionDialogGone {
			t.Errorf("%v: %v, want the dialog gone", at, err)
		}
	}
	if len(got) != 3 {
		t.Fatalf("a refused chooser asked the library: %+v", got)
	}
	must(t, r.x.Switch(tctx, extensionOf(t, r, run), false))
	if _, err := r.x.ChooserList(tctx, api.ExtensionChooserList{Dialog: run, Form: "rule", Field: "folder"}); err == nil || len(got) != 3 {
		t.Errorf("switched off, its chooser still lists: %v %+v", err, got)
	}
}

// extensionOf is the extension of a dialog kept.
func extensionOf(t *testing.T, r *rig, dialog string) string {
	t.Helper()
	d, err := r.x.Dialog(dialog)
	must(t, err)
	return d.Extension
}

// Without the assembly's rows no chooser opens.
func TestAChooserNeedsItsRows(t *testing.T) {
	t.Parallel()
	r, _, run := openDialog(t, chooserView)
	if _, err := r.x.ChooseIn(tctx, api.ExtensionChooseIn{Dialog: run, Form: "rule", Field: "folder"}); reason(err) != api.ReasonExtensionDialogGone {
		t.Errorf("no rows handed in: %v", err)
	}
}
