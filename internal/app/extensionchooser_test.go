package app

import (
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/extensions"

	c "reflib/internal/contracts"
)

// The rows of an extension's chooser (board 205), on the library of the
// leak walk: Refs with a.png to e.png and gone.png, open with d.png and
// f.png, and, marked NSFW, zzhidfile.png and the folder zzhiddir.

// chooserNames are the names of a page's rows, in order.
func chooserNames(p api.ExtensionChooserPage) []string {
	out := make([]string, 0, len(p.Items))
	for _, it := range p.Items {
		out = append(out, it.Name)
	}
	return out
}

// chooserAsk asks the chooser's rows of the rig's library for an
// extension given every folder.
func chooserAsk(t *testing.T, r *leakRig, ask extensions.ChooserAsk) api.ExtensionChooserPage {
	t.Helper()
	page, err := r.core.extensionChooser(tctx, nil, ask)
	must(t, err)
	return page
}

// The top is the library's folders; a folder lists its folders, and for a
// file field its files after them, by name; a folder field lists no file.
func TestAChooserListsTheLibraryAFolderAtATime(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, false)
	top := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFolder})
	if got := chooserNames(top); !slices.Equal(got, []string{"Refs"}) || top.Scoped || top.Folder != "" || len(top.Crumbs) != 0 {
		t.Fatalf("the top: %v %+v", got, top)
	}
	if top.Items[0].Key != "Refs" || top.Items[0].Kind != api.ChooserFolder {
		t.Fatalf("the top's row: %+v", top.Items[0])
	}
	folders := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFolder, Folder: "Refs"})
	if got := chooserNames(folders); !slices.Equal(got, []string{"open"}) || folders.Files != 0 || folders.Folders != 1 {
		t.Fatalf("a folder field's rows: %v %+v", got, folders)
	}
	if it := folders.Items[0]; it.Key != "Refs/open" || it.Count != 2 {
		t.Errorf("a folder's row counts the files in it: %+v", it)
	}
	files := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFile, Folder: "Refs"})
	got := chooserNames(files)
	if len(got) < 5 || got[0] != "open" || got[1] != "a.png" || !slices.IsSorted(got[1:]) {
		t.Fatalf("a file field's rows, folders first: %v", got)
	}
	if !slices.Equal(files.Crumbs, []string{"Refs"}) || files.Folders != 1 || files.Files != len(got)-1 || files.After != 0 {
		t.Errorf("the page: %+v", files)
	}
	a := files.Items[1]
	if a.Kind != api.ChooserFile || a.File != r.file("a.png") || a.Key != chooserFileKey(c.FileID(a.File)) || a.Path != "Refs/a.png" {
		t.Errorf("a file's row: %+v", a)
	}
}

// The first read opens the folder the field's value lies in, the value
// picked; a value the extension may not see opens the top.
func TestAChooserOpensOnTheFieldsValue(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, false)
	d := r.file("d.png")
	file := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFile, Open: true, File: c.FileID(d)})
	if file.Folder != "Refs/open" || file.Value != chooserFileKey(c.FileID(d)) || !slices.Equal(file.Crumbs, []string{"Refs", "open"}) {
		t.Fatalf("a file field's: %+v", file)
	}
	folder := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFolder, Open: true, Folder: `Refs\open`})
	if folder.Folder != "Refs" || folder.Value != "Refs/open" || !slices.Equal(chooserNames(folder), []string{"open"}) {
		t.Fatalf("a folder field's: %+v", folder)
	}
	root := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFolder, Open: true, Folder: "Refs"})
	if root.Folder != "" || root.Value != "Refs" {
		t.Errorf("a library folder is picked at the top: %+v", root)
	}
	for _, ask := range []extensions.ChooserAsk{
		{Pick: api.ChooserFolder, Open: true, Folder: "Refs/nowhere"},
		{Pick: api.ChooserFolder, Open: true, Folder: "Refs/../Refs"},
		{Pick: api.ChooserFile, Open: true, File: 987654},
		{Pick: api.ChooserFile, Open: true},
	} {
		if p := chooserAsk(t, r, ask); p.Folder != "" || p.Value != "" || !slices.Equal(chooserNames(p), []string{"Refs"}) {
			t.Errorf("%+v opens %+v, want the top", ask, p)
		}
	}
}

// Finding looks at the names below the open folder: files for a file
// field, each with its folder from there; folders for a folder field.
func TestAChooserFindsByNameBelowTheOpenFolder(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, false)
	found := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFile, Folder: "Refs", Query: "d.png"})
	if got := chooserNames(found); !slices.Equal(got, []string{"d.png"}) || found.Items[0].Detail != "open" || found.Files != 1 {
		t.Fatalf("a file found: %v %+v", got, found)
	}
	top := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFile, Query: "D.PNG"})
	if got := chooserNames(top); !slices.Equal(got, []string{"d.png"}) || top.Items[0].Detail != "Refs/open" {
		t.Fatalf("found from the top: %v %+v", got, top)
	}
	dirs := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFolder, Query: "op"})
	if got := chooserNames(dirs); !slices.Equal(got, []string{"open"}) || dirs.Items[0].Detail != "Refs" || dirs.Folders != 1 {
		t.Fatalf("a folder found: %v %+v", got, dirs)
	}
	for _, query := range []string{"no such name", "..."} {
		if none := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFile, Folder: "Refs", Query: query}); len(none.Items) != 0 {
			t.Errorf("%q finds %v", query, chooserNames(none))
		}
	}
}

// An extension given folders sees those alone: the library's other
// folders are not at the top, not opened and not found.
func TestAChooserIsHeldToTheExtensionsFolders(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, false)
	other := []c.DirID{c.DirID(r.dir("open"))} // no library folder: nothing is in scope
	top, err := r.core.extensionChooser(tctx, other, extensions.ChooserAsk{Pick: api.ChooserFile})
	must(t, err)
	if len(top.Items) != 0 || !top.Scoped {
		t.Fatalf("the top of a scope of no library folder: %+v", top)
	}
	if _, err := r.core.extensionChooser(tctx, other, extensions.ChooserAsk{Pick: api.ChooserFile, Folder: "Refs"}); reason(err) != api.ReasonFolderUnknown {
		t.Errorf("a folder outside the scope: %v", err)
	}
	found, err := r.core.extensionChooser(tctx, other, extensions.ChooserAsk{Pick: api.ChooserFile, Query: "a.png"})
	must(t, err)
	if len(found.Items) != 0 {
		t.Errorf("found outside the scope: %v", chooserNames(found))
	}
	opened, err := r.core.extensionChooser(tctx, other, extensions.ChooserAsk{Pick: api.ChooserFile, Open: true, File: c.FileID(r.file("a.png"))})
	must(t, err)
	if opened.Folder != "" || opened.Value != "" {
		t.Errorf("a value outside the scope opens %+v", opened)
	}
	mine, err := r.core.extensionChooser(tctx, []c.DirID{c.DirID(r.dir(""))}, extensions.ChooserAsk{Pick: api.ChooserFolder})
	must(t, err)
	if !slices.Equal(chooserNames(mine), []string{"Refs"}) || !mine.Scoped {
		t.Errorf("the top of a scope of the library folder: %+v", mine)
	}
}

// everyChooserRow are the names and paths of every row the chooser gives
// of the rig's library: the top, each folder for a file field, and what
// is found by the hidden name.
func everyChooserRow(t *testing.T, r *leakRig) string {
	t.Helper()
	var out []string
	open := []string{""}
	for len(open) > 0 {
		page := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFile, Folder: open[0]})
		open = open[1:]
		for _, it := range page.Items {
			out = append(out, it.Path)
			if it.Kind == api.ChooserFolder {
				open = append(open, it.Key)
			}
		}
	}
	for _, pick := range []string{api.ChooserFile, api.ChooserFolder} {
		for _, it := range chooserAsk(t, r, extensions.ChooserAsk{Pick: pick, Query: hiddenName}).Items {
			out = append(out, it.Path)
		}
	}
	return strings.ToLower(strings.Join(out, "\n"))
}

// Nothing marked NSFW is a row while the never-send rules hold it back
// (they do from the start, ADR 0079), whatever the window shows; taken
// off the list, it is a row only while the window shows it. A marked
// folder is not opened by its path either.
func TestAChooserListsNothingHidden(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, true)
	if page := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFile}); !page.Held {
		t.Errorf("the never-send rules apply from the start: %+v", page)
	}
	for _, shown := range []bool{true, false} {
		r.core.ShowNsfw(shown)
		if got := everyChooserRow(t, r); strings.Contains(got, hiddenName) || !strings.Contains(got, "refs/a.png") {
			t.Errorf("held back by the never-send rules, the window showing NSFW %v:\n%s", shown, got)
		}
	}
	tag, err := r.core.Lib.NsfwTag(tctx)
	must(t, err)
	must(t, NewPrivacyService(r.core).RemoveNeverSendTag(int64(tag)))
	r.core.ShowNsfw(true)
	if got := everyChooserRow(t, r); !strings.Contains(got, "zzhidfile.png") || !strings.Contains(got, "zzhiddir/zzhid1.png") {
		t.Errorf("taken off the list and shown in the window:\n%s", got)
	}
	r.core.ShowNsfw(false)
	if got := everyChooserRow(t, r); strings.Contains(got, hiddenName) || !strings.Contains(got, "refs/a.png") {
		t.Errorf("hidden in the window:\n%s", got)
	}
	if _, err := r.core.extensionChooser(tctx, nil, extensions.ChooserAsk{Pick: api.ChooserFile, Folder: "Refs/zzhiddir"}); reason(err) != api.ReasonFolderUnknown {
		t.Errorf("a marked folder opened by its path: %v", err)
	}
	hid := c.FileID(r.file("zzhid1.png"))
	if p := chooserAsk(t, r, extensions.ChooserAsk{Pick: api.ChooserFile, Open: true, File: hid}); p.Folder != "" || p.Value != "" {
		t.Errorf("a hidden file's folder is opened: %+v", p)
	}
}
