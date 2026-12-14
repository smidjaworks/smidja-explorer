package libtest

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The pictures the owner gave tags (ADR 0078, boards 230 and 231).
var tagPictureTests = map[string]func(*testing.T, Store){
	"ATagsPictureIsKeptWithWhereItWasCut":    testATagsPictureIsKeptWithWhereItWasCut,
	"ATagsPictureOutlivesItsFile":            testATagsPictureOutlivesItsFile,
	"ATagsPictureFollowsMergesAndDeletes":    testATagsPictureFollowsMergesAndDeletes,
	"SettingATagsPictureIsAStepOfUndo":       testSettingATagsPictureIsAStepOfUndo,
	"PruneKeepsTheFileOfATagsPicture":        testPruneKeepsTheFileOfATagsPicture,
	"WhatIsNoPictureOfATagIsNotStored":       testWhatIsNoPictureOfATagIsNotStored,
	"UndoOfATagsPictureWithItsFileGoneWorks": testUndoOfATagsPictureWithItsFileGoneWorks,
}

// aCut is the part of a picture cut for a tag.
var aCut = c.FaceBox{X: 0.25, Y: 0.1, W: 0.5, H: 0.4}

// cutFrom is a picture of a tag cut from a file of the library.
func cutFrom(tag c.TagID, file c.FileID, cut string) c.TagPicture {
	return c.TagPicture{Tag: tag, From: c.TagPictureLibrary, File: file, Box: aCut, Cut: []byte(cut)}
}

// tagPictures are the pictures of every tag, each read whole; the list
// must say the same but for the copies.
func tagPictures(t *testing.T, l Store) []c.TagPicture {
	t.Helper()
	list, err := l.TagPictures(ctx)
	testkit.Must(t, err)
	out := make([]c.TagPicture, 0, len(list))
	for _, p := range list {
		if p.Cut != nil {
			t.Errorf("the list gives the copy of tag %d", p.Tag)
		}
		whole, err := l.TagPicture(ctx, p.Tag)
		testkit.Must(t, err)
		p.Cut = whole.Cut
		if !reflect.DeepEqual(p, whole) {
			t.Errorf("the list says %+v and the picture %+v", p, whole)
		}
		out = append(out, whole)
	}
	return out
}

func samePictures(t *testing.T, what string, l Store, want ...c.TagPicture) {
	t.Helper()
	got := tagPictures(t, l)
	for i := range got {
		got[i].SetAt = got[i].SetAt.UTC()
	}
	if len(got) != len(want) || (len(want) > 0 && !reflect.DeepEqual(got, want)) {
		t.Errorf("%s:\n got %+v\nwant %+v", what, got, want)
	}
}

// at is the picture set at the moment.
func at(p c.TagPicture, when time.Time) c.TagPicture {
	p.SetAt = when.UTC()
	return p
}

func testATagsPictureIsKeptWithWhereItWasCut(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { return now })
	a, b, _ := fill(t, l)
	tags := makeTags(t, l, "horse", "armor")
	horse, armor := tags[0], tags[1]
	if _, err := l.TagPicture(ctx, horse); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a tag without a picture: %v; want ErrNoRow", err)
	}
	samePictures(t, "at first", l)

	fine := cutFrom(horse, a, "horse's head")
	fine.Box = c.FaceBox{X: 0.12345678, Y: 0.5, W: 0.25, H: 0.3000004}
	fine.Turn = 5
	testkit.Must(t, l.SetTagPicture(ctx, 0, fine))
	disk := c.TagPicture{Tag: armor, From: c.TagPictureDisk, Path: p("/else/helmet.png"), Box: aCut, Cut: []byte{0, 255, 1}}
	testkit.Must(t, l.SetTagPicture(ctx, 0, disk))
	fine.Box, fine.Turn = c.FaceBox{X: 0.123457, Y: 0.5, W: 0.25, H: 0.3}, 1
	samePictures(t, "set", l, at(fine, t0), at(disk, t0))

	now = t0.Add(time.Minute)
	other := cutFrom(horse, b, "another horse")
	testkit.Must(t, l.SetTagPicture(ctx, 0, other))
	samePictures(t, "a second replaces the first", l, at(other, now), at(disk, t0))

	testkit.Must(t, l.ClearTagPicture(ctx, 0, horse))
	testkit.Must(t, l.ClearTagPicture(ctx, 0, horse)) // none is no error
	samePictures(t, "cleared", l, at(disk, t0))
}

func testATagsPictureOutlivesItsFile(t *testing.T, l Store) {
	l.SetClock(func() time.Time { return t0 })
	a, b, cc := fill(t, l)
	tags := makeTags(t, l, "horse", "armor")
	testkit.Must(t, l.SetTagPicture(ctx, 0, cutFrom(tags[0], a, "horse")))
	testkit.Must(t, l.SetTagPicture(ctx, 0, cutFrom(tags[1], b, "armor")))
	testkit.Must(t, l.MergeDuplicate(ctx, 0, a, cc)) // a is a copy of cc, removed
	samePictures(t, "the file's copy kept is named", l, at(cutFrom(tags[0], cc, "horse"), t0), at(cutFrom(tags[1], b, "armor"), t0))

	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{b}, t0))
	_, err := l.PurgeDeleted(ctx, t0.Add(time.Hour))
	testkit.Must(t, err)
	if files, err := l.Files(ctx, []c.FileID{b}); err != nil || len(files) != 0 {
		t.Fatalf("the purged file: %v, %v", files, err)
	}
	samePictures(t, "with the file's row gone", l, at(cutFrom(tags[0], cc, "horse"), t0), at(cutFrom(tags[1], b, "armor"), t0))
}

func testATagsPictureFollowsMergesAndDeletes(t *testing.T, l Store) {
	l.SetClock(func() time.Time { return t0 })
	a, b, _ := fill(t, l)
	tags := makeTags(t, l, "horses", "horse", "armour", "armor", "gone")
	horses, horse, armour, armor, gone := tags[0], tags[1], tags[2], tags[3], tags[4]
	testkit.Must(t, l.SetTagPicture(ctx, 0, cutFrom(horses, a, "horses")))
	testkit.Must(t, l.SetTagPicture(ctx, 0, cutFrom(armour, a, "armour")))
	testkit.Must(t, l.SetTagPicture(ctx, 0, cutFrom(armor, b, "armor")))
	testkit.Must(t, l.SetTagPicture(ctx, 0, cutFrom(gone, b, "gone")))
	testkit.Must(t, l.MergeTags(ctx, 0, horses, horse))
	testkit.Must(t, l.MergeTags(ctx, 0, armour, armor))
	testkit.Must(t, l.DeleteTag(ctx, 0, gone))
	samePictures(t, "the kept tag keeps its own, or takes the other's", l,
		at(cutFrom(horse, a, "horses"), t0), at(cutFrom(armor, b, "armor"), t0))
}

func testSettingATagsPictureIsAStepOfUndo(t *testing.T, l Store) {
	f := undoSetUp(t, l)
	a, b := f.files[0], f.files[1]
	set := func(p c.TagPicture) func(c.StepID) error {
		return func(s c.StepID) error { return l.SetTagPicture(ctx, s, p) }
	}
	steps := []struct {
		action string
		change func(step c.StepID) error
	}{
		{"tag.picture", set(cutFrom(f.x, a, "first"))},
		{"tag.picture", set(cutFrom(f.x, b, "second"))},
		{"tag.picture", set(c.TagPicture{Tag: f.y, From: c.TagPictureDisk, Path: p("/else/a b.png"), Box: aCut, Cut: []byte{0, 1, 2, 255}})},
		{"tag.pictureOff", func(s c.StepID) error { return l.ClearTagPicture(ctx, s, f.x) }},
		{"tag.merge", func(s c.StepID) error { return l.MergeTags(ctx, s, f.y, f.x) }},
		{"tag.delete", func(s c.StepID) error { return l.DeleteTag(ctx, s, f.x) }},
	}
	for _, st := range steps {
		roundTrip(t, l, f.files, st.action, st.change)
	}
}

func testUndoOfATagsPictureWithItsFileGoneWorks(t *testing.T, l Store) {
	l.SetClock(func() time.Time { return t0 })
	a, b, _ := fill(t, l)
	horse := makeTags(t, l, "horse")[0]
	testkit.Must(t, l.SetTagPicture(ctx, 0, cutFrom(horse, a, "first")))
	step := newStep(t, l, "tag.picture")
	testkit.Must(t, l.SetTagPicture(ctx, step, cutFrom(horse, b, "second")))
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{a, b}, t0))
	_, err := l.PurgeDeleted(ctx, t0.Add(time.Hour))
	testkit.Must(t, err)
	res, err := l.UndoStep(ctx, step)
	testkit.Must(t, err)
	if res.State != c.StepUndone {
		t.Fatalf("undone with the files gone: %+v", res)
	}
	samePictures(t, "the first picture is back", l, at(cutFrom(horse, a, "first"), t0))
}

// A folder outside the library, visited long ago, is kept for the file a
// tag's picture was cut from: "Open the file it is from" still finds it.
func testPruneKeepsTheFileOfATagsPicture(t *testing.T, l Store) {
	kept := scanOne(t, l, "/away/kept", "a.png", 1, "")
	scanOne(t, l, "/away/dropped", "b.png", 2, "")
	horse := makeTags(t, l, "horse")[0]
	testkit.Must(t, l.SetTagPicture(ctx, 0, cutFrom(horse, kept, "horse")))
	removed, err := l.PruneVisited(ctx, time.Now().AddDate(100, 0, 0), nil)
	testkit.Must(t, err)
	if len(removed) != 1 || removed[0] == kept {
		t.Errorf("removed %v; want the other file alone, not %d", removed, kept)
	}
}

func testWhatIsNoPictureOfATagIsNotStored(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	horse := makeTags(t, l, "horse")[0]
	good := cutFrom(horse, a, "horse")
	for what, change := range map[string]func(*c.TagPicture){
		"no source":           func(p *c.TagPicture) { p.From = "" },
		"no file":             func(p *c.TagPicture) { p.File = 0 },
		"a file and a path":   func(p *c.TagPicture) { p.Path = "C:\\a.png" },
		"disk without a path": func(p *c.TagPicture) { p.From, p.File = c.TagPictureDisk, 0 },
		"a box past the edge": func(p *c.TagPicture) { p.Box.X = 0.9 },
		"no copy":             func(p *c.TagPicture) { p.Cut = nil },
		"a copy too large":    func(p *c.TagPicture) { p.Cut = make([]byte, c.MaxTagPicture+1) },
	} {
		bad := good
		change(&bad)
		if err := l.SetTagPicture(ctx, 0, bad); !errors.Is(err, c.ErrBadTagPicture) {
			t.Errorf("%s: %v; want ErrBadTagPicture", what, err)
		}
	}
	for _, unknown := range []c.TagPicture{cutFrom(999, a, "x"), cutFrom(horse, 999, "x")} {
		if err := l.SetTagPicture(ctx, 0, unknown); !errors.Is(err, c.ErrNoRow) {
			t.Errorf("an unknown tag or file: %v; want ErrNoRow", err)
		}
	}
	samePictures(t, "a refused picture wrote", l)
}
