package app

import (
	"os"
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
)

// askedDialogs answers every file dialog with the next answer and records
// the folder each one started in.
func askedDialogs(core *Core, answers ...string) *[]string {
	started := []string{}
	core.PickFile = func(d FileDialog) (string, error) {
		started = append(started, d.Dir)
		answer := answers[0]
		answers = answers[1:]
		return answer, nil
	}
	return &started
}

func TestAFileDialogStartsInDocumentsThenWhereItsKindLastEnded(t *testing.T) {
	core, plat, root := newCore(t)
	docs, saved := t.TempDir(), filepath.Join(root, "sub")
	plat.PlaceList = []c.Place{{Kind: "known", Name: "Pictures", Path: root}, {Kind: "known", Name: "Documents", Path: docs}}
	started := askedDialogs(core, filepath.Join(saved, "list.txt"), "", filepath.Join(root, "e.jsonl"), "")

	for _, kind := range []string{dialogList, dialogList, dialogExport, dialogList} {
		if _, err := core.ChooseFile(FileDialog{Title: "t", Save: kind == dialogList, Name: "n"}, kind); err != nil {
			t.Fatal(err)
		}
	}
	// The first list starts in Documents; the second where the first ended,
	// as a cancelled one changes nothing; an export has its own folder.
	want := []string{docs, saved, docs, saved}
	for i, dir := range want {
		if (*started)[i] != dir {
			t.Errorf("dialog %d started in %q, want %q", i, (*started)[i], dir)
		}
	}
	if dir := core.dialogFolder(tctx, dialogExport); dir != root {
		t.Errorf("the next export dialog starts in %q, want %q", dir, root)
	}
}

func TestAFileDialogWhoseLastFolderIsGoneStartsInDocuments(t *testing.T) {
	core, plat, root := newCore(t)
	docs, gone := t.TempDir(), filepath.Join(root, "gone")
	plat.PlaceList = []c.Place{{Kind: "known", Name: "Documents", Path: docs}}
	if err := os.Mkdir(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	core.rememberDialogFolder(tctx, dialogList, gone)
	if dir := core.dialogFolder(tctx, dialogList); dir != gone {
		t.Fatalf("started in %q, want %q", dir, gone)
	}
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	if dir := core.dialogFolder(tctx, dialogList); dir != docs {
		t.Errorf("started in %q after the folder went, want %q", dir, docs)
	}
}
