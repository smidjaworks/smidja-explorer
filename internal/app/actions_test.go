package app

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/feature/browse"

	c "reflib/internal/contracts"
)

// opened is a folder with its files listed by name, and the services over it.
type opened struct {
	nav  *browse.NavService
	lib  *LibraryService
	loc  api.Location
	rows []api.FileRow
}

func openRoot(t *testing.T, core *Core, root string) opened {
	t.Helper()
	ctx := tctx
	o := opened{nav: browse.NewNavService(core.Browser), lib: NewLibraryService(core)}
	var err error
	if o.loc, err = o.nav.Open(ctx, root); err != nil {
		t.Fatal(err)
	}
	res, err := o.lib.Query(ctx, api.Filter{Dirs: []int64{o.loc.Dir.ID}, Order: []api.SortBy{{Key: "name", Ascending: true}}})
	if err != nil {
		t.Fatal(err)
	}
	if o.rows, err = o.lib.Rows(res.IDs); err != nil || len(o.rows) != 3 {
		t.Fatalf("rows: %+v, %v", o.rows, err)
	}
	return o
}

func TestOpenExternal(t *testing.T) {
	t.Parallel()
	core, plat, root := newCore(t)
	o := openRoot(t, core, root)

	if err := o.lib.OpenExternal(o.rows[2].ID); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "notes.txt"); len(plat.Opened) != 1 || plat.Opened[0] != want {
		t.Errorf("opened %v, want %s", plat.Opened, want)
	}
	if err := o.lib.OpenExternal(9999); reason(err) != api.ReasonFileUnknown {
		t.Errorf("an unknown file: %v", err)
	}

	plat.Err = errors.New("no program")
	err := o.lib.OpenExternal(o.rows[0].ID)
	if code(err) != api.APIFileSystem || reason(err) != api.ReasonOpenFailed || apptest.Value(err, "detail") != "no program" {
		t.Errorf("a refusal of the system: %+v", err)
	}
	plat.Err = fmt.Errorf("open: %w", c.ErrTooLong)
	if err := o.lib.OpenExternal(o.rows[0].ID); reason(err) != api.ReasonOpenTooLong {
		t.Errorf("a path too long to open: %v", err)
	}
	if len(plat.Opened) != 1 {
		t.Errorf("a refused file was recorded as opened: %v", plat.Opened)
	}
}

func TestRevealFolder(t *testing.T) {
	t.Parallel()
	core, plat, root := newCore(t)
	o := openRoot(t, core, root)

	if err := o.nav.Reveal(o.loc.Dirs[0].ID); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "sub"); len(plat.Revealed) != 1 || plat.Revealed[0] != want {
		t.Errorf("revealed %v, want %s", plat.Revealed, want)
	}
	if err := o.nav.Reveal(9999); reason(err) != api.ReasonFolderUnknown {
		t.Errorf("an unknown folder: %v", err)
	}
	plat.Err = errors.New("no explorer")
	if err := o.nav.Reveal(o.loc.Dir.ID); reason(err) != api.ReasonRevealFailed {
		t.Errorf("a refusal of the system: %v", err)
	}
}

func TestCopyPaths(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	var clip []string
	core.Clip = func(text string) bool {
		clip = append(clip, text)
		return true
	}

	// Folders come first, then the files in the order asked; an unknown ID is skipped.
	files := []int64{o.rows[1].ID, 9999, o.rows[0].ID}
	if err := o.lib.CopyPaths(files, []int64{o.loc.Dirs[0].ID, 8888}); err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{filepath.Join(root, "sub"), filepath.Join(root, "b.tif"), filepath.Join(root, "a.png")}, "\n")
	if len(clip) != 1 || clip[0] != want {
		t.Errorf("clipboard:\n%q\nwant:\n%q", clip, want)
	}

	if err := o.lib.CopyPaths(nil, []int64{o.loc.Dir.ID}); err != nil || clip[len(clip)-1] != root {
		t.Errorf("the open folder alone: %v, %q", err, clip)
	}
	if err := o.lib.CopyPaths([]int64{9999}, nil); reason(err) != api.ReasonFileUnknown || len(clip) != 2 {
		t.Errorf("nothing known to copy: %v, %q", err, clip)
	}
}

func TestCopyPathsWithoutAClipboard(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)

	if err := o.lib.CopyPaths([]int64{o.rows[0].ID}, nil); reason(err) != api.ReasonCopyFailed {
		t.Errorf("no clipboard: %v", err)
	}
	core.Clip = func(string) bool { return false }
	if err := o.lib.CopyPaths([]int64{o.rows[0].ID}, nil); reason(err) != api.ReasonCopyFailed {
		t.Errorf("a clipboard that refuses: %v", err)
	}
}
