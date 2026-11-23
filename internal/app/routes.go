package app

import (
	"net/http"
	"strconv"
	"strings"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// Routes puts the byte routes in front of the UI's own assets. Image bytes
// never travel through a call (ADR 0019).
//
// Only /file/ exists so far. A request names a file by its ID, never by a
// path, so the webview can reach nothing the library has not listed. It
// serves images and video only, and every answer is sandboxed: a downloaded
// HTML or SVG file must never run as a page of the app, where it could call
// the Go services.
func (k *Core) Routes(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, api.RouteFile) {
			k.serveFile(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (k *Core) serveFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, api.RouteFile), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "bad file id", http.StatusBadRequest)
		return
	}
	files, err := k.Lib.Files(r.Context(), []c.FileID{c.FileID(id)})
	if err != nil || len(files) == 0 {
		http.NotFound(w, r)
		return
	}
	if kind := files[0].Kind; kind != c.KindImage && kind != c.KindVideo {
		http.Error(w, "not an image or a video", http.StatusUnsupportedMediaType)
		return
	}
	path, err := k.Lib.Path(r.Context(), c.FileID(id))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// ServeFile sets the type from the extension, answers range requests and
	// revalidates by modified time, so a changed file is never shown stale.
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFile(w, r, path)
}
