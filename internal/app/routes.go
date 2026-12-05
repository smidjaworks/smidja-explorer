package app

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Routes puts the byte routes in front of the UI's own assets. Image bytes
// never travel through a call (ADR 0019).
//
// /file/ gives the original, /thumb/ its thumbnail and /preview/ a large
// picture of an image the webview cannot draw; /icon/ is the system's icon
// for a file without a picture. A request names a
// file by its ID, never by a path, so the webview can reach nothing the
// library has not listed. /file/ serves images and video only, and every
// answer is sandboxed: a downloaded HTML or SVG file must never run as a page
// of the app, where it could call the Go services.
func (k *Core) Routes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, api.RouteFile):
			k.serveFile(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteThumb):
			k.serveThumb(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RoutePreview):
			k.servePreview(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteIcon):
			k.serveIcon(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteOutside):
			k.serveOutside(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// routeFile finds the file a byte route names: /<prefix>/<file id>. It has
// answered the request itself when ok is false.
func (k *Core) routeFile(w http.ResponseWriter, r *http.Request, prefix string) (f c.File, path string, ok bool) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return f, "", false
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, prefix), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "bad file id", http.StatusBadRequest)
		return f, "", false
	}
	files, err := k.Lib.Files(r.Context(), []c.FileID{c.FileID(id)})
	if err != nil || len(files) == 0 {
		http.NotFound(w, r)
		return f, "", false
	}
	path, err = k.Lib.Path(r.Context(), c.FileID(id))
	if err != nil {
		http.NotFound(w, r)
		return f, "", false
	}
	return files[0], path, true
}

// serveThumb answers /thumb/<file id>?v=<version>&s=<n or l>. The picture is
// made on the first request and comes from the store after that. The version
// names the file's state and the thumbnail settings, so an answer to the
// current one never changes and the webview may keep it.
func (k *Core) serveThumb(w http.ResponseWriter, r *http.Request) {
	f, path, ok := k.routeFile(w, r, api.RouteThumb)
	if !ok {
		return
	}
	version := k.Thumbs.Version(f)
	if version == "" {
		http.NotFound(w, r)
		return
	}
	size := c.ThumbNormal
	if r.URL.Query().Get("s") == string(c.ThumbLarge) {
		size = c.ThumbLarge
	}
	data, err := k.Thumbs.Get(k.browsing(r.Context()), f, path, size)
	switch {
	case len(data) > 0: // made and stored; only the probe made with it may have failed
	case errors.Is(err, errNoThumb):
		http.Error(w, "no thumbnail can be made of this file", http.StatusUnsupportedMediaType)
		return
	case err != nil:
		http.Error(w, "the thumbnail is not ready", http.StatusServiceUnavailable)
		return
	}
	writePicture(w, r, "image/webp", version, data)
}

// writePicture answers with a picture made by the worker. The webview may
// keep it for good when the request named the current version.
func writePicture(w http.ResponseWriter, r *http.Request, mime, version string, data []byte) {
	w.Header().Set("Content-Type", mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")
	if r.URL.Query().Get("v") == version {
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	}
	_, _ = w.Write(data)
}

// servePreview answers /preview/<file id>?v=<version>: the image as a JPEG
// for the viewer, for a format the webview cannot draw. It comes from the
// preview cache, or is made in the previews' own lane and kept there.
func (k *Core) servePreview(w http.ResponseWriter, r *http.Request) {
	f, path, ok := k.routeFile(w, r, api.RoutePreview)
	if !ok {
		return
	}
	version := k.Thumbs.Version(f)
	if version == "" {
		http.NotFound(w, r)
		return
	}
	data, err := k.Thumbs.Preview(k.browsing(r.Context()), f, path)
	switch {
	case errors.Is(err, errNoThumb):
		http.Error(w, "no preview can be made of this file", http.StatusUnsupportedMediaType)
		return
	case err != nil:
		http.Error(w, "the preview is not ready", http.StatusServiceUnavailable)
		return
	}
	writePicture(w, r, "image/jpeg", version, data)
}

func (k *Core) serveFile(w http.ResponseWriter, r *http.Request) {
	f, path, ok := k.routeFile(w, r, api.RouteFile)
	if !ok {
		return
	}
	if f.Kind != c.KindImage && f.Kind != c.KindVideo {
		http.Error(w, "not an image or a video", http.StatusUnsupportedMediaType)
		return
	}
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// ServeFile sets the type from the extension, answers range requests and
	// revalidates by modified time, so a changed file is never shown stale.
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, path)
}
