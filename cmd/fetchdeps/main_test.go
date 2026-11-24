package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func archive(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, text := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// serve gives the archive at a local address and writes a lock file for it.
func serve(t *testing.T, raw []byte, sum string) (lock string, hits *int) {
	t.Helper()
	hits = new(int)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		*hits++
		_, _ = w.Write(raw)
	}))
	t.Cleanup(srv.Close)
	d := dep{Name: "lib", Version: "1", URL: srv.URL, SHA256: sum, Size: int64(len(raw)), Dir: "out/lib", Strip: 1}
	text, err := json.Marshal(map[string][]dep{"deps": {d}})
	if err != nil {
		t.Fatal(err)
	}
	lock = filepath.Join(t.TempDir(), "deps.lock.json")
	if err := os.WriteFile(lock, text, 0o600); err != nil {
		t.Fatal(err)
	}
	return lock, hits
}

func sumOf(raw []byte) string {
	s := sha256.Sum256(raw)
	return hex.EncodeToString(s[:])
}

func TestFetchUnpacksOnceAndStripsTheTopFolder(t *testing.T) {
	raw := archive(t, map[string]string{"lib-1/bin/a.dll": "dll", "lib-1/LICENSE": "terms"})
	lock, hits := serve(t, raw, sumOf(raw))
	for range 2 {
		if err := run(lock, http.DefaultClient); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(filepath.Join(filepath.Dir(lock), "out", "lib", "bin", "a.dll"))
	if err != nil || string(got) != "dll" {
		t.Fatalf("a.dll = %q, %v", got, err)
	}
	if *hits != 1 {
		t.Fatalf("downloaded %d times, want once", *hits)
	}
}

func TestFetchRefusesAnotherChecksum(t *testing.T) {
	raw := archive(t, map[string]string{"lib-1/a": "x"})
	lock, _ := serve(t, raw, sumOf([]byte("something else")))
	if err := run(lock, http.DefaultClient); err == nil {
		t.Fatal("a wrong checksum was accepted")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(lock), "out", "lib")); err == nil {
		t.Fatal("something was unpacked")
	}
}

func TestFetchRefusesAFolderOutsideTheRepository(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "deps.lock.json")
	text := `{"deps":[{"name":"lib","url":"http://127.0.0.1:1/x","dir":"../elsewhere"}]}`
	if err := os.WriteFile(lock, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(lock, http.DefaultClient); err == nil {
		t.Fatal("a folder outside the repository was accepted")
	}
}

func TestUnzipRefusesAPathOutsideTheFolder(t *testing.T) {
	raw := archive(t, map[string]string{"lib-1/../../evil": "x"})
	if err := unzip(raw, t.TempDir(), 1); err == nil {
		t.Fatal("a path outside the folder was accepted")
	}
}
