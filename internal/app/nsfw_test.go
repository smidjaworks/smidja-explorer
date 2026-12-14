package app

import (
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/feature/browse"
	"reflib/internal/app/feature/undo"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Marking files and folders NSFW, and the hiding where the walk of
// nsfwleak_test.go has no data (ADR 0079).

// markNsfw marks files NSFW themselves.
func markNsfw(t *testing.T, k *Core, files ...c.FileID) {
	t.Helper()
	tag, err := k.Lib.NsfwTag(tctx)
	must(t, err)
	must(t, k.Lib.SetState(tctx, 0, files, tag, c.TagConfirmed))
}

// nsfwOfRow is why a file counts as NSFW, as its row says it.
func nsfwOfRow(t *testing.T, r *leakRig, name string) string {
	t.Helper()
	rows, err := NewLibraryService(r.core).Rows(r.int64s(name))
	must(t, err)
	if len(rows) != 1 {
		t.Fatalf("%s has no row", name)
	}
	return rows[0].Nsfw
}

func TestFilesAreMarkedAndTheMarkTakenOff(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, true)
	svc := NewNsfwService(r.core)
	hist := undo.NewUndoService(r.core.Undoing)
	// Some marked and some not: the press marks all.
	got, err := svc.ToggleFiles(r.int64s("a.png", "zzhidfile.png", "zzhid1.png"))
	must(t, err)
	if !got.On || got.Files != 1 {
		t.Errorf("the first press: %+v, want a.png marked alone", got)
	}
	if why := nsfwOfRow(t, r, "a.png"); why != api.NsfwOwn {
		t.Errorf("a.png is NSFW by %q", why)
	}
	// All marked: the second takes the files' own marks off, and the one of
	// the folder stays.
	got, err = svc.ToggleFiles(r.int64s("a.png", "zzhidfile.png", "zzhid1.png"))
	must(t, err)
	if got.On || got.Files != 2 || got.Stay != 1 || got.Folder == nil || got.Folder.Name != "zzhiddir" {
		t.Errorf("the second press: %+v", got)
	}
	if why := nsfwOfRow(t, r, "zzhid1.png"); why != api.NsfwByFolder {
		t.Errorf("a file of the marked folder is NSFW by %q", why)
	}
	_, err = hist.Undo()
	must(t, err)
	if nsfwOfRow(t, r, "a.png") != api.NsfwOwn || nsfwOfRow(t, r, "zzhidfile.png") != api.NsfwOwn {
		t.Error("undo did not put the marks back")
	}
	_, err = hist.Undo()
	must(t, err)
	if nsfwOfRow(t, r, "a.png") != "" || nsfwOfRow(t, r, "zzhidfile.png") != api.NsfwOwn {
		t.Error("undo of the first press took the wrong marks")
	}
}

func TestAFolderIsMarkedWithEverythingInIt(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, false)
	svc := NewNsfwService(r.core)
	got, err := svc.SetDirs([]int64{r.dir("open")}, true)
	must(t, err)
	if !got.On || got.Files != 2 || nsfwOfRow(t, r, "d.png") != api.NsfwByFolder {
		t.Errorf("marked: %+v", got)
	}
	detail, err := NewLibraryService(r.core).Detail(r.file("d.png"))
	must(t, err)
	if detail.NsfwBy == nil || detail.NsfwBy.Name != "open" {
		t.Errorf("the folder named: %+v", detail.NsfwBy)
	}
	pin, err := browse.NewPinService(r.core.Browser).PinDir(r.dir("open"), 0)
	must(t, err)
	if !pin.Nsfw || pin.NsfwBy == nil || pin.NsfwBy.Name != "open" {
		t.Errorf("its pin: %+v", pin)
	}
	_, err = undo.NewUndoService(r.core.Undoing).Undo()
	must(t, err)
	if nsfwOfRow(t, r, "d.png") != "" {
		t.Error("undo left the mark")
	}
	drive, err := r.core.Lib.EnsureDir(tctx, filepath.VolumeName(r.root)+`\`)
	must(t, err)
	if _, err := svc.SetDirs([]int64{int64(drive.ID)}, true); reason(err) != api.ReasonNsfwDrive {
		t.Errorf("a drive: %v", err)
	}
}

func TestAHiddenFolderIsRefused(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, true)
	r.core.ShowNsfw(false)
	nav := browse.NewNavService(r.core.Browser)
	marked := filepath.Join(r.root, "zzhiddir")
	for _, path := range []string{marked, filepath.Join(marked, "zzhidsub")} {
		_, err := nav.Open(tctx, path)
		if reason(err) != api.ReasonNsfwHidden || apiValue(err, api.ValuePath) != marked {
			t.Errorf("%s: %v, want it refused by the folder marked", path, err)
		}
	}
	if _, err := nav.OpenDir(tctx, r.dir("zzhiddir")); reason(err) != api.ReasonNsfwHidden || apiValue(err, api.ValuePath) != "" {
		t.Errorf("by its ID: %v, want it refused without a name", err)
	}
	open := filepath.Join(r.root, "open")
	got, err := NewNsfwService(r.core).ShownAbove([]string{open, filepath.Join(marked, "zzhidsub"), marked})
	must(t, err)
	if !slices.Equal(got, []string{open, r.root, r.root}) {
		t.Errorf("the tabs go to %v", got)
	}
	r.core.ShowNsfw(true)
	if _, err := nav.Open(tctx, marked); err != nil {
		t.Errorf("shown again: %v", err)
	}
}

func apiValue(err error, name string) string {
	var e *api.APIError
	if !errorAs(err, &e) {
		return ""
	}
	return e.Values[name]
}

// The marks say which the switch hides at once, and its setting is kept.
func TestTheSwitchIsASetting(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, true)
	set := NewSettingsService(r.core)
	s, err := r.core.settings(tctx)
	must(t, err)
	if !s.ShowNsfw {
		t.Fatal("NSFW files are hidden before anyone asked")
	}
	s.ShowNsfw = false
	must(t, set.Set(s))
	if !r.core.HidesNsfw() {
		t.Error("the switch did not hide")
	}
	again := NewCore(r.core.Lib, r.plat, r.plat, aRun())
	again.LoadShowNsfw(tctx)
	if !again.HidesNsfw() {
		t.Error("a start forgot the switch")
	}
}

// What an assistant is given (board 234): nothing that counts as NSFW while
// the list "Never send" has the tag, which it has from the start, also of a
// file marked only through its folder; with the tag taken off the list the
// window's switch decides. The owner's command line has everything.
func TestAnAssistantIsGivenNothingHidden(t *testing.T) {
	t.Parallel()
	r := newLeakRig(t, true)
	given := func() map[string]bool {
		t.Helper()
		s, err := NewAssistant(r.core).scope(tctx)
		must(t, err)
		seen, err := s.visible(tctx, r.files64("a.png", "zzhidfile.png", "zzhid1.png", "zzhid3.png"))
		must(t, err)
		files, err := r.core.Lib.Files(tctx, seen)
		must(t, err)
		return conv.Set(conv.Map(files, func(f c.File) string { return f.Name }))
	}
	if got := given(); len(got) != 1 || !got["a.png"] {
		t.Errorf("NSFW on Never send, shown in the window: given %v, want a.png alone", got)
	}
	tag, err := r.core.Lib.NsfwTag(tctx)
	must(t, err)
	must(t, NewPrivacyService(r.core).RemoveNeverSendTag(int64(tag)))
	if got := given(); len(got) != 4 {
		t.Errorf("NSFW taken off the list: given %v, want all", got)
	}
	r.core.ShowNsfw(false)
	if got := given(); len(got) != 1 || !got["a.png"] {
		t.Errorf("hidden in the window: given %v, want a.png alone", got)
	}
}

func TestATransferOfWhatIsHiddenHasNoName(t *testing.T) {
	t.Parallel()
	r, wait := newTransferRig(t)
	dest := r.dir(t, filepath.Join(r.root, hiddenName))
	must(t, os.MkdirAll(dest.Path, 0o755))
	must(t, r.core.Lib.SetDirsNsfw(tctx, 0, []c.DirID{c.DirID(dest.ID)}, true))
	id, err := r.ops.Copy([]int64{r.o.rows[0].ID}, nil, dest.ID)
	must(t, err)
	if tr := wait(id, "done"); tr.DestName != hiddenName || tr.Nsfw.Began != 1 {
		t.Errorf("shown: %+v, want its folder named and one file that counts now", tr)
	}
	r.core.ShowNsfw(false)
	all, err := r.ops.Transfers()
	must(t, err)
	if len(all) != 1 || all[0].DestName != "" {
		t.Errorf("hidden: %+v, want no name", all)
	}
}

func TestAnAskNamesNothingHidden(t *testing.T) {
	t.Parallel()
	r := offRig(t, 3)
	markNsfw(t, r.core, r.files[0])
	scope := api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir)}
	svc := NewDescribeService(r.core)
	plan := func() api.DescribePlan {
		t.Helper()
		p, err := svc.Plan(scope)
		must(t, err)
		return p
	}
	if p := plan(); p.Pictures != 3 {
		t.Errorf("shown: %+v", p)
	}
	r.core.ShowNsfw(false)
	if p := plan(); p.Pictures != 2 {
		t.Errorf("hidden: %+v, want the marked one left out", p)
	}
	r.core.ShowNsfw(true)
	_, err := svc.Ask(scope)
	must(t, err)
	must(t, r.lib.SetDirsNsfw(tctx, 0, []c.DirID{r.dir}, true))
	r.core.ShowNsfw(false)
	asks, err := svc.Asks()
	must(t, err)
	if len(asks) != 1 || asks[0].Name != "" || asks[0].Total != 3 {
		t.Errorf("the ask of a folder hidden since: %+v, want it counted without a name", asks)
	}
}

func TestAnImportIntoAHiddenFolderHasNoName(t *testing.T) {
	t.Parallel()
	r := newImportRig(t)
	out, err := r.core.Lib.DirByPath(tctx, r.root)
	must(t, err)
	must(t, r.svc.Plan(api.FolderImportOptions{From: r.from, Into: r.root}))
	ready := r.phase(t, api.FolderImportReady)
	if ready.Library == "" || ready.Plan == nil {
		t.Fatalf("shown: %+v", ready)
	}
	must(t, r.core.Lib.SetDirsNsfw(tctx, 0, []c.DirID{out.ID}, true))
	r.core.ShowNsfw(false)
	now, err := r.svc.State()
	must(t, err)
	if now.Library != "" || now.From != "" || now.IntoName != "" || now.Plan != nil || now.Phase != api.FolderImportReady {
		t.Errorf("hidden: %+v, want how far it is and no name", now)
	}
}

func TestTagMatchLeavesHiddenFilesOut(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	tags := r.tagService(t)
	r.examples(t)
	before, err := tags.FindImages(tctx, int64(r.tag), 4)
	must(t, err)
	best := c.FileID(before.Files[0].ID)
	markNsfw(t, tags.core, best)
	tags.core.ShowNsfw(false)
	got, err := tags.FindImages(tctx, int64(r.tag), 4)
	must(t, err)
	if len(got.Files) != 4 || got.Images != before.Images { // the images of the model's coverage, as the Queue counts them
		t.Fatalf("found %d of %d images", len(got.Files), got.Images)
	}
	for _, row := range got.Files {
		if row.ID == int64(best) {
			t.Error("the hidden file is found")
		}
	}
	all, err := tags.AnsweredFiles()
	must(t, err)
	tags.core.ShowNsfw(true)
	shown, err := tags.AnsweredFiles()
	must(t, err)
	if len(all) != len(shown) {
		t.Errorf("the taggers answered on: hidden %v, shown %v", all, shown)
	}
}

// The faces of hidden files leave every list of the People view, and a
// group no shown face is left of goes.
func TestHiddenFilesLeaveTheFaces(t *testing.T) {
	t.Parallel()
	v := newFaceView(t)
	markNsfw(t, v.r.core, v.one[0], v.ring[0][0], v.ring[1][0], v.ring[1][1])
	v.r.core.ShowNsfw(false)
	gone := conv.Set([]c.FileID{v.one[0], v.ring[0][0], v.ring[1][0], v.ring[1][1]})
	got := v.overview(t)
	if got.Faces != 5 || got.Photos != 5 || len(got.People) != 1 || got.People[0].Faces != 2 || len(got.Groups) != 1 || got.Groups[0].Faces != 2 {
		t.Errorf("the overview: %+v", got)
	}
	if f := got.People[0].Face; f != nil && gone[c.FileID(f.File.ID)] {
		t.Error("the person's face is a hidden one")
	}
	if rows, err := v.svc.People([]int64{int64(v.anna)}); err != nil || !reflect.DeepEqual(rows, got.People) {
		t.Errorf("the person's row read alone: %+v, %v; the overview's %+v", rows, err, got.People)
	}
	for what, set := range map[string]api.FaceSet{
		"anna": {Kind: api.FaceSetPerson, Tag: int64(v.anna)}, "the group": {Kind: api.FaceSetGroup, Group: got.Groups[0].Group},
		"the loose ones": {Kind: api.FaceSetLoose},
	} {
		for _, ref := range pageOf(t, v.svc, set) {
			if gone[c.FileID(ref.File)] {
				t.Errorf("%s lists a face of the hidden file %d", what, ref.File)
			}
		}
	}
	tags := NewTagService(v.r.core)
	if _, err := tags.FileFaces(int64(v.one[0])); reason(err) != api.ReasonNsfwHidden {
		t.Errorf("the faces of a hidden file: %v", err)
	}
	used, err := tags.FacesUsed(int64(v.anna), 0, 10)
	must(t, err)
	for _, f := range used.Faces {
		if gone[c.FileID(f.File.ID)] {
			t.Error("anna is recognised by a hidden face the window shows")
		}
	}
	if ms, err := NewLibraryService(v.r.core).PersonMatches([]int64{int64(v.one[0])}, "anna"); err != nil || len(ms) != 0 {
		t.Errorf("a person found in a hidden file: %+v, %v", ms, err)
	}
}

// A tag's picture cut from something hidden is not shown: the tag has its
// face or its icon, the copy is not served, and the file on disk is not
// held again. The app keeps the picture (ADR 0078, 0079).
func TestATagsPictureOfAHiddenFileIsNotShown(t *testing.T) {
	t.Parallel()
	core, _, gif, _ := animCore(t)
	tags, h := NewTagService(core), core.Routes(http.NotFoundHandler())
	horse, err := tags.Create(string(c.TagGeneral), "horse")
	must(t, err)
	must(t, tags.SetPicture(horse.ID, api.TagPictureCut{File: gif.ID, Box: aBox}))
	shows := picturesTag(t, tags, horse.ID)
	check := func(what string, want bool) {
		t.Helper()
		if got := picturesTag(t, tags, horse.ID).Picture != nil; got != want {
			t.Errorf("%s: the tag lists its picture: %v", what, got)
		}
		if got := fetch(h, pictureURL(shows)).Code == 200; got != want {
			t.Errorf("%s: the copy is served: %v", what, got)
		}
	}
	markNsfw(t, core, c.FileID(gif.ID))
	check("marked and shown", true)
	core.ShowNsfw(false)
	check("marked and hidden", false)
	tag, err := core.Lib.NsfwTag(tctx)
	must(t, err)
	must(t, core.Lib.TakeOff(tctx, 0, []c.FileID{c.FileID(gif.ID)}, tag))
	check("the mark taken off", true)
	file, err := core.Lib.Files(tctx, []c.FileID{c.FileID(gif.ID)})
	must(t, err)
	must(t, core.Lib.SetDirsNsfw(tctx, 0, []c.DirID{file[0].Dir}, true))
	check("its folder marked", false)
	path, err := core.Lib.Path(tctx, c.FileID(gif.ID))
	must(t, err)
	if _, err := core.holdPicture(tctx, path); reason(err) != api.ReasonNsfwHidden {
		t.Errorf("a hidden file is held: %v", err)
	}
	core.ShowNsfw(true)
	check("shown again", true)
}
