package outside

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/conv"
	"reflib/internal/formats"

	c "reflib/internal/contracts"
)

// Search with an image from outside the library (ADR 0055 point 3, board
// 72). An image dropped, pasted or chosen is held here, in memory only,
// until its tab is closed: what it is, then, once the worker has read it,
// a small picture of it and its vectors. Nothing of it goes into
// library.db, thumbs.db or vectors.db, and nothing leaves the machine
// (ADR 0016). A dropped file the library has is searched by its stored
// vector.

// MakeThumbnail makes a small picture of an image: the thumbnails' maker.
type MakeThumbnail = func(ctx context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error)

// Outside holds the outside images being searched with. The zero value is
// not usable; NewOutside makes it.
type Outside struct {
	*base.Base
	// Embedder is the model in the image embedder's role, whichever it is
	// (the classifier's); the assembly sets it, nil is none.
	Embedder func() (c.Embedder, bool)
	// Maker is the thumbnails' maker as it is now, nil without one (the
	// thumbnail work's); the assembly sets it, nil makes no pictures.
	Maker func() MakeThumbnail
	// NameError is the error for a name the system does not allow (the
	// browse's); the assembly sets it, nil allows every name.
	NameError func(name string) error

	emit event.Emit
	now  func() time.Time

	mu   sync.Mutex
	last int64
	held map[int64]*outsideEntry
}

// outsideEntry is one image held, or several searched together.
type outsideEntry struct {
	img   api.OutsideImage
	files []c.FileID // those the library has
	paths []string   // those it has not, read where they are
	png   []byte     // a pasted image, which has no file: written for the worker, and by Save

	read   sync.Mutex  // one reading at a time
	model  string      // the embedder that read it
	vecs   [][]float32 // every view of every image, once read
	pics   [][]byte    // small pictures of the outside images, once read
	failed error       // why it could not be read; it is not read again
}

// NewOutside makes the holder of the outside images over b; emit sends the
// drop's event.
func NewOutside(b *base.Base, emit event.Emit) *Outside {
	return &Outside{Base: b, emit: emit, now: time.Now, held: map[int64]*outsideEntry{}}
}

func errNoPicture() error {
	return apierr.New(api.APIInvalid, api.ReasonNoPicture, "The clipboard holds no picture", nil)
}

func errNotImage() error {
	return apierr.New(api.APIInvalid, api.ReasonNotImage, "Only an image can be searched with", nil)
}

// ErrNotSearched refuses a picture from outside the library of a format not
// approved (base.Searched): the search with a picture, and a tag's picture.
func ErrNotSearched() error {
	return apierr.New(api.APIInvalid, api.ReasonNotSearched, "This format cannot be searched with", nil)
}

// Approved says whether a file outside the library at path is of a format
// searched with (base.Searched).
func Approved(path string) bool { return slices.Contains(base.Searched, c.FileExt(path)) }

func errTooMany(count int) error {
	return apierr.New(api.APIInvalid, api.ReasonTooMany, "Too many images to search with together",
		map[string]string{api.ValueCount: strconv.Itoa(count), "most": strconv.Itoa(api.OutsideMost)})
}

func errCannotRead() error {
	return apierr.New(api.APIInvalid, api.ReasonCannotRead, "The image could not be read", nil)
}

func errOutsideGone() error {
	return apierr.New(api.APINotFound, api.ReasonOutsideGone, "The image is no longer held", nil)
}

// ready is "" when an outside image can be searched with, else the reason.
func (o *Outside) ready() string {
	if _, ok := o.embedder(); !ok || o.Vectors == nil || o.Held == nil {
		return api.ReasonNoEmbedder
	}
	return ""
}

// embedder is the model in the image embedder's role, whichever it is.
func (o *Outside) embedder() (c.Embedder, bool) {
	if o.Embedder == nil {
		return nil, false
	}
	return o.Embedder()
}

// hold keeps an entry under a new ID and says what it is.
func (o *Outside) hold(e *outsideEntry, origin string) api.OutsideImage {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.last++
	e.img.ID, e.img.Origin, e.img.AtMs = o.last, origin, base.Ms(o.now())
	e.img.Count, e.img.Outside = len(e.files)+len(e.paths), len(e.paths)
	if e.png != nil {
		e.img.Count, e.img.Outside = 1, 1
	}
	e.img.Files = conv.Map(e.files, func(f c.FileID) int64 { return int64(f) })
	e.img.Savable = e.img.Outside == 1 && e.img.Count == 1
	o.held[e.img.ID] = e
	return e.img
}

// entry is the entry held under id.
func (o *Outside) entry(id int64) (*outsideEntry, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	e, ok := o.held[id]
	if !ok {
		return nil, errOutsideGone()
	}
	return e, nil
}

// forget lets an entry go.
func (o *Outside) forget(id int64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.held, id)
}

// pasted holds the picture on the clipboard.
func (o *Outside) pasted() (api.OutsideImage, error) {
	png, err := o.Plat.ClipboardImage()
	if err != nil {
		logger.Warn("reading the clipboard", "err", err)
		return api.OutsideImage{}, errNoPicture()
	}
	if len(png) == 0 {
		return api.OutsideImage{}, errNoPicture()
	}
	if reason := o.ready(); reason != "" {
		return api.OutsideImage{}, apierr.EmbedderNotInUse()
	}
	return o.hold(&outsideEntry{png: png}, api.OutsidePasted), nil
}

// fromPaths holds files from the disk: images only, at most OutsideMost.
func (o *Outside) fromPaths(ctx context.Context, paths []string, origin string) (api.OutsideImage, error) {
	var clean []string
	for _, p := range paths {
		if !filepath.IsAbs(p) {
			continue
		}
		if formats.App().KindOf(p) != c.KindImage {
			return api.OutsideImage{}, errNotImage()
		}
		clean = append(clean, filepath.Clean(p))
	}
	switch {
	case len(clean) == 0:
		return api.OutsideImage{}, errNotImage()
	case len(clean) > api.OutsideMost:
		return api.OutsideImage{}, errTooMany(len(clean))
	case o.ready() != "":
		return api.OutsideImage{}, apierr.EmbedderNotInUse()
	}
	e := &outsideEntry{}
	for _, p := range clean {
		if f, ok := o.inLibrary(ctx, p); ok && !o.HidesFile(ctx, f) {
			e.files = append(e.files, f)
		} else if !Approved(p) {
			return api.OutsideImage{}, ErrNotSearched()
		} else {
			e.paths = append(e.paths, p)
		}
	}
	if len(clean) == 1 {
		e.img.Name, e.img.From = filepath.Base(clean[0]), filepath.Dir(clean[0])
	}
	return o.hold(e, origin), nil
}

// inLibrary is the library's file at path, when a library folder holds it.
func (o *Outside) inLibrary(ctx context.Context, path string) (c.FileID, bool) {
	return InLibrary(ctx, o.Lib, path)
}

// InLibrary is the library's file at path, when a library folder holds it:
// a file chosen on disk that is one of the library's is taken as that.
func InLibrary(ctx context.Context, lib c.FileStore, path string) (c.FileID, bool) {
	d, err := lib.DirByPath(ctx, filepath.Dir(path))
	if err != nil || !d.Library {
		return 0, false
	}
	names, err := lib.FileNames(ctx, d.ID)
	if err != nil {
		return 0, false
	}
	base := filepath.Base(path)
	for _, n := range names {
		if c.SameName(n.Name, base) {
			return n.ID, true
		}
	}
	return 0, false
}

// Dropped holds files dropped on the search field or its button and tells
// the UI, which opens the tab; or tells it why they were not taken. The
// paths come from the window's drop, not from a call of the UI.
func (o *Outside) Dropped(ctx context.Context, paths []string) {
	img, err := o.fromPaths(ctx, paths, api.OutsideDropped)
	drop := api.OutsideDrop{Image: img, Values: map[string]string{}}
	if refused, ok := errors.AsType[*api.APIError](err); ok {
		drop.Reason = refused.Reason
		maps.Copy(drop.Values, refused.Values)
	}
	if drop.Image.Files == nil {
		drop.Image.Files = []int64{}
	}
	if o.emit != nil {
		o.emit(api.EvOutsideImage, drop)
	}
}
