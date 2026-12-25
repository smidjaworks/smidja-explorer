package app

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/filegrouping"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The file groups through the app (ADR 0083): what is found by name folds
// into one tile, and the files go together through the app's delete,
// rename, move and undo.

// groupRig is a library folder with a film, its subtitles and a page of
// notes.
type groupRig struct {
	t      *testing.T
	core   *Core
	root   string
	lib    *LibraryService
	groups *filegrouping.FileGroupService
	dir    int64
}

func newGroupRig(t *testing.T) *groupRig {
	t.Helper()
	core, plat, _ := newCore(t)
	plat.BinDir = t.TempDir()
	root := t.TempDir()
	putFiles(t, root, map[string]string{
		"film.mp4": "film", "film.en.srt": "en", "film.cs.srt": "cs", "film.mp4.xmp": "<x/>", "notes.txt": "notes", "sub/x.png": "x",
	})
	must(t, core.LoadGrouping(tctx))
	loc, err := browse.NewNavService(core.Browser).Open(tctx, root)
	must(t, err)
	must(t, core.Lib.SetLibrary(tctx, c.DirID(loc.Dir.ID), true))
	return &groupRig{t, core, root, NewLibraryService(core), filegrouping.NewFileGroupService(core.Base), loc.Dir.ID}
}

// rows are the tiles of a folder, by name.
func (r *groupRig) rows(dir int64) []api.FileRow {
	r.t.Helper()
	res, err := r.lib.Query(tctx, api.Filter{Dirs: []int64{dir}, Order: []api.SortBy{{Key: "name", Ascending: true}}})
	must(r.t, err)
	rows, err := r.lib.Rows(res.IDs)
	must(r.t, err)
	return rows
}

func (r *groupRig) tiles() []string {
	out := []string{}
	for _, f := range r.rows(r.dir) {
		out = append(out, f.Name)
	}
	return out
}

// rescan lists the folder as it is on disk now.
func (r *groupRig) rescan() {
	r.t.Helper()
	_, err := r.core.Scan.ScanDir(tctx, r.root)
	must(r.t, err)
}

func (r *groupRig) id(name string) int64 {
	r.t.Helper()
	rows, err := r.core.EnsureRowsIn(tctx, r.root)
	must(r.t, err)
	return int64(rows[c.NameKey(name)])
}

func TestAFilmAndItsSubtitlesAreOneTile(t *testing.T) {
	t.Parallel()
	r := newGroupRig(t)
	testkit.Same(t, "tiles", r.tiles(), []string{"film.mp4", "notes.txt"})
	film := r.rows(r.dir)[0]
	if film.Group == nil || *film.Group != (api.GroupMark{Lead: film.ID, Files: 4}) {
		t.Errorf("the film's mark: %+v", film.Group)
	}
	g, err := r.groups.Of(r.id("film.en.srt"))
	must(t, err)
	if g == nil || g.Lead != film.ID || len(g.Files) != 4 || g.Files[0].Role != api.GroupLead || g.Files[2].Label != "en" || g.Files[2].Role != api.GroupSubtitle {
		t.Errorf("the group: %+v", g)
	}
	next, err := r.core.settings(tctx)
	must(t, err)
	next.FoldGroups = false
	must(t, NewSettingsService(r.core).Set(next))
	if got := r.tiles(); len(got) != 5 {
		t.Errorf("unfolded: %v", got)
	}
	next.FoldGroups, next.GroupSubtitles = true, false
	must(t, NewSettingsService(r.core).Set(next))
	_, err = r.core.Scan.ScanDir(tctx, r.root)
	must(t, err)
	testkit.Same(t, "subtitles on their own", r.tiles(), []string{"film.cs.srt", "film.en.srt", "film.mp4", "notes.txt"})
}

func TestADeletedFilmTakesItsGroupAndBack(t *testing.T) {
	t.Parallel()
	r := newGroupRig(t)
	allowDelete(t, r.core, true)
	if n, err := r.groups.Count([]int64{r.id("film.mp4"), r.id("film.en.srt")}); err != nil || n != 4 {
		t.Errorf("the question says %d files, %v", n, err)
	}
	res, err := r.lib.Delete([]int64{r.id("film.mp4")})
	if err != nil || len(res.Recycled) != 4 || res.Skipped != 0 {
		t.Fatalf("delete: %+v, %v", res, err)
	}
	if got := fileNames(t, r.root); got != "notes.txt,sub" && got != "notes.txt" {
		t.Errorf("left: %s", got)
	}
	undone, err := newUndo(r.core).Undo()
	if err != nil || len(undone.Left) != 0 {
		t.Fatalf("undo: %+v, %v", undone, err)
	}
	testkit.Same(t, "tiles back", r.tiles(), []string{"film.mp4", "notes.txt"})
}

// What the window does not list goes along, and is not named in the answer.
func TestADeletedFilmCountsOnlyWhatTheWindowLists(t *testing.T) {
	t.Parallel()
	r := newGroupRig(t)
	allowDelete(t, r.core, true)
	meta := "film.mp4" + c.AppMetaSuffix
	putFiles(t, r.root, map[string]string{meta: "{}"})
	r.rescan()
	mark := r.rows(r.dir)[0].Group
	if mark == nil || mark.Files != 4 {
		t.Fatalf("mark: %+v", mark)
	}
	res, err := r.lib.Delete([]int64{r.id("film.mp4")})
	if err != nil || len(res.Recycled) != mark.Files || res.Skipped != 0 {
		t.Errorf("delete: %+v, %v", res, err)
	}
	if exists(filepath.Join(r.root, meta)) {
		t.Error("the metadata file stayed")
	}
}

func TestARenamedFilmRenamesItsGroupAndBack(t *testing.T) {
	t.Parallel()
	r := newGroupRig(t)
	film := r.id("film.mp4")
	must(t, r.groups.Make(tctx, film, []int64{r.id("notes.txt")}))
	also, err := r.groups.Renamed(film, "trip.mp4")
	must(t, err)
	testkit.Same(t, "also renamed", also, []api.NewName{
		{From: "film.cs.srt", To: "trip.cs.srt"}, {From: "film.en.srt", To: "trip.en.srt"}, {From: "film.mp4.xmp", To: "trip.mp4.xmp"},
	})
	_, err = browse.NewFileOpsService(r.core.Browser).Rename(film, "trip.mp4")
	must(t, err)
	for _, name := range []string{"trip.mp4", "trip.en.srt", "trip.cs.srt", "trip.mp4.xmp", "notes.txt"} {
		if !exists(filepath.Join(r.root, name)) {
			t.Errorf("%s is not there: %s", name, fileNames(t, r.root))
		}
	}
	testkit.Same(t, "tiles", r.tiles(), []string{"trip.mp4"})
	_, err = newUndo(r.core).Undo()
	must(t, err)
	if !exists(filepath.Join(r.root, "film.en.srt")) || exists(filepath.Join(r.root, "trip.en.srt")) {
		t.Errorf("after the undo: %s", fileNames(t, r.root))
	}
	testkit.Same(t, "tiles after the undo", r.tiles(), []string{"film.mp4"})
}

// The undo of a rename turns back exactly what the rename turned: the
// subtitles though another film ended the group since, and no file that
// only looks like one of them.
func TestTheUndoOfARenameTurnsBackWhatItTurned(t *testing.T) {
	t.Parallel()
	r := newGroupRig(t)
	ops := browse.NewFileOpsService(r.core.Browser)
	film := r.id("film.mp4")
	must(t, r.groups.Make(tctx, film, []int64{r.id("notes.txt")}))
	putFiles(t, r.root, map[string]string{"trip.mkv": "another", "trip.de.srt": "its own", "trip.cs.srt": "in the way"})
	done, err := ops.Rename(film, "trip.mp4")
	must(t, err)
	testkit.Same(t, "kept", done.Kept, []string{"film.cs.srt"})
	r.rescan()
	res, err := newUndo(r.core).Undo()
	must(t, err)
	if len(res.Left) != 0 {
		t.Errorf("undo: %+v", res)
	}
	for _, name := range []string{"film.mp4", "film.en.srt", "film.cs.srt", "film.mp4.xmp", "notes.txt", "trip.mkv", "trip.de.srt", "trip.cs.srt"} {
		if !exists(filepath.Join(r.root, name)) {
			t.Errorf("%s is not there: %s", name, fileNames(t, r.root))
		}
	}
}

// A film cut or copied for another program takes its subtitles along, each
// once.
func TestTheClipboardTakesTheGroup(t *testing.T) {
	t.Parallel()
	r := newGroupRig(t)
	must(t, browse.NewFileOpsService(r.core.Browser).ClipFiles([]int64{r.id("film.en.srt"), r.id("film.mp4"), r.id("notes.txt")}, nil, true))
	now, err := r.core.Plat.ClipboardFiles()
	must(t, err)
	if len(now.Paths) != 5 || !now.Cut {
		t.Errorf("on the clipboard: %+v", now)
	}
}

func TestAMovedFilmTakesItsGroupAndBack(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	must(t, r.core.LoadGrouping(tctx))
	putFiles(t, r.root, map[string]string{"film.mp4": "film", "film.en.srt": "en"})
	sub := r.dir(t, filepath.Join(r.root, "sub"))
	_, err := r.core.Scan.ScanDir(tctx, r.root)
	must(t, err)
	rows, err := r.core.EnsureRowsIn(tctx, r.root)
	must(t, err)
	film := rows["film.mp4"]
	tr, err := r.ops.Move([]int64{int64(film)}, nil, sub.ID)
	must(t, err)
	if got := wait(tr, "done"); got.Done != 2 || len(got.Failed) != 0 {
		t.Fatalf("the move: %+v", got)
	}
	groups, err := r.core.Lib.FileGroups(tctx, []c.FileID{film})
	must(t, err)
	if g := groups[film]; len(g.Parts) != 1 || g.Parts[0].File != rows["film.en.srt"] {
		t.Errorf("the group in its new folder: %+v", g)
	}
	res, err := newUndo(r.core).Undo()
	must(t, err)
	if len(res.Left) != 0 {
		t.Fatalf("undo: %+v", res)
	}
	testkit.WaitFor(t, testkit.Patience, "the film and its subtitles back", func() (struct{}, bool) {
		return struct{}{}, exists(filepath.Join(r.root, "film.mp4")) && exists(filepath.Join(r.root, "film.en.srt"))
	})
}

func TestGroupsByHand(t *testing.T) {
	t.Parallel()
	r := newGroupRig(t)
	notes, film := r.id("notes.txt"), r.id("film.mp4")
	must(t, r.groups.Make(tctx, notes, []int64{film}))
	testkit.Same(t, "grouped under the notes", r.tiles(), []string{"notes.txt"})
	must(t, r.groups.Ungroup(tctx, []int64{notes}))
	if got := r.tiles(); len(got) != 5 {
		t.Errorf("ungrouped: %v", got)
	}
	_, err := newUndo(r.core).Undo()
	must(t, err)
	testkit.Same(t, "after the undo", r.tiles(), []string{"notes.txt"})

	if err := r.groups.Make(tctx, notes, []int64{notes}); reason(err) != api.ReasonGroupBad {
		t.Errorf("one file: %v", err)
	}
	loc, err := browse.NewNavService(r.core.Browser).Open(tctx, filepath.Join(r.root, "sub"))
	must(t, err)
	other := r.rows(loc.Dir.ID)[0].ID
	if err := r.groups.Make(tctx, notes, []int64{other}); reason(err) != api.ReasonGroupBad {
		t.Errorf("files of two folders: %v", err)
	}
	must(t, r.core.Lib.SetLibrary(tctx, c.DirID(r.dir), false))
	if err := r.groups.Make(tctx, notes, []int64{film}); reason(err) != api.ReasonGroupBad {
		t.Errorf("outside the library: %v", err)
	}
}

func TestASubtitleIsServedAsWebVTT(t *testing.T) {
	t.Parallel()
	r := newGroupRig(t)
	putFiles(t, r.root, map[string]string{
		"film.cs.srt": "1\n00:00:01,000 --> 00:00:02,000\nk\xf9\xf2\n", // kůň as Windows saved it
		"film.mp4":    "film",
		"notes.srt":   "nothing",
	})
	r.rescan()
	h := r.core.Routes(http.NotFoundHandler())
	get := func(name string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, api.RouteSubtitle+strconv.FormatInt(r.id(name), 10)+"?lang=en", nil))
		return rec
	}
	got := get("film.cs.srt")
	if got.Code != 200 || !strings.HasPrefix(got.Header().Get("Content-Type"), "text/vtt") {
		t.Errorf("subtitles: %d %v", got.Code, got.Header())
	}
	testkit.Same(t, "as WebVTT", got.Body.String(), "WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nkůň\n")
	for _, name := range []string{"film.mp4", "notes.txt", "notes.srt"} {
		if code := get(name).Code; code != http.StatusUnsupportedMediaType {
			t.Errorf("%s: got %d, want 415", name, code)
		}
	}
	markNsfw(t, r.core, c.FileID(r.id("film.cs.srt")))
	r.core.ShowNsfw(false)
	if code := get("film.cs.srt").Code; code == http.StatusOK {
		t.Error("the subtitles of a hidden film are given")
	}
	r.core.ShowNsfw(true)
	must(t, os.Remove(filepath.Join(r.root, "film.en.srt")))
	if code := get("film.en.srt").Code; code != http.StatusNotFound {
		t.Errorf("gone: got %d, want 404", code)
	}
}
