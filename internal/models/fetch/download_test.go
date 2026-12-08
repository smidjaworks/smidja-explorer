package fetch

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func sha(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// writeFile writes text into dir/name and returns its path.
func writeFile(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// partSize is the size of path's part, or 0 when there is none.
func partSize(path string) int64 {
	info, err := os.Stat(PartName(path))
	if err != nil {
		return 0
	}
	return info.Size()
}

// A reply longer than the file is cut one byte past its size and fails,
// so a wrong reply cannot fill the drive (review MW-5).
func TestAReplyLongerThanTheFileIsCutAndFails(t *testing.T) {
	long := bytes.Repeat([]byte("x"), 1<<20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(long) }))
	t.Cleanup(srv.Close)
	f := File{Name: "model.onnx", URL: srv.URL, Size: 100, SHA256: sha(long[:100])}
	path := filepath.Join(t.TempDir(), "model.onnx")
	d := &Fetcher{Client: srv.Client()}
	if err := d.Fetch(context.Background(), f, path); !errors.Is(err, errLong) {
		t.Fatalf("a long reply: %v", err)
	}
	if size := partSize(path); size != f.Size+1 {
		t.Errorf("the part holds %d bytes", size)
	}
}

// A part of the file from another place than the one asked for is
// refused; one from the start is taken as the whole file (review MW-5).
func TestAPartFromElsewhereIsRefused(t *testing.T) {
	body := bytes.Repeat([]byte("abcd"), 50)
	from := "bytes 7-199/200"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") == "" {
			_, _ = w.Write(body)
			return
		}
		start, _ := rangeStart(from)
		w.Header().Set("Content-Range", from)
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(body[start:])
	}))
	t.Cleanup(srv.Close)
	f := File{Name: "model.onnx", URL: srv.URL, Size: int64(len(body)), SHA256: sha(body)}
	path := filepath.Join(t.TempDir(), "model.onnx")
	writeFile(t, filepath.Dir(path), "model.onnx.part", string(body[:50]))
	d := &Fetcher{Client: srv.Client()}
	if err := d.Fetch(context.Background(), f, path); !errors.Is(err, errRange) {
		t.Fatalf("a part from elsewhere: %v", err)
	}
	from = "bytes 0-199/200"
	if err := d.Fetch(context.Background(), f, path); err != nil {
		t.Fatalf("the whole file as a part: %v", err)
	}
	if data, err := os.ReadFile(path); err != nil || !bytes.Equal(data, body) {
		t.Errorf("the file: %v", err)
	}
}

func TestARequestTellsWhatItGot(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cases := []struct {
		ctx  context.Context
		err  error
		want Outcome
	}{
		{context.Background(), nil, OutcomeFile},
		{ctx, context.Canceled, OutcomeStopped},
		{context.Background(), errStatus, OutcomeBadReply},
		{context.Background(), errShort, OutcomeBadReply},
		{context.Background(), errors.New("dial tcp: refused"), OutcomeUnreachable},
	}
	for _, tc := range cases {
		if got := outcomeOf(tc.ctx, tc.err); got != tc.want {
			t.Errorf("%v: %d, want %d", tc.err, got, tc.want)
		}
	}
}

// HashFile and HashReader give one file's SHA-256 alike, the known one of
// the empty file and of "abc", with the size.
func TestHashFileAndHashReaderAgree(t *testing.T) {
	for text, want := range map[string]string{
		"":    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		"abc": "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
	} {
		path := filepath.Join(t.TempDir(), "f")
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		sum, n, err := HashFile(path)
		if err != nil || sum != want || n != int64(len(text)) {
			t.Errorf("HashFile(%q) = %s, %d, %v", text, sum, n, err)
		}
		if sum, n, err = HashReader(bytes.NewReader([]byte(text))); err != nil || sum != want || n != int64(len(text)) {
			t.Errorf("HashReader(%q) = %s, %d, %v", text, sum, n, err)
		}
	}
	if _, _, err := HashFile(filepath.Join(t.TempDir(), "none")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing file: %v", err)
	}
}
