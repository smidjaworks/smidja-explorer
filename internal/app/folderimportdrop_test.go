package app

import (
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
)

// dropsKept keeps the folderimport.dropped events a core sends.
type dropsKept struct {
	mu   sync.Mutex
	seen []api.FolderImportDrop
}

func (d *dropsKept) emit(name string, data any) {
	if drop, ok := data.(api.FolderImportDrop); ok && name == api.EvFolderImportDropped {
		d.mu.Lock()
		d.seen = append(d.seen, drop)
		d.mu.Unlock()
	}
}

func (d *dropsKept) count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.seen)
}

func TestAFolderDroppedOnALibraryFolderOpensTheImport(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	kept := &dropsKept{}
	r.core.UseEvents(kept.emit)
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	id, err := r.core.Dropped(tctx, []string{r.from}, browse.DropTarget{Dir: strconv.FormatInt(sub.ID, 10)})
	if err != nil || id != 0 {
		t.Fatalf("the drop: %d, %v", id, err)
	}
	if kept.count() != 1 || kept.seen[0].From != r.from || kept.seen[0].Into != sub.Path {
		t.Fatalf("folderimport.dropped: %+v", kept.seen)
	}
	if _, err := os.Stat(filepath.Join(sub.Path, filepath.Base(r.from))); !os.IsNotExist(err) {
		t.Fatalf("the folder was copied: %v", err)
	}
}

func TestWhatADropOnALibraryFolderStillCopies(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	kept := &dropsKept{}
	r.core.UseEvents(kept.emit)
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	at := browse.DropTarget{Dir: strconv.FormatInt(sub.ID, 10)}
	file := filepath.Join(r.from, "top.png")
	for name, drop := range map[string]struct {
		paths []string
		at    browse.DropTarget
	}{
		"a file":            {[]string{file}, at},
		"a folder and more": {[]string{r.from, file}, at},
		"with Shift":        {[]string{filepath.Join(r.from, "ixy")}, browse.DropTarget{Dir: at.Dir, Move: true}},
		"a library folder":  {[]string{sub.Path}, browse.DropTarget{Path: r.root}},
	} {
		if _, err := r.core.Dropped(tctx, drop.paths, drop.at); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if n := kept.count(); n != 0 {
		t.Fatalf("%d drops opened the import: %+v", n, kept.seen)
	}
}

func TestAFolderDroppedOutsideTheLibraryIsCopied(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	kept := &dropsKept{}
	r.core.UseEvents(kept.emit)
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	from := filepath.Join(t.TempDir(), "gallery")
	putFiles(t, from, map[string]string{"1.png": "one"})
	id, err := r.core.Dropped(tctx, []string{from}, browse.DropTarget{Dir: strconv.FormatInt(sub.ID, 10)})
	if err != nil {
		t.Fatal(err)
	}
	if tr := wait(id, "done"); tr.Op != "copy" || kept.count() != 0 {
		t.Fatalf("a folder dropped outside the library is copied: %+v, %+v", tr, kept.seen)
	}
}
