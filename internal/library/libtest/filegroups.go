package libtest

import (
	"errors"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The file groups (ADR 0083).

var groupTests = map[string]func(*testing.T, Store){
	"AFoundGroupFoldsIntoItsLead":        testAFoundGroupFoldsIntoItsLead,
	"FoundGroupsAreTheFoldersOnly":       testFoundGroupsAreTheFoldersOnly,
	"APartIsShownWithoutItsLead":         testAPartIsShownWithoutItsLead,
	"APartsNameFindsItsLead":             testAPartsNameFindsItsLead,
	"AQueryForThePartsShowsThem":         testAQueryForThePartsShowsThem,
	"UngroupedIsNotFoundAgain":           testUngroupedIsNotFoundAgain,
	"AGroupByHandWins":                   testAGroupByHandWins,
	"AGroupByHandTakesTheGroupsOfItsOwn": testAGroupByHandTakesTheGroupsOfItsOwn,
	"AGroupByHandIsOfOneFolder":          testAGroupByHandIsOfOneFolder,
	"GroupsAreUndone":                    testGroupsAreUndone,
	"AGroupIsUndoneWithoutItsLead":       testAGroupIsUndoneWithoutItsLead,
	"AGroupFollowsItsFiles":              testAGroupFollowsItsFiles,
	"ACompanionGoesWithItsFile":          testACompanionGoesWithItsFile,
	"ALeadByHandThatIsGoneHoldsNone":     testALeadByHandThatIsGoneHoldsNone,
	"ALeadByHandIsNoPart":                testALeadByHandIsNoPart,
	"AMovedGroupIsKept":                  testAMovedGroupIsKept,
	"AStepInAGroupHidesNoOther":          testAStepInAGroupHidesNoOther,
}

// foundGroup is a group of subtitles as a grouper finds it.
func foundGroup(lead string, parts ...string) c.FoundGroup {
	g := c.FoundGroup{Lead: lead}
	for _, n := range parts {
		g.Parts = append(g.Parts, c.FoundPart{Name: n, Role: c.PartSubtitle, Label: "en", FoundBy: "subtitles@1"})
	}
	return g
}

// film scans /lib/film.mp4, film.en.srt, film.cs.srt and notes.txt, the
// subtitles found with the film, and returns the folder and the files.
func film(t *testing.T, l Store) (c.DirID, []c.FileID) {
	t.Helper()
	markLibrary(t, l, "/lib")
	var ids []c.FileID
	for i, n := range []string{"film.mp4", "film.en.srt", "film.cs.srt", "notes.txt"} {
		ids = append(ids, scanOne(t, l, "/lib", n, int64(i+1), ""))
	}
	d, err := l.DirByPath(ctx, p("/lib"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetFoundGroups(ctx, d.ID, []c.FoundGroup{foundGroup("film.mp4", "film.en.srt", "film.cs.srt", "gone.srt"), foundGroup("no.mp4", "notes.txt")}))
	return d.ID, ids
}

var byName = []c.SortBy{{Key: c.SortName, Ascending: true}}

// shown is what a folded query of the folder lists.
func shown(t *testing.T, l Store, dir c.DirID) []c.FileID {
	t.Helper()
	return query(t, l, c.Query{Dirs: []c.DirID{dir}, FoldGroups: true, Order: byName})
}

func partsOf(t *testing.T, l Store, file c.FileID) (lead c.FileID, parts []c.FileID) {
	t.Helper()
	got, err := l.FileGroups(ctx, []c.FileID{file})
	testkit.Must(t, err)
	for _, part := range got[file].Parts {
		parts = append(parts, part.File)
	}
	return got[file].Lead, parts
}

func testAFoundGroupFoldsIntoItsLead(t *testing.T, l Store) {
	dir, f := film(t, l)
	testkit.Same(t, "folded", shown(t, l, dir), []c.FileID{f[0], f[3]})
	testkit.Same(t, "each file", query(t, l, c.Query{Dirs: []c.DirID{dir}, Order: byName}), []c.FileID{f[2], f[1], f[0], f[3]})
	if n, err := l.CountQuery(ctx, c.Query{FoldGroups: true}); err != nil || n != 2 {
		t.Errorf("counted %d, %v", n, err)
	}
	for fold, want := range map[bool]int{true: 2, false: 4} {
		if got, err := l.FileCounts(ctx, []c.DirID{dir}, false, fold, c.NsfwAll); err != nil || got[dir] != want {
			t.Errorf("the folder's count, fold %v: %v, %v", fold, got, err)
		}
	}
	got, err := l.FileGroups(ctx, f)
	testkit.Must(t, err)
	if len(got) != 3 || got[f[1]].Lead != f[0] || len(got[f[2]].Parts) != 2 {
		t.Fatalf("the groups: %+v", got)
	}
	want := c.GroupPart{File: f[2], Name: "film.cs.srt", Size: 3, Role: c.PartSubtitle, Label: "en", FoundBy: "subtitles@1"}
	if got[f[0]].Parts[0] != want {
		t.Errorf("the part: %+v, want %+v", got[f[0]].Parts[0], want)
	}
}

func testFoundGroupsAreTheFoldersOnly(t *testing.T, l Store) {
	dir, f := film(t, l)
	other := scanOne(t, l, "/lib/b", "film.mp4", 1, "")
	sub := scanOne(t, l, "/lib/b", "film.srt", 1, "")
	b, err := l.DirByPath(ctx, p("/lib/b"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetFoundGroups(ctx, b.ID, []c.FoundGroup{foundGroup("FILM.mp4", "Film.SRT")}))
	testkit.Must(t, l.SetFoundGroups(ctx, dir, []c.FoundGroup{foundGroup("film.mp4", "film.en.srt")}))
	testkit.Same(t, "one let go", shown(t, l, dir), []c.FileID{f[2], f[0], f[3]})
	testkit.Same(t, "the other folder", shown(t, l, b.ID), []c.FileID{other})
	if lead, _ := partsOf(t, l, sub); lead != other {
		t.Errorf("the other folder's lead is %d", lead)
	}
	told := listen(l)
	testkit.Must(t, l.SetFoundGroups(ctx, dir, []c.FoundGroup{foundGroup("film.mp4", "film.en.srt")}))
	if a := told.take(); a != 0 {
		t.Errorf("the same groups told %v", a)
	}
	testkit.Must(t, l.SetFoundGroups(ctx, dir, nil))
	testkit.Same(t, "none", shown(t, l, dir), []c.FileID{f[2], f[1], f[0], f[3]})
}

func testAPartIsShownWithoutItsLead(t *testing.T, l Store) {
	dir, f := film(t, l)
	testkit.Must(t, l.MarkDeleted(ctx, one(f[0]), t0))
	testkit.Same(t, "the lead deleted", shown(t, l, dir), []c.FileID{f[2], f[1], f[3]})
	if got, err := l.FileGroups(ctx, f); err != nil || len(got) != 0 {
		t.Errorf("groups without a lead: %+v, %v", got, err)
	}
	hidden := entry("film.mp4", 1, t0)
	hidden.Hidden = true
	testkit.Must(t, l.UpsertScan(ctx, p("/lib"), []c.ScanEntry{hidden}))
	testkit.Same(t, "the lead hidden", shown(t, l, dir), []c.FileID{f[2], f[1], f[3]})
	testkit.Same(t, "hidden files shown", query(t, l, c.Query{Dirs: []c.DirID{dir}, FoldGroups: true, ShowHidden: true, Order: byName}), []c.FileID{f[0], f[3]})
	testkit.Must(t, l.MarkMissing(ctx, one(f[1])))
	testkit.Same(t, "a part missing is listed as missing", query(t, l, c.Query{Missing: true, FoldGroups: true}), one(f[1]))
}

func testAPartsNameFindsItsLead(t *testing.T, l Store) {
	_, f := film(t, l)
	find := func(w c.SearchWord, fold bool) []c.FileID {
		return query(t, l, c.Query{Words: []c.SearchWord{w}, FoldGroups: fold, Order: byName})
	}
	testkit.Same(t, "folded", find(c.SearchWord{Text: "film.cs"}, true), one(f[0]))
	testkit.Same(t, "each file", find(c.SearchWord{Text: "film.cs"}, false), one(f[2]))
	testkit.Same(t, "negated", find(c.SearchWord{Text: "film.cs", Negated: true}, true), one(f[3]))
}

func testAQueryForThePartsShowsThem(t *testing.T, l Store) {
	_, f := film(t, l)
	testkit.Same(t, "by ending", query(t, l, c.Query{Exts: []string{"srt"}, FoldGroups: true, Order: byName}), []c.FileID{f[2], f[1]})
}

func testUngroupedIsNotFoundAgain(t *testing.T, l Store) {
	dir, f := film(t, l)
	again := []c.FoundGroup{foundGroup("film.mp4", "film.en.srt", "film.cs.srt")}
	testkit.Must(t, l.Ungroup(ctx, 0, one(f[1])))
	testkit.Must(t, l.SetFoundGroups(ctx, dir, again))
	testkit.Same(t, "one part taken out", shown(t, l, dir), []c.FileID{f[1], f[0], f[3]})
	testkit.Must(t, l.Ungroup(ctx, 0, one(f[0])))
	testkit.Must(t, l.SetFoundGroups(ctx, dir, again))
	testkit.Same(t, "the group ended", shown(t, l, dir), []c.FileID{f[2], f[1], f[0], f[3]})
	testkit.Must(t, l.Ungroup(ctx, 0, one(f[3]))) // in no group
}

func testAGroupByHandWins(t *testing.T, l Store) {
	dir, f := film(t, l)
	testkit.Must(t, l.GroupFiles(ctx, 0, f[3], one(f[1])))
	testkit.Must(t, l.SetFoundGroups(ctx, dir, []c.FoundGroup{foundGroup("film.mp4", "film.en.srt", "film.cs.srt")}))
	if lead, parts := partsOf(t, l, f[1]); lead != f[3] || len(parts) != 1 {
		t.Errorf("by hand: lead %d, parts %v", lead, parts)
	}
	if _, parts := partsOf(t, l, f[0]); len(parts) != 1 || parts[0] != f[2] {
		t.Errorf("the film keeps %v", parts)
	}
	testkit.Must(t, l.GroupFiles(ctx, 0, f[3], one(f[0])))
	testkit.Must(t, l.SetFoundGroups(ctx, dir, []c.FoundGroup{foundGroup("film.mp4", "film.en.srt", "film.cs.srt")}))
	if _, parts := partsOf(t, l, f[3]); len(parts) != 3 {
		t.Errorf("a found part of a part goes to the lead by hand: %v", parts)
	}
}

func testAGroupByHandTakesTheGroupsOfItsOwn(t *testing.T, l Store) {
	dir, f := film(t, l)
	testkit.Must(t, l.GroupFiles(ctx, 0, f[3], one(f[0])))
	testkit.Same(t, "shown", shown(t, l, dir), one(f[3]))
	got, err := l.FileGroups(ctx, one(f[3]))
	testkit.Must(t, err)
	if parts := got[f[3]].Parts; len(parts) != 3 || parts[0].Role != c.PartSubtitle || parts[2].Role != c.PartOther || parts[0].FoundBy != c.GroupedByOwner {
		t.Errorf("the parts: %+v", parts)
	}
	testkit.Must(t, l.GroupFiles(ctx, 0, f[0], one(f[3]))) // another of them shown
	testkit.Same(t, "the film shown", shown(t, l, dir), one(f[0]))
}

func testAGroupByHandIsOfOneFolder(t *testing.T, l Store) {
	_, f := film(t, l)
	far := scanOne(t, l, "/lib/b", "x.png", 1, "")
	for name, tc := range map[string]struct {
		files []c.FileID
		want  error
	}{
		"another folder": {one(far), c.ErrBadGroup},
		"itself alone":   {one(f[0]), c.ErrBadGroup},
		"not known":      {one(9999), c.ErrNoRow},
	} {
		if err := l.GroupFiles(ctx, 0, f[0], tc.files); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", name, err, tc.want)
		}
	}
	if _, parts := partsOf(t, l, f[0]); len(parts) != 2 {
		t.Errorf("a refusal changed the group: %v", parts)
	}
}

func testGroupsAreUndone(t *testing.T, l Store) {
	dir, f := film(t, l)
	before := shown(t, l, dir)
	for name, change := range map[string]func(c.StepID) error{
		"group":   func(s c.StepID) error { return l.GroupFiles(ctx, s, f[3], []c.FileID{f[0]}) },
		"ungroup": func(s c.StepID) error { return l.Ungroup(ctx, s, one(f[0])) },
	} {
		step, err := l.NewStep(ctx, c.StepInfo{Action: name})
		testkit.Must(t, err)
		testkit.Must(t, change(step))
		after := shown(t, l, dir)
		_, err = l.UndoStep(ctx, step)
		testkit.Must(t, err)
		testkit.Same(t, name+" undone", shown(t, l, dir), before)
		testkit.Must(t, l.SetFoundGroups(ctx, dir, []c.FoundGroup{foundGroup("film.mp4", "film.en.srt", "film.cs.srt")}))
		testkit.Same(t, name+" undone, found again", shown(t, l, dir), before)
		_, err = l.RedoStep(ctx, step)
		testkit.Must(t, err)
		testkit.Same(t, name+" redone", shown(t, l, dir), after)
		_, err = l.UndoStep(ctx, step)
		testkit.Must(t, err)
	}
}

// The row of the lead a part had before is gone: the undo takes the part
// out of its group, and puts it in none.
func testAGroupIsUndoneWithoutItsLead(t *testing.T, l Store) {
	dir, f := film(t, l)
	step, err := l.NewStep(ctx, c.StepInfo{Action: "group"})
	testkit.Must(t, err)
	testkit.Must(t, l.GroupFiles(ctx, step, f[3], []c.FileID{f[1]}))
	testkit.Must(t, l.MarkMissing(ctx, one(f[0])))
	_, err = l.RemoveMissing(ctx, one(f[0]))
	testkit.Must(t, err)
	_, err = l.UndoStep(ctx, step)
	testkit.Must(t, err)
	testkit.Same(t, "undone", shown(t, l, dir), []c.FileID{f[2], f[1], f[3]})
}

func testAGroupFollowsItsFiles(t *testing.T, l Store) {
	dir, f := film(t, l)
	sub, err := l.EnsureDir(ctx, p("/lib/b"))
	testkit.Must(t, err)
	testkit.Must(t, l.MoveFile(ctx, f[0], sub.ID, "film.mp4", c.KindVideo))
	testkit.Same(t, "the lead moved alone", shown(t, l, dir), []c.FileID{f[2], f[1], f[3]})
	testkit.Must(t, l.MoveFile(ctx, f[1], sub.ID, "film.en.srt", c.KindOther))
	testkit.Same(t, "a part followed", shown(t, l, sub.ID), one(f[0]))
	testkit.Must(t, l.MarkMissing(ctx, one(f[0])))
	_, err = l.RemoveMissing(ctx, one(f[0]))
	testkit.Must(t, err)
	testkit.Same(t, "the lead's row gone", shown(t, l, sub.ID), one(f[1]))
}

// rawPair is /lib/d.jpg with d.nef, and d.nef.xmp, found as the groupers
// find them: the sidecar under the raw.
func rawPair(t *testing.T, l Store) (c.DirID, []c.FileID, []c.FoundGroup) {
	t.Helper()
	markLibrary(t, l, "/lib")
	var ids []c.FileID
	for i, n := range []string{"d.jpg", "d.nef", "d.nef.xmp", "z.psd"} {
		ids = append(ids, scanOne(t, l, "/lib", n, int64(i+1), ""))
	}
	d, err := l.DirByPath(ctx, p("/lib"))
	testkit.Must(t, err)
	found := []c.FoundGroup{foundGroup("d.jpg", "d.nef"), foundGroup("d.nef", "d.nef.xmp")}
	testkit.Must(t, l.SetFoundGroups(ctx, d.ID, found))
	if _, parts := partsOf(t, l, ids[0]); len(parts) != 2 {
		t.Fatalf("the sidecar of the raw is not with the JPEG: %v", parts)
	}
	return d.ID, ids, found
}

// The sidecar of a raw never stays with the JPEG the raw was taken from:
// deleting the JPEG would take the raw's edits along.
func testACompanionGoesWithItsFile(t *testing.T, l Store) {
	dir, f, found := rawPair(t, l)
	lead := func(when string, want c.FileID) {
		t.Helper()
		if got, _ := partsOf(t, l, f[2]); got != want {
			t.Errorf("%s: the sidecar is with %d, want %d", when, got, want)
		}
	}
	step, err := l.NewStep(ctx, c.StepInfo{Action: "ungroup"})
	testkit.Must(t, err)
	testkit.Must(t, l.Ungroup(ctx, step, one(f[1])))
	lead("ungrouped", f[1])
	testkit.Must(t, l.SetFoundGroups(ctx, dir, found))
	lead("found again", f[1])
	_, err = l.UndoStep(ctx, step)
	testkit.Must(t, err)
	lead("undone", f[0])
	testkit.Must(t, l.GroupFiles(ctx, 0, f[3], one(f[1])))
	lead("the raw grouped by hand", f[3])
	testkit.Must(t, l.SetFoundGroups(ctx, dir, found))
	lead("by hand, found again", f[3])
	testkit.Must(t, l.Ungroup(ctx, 0, one(f[3])))
	testkit.Must(t, l.SetFoundGroups(ctx, dir, found))
	testkit.Same(t, "the whole group ended", query(t, l, c.Query{Dirs: []c.DirID{dir}, FoldGroups: true, Order: byName}), []c.FileID{f[0], f[2], f[3]})
}

func testALeadByHandThatIsGoneHoldsNone(t *testing.T, l Store) {
	dir, f := film(t, l)
	testkit.Must(t, l.GroupFiles(ctx, 0, f[3], one(f[0])))
	testkit.Must(t, l.Ungroup(ctx, 0, one(f[1])))
	testkit.Must(t, l.MarkMissing(ctx, one(f[3])))
	extra := scanOne(t, l, "/lib", "film.de.srt", 9, "")
	testkit.Must(t, l.SetFoundGroups(ctx, dir, []c.FoundGroup{foundGroup("film.mp4", "film.de.srt")}))
	if lead, _ := partsOf(t, l, extra); lead != f[0] {
		t.Errorf("a new part is with %d, not the film", lead)
	}
}

// A lead by hand whose part is in another folder for now is found as no
// part: its own part, back again, would be in a group in a group.
func testALeadByHandIsNoPart(t *testing.T, l Store) {
	dir, f := film(t, l)
	testkit.Must(t, l.GroupFiles(ctx, 0, f[1], one(f[3])))
	sub, err := l.EnsureDir(ctx, p("/lib/b"))
	testkit.Must(t, err)
	testkit.Must(t, l.MoveFile(ctx, f[3], sub.ID, "notes.txt", c.KindOther))
	testkit.Must(t, l.SetFoundGroups(ctx, dir, []c.FoundGroup{foundGroup("film.mp4", "film.en.srt", "film.cs.srt")}))
	testkit.Must(t, l.MoveFile(ctx, f[3], dir, "notes.txt", c.KindOther))
	if lead, _ := partsOf(t, l, f[3]); lead != f[1] {
		t.Errorf("back again, with %d", lead)
	}
	testkit.Same(t, "shown", shown(t, l, dir), []c.FileID{f[1], f[0]})
}

// A film and its subtitle moved outside the app, found as new files in
// another folder, then known for the ones that went, in either order.
func testAMovedGroupIsKept(t *testing.T, l Store) {
	_, f := film(t, l)
	testkit.Must(t, l.MarkMissing(ctx, f[:3]))
	var found []c.FileID
	for i, n := range []string{"film.mp4", "film.en.srt", "film.cs.srt"} {
		found = append(found, scanOne(t, l, "/lib/b", n, int64(i+1), ""))
	}
	b, err := l.DirByPath(ctx, p("/lib/b"))
	testkit.Must(t, err)
	testkit.Must(t, l.SetFoundGroups(ctx, b.ID, []c.FoundGroup{foundGroup("film.mp4", "film.en.srt", "film.cs.srt")}))
	for _, i := range []int{1, 0, 2} {
		testkit.Must(t, l.AttachFile(ctx, found[i], f[i]))
	}
	if _, parts := partsOf(t, l, f[0]); len(parts) != 2 {
		t.Errorf("the film keeps %v", parts)
	}
	testkit.Same(t, "shown", shown(t, l, b.ID), one(f[0]))
}

// The first step of a sequence folded into a group stands for no later
// one: the next has the tile.
func testAStepInAGroupHidesNoOther(t *testing.T, l Store) {
	markLibrary(t, l, "/lib")
	var f []c.FileID
	for i, n := range []string{"a.png", "b.png", "c.png", "z.psd"} {
		f = append(f, scanOne(t, l, "/lib", n, int64(i+1), ""))
	}
	makeSeq(t, l, "walk", steps(f[:3]...))
	both := c.Query{FoldGroups: true, FoldSequences: true, Order: byName}
	testkit.Same(t, "in no group", query(t, l, both), []c.FileID{f[0], f[3]})
	testkit.Must(t, l.GroupFiles(ctx, 0, f[3], one(f[0])))
	testkit.Same(t, "the first in a group", query(t, l, both), []c.FileID{f[1], f[3]})
	testkit.Must(t, l.GroupFiles(ctx, 0, f[1], []c.FileID{f[0], f[2]}))
	testkit.Same(t, "the second leads the others", query(t, l, both), []c.FileID{f[1], f[3]})
}
