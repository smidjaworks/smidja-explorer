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
	d := dep{Name: "lib", System: "windows", Version: "1", URL: srv.URL, SHA256: sum, Size: int64(len(raw)), Dir: "worker/deps/lib", Strip: 1}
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
		if err := run(lock, "windows", http.DefaultClient); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(filepath.Join(filepath.Dir(lock), "worker", "deps", "lib", "bin", "a.dll"))
	if err != nil || string(got) != "dll" {
		t.Fatalf("a.dll = %q, %v", got, err)
	}
	if *hits != 1 {
		t.Fatalf("downloaded %d times, want once", *hits)
	}
}

// A system's libraries are its own: another system's are not fetched in
// their place, and with none the fetch says so.
func TestFetchTakesOnlyTheSystemsLibraries(t *testing.T) {
	raw := archive(t, map[string]string{"lib-1/a": "x"})
	lock, hits := serve(t, raw, sumOf(raw))
	if err := run(lock, "linux", http.DefaultClient); err == nil || *hits != 0 {
		t.Fatalf("linux with only windows libraries: %v, %d downloads", err, *hits)
	}
	deps := []dep{{Name: "lib", System: "windows"}, {Name: "lib", System: "linux", Version: "2"}}
	got, err := on("linux", deps)
	if err != nil || len(got) != 1 || got[0].Version != "2" {
		t.Fatalf("linux's libraries: %+v, %v", got, err)
	}
}

func TestFetchRefusesAnotherChecksum(t *testing.T) {
	raw := archive(t, map[string]string{"lib-1/a": "x"})
	lock, _ := serve(t, raw, sumOf([]byte("something else")))
	if err := run(lock, "windows", http.DefaultClient); err == nil {
		t.Fatal("a wrong checksum was accepted")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(lock), "worker", "deps", "lib")); err == nil {
		t.Fatal("something was unpacked")
	}
}

func TestFetchRefusesAFolderOutsideTheRepository(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "deps.lock.json")
	text := `{"deps":[{"name":"lib","system":"windows","url":"http://127.0.0.1:1/x","dir":"../elsewhere"}]}`
	if err := os.WriteFile(lock, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(lock, "windows", http.DefaultClient); err == nil {
		t.Fatal("a folder outside the repository was accepted")
	}
}

func TestDepDirMustBeStrictlyBelowTheDepsFolder(t *testing.T) {
	cases := map[string]bool{
		"worker/deps/vips":    true,
		"worker/deps/vips/":   true,
		"worker/deps/a/b":     true,
		"worker/deps/a/../b":  true,
		"./worker/deps/vips":  true,
		"worker/./deps/vips":  true,
		"":                    false,
		".":                   false,
		"a/..":                false,
		"worker":              false,
		"worker/deps":         false,
		"worker/deps/":        false,
		"worker/deps/.":       false,
		"worker/deps/a/..":    false,
		"worker/deps/..":      false,
		"worker/deps/../src":  false,
		"worker/deps/../../x": false,
		"..":                  false,
		"../worker/deps/x":    false,
		"/worker/deps/x":      false,
		"C:/worker/deps/x":    false,
		`worker\deps\x`:       false,
		"worker/depsx/y":      false,
	}
	for dir, ok := range cases {
		got, err := depDir(dir)
		if (err == nil) != ok {
			t.Errorf("%q: %q, %v; want accepted %v", dir, got, err, ok)
		}
	}
}

func TestFetchRefusesTheWorkerFolderAndEmptiesNothing(t *testing.T) {
	root := t.TempDir()
	keep := filepath.Join(root, "worker", "src", "main.zig")
	if err := os.MkdirAll(filepath.Dir(keep), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keep, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(root, "deps.lock.json")
	text := `{"deps":[{"name":"lib","system":"windows","url":"http://127.0.0.1:1/x","dir":"worker"}]}`
	if err := os.WriteFile(lock, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(lock, "windows", http.DefaultClient); err == nil {
		t.Fatal("the worker folder was accepted")
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("the worker's sources are gone: %v", err)
	}
}

func TestUnzipRefusesAPathOutsideTheFolder(t *testing.T) {
	raw := archive(t, map[string]string{"lib-1/../../evil": "x"})
	if err := unzip(raw, t.TempDir(), 1, nil); err == nil {
		t.Fatal("a path outside the folder was accepted")
	}
}

func TestCheckZigVersionComparesWithTheLockFile(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "deps.lock.json")
	if err := os.WriteFile(lock, []byte(`{"zig": "0.17.1", "deps": []}`), 0o600); err != nil {
		t.Fatal(err)
	}
	same := func() (string, error) { return "0.17.1", nil }
	if err := checkZigVersion(lock, same); err != nil {
		t.Fatalf("the pinned release was refused: %v", err)
	}
	older := func() (string, error) { return "0.16.0", nil }
	if err := checkZigVersion(lock, older); err == nil {
		t.Fatal("another release was accepted")
	}
	missing := func() (string, error) { return "", os.ErrNotExist }
	if err := checkZigVersion(lock, missing); err == nil {
		t.Fatal("a missing zig was accepted")
	}
}

func TestCheckZigVersionNeedsAPinnedRelease(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "deps.lock.json")
	if err := os.WriteFile(lock, []byte(`{"deps": []}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := checkZigVersion(lock, func() (string, error) { return "0.17.1", nil }); err == nil {
		t.Fatal("a lock file without a zig release was accepted")
	}
}

func TestTheRepositoryLockFilePinsZig(t *testing.T) {
	file, err := readLock(filepath.Join("..", "..", "deps.lock.json"))
	if err != nil {
		t.Fatal(err)
	}
	if file.Zig == "" || len(file.Deps) == 0 {
		t.Fatalf("lock file: zig %q, %d deps", file.Zig, len(file.Deps))
	}
	for _, d := range file.Deps {
		if d.System == "" {
			t.Errorf("%s names no system", d.Name)
		}
	}
}

func TestUnzipKeepsOnlyTheNamedFolders(t *testing.T) {
	raw := archive(t, map[string]string{
		"runtimes/win-x64/native/a.dll":  "a",
		"runtimes/linux-x64/native/a.so": "b",
		"LICENSE":                        "terms",
		"LICENSE.old":                    "old",
	})
	dir := t.TempDir()
	if err := unzip(raw, dir, 0, []string{"runtimes/win-x64/native/", "LICENSE"}); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{
		"runtimes/win-x64/native/a.dll":  true,
		"runtimes/linux-x64/native/a.so": false,
		"LICENSE":                        true,
		"LICENSE.old":                    false,
	} {
		_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
		if (err == nil) != want {
			t.Errorf("%s: unpacked %v, want %v", name, err == nil, want)
		}
	}
}
