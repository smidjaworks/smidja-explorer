package app

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// confirmedOn is how many of the files carry the tag confirmed.
func confirmedOn(t *testing.T, tags *TagService, files []int64, tag c.TagID) int {
	t.Helper()
	counts, err := tags.Counts(files)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range counts {
		if n.Tag == int64(tag) {
			return n.Count
		}
	}
	return 0
}

func TestOnlyTheLibrarysFilesAreFoundByTheirPaths(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	a, b, notes := o.rows[0].ID, o.rows[1].ID, o.rows[2].ID
	paths := []string{
		filepath.Join(root, "notes.txt"),
		filepath.Join(root, "A.PNG"), // Windows names are the same in any case
		filepath.Join(root, "sub"),   // a folder is no file
		filepath.Join(t.TempDir(), "elsewhere.png"),
		"b.tif", // not a full path
		filepath.Join(root, "b.tif"),
	}
	if got := core.LibraryFiles(tctx, paths); len(got) != 0 {
		t.Fatalf("a folder outside the library has no file in it: %v", got)
	}
	must(t, core.Lib.SetLibrary(tctx, c.DirID(o.loc.Dir.ID), true))
	if got, want := core.LibraryFiles(tctx, paths), []int64{notes, a, b}; !slices.Equal(got, want) {
		t.Fatalf("library files %v, want %v in the order of the paths", got, want)
	}
}

func TestADraggedImageIsUnsearchedOutsideTheLibraryInAFormatNotApproved(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	core, _, root := newCore(t)
	must(t, os.WriteFile(filepath.Join(root, "kept.psd"), []byte("psd"), 0o644))
	loc, err := browse.NewNavService(core.Browser).Open(tctx, root)
	must(t, err)
	must(t, core.Lib.SetLibrary(tctx, c.DirID(loc.Dir.ID), true))
	away := t.TempDir()
	for _, tc := range []struct {
		paths []string
		want  bool
	}{
		{[]string{filepath.Join(away, "a.png"), filepath.Join(away, "b.TIFF")}, false},
		{[]string{filepath.Join(away, "doc.pdf"), filepath.Join(away, "Sub")}, false}, // no image: their types say so
		{[]string{filepath.Join(away, "a.png"), filepath.Join(away, "scan.bmp")}, true},
		{[]string{filepath.Join(away, "study.psd")}, true},
		{[]string{filepath.Join(root, "KEPT.psd")}, false}, // the library's: searched with by its stored vector
	} {
		if got := core.DragUnsearched(tctx, tc.paths); got != tc.want {
			t.Errorf("%q: unsearched %v, want %v", tc.paths, got, tc.want)
		}
	}
}

func TestExplorersFilesDroppedOnATagTagOnlyTheLibrarys(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	rim, err := core.Lib.PutTag(tctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	must(t, err)
	paths := []string{filepath.Join(root, "a.png"), filepath.Join(t.TempDir(), "outside.png")}
	if err := core.DroppedOnTag(tctx, paths, int64(rim), false); !errors.Is(err, ErrNoneInLibrary) {
		t.Fatalf("none in the library: %v", err)
	}
	must(t, core.Lib.SetLibrary(tctx, c.DirID(o.loc.Dir.ID), true))
	must(t, core.DroppedOnTag(tctx, paths, int64(rim), false))
	all := []int64{o.rows[0].ID, o.rows[1].ID, o.rows[2].ID}
	if n := confirmedOn(t, tags, all, rim); n != 1 {
		t.Fatalf("the tag is on %d files, want a.png alone", n)
	}
	if _, err := newUndo(core).Undo(); err != nil {
		t.Fatal(err)
	}
	if n := confirmedOn(t, tags, all, rim); n != 0 {
		t.Fatalf("undone, the tag is still on %d files", n)
	}
}

func TestAMediumDroppedOnReplacesTheOneBefore(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	photo, err := core.Lib.PutTag(tctx, 0, c.Tag{Type: c.TagMedium, Name: "photo"})
	must(t, err)
	art, err := core.Lib.PutTag(tctx, 0, c.Tag{Type: c.TagMedium, Name: "illustration"})
	must(t, err)
	a, b := o.rows[0].ID, o.rows[1].ID
	must(t, tags.SetMedium([]int64{a, b}, int64(art)))
	must(t, tags.SetMedium([]int64{a}, int64(photo)))
	if n := confirmedOn(t, tags, []int64{a}, art); n != 0 {
		t.Errorf("a.png keeps its old medium beside the new one")
	}
	if p, i := confirmedOn(t, tags, []int64{a, b}, photo), confirmedOn(t, tags, []int64{a, b}, art); p != 1 || i != 1 {
		t.Errorf("photo on %d, illustration on %d; want one each", p, i)
	}
	h, err := newUndo(core).History(1)
	must(t, err)
	if len(h.Steps) != 1 || h.Steps[0].Action != "tags.medium" || h.Steps[0].Args[api.ValueTag] != "photo" {
		t.Errorf("the step: %+v", h.Steps)
	}
	if _, err := newUndo(core).Undo(); err != nil {
		t.Fatal(err)
	}
	if n := confirmedOn(t, tags, []int64{a}, art); n != 1 {
		t.Errorf("undone, a.png is not back to illustration")
	}
}

func TestOnlyAMediumIsMadeAFilesMedium(t *testing.T) {
	t.Parallel()
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	tags := NewTagService(core)
	rim, err := core.Lib.PutTag(tctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	must(t, err)
	if got := refusal(tags.SetMedium([]int64{o.rows[0].ID}, int64(rim))); got != api.ReasonTagNotMedium {
		t.Errorf("a general tag as a medium: %s", got)
	}
	if got := refusal(tags.SetMedium([]int64{o.rows[0].ID}, 999)); got != api.ReasonTagUnknown {
		t.Errorf("an unknown tag: %s", got)
	}
}
