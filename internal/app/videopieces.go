package app

import (
	"math"
	"net/http"
	"strconv"
	"strings"
)

// videoPiece is the most of a video one answer holds. The shell keeps a
// whole answer in memory before the page gets it (docs/wails.md), and the
// web engine asks for a video from a place to its end, so an answer in full
// would read a film of several GB at once (ADR 0082 §2). The engine asks on
// from where a piece ends.
const videoPiece = 4 << 20

// servePieces answers a video's bytes a piece at a time: every answer is a
// range of at most videoPiece, 206 with its true Content-Range, also when
// none was asked for. The page keeps none of it: a film would push everything
// else out of the web view's cache.
func servePieces(w http.ResponseWriter, r *http.Request, path string) {
	asked := r.Clone(r.Context())
	// An answer to a condition that does not hold is the whole file.
	for _, name := range []string{"If-Range", "If-Match", "If-None-Match", "If-Modified-Since", "If-Unmodified-Since"} {
		asked.Header.Del(name)
	}
	asked.Header.Set("Range", pieceOf(r.Header.Get("Range"), videoPiece))
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, asked, path)
}

// pieceOf cuts a Range header to one range of at most most bytes: the first
// of several, the start of the file when there is none or it is no range of
// bytes. A start past the end is left for the server to refuse.
func pieceOf(header string, most int64) string {
	first := "bytes=0-" + strconv.FormatInt(most-1, 10)
	spec, ok := strings.CutPrefix(header, "bytes=")
	if !ok {
		return first
	}
	spec, _, _ = strings.Cut(spec, ",")
	from, to, ok := strings.Cut(strings.TrimSpace(spec), "-")
	if !ok {
		return first
	}
	if from == "" { // the last so many bytes
		n, err := strconv.ParseInt(to, 10, 64)
		if err != nil || n < 0 {
			return first
		}
		return "bytes=-" + strconv.FormatInt(min(n, most), 10)
	}
	start, err := strconv.ParseInt(from, 10, 64)
	if err != nil || start < 0 {
		return first
	}
	last := start + min(most-1, math.MaxInt64-start)
	if end, err := strconv.ParseInt(to, 10, 64); err == nil && end >= start {
		last = min(last, end)
	}
	return "bytes=" + strconv.FormatInt(start, 10) + "-" + strconv.FormatInt(last, 10)
}
