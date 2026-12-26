package app

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/feature/outside"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The picture the owner gives a tag (ADR 0078, boards 230 and 231): the
// service's calls, the file on disk held while its square is placed, and
// the routes that serve both.

// The steps of a tag's picture.
const (
	stepTagPicture    = "tag.picture"
	stepTagPictureOff = "tag.pictureOff"
)

var (
	// tagPictureCut is the copy kept of the part cut.
	tagPictureCut = c.ThumbnailParams{Size: c.TagPictureSide, Quality: 85, Format: "webp"}
	// heldPictureLook is the picture of a file held the square is placed on.
	heldPictureLook = c.ThumbnailParams{Size: 1024, Quality: 80, Format: "webp"}
)

// pictureHolder holds the file chosen on disk while the dialog places its
// square: one at a time, the next takes the place of the last. Its path
// never reaches the UI.
type pictureHolder struct {
	mu   sync.Mutex
	last int64
	path string
	look []byte
}

// hold holds the file and gives its ID.
func (h *pictureHolder) hold(path string, look []byte) int64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.last++
	h.path, h.look = path, look
	return h.last
}

// get is the file held under the ID.
func (h *pictureHolder) get(id int64) (path string, look []byte, ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.path, h.look, id > 0 && id == h.last
}

// SetPicture gives the tag a picture cut from a file, as one step.
func (s *TagService) SetPicture(tag int64, cut api.TagPictureCut) error {
	ctx := s.core.Browse()
	t, err := s.core.knownTag(ctx, tag)
	if err != nil {
		return err
	}
	p, err := s.core.cutPicture(ctx, cut)
	if err != nil {
		return err
	}
	p.Tag = t.ID
	err = s.core.InStep(ctx, s.core.tagStep(ctx, stepTagPicture, 0, tagArg{api.ValueTag, t.ID}), func(step c.StepID) error {
		err := s.core.Lib.SetTagPicture(ctx, step, p)
		if errors.Is(err, c.ErrBadTagPicture) {
			return errTagPictureRefused()
		}
		return storeError(err, errFileUnknown()) // the tag is known
	})
	if err == nil {
		s.core.TagsChanged.Reset()
	}
	return err
}

// ClearPicture takes the owner's picture of the tag away, as one step whose
// label says whether its face shows again.
func (s *TagService) ClearPicture(tag int64) error {
	ctx := context.Background()
	t, err := s.core.knownTag(ctx, tag)
	if err != nil {
		return err
	}
	if _, err := s.core.Lib.TagPicture(ctx, t.ID); err != nil {
		if errors.Is(err, c.ErrNoRow) {
			return nil // it has none: no step
		}
		return tagError(err)
	}
	info := s.core.tagStep(ctx, stepTagPictureOff, 0, tagArg{api.ValueTag, t.ID})
	if used, err := s.FacesUsed(tag, 0, 1); err == nil && len(used.Faces) > 0 {
		info.Args["state"] = "face"
	}
	err = s.core.InStep(ctx, info, func(step c.StepID) error {
		return tagError(s.core.Lib.ClearTagPicture(ctx, step, t.ID))
	})
	if err == nil {
		s.core.TagsChanged.Reset()
	}
	return err
}

// ChoosePicture asks for a picture on disk and holds it. One outside the
// library is held only in a format searched with (base.Searched), as the
// dialog offers.
func (s *TagService) ChoosePicture(title, filter string) (api.HeldPicture, error) {
	path, err := s.core.ChooseFile(base.FileDialog{Title: title, Name: filter, Pattern: base.ImagePattern}, base.DialogImage)
	if err != nil || path == "" {
		return api.HeldPicture{}, err
	}
	ctx, path := s.core.Browse(), filepath.Clean(path)
	if f, ok := outside.InLibrary(ctx, s.core.Lib, path); ok {
		return api.HeldPicture{File: int64(f), Name: filepath.Base(path)}, nil
	}
	if !outside.Approved(path) {
		return api.HeldPicture{}, outside.ErrNotSearched()
	}
	return s.core.holdPicture(ctx, path)
}

// HoldPictureOf holds again the file on disk the tag's picture is from.
func (s *TagService) HoldPictureOf(tag int64) (api.HeldPicture, error) {
	ctx := s.core.Browse()
	p, err := s.core.Lib.TagPicture(ctx, c.TagID(tag))
	if err != nil {
		return api.HeldPicture{}, tagError(err)
	}
	if p.From != c.TagPictureDisk {
		return api.HeldPicture{}, errTagPictureRefused()
	}
	if _, err := s.core.Files.Stat(ctx, p.Path); err != nil {
		return api.HeldPicture{}, errTagPictureGone(p.Path)
	}
	return s.core.holdPicture(ctx, p.Path)
}

// holdPicture has the worker draw the file at path small and holds it. One
// that is hidden is refused.
func (k *Core) holdPicture(ctx context.Context, path string) (api.HeldPicture, error) {
	if k.HidesPath(ctx, path) {
		return api.HeldPicture{}, apierr.NsfwHidden("")
	}
	if k.Thumbs == nil {
		return api.HeldPicture{}, errNotBuilt()
	}
	res, err := k.Thumbs.Once(ctx, 0, path, heldPictureLook)
	if err != nil {
		return api.HeldPicture{}, outside.ReadError(err)
	}
	id := k.heldPicture.hold(path, res.Data)
	return api.HeldPicture{ID: id, Name: filepath.Base(path), Width: res.Width, Height: res.Height}, nil
}

// cutPicture has the worker cut the part of the file, from the file itself
// rather than its thumbnail, and gives the picture to store.
func (k *Core) cutPicture(ctx context.Context, cut api.TagPictureCut) (c.TagPicture, error) {
	p := c.TagPicture{Box: c.FaceBox(cut.Box)}
	if (cut.File > 0) == (cut.Held > 0) || !p.Box.Valid() {
		return p, errTagPictureRefused()
	}
	if k.Thumbs == nil {
		return p, errNotBuilt()
	}
	var path string
	if cut.Held > 0 {
		held, _, ok := k.heldPicture.get(cut.Held)
		if !ok {
			return p, errTagPictureNotHeld()
		}
		p.From, p.Path, path = c.TagPictureDisk, held, held
	} else {
		f, err := k.File(ctx, c.FileID(cut.File))
		if err != nil {
			return p, err
		}
		if path, err = k.Lib.Path(ctx, f.ID); err != nil {
			return p, storeError(err, errFileUnknown())
		}
		p.From, p.File, p.Turn = c.TagPictureLibrary, f.ID, f.Turn
	}
	params := tagPictureCut
	params.Cut = &c.PictureCut{X: p.Box.X, Y: p.Box.Y, W: p.Box.W, H: p.Box.H, Turn: p.Turn}
	res, err := k.Thumbs.Once(ctx, p.File, path, params)
	if err != nil {
		return p, outside.ReadError(err)
	}
	p.Cut = res.Data
	return p, nil
}

// withPictures gives the tags the owner's pictures.
func (k *Core) withPictures(ctx context.Context, tags []api.Tag) error {
	list, err := k.Lib.TagPictures(ctx)
	if err != nil || len(list) == 0 {
		return err
	}
	files, err := k.Lib.Files(ctx, conv.Map(list, func(p c.TagPicture) c.FileID { return p.File }))
	if err != nil {
		return err
	}
	there := map[c.FileID]bool{0: true} // a file on disk is looked for when it is wanted
	for _, f := range files {
		there[f.ID] = !f.Missing && f.DeletedAt.IsZero()
	}
	if list, err = k.shownPictures(ctx, list); err != nil {
		return err
	}
	byTag := map[int64]*api.TagPicture{}
	for _, p := range list {
		byTag[int64(p.Tag)] = &api.TagPicture{
			Version: pictureVersion(p), File: int64(p.File), Gone: !there[p.File], Box: api.FaceBox(p.Box),
		}
	}
	for i := range tags {
		tags[i].Picture = byTag[tags[i].ID]
	}
	return nil
}

// shownPictures are the pictures not cut from something hidden now: such a
// tag shows its face or its icon, and the app keeps the picture (ADR 0079).
func (k *Core) shownPictures(ctx context.Context, list []c.TagPicture) ([]c.TagPicture, error) {
	list, err := base.ShownOf(ctx, k.Base, list, func(p c.TagPicture) c.FileID { return p.File })
	if err != nil {
		return nil, err
	}
	hidden := k.HiddenPaths(ctx, conv.Map(list, func(p c.TagPicture) string { return p.Path })...)
	return slices.DeleteFunc(slices.Clone(list), func(p c.TagPicture) bool { return hidden[p.Path] }), nil
}

// pictureVersion names the copy of a tag's picture: when it was set. As a
// text, since the UI's numbers do not hold it.
func pictureVersion(p c.TagPicture) string { return strconv.FormatInt(p.SetAt.UnixNano(), 36) }

// serveTagPicture answers /tagpicture/<tag id>?v=<version>: the copy of the
// owner's picture, from the library's file.
func (k *Core) serveTagPicture(w http.ResponseWriter, r *http.Request) {
	tag, ok := routeNumber(w, r, api.RouteTagPicture)
	if !ok {
		return
	}
	p, err := k.Lib.TagPicture(r.Context(), c.TagID(tag))
	if err == nil {
		shown, hidesErr := k.shownPictures(r.Context(), []c.TagPicture{p})
		if err = hidesErr; len(shown) == 0 {
			err = c.ErrNoRow
		}
	}
	if err != nil {
		http.NotFound(w, r)
		return
	}
	writePicture(w, r, "image/webp", pictureVersion(p), p.Cut)
}

// serveHeldPicture answers /heldpicture/<id>: the file on disk held, small.
func (k *Core) serveHeldPicture(w http.ResponseWriter, r *http.Request) {
	id, ok := routeNumber(w, r, api.RouteHeldPicture)
	if !ok {
		return
	}
	path, look, ok := k.heldPicture.get(id)
	if !ok || k.HidesPath(r.Context(), path) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(look)
}

// routeNumber is the number a byte route names: /<prefix>/<number>. It has
// answered the request itself when ok is false.
func routeNumber(w http.ResponseWriter, r *http.Request, prefix string) (n int64, ok bool) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return 0, false
	}
	n, err := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, prefix), 10, 64)
	if err != nil || n <= 0 {
		http.Error(w, "bad id", http.StatusBadRequest)
		return 0, false
	}
	return n, true
}

func errTagPictureRefused() error {
	return fail(api.APIInvalid, api.ReasonTagPictureRefused, "A tag's picture is cut from one file, by a box in it", nil)
}

func errTagPictureGone(path string) error {
	return fail(api.APINotFound, api.ReasonTagPictureGone, "The file the picture is from is no longer there",
		map[string]string{"name": filepath.Base(path)})
}

func errTagPictureNotHeld() error {
	return fail(api.APINotFound, api.ReasonTagPictureNotHeld, "The file chosen is no longer held", nil)
}
