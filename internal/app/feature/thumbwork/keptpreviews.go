package thumbwork

import (
	"context"
	"errors"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/formats"
	"reflib/internal/previews"
	"reflib/internal/standin"

	c "reflib/internal/contracts"
)

// The stand-ins extensions make (file.preview; ADR 0056, 0072): the picture
// is asked for once, in the background, and kept (internal/previews), so a
// thumbnail, a preview or a model reads the kept one and never waits for
// the tool. Until it is there, and after the file changed until it is made
// again, the file has no picture: an icon, with no job made for it.

// ByExtension is the adapter's name, and the stand-in's source, of a
// picture an extension made.
const ByExtension = "extension"

// errNotMadeYet says the extension has no picture of the file as it is on
// disk now: it may have one later.
var errNotMadeYet = errors.New("no extension made a picture of this file as it is now")

// kept is what an extension made of f as the library knows it; false when
// it has not been asked since f changed.
func (s *StandIns) kept(owner string, f c.File) (previews.Picture, bool) {
	if s == nil {
		return previews.Picture{}, false
	}
	p, ok := s.Kept.Of(owner, f.ID)
	return p, ok && p.For(f)
}

// takeKept is the picture owner made of the file id at path, when it is
// of the file as it is on disk.
func (s *StandIns) takeKept(ctx context.Context, owner string, id c.FileID, path string) (StandIn, error) {
	p, ok := s.Kept.Of(owner, id)
	if !ok {
		return StandIn{}, errNotMadeYet
	}
	info, err := s.stat(ctx, path)
	if err != nil {
		return StandIn{}, standInError(err)
	}
	if !p.For(c.File{Size: info.Size(), ModifiedAt: info.ModTime()}) {
		return StandIn{}, errNotMadeYet
	}
	switch p.None {
	case "":
	case previews.Unreadable:
		return StandIn{}, standInError(standin.ErrMalformed)
	default:
		return StandIn{}, standInError(standin.ErrNoPreview)
	}
	return StandIn{
		Path: p.Path, Format: ByExtension, Size: p.Size,
		About: standin.About{Width: p.Width, Height: p.Height, Source: ByExtension},
	}, nil
}

// HasPicture says whether the worker has something to read of f: false
// for a file whose picture an extension has yet to make, or said it has
// none.
func (t *Thumbs) HasPicture(f c.File) bool {
	owner := formats.App().Owner(f.Name)
	if owner == "" {
		return true
	}
	p, ok := t.StandIns.kept(owner, f)
	return ok && p.None == ""
}

// Drawn is the extension that makes the pictures of files of f's format,
// "" for none, and why f has none of it now (api.UndrawnWaiting, ...), ""
// when it has one. A video is the app's: by is "", and undrawn why it has
// no frame.
func (t *Thumbs) Drawn(f c.File) (by, undrawn string) {
	if t != nil && isVideo(f) {
		return "", t.unframed(f)
	}
	owner := formats.App().Owner(f.Name)
	if owner == "" {
		return "", ""
	}
	p, ok := t.StandIns.kept(owner, f)
	switch {
	case !ok:
		return owner, api.UndrawnWaiting
	case p.None == previews.Unreadable:
		return owner, api.UndrawnUnreadable
	case p.None != "":
		return owner, api.UndrawnNone
	}
	return owner, ""
}

// keptVersion is what the picture owner made adds to the version of f's
// pictures; false when there is none yet.
func (t *Thumbs) keptVersion(owner string, f c.File) (string, bool) {
	p, ok := t.StandIns.kept(owner, f)
	return "-" + owner + strconv.Itoa(p.Version), ok
}
