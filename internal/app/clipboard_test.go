package app

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
)

// Files on the system's clipboard (board 23): what the app copies reaches
// the file manager, and what the file manager copies or cuts is pasted.

func TestCopiedFilesReachTheSystemsClipboard(t *testing.T) {
	t.Parallel()
	r, _ := newTransferRig(t)
	a := r.o.rows[0]
	if err := r.ops.ClipFiles([]int64{a.ID}, nil, true); err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(r.root, a.Name)}
	if !slices.Equal(r.plat.ClipFiles.Paths, want) || !r.plat.ClipFiles.Cut {
		t.Fatalf("the clipboard holds %+v, want %q cut", r.plat.ClipFiles, want)
	}
	got, err := r.ops.Clipboard()
	if err != nil || got != (api.ClipboardFiles{Files: 1, Cut: true, Own: true}) {
		t.Fatalf("Clipboard: %+v, %v", got, err)
	}
	r.plat.ClipFiles.Cut = false // another program copied the same file
	if got, _ := r.ops.Clipboard(); got.Own {
		t.Fatalf("a copy by another program reads as the app's: %+v", got)
	}
}

func TestAClipboardThatTakesNothingIsCopyFailed(t *testing.T) {
	t.Parallel()
	r, _ := newTransferRig(t)
	r.plat.NoClipboard = true
	err := r.ops.ClipFiles([]int64{r.o.rows[0].ID}, nil, false)
	if reason(err) != api.ReasonCopyFailed {
		t.Fatalf("ClipFiles: %v, want %s", err, api.ReasonCopyFailed)
	}
}

func TestPasteCopiesWhatTheFileManagerCopied(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	outside := t.TempDir()
	src := filepath.Join(outside, "from explorer.png")
	if err := os.WriteFile(src, []byte("png"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.plat.ClipFiles.Paths = []string{src}
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	id, err := r.ops.PasteFiles(sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if tr := wait(id, "done"); tr.Op != "copy" || tr.Done != 1 {
		t.Fatalf("the transfer: %+v", tr)
	}
	if _, err := os.Stat(src); err != nil {
		t.Errorf("a copy took the source: %v", err)
	}
	if len(r.plat.ClipFiles.Paths) != 1 {
		t.Error("a copy emptied the clipboard; it pastes as often as wanted")
	}
}

func TestPasteMovesWhatWasCutOnce(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	a := r.o.rows[0]
	if err := r.ops.ClipFiles([]int64{a.ID}, nil, true); err != nil {
		t.Fatal(err)
	}
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	id, err := r.ops.PasteFiles(sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if tr := wait(id, "done"); tr.Op != "move" {
		t.Fatalf("the transfer: %+v", tr)
	}
	if _, err := os.Stat(filepath.Join(r.root, "sub", a.Name)); err != nil {
		t.Errorf("not moved: %v", err)
	}
	if _, err := r.ops.PasteFiles(sub.ID); reason(err) != api.ReasonNoClipFiles {
		t.Fatalf("a second paste of a cut: %v, want %s", err, api.ReasonNoClipFiles)
	}
}

func TestPasteWithNoFilesSaysSo(t *testing.T) {
	t.Parallel()
	r, _ := newTransferRig(t)
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	if _, err := r.ops.PasteFiles(sub.ID); reason(err) != api.ReasonNoClipFiles {
		t.Fatalf("PasteFiles: %v, want %s", err, api.ReasonNoClipFiles)
	}
}
