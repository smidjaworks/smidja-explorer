package app

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/feature/extensions"
	"reflib/internal/app/feature/thumbwork"
	"reflib/internal/extensions/canvas"
	"reflib/internal/metrics"

	c "reflib/internal/contracts"
)

// Routes puts the byte routes in front of the UI's own assets. Image bytes
// never travel through a call (ADR 0019).
//
// /file/ gives the original, /subtitle/ a subtitle file as WebVTT, /thumb/ its thumbnail, /preview/ a large
// picture of an image the webview cannot draw and /anim/ the start of an
// animated image for the tile that plays; /icon/ is the system's icon
// for a file without a picture; /ext/ a picture an extension's view
// holds, from the view the app keeps, its own icon, or an extension's
// canvas component, for its closed frame only; /marketicon/ the picture of
// an extension a marketplace source lists. A request names a
// file by its ID, never by a path, so the webview can reach nothing the
// library has not listed, nor one that is hidden now. /file/ serves images and video only, a video a
// piece at a time, and every
// answer is sandboxed: a downloaded HTML or SVG file must never run as a page
// of the app, where it could call the Go services. Everything else, the
// page itself, carries the page's policy (canvas.PagePolicy): a canvas's
// frame loads and goes only to /ext/ of the app's own origin, so a component
// that sends its frame to an address of its own is stopped before a request
// leaves.
func (k *Core) Routes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, api.RouteFile):
			k.serveFile(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteSubtitle):
			k.serveSubtitle(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteThumb):
			k.serveThumb(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RoutePreview):
			k.servePreview(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteAnim):
			k.serveAnim(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteIcon):
			k.ServeIcon(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteOutside):
			k.serveOutside(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteTagPicture):
			k.serveTagPicture(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteHeldPicture):
			k.serveHeldPicture(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteExtension):
			k.serveExtension(w, r)
			return
		case strings.HasPrefix(r.URL.Path, api.RouteMarketIcon):
			k.serveMarketIcon(w, r)
			return
		}
		w.Header().Set("Content-Security-Policy", canvas.PagePolicy(originOf(r)))
		next.ServeHTTP(w, r)
	})
}

// serveExtension answers what the app serves of an extension's (ADR
// 0072): /ext/<id>/component/<component>/… and /ext/<id>/canvas/<token>/,
// its own component for its closed frame, from its folder or its view,
// with the policy of internal/extensions/canvas on every answer (stage 6);
// /ext/<id>/icon, its own icon, from its folder; and
// /ext/<id>/image/<token>, a picture of a view it answered with, from
// the view the app keeps. Not found before the extensions are made.
func (k *Core) serveExtension(w http.ResponseWriter, r *http.Request) {
	if k.Extensions == nil {
		http.NotFound(w, r)
		return
	}
	if canvas.Served(r.URL.Path) {
		writeAnswer(w, k.Extensions.Canvas(k.Browsing(r.Context()), r.Method, r.URL.Path, originOf(r)))
		return
	}
	if extensions.IconPath(r.URL.Path) {
		writeAnswer(w, k.Extensions.Icon(k.Browsing(r.Context()), r.URL.Path, r.Header.Get("If-None-Match")))
		return
	}
	writeAnswer(w, k.Extensions.Picture(r.URL.Path, r.Header.Get("If-None-Match")))
}

// serveMarketIcon answers /marketicon/<sha256>: the own picture of an item
// a source read in this run lists, checked (ADR 0076). Its address names its
// bytes, so the webview may keep it. Sandboxed as /ext/'s pictures are: an
// SVG opened as a page runs nothing.
func (k *Core) serveMarketIcon(w http.ResponseWriter, r *http.Request) {
	if k.Market == nil {
		http.NotFound(w, r)
		return
	}
	pic, err := k.Market.Icon(r.Context(), strings.TrimPrefix(r.URL.Path, api.RouteMarketIcon))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", pic.Type)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(pic.Data)
}

// writeAnswer writes what the extensions' feature answered a route with:
// the feature itself speaks no HTTP (only internal/extensions/call does).
func writeAnswer(w http.ResponseWriter, a extensions.Answer) {
	for _, h := range a.Headers {
		w.Header().Set(h.Name, h.Value)
	}
	w.WriteHeader(a.Status)
	_, _ = w.Write(a.Body)
}

// originOf is the scheme and host a request came to, for the canvas
// policy's "self" written out; "" when the request names no host.
func originOf(r *http.Request) string {
	if r.Host == "" {
		return ""
	}
	if r.TLS != nil || r.URL.Scheme == "https" {
		return "https://" + r.Host
	}
	return "http://" + r.Host
}

// routeFile finds the file a byte route names: /<prefix>/<file id>. It has
// answered the request itself when ok is false.
func (k *Core) routeFile(w http.ResponseWriter, r *http.Request, prefix string) (f c.File, path string, ok bool) {
	id, ok := routeNumber(w, r, prefix)
	if !ok {
		return f, "", false
	}
	f, err := k.File(r.Context(), c.FileID(id)) // refuses one marked NSFW while such files are hidden
	if err == nil {
		path, err = k.Lib.Path(r.Context(), f.ID)
	}
	if err != nil {
		http.NotFound(w, r)
		return c.File{}, "", false
	}
	return f, path, true
}

// thumbServed is how long the thumbnail route takes to answer (ADR 0075).
var thumbServed = metrics.Default.Timing(metrics.ThumbServe, "")

// serveThumb answers /thumb/<file id>?v=<version>&s=<n or l>. The picture is
// made on the first request and comes from the store after that. The version
// names the file's state and the thumbnail settings, so an answer to the
// current one never changes and the webview may keep it.
func (k *Core) serveThumb(w http.ResponseWriter, r *http.Request) {
	defer thumbServed.Since(time.Now())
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
	data, err := k.Thumbs.Get(k.Browsing(r.Context()), f, path, size)
	switch {
	case len(data) > 0: // made and stored; only the probe made with it may have failed
	case errors.Is(err, thumbwork.ErrNoThumb):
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
	k.serveMade(w, r, api.RoutePreview, "image/jpeg", func(f c.File) bool { return f.Kind == c.KindImage }, k.Thumbs.Preview)
}

// serveAnim answers /anim/<file id>?v=<version>: the start of an animated
// GIF or WebP as an animated WebP of the thumbnail's size, for the tile
// that plays (ADR 0068), or the preview of a video (ADR 0082). It comes from the animation cache, or is made in
// the previews' lane and kept there. A file that is not animated has none.
func (k *Core) serveAnim(w http.ResponseWriter, r *http.Request) {
	k.serveMade(w, r, api.RouteAnim, "image/webp", k.Thumbs.Plays, k.Thumbs.Animation)
}

// serveMade answers a route whose picture the worker makes on demand and a
// cache keeps: 404 for a file that has none (has says), 415 for one the
// worker refuses, 503 when it is not ready.
func (k *Core) serveMade(w http.ResponseWriter, r *http.Request, prefix, mime string, has func(c.File) bool,
	picture func(ctx context.Context, f c.File, path string) ([]byte, error),
) {
	f, path, ok := k.routeFile(w, r, prefix)
	if !ok {
		return
	}
	version := k.Thumbs.Version(f)
	if version == "" || !has(f) {
		http.NotFound(w, r)
		return
	}
	data, err := picture(k.Browsing(r.Context()), f, path)
	switch {
	case errors.Is(err, thumbwork.ErrNoThumb):
		http.Error(w, "no such picture can be made of this file", http.StatusUnsupportedMediaType)
		return
	case err != nil:
		http.Error(w, "the picture is not ready", http.StatusServiceUnavailable)
		return
	}
	writePicture(w, r, mime, version, data)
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
	if f.Kind == c.KindVideo {
		servePieces(w, r, path)
		return
	}
	// ServeFile sets the type from the extension, answers range requests and
	// revalidates by modified time, so a changed file is never shown stale.
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, path)
}
