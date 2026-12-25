package app

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"slices"

	"reflib/internal/api"
	"reflib/internal/subtitles"
	"reflib/internal/textenc"

	c "reflib/internal/contracts"
)

// maxSubtitle is the largest subtitle file read; a film's is a tenth of a
// megabyte.
const maxSubtitle = 8 << 20

// serveSubtitle answers /subtitle/<file id>: a subtitle file as WebVTT, for
// the video it belongs to (ADR 0083 §5).
func (k *Core) serveSubtitle(w http.ResponseWriter, r *http.Request) {
	f, path, ok := k.routeFile(w, r, api.RouteSubtitle)
	if !ok {
		return
	}
	ext := c.FileExt(f.Name)
	if !slices.Contains(subtitles.Exts, ext) {
		http.Error(w, "not a subtitle file", http.StatusUnsupportedMediaType)
		return
	}
	data, err := readSubtitle(k.Browsing(r.Context()), k.Files, path)
	if errors.Is(err, fs.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		logger.Error("read the subtitles", "path", path, "err", err)
		http.Error(w, "the file cannot be read", http.StatusServiceUnavailable)
		return
	}
	hint := textenc.Hint{App: r.URL.Query().Get("lang")}
	if groups, err := k.Lib.FileGroups(r.Context(), []c.FileID{f.ID}); err == nil {
		for _, p := range groups[f.ID].Parts {
			if p.File == f.ID {
				hint.Named = subtitles.LanguageOf(p.Label)
			}
		}
	}
	text, err := subtitles.WebVTT(data, ext, hint)
	if err != nil {
		http.Error(w, "no subtitles in the file", http.StatusUnsupportedMediaType)
		return
	}
	w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(text)
}

// readSubtitle reads a file no larger than a subtitle file is.
func readSubtitle(ctx context.Context, files c.Files, path string) ([]byte, error) {
	f, err := files.Open(ctx, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxSubtitle+1))
	if err == nil && len(data) > maxSubtitle {
		return nil, errors.New("too large for a subtitle file")
	}
	return data, err
}
