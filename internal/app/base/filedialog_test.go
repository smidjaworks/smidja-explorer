package base

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// tctx is a context with a test's actor.
var tctx = c.WithActor(context.Background(), c.Actor{By: "test", Action: "a0-1"})

// newBase is a base on the library in memory and the fake platform on the
// real disk, with a test folder holding a folder "sub".
func newBase(t *testing.T) (*Base, *platformtest.Fake, string) {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	plat := platformtest.NewFake()
	return &Base{Lib: memlib.New(), Plat: plat, Files: plat, Run: c.NewRun(time.Now())}, plat, root
}

// askedDialogs answers every file dialog with the next answer and records
// the folder each one started in.
func askedDialogs(core *Base, answers ...string) *[]string {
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
	core, plat, root := newBase(t)
	docs, saved := t.TempDir(), filepath.Join(root, "sub")
	plat.PlaceList = []c.Place{{Kind: "known", Name: "Pictures", Path: root}, {Kind: "known", Name: "Documents", Path: docs}}
	started := askedDialogs(core, filepath.Join(saved, "list.txt"), "", filepath.Join(root, "e.jsonl"), "")

	for _, kind := range []string{DialogList, DialogList, DialogExport, DialogList} {
		if _, err := core.ChooseFile(FileDialog{Title: "t", Save: kind == DialogList, Name: "n"}, kind); err != nil {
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
	if dir := core.dialogFolder(tctx, DialogExport); dir != root {
		t.Errorf("the next export dialog starts in %q, want %q", dir, root)
	}
}

func TestAFileDialogWhoseLastFolderIsGoneStartsInDocuments(t *testing.T) {
	core, plat, root := newBase(t)
	docs, gone := t.TempDir(), filepath.Join(root, "gone")
	plat.PlaceList = []c.Place{{Kind: "known", Name: "Documents", Path: docs}}
	if err := os.Mkdir(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	core.rememberDialogFolder(tctx, DialogList, gone)
	if dir := core.dialogFolder(tctx, DialogList); dir != gone {
		t.Fatalf("started in %q, want %q", dir, gone)
	}
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}
	if dir := core.dialogFolder(tctx, DialogList); dir != docs {
		t.Errorf("started in %q after the folder went, want %q", dir, docs)
	}
}
