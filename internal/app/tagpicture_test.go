package app

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/feature/undo"

	c "reflib/internal/contracts"
)

var aBox = api.FaceBox{X: 0.25, Y: 0.1, W: 0.5, H: 0.4}

// picturesTag is the tag as the tag manager lists it.
func picturesTag(t *testing.T, tags *TagService, id int64) api.Tag {
	t.Helper()
	list, err := tags.Managed()
	must(t, err)
	i := slices.IndexFunc(list, func(x api.Tag) bool { return x.ID == id })
	if i < 0 {
		t.Fatalf("tag %d is not listed", id)
	}
	return list[i]
}

func pictureURL(tag api.Tag) string {
	return api.RouteTagPicture + strconv.FormatInt(tag.ID, 10) + "?v=" + tag.Picture.Version
}

func TestATagsPictureIsCutFromTheFileAndServedByItsVersion(t *testing.T) {
	t.Parallel()
	core, maker, gif, _ := animCore(t)
	tags, h := NewTagService(core), core.Routes(http.NotFoundHandler())
	horse, err := tags.Create(string(c.TagGeneral), "horse")
	must(t, err)
	if horse.Picture != nil {
		t.Errorf("a new tag has a picture: %+v", horse.Picture)
	}
	must(t, core.Lib.SetTurn(tctx, c.FileID(gif.ID), 1))
	must(t, tags.SetPicture(horse.ID, api.TagPictureCut{File: gif.ID, Box: aBox}))

	p, _ := maker.Last.Load().(c.ThumbnailParams)
	if p.Cut == nil || *p.Cut != (c.PictureCut{X: 0.25, Y: 0.1, W: 0.5, H: 0.4, Turn: 1}) || p.Size != c.TagPictureSide || !strings.HasSuffix(p.Path, "animated.gif") {
		t.Errorf("the worker was asked for %+v, cut %+v", p, p.Cut)
	}
	horse = picturesTag(t, tags, horse.ID)
	if horse.Picture == nil || horse.Picture.File != gif.ID || horse.Picture.Gone || horse.Picture.Box != aBox {
		t.Fatalf("the tag's picture: %+v", horse.Picture)
	}
	got := fetch(h, pictureURL(horse))
	if got.Code != 200 || got.Header().Get("Content-Type") != "image/webp" || !strings.Contains(got.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("the route: %d %v", got.Code, got.Header())
	}

	must(t, core.Lib.MarkMissing(tctx, []c.FileID{c.FileID(gif.ID)}))
	if horse = picturesTag(t, tags, horse.ID); horse.Picture == nil || !horse.Picture.Gone {
		t.Errorf("with the file gone: %+v", horse.Picture)
	}
	if got := fetch(h, pictureURL(horse)); got.Code != 200 {
		t.Errorf("the copy with the file gone: %d", got.Code)
	}

	undoing := undo.NewUndoService(core.Undoing)
	must(t, tags.ClearPicture(horse.ID))
	must(t, tags.ClearPicture(horse.ID)) // none is no step
	_, err = undoing.Undo()
	must(t, err)
	if horse = picturesTag(t, tags, horse.ID); horse.Picture == nil {
		t.Error("undo did not bring the picture back")
	}
	_, err = undoing.Undo()
	must(t, err)
	if horse = picturesTag(t, tags, horse.ID); horse.Picture != nil {
		t.Error("a second undo left the picture")
	}
}

func TestATagsPictureFromAFileOnDiskIsOnlyRead(t *testing.T) {
	t.Parallel()
	core, _, _, _ := animCore(t)
	tags, h := NewTagService(core), core.Routes(http.NotFoundHandler())
	horse, err := tags.Create(string(c.TagGeneral), "horse")
	must(t, err)
	path := filepath.Join(t.TempDir(), "helmet.png")
	must(t, os.WriteFile(path, []byte("helmet"), 0o644))
	choose := path
	core.PickFile = func(base.FileDialog) (string, error) { return choose, nil }

	held, err := tags.ChoosePicture("Choose a picture", "Images")
	must(t, err)
	if held.ID == 0 || held.File != 0 || held.Name != "helmet.png" || held.Width != 4 || held.Height != 3 {
		t.Fatalf("held: %+v", held)
	}
	if got := fetch(h, api.RouteHeldPicture+strconv.FormatInt(held.ID, 10)); got.Code != 200 {
		t.Errorf("the held file's route: %d", got.Code)
	}
	must(t, tags.SetPicture(horse.ID, api.TagPictureCut{Held: held.ID, Box: aBox}))
	if p := picturesTag(t, tags, horse.ID).Picture; p == nil || p.File != 0 || p.Gone {
		t.Errorf("the tag's picture: %+v", p)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != "helmet" {
		t.Errorf("the file on disk: %q, %v", b, err)
	}

	again, err := tags.HoldPictureOf(horse.ID)
	must(t, err)
	wantReason(t, "a file no longer held", tags.SetPicture(horse.ID, api.TagPictureCut{Held: held.ID, Box: aBox}), api.ReasonTagPictureNotHeld)
	must(t, tags.SetPicture(horse.ID, api.TagPictureCut{Held: again.ID, Box: aBox}))
	must(t, os.Rename(path, path+".away"))
	_, err = tags.HoldPictureOf(horse.ID)
	wantReason(t, "the file moved away", err, api.ReasonTagPictureGone)

	choose = ""
	if held, err := tags.ChoosePicture("", ""); err != nil || held != (api.HeldPicture{}) {
		t.Errorf("cancelled: %+v, %v", held, err)
	}
}

func TestATagsPictureOnDiskIsOnlyOfAFormatSearchedWith(t *testing.T) {
	t.Parallel()
	core, _, _, _ := animCore(t)
	tags := NewTagService(core)
	for _, name := range []string{"scan.BMP", "study.psd", "painting.kra", "photo.heic"} {
		path := filepath.Join(t.TempDir(), name)
		must(t, os.WriteFile(path, []byte("picture"), 0o644))
		core.PickFile = func(base.FileDialog) (string, error) { return path, nil } // "All files" in the dialog
		_, err := tags.ChoosePicture("", "")
		wantReason(t, name, err, api.ReasonNotSearched)
	}
}

func TestATagsPictureIsRefusedWithoutOneFileOrABoxInIt(t *testing.T) {
	t.Parallel()
	core, _, gif, _ := animCore(t)
	tags := NewTagService(core)
	horse, err := tags.Create(string(c.TagGeneral), "horse")
	must(t, err)
	for what, cut := range map[string]api.TagPictureCut{
		"no file":      {Box: aBox},
		"both":         {File: gif.ID, Held: 1, Box: aBox},
		"no box":       {File: gif.ID},
		"past an edge": {File: gif.ID, Box: api.FaceBox{X: 0.9, Y: 0, W: 0.5, H: 0.5}},
	} {
		wantReason(t, what, tags.SetPicture(horse.ID, cut), api.ReasonTagPictureRefused)
	}
	wantReason(t, "an unknown file", tags.SetPicture(horse.ID, api.TagPictureCut{File: 9999, Box: aBox}), api.ReasonFileUnknown)
	wantReason(t, "an unknown tag", tags.SetPicture(9999, api.TagPictureCut{File: gif.ID, Box: aBox}), api.ReasonTagUnknown)
}
