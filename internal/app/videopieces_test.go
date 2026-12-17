package app

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestPieceOf(t *testing.T) {
	t.Parallel()
	for header, want := range map[string]string{
		"":                            "bytes=0-9",
		"bytes=0-":                    "bytes=0-9",
		"bytes=5-":                    "bytes=5-14",
		"bytes=5-7":                   "bytes=5-7",
		"bytes=5-900":                 "bytes=5-14",
		"bytes=-4":                    "bytes=-4",
		"bytes=-400":                  "bytes=-10",
		"bytes=3-4,0-900":             "bytes=3-4",
		"bytes=7-3":                   "bytes=7-16",
		"items=0-":                    "bytes=0-9",
		"bytes=x-":                    "bytes=0-9",
		"bytes=9223372036854775807-":  "bytes=9223372036854775807-9223372036854775807",
		"bytes=99999999999999999999-": "bytes=0-9",
	} {
		if got := pieceOf(header, 10); got != want {
			t.Errorf("%q: got %q, want %q", header, got, want)
		}
	}
}

func TestAVideoIsAnsweredAPieceAtATime(t *testing.T) {
	t.Parallel()
	film := bytes.Repeat([]byte("0123456789abcdef"), (videoPiece+4096)/16)
	path := filepath.Join(t.TempDir(), "film.mp4")
	if err := os.WriteFile(path, film, 0o600); err != nil {
		t.Fatal(err)
	}
	ask := func(headers map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/file/1", nil)
		for k, v := range headers {
			r.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		servePieces(rec, r, path)
		return rec
	}
	first := ask(nil)
	if first.Code != http.StatusPartialContent || first.Body.Len() != videoPiece || first.Header().Get("Content-Range") != "bytes 0-4194303/4198400" {
		t.Errorf("with no range: %d, %d bytes, %q", first.Code, first.Body.Len(), first.Header().Get("Content-Range"))
	}
	if first.Header().Get("Content-Type") != "video/mp4" || first.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("headers: %v", first.Header())
	}
	rest := ask(map[string]string{"Range": "bytes=4194304-"})
	if rest.Code != http.StatusPartialContent || !bytes.Equal(rest.Body.Bytes(), film[videoPiece:]) {
		t.Errorf("the rest: %d, %d bytes", rest.Code, rest.Body.Len())
	}
	if got := ask(map[string]string{"Range": "bytes=0-", "If-Range": `"another"`}); got.Code != http.StatusPartialContent || got.Body.Len() != videoPiece {
		t.Errorf("a condition that does not hold: %d, %d bytes", got.Code, got.Body.Len())
	}
	if got := ask(map[string]string{"Range": "bytes=9999999-"}); got.Code != http.StatusRequestedRangeNotSatisfiable {
		t.Errorf("past the end: %d", got.Code)
	}
}
