package extensions

import (
	"context"
	"io"
	"net/url"
	"strings"

	"reflib/internal/api"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// An extension's own icon (extensions.md, the manifest's icon): the picture
// its manifest names, from its folder, checked again each time it is
// served. One that fails the check is not served, and the window draws the
// fallback.

// iconPart ends the address of an extension's own icon.
const iconPart = "/icon"

// iconSrc is where the app serves e's own icon from: "" when its manifest m
// names none, and for a tool added by address, which has no folder. The
// version is there so an update's picture has another address.
func iconSrc(e c.Extension, m extensions.Manifest) string {
	if m.Icon == nil || m.Icon.File == "" || e.Path == "" {
		return ""
	}
	return api.RouteExtension + e.ID + iconPart + "?v=" + url.QueryEscape(e.Version)
}

// IconPath says whether path is that of an extension's own icon.
func IconPath(path string) bool {
	id, ok := strings.CutSuffix(strings.TrimPrefix(path, api.RouteExtension), iconPart)
	return ok && id != "" && !strings.Contains(id, "/")
}

// Icon answers /ext/<id>/icon, whether the extension is on or not;
// ifNoneMatch is the request's header of that name.
func (x *Extensions) Icon(ctx context.Context, path, ifNoneMatch string) Answer {
	id := strings.TrimSuffix(strings.TrimPrefix(path, api.RouteExtension), iconPart)
	e, err := x.store.Extension(ctx, id)
	if err != nil {
		return Answer{Status: statusNotFound}
	}
	m := x.manifestOf(e)
	if iconSrc(e, m) == "" {
		return Answer{Status: statusNotFound}
	}
	var data []byte
	err = folderFiles{ctx: ctx, files: x.b.Files, dir: e.Path}.read(m.Icon.File, func(in io.Reader) error {
		var err error
		data, err = io.ReadAll(io.LimitReader(in, extensions.MaxIconPicture+1))
		return err
	})
	pic, why := extensions.CheckIconPicture(m.Icon.File, data)
	if err != nil || why != "" {
		logger.Warn("an extension's icon is not served", "extension", id, "why", why, "err", err)
		return Answer{Status: statusNotFound}
	}
	return pictureAnswer(pic.Type, sum(pic.Data), pic.Data, ifNoneMatch)
}
