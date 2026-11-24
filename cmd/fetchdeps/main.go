// Command fetchdeps downloads the prebuilt libraries the build needs and
// unpacks them. deps.lock.json names each one with its address, size and
// SHA-256; nothing is unpacked unless all three match (docs/build.md).
//
//	go run ./cmd/fetchdeps            fetch what is missing or out of date
//	go run ./cmd/fetchdeps -lock f    use another lock file
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// dep is one entry of the lock file.
type dep struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
	Size    int64  `json:"size"`
	Dir     string `json:"dir"`   // where it is unpacked, from the lock file's folder
	Strip   int    `json:"strip"` // leading path parts of the archive to drop
}

// stamp is the file in a dep's folder that records what was unpacked there.
const stamp = ".fetched"

func main() {
	lock := flag.String("lock", "deps.lock.json", "the lock file")
	flag.Parse()
	if err := run(*lock, &http.Client{Timeout: 10 * time.Minute}); err != nil {
		fmt.Fprintln(os.Stderr, "fetchdeps:", err)
		os.Exit(1)
	}
}

func run(lock string, client *http.Client) error {
	deps, err := readLock(lock)
	if err != nil {
		return err
	}
	root := filepath.Dir(lock)
	for _, d := range deps {
		// The folder is emptied before it is filled: it must be one inside
		// the repository.
		if !filepath.IsLocal(filepath.FromSlash(d.Dir)) {
			return fmt.Errorf("%s: dir must be a folder inside the repository, not %q", d.Name, d.Dir)
		}
		dir := filepath.Join(root, filepath.FromSlash(d.Dir))
		if upToDate(dir, d) {
			continue
		}
		fmt.Printf("fetching %s %s\n", d.Name, d.Version)
		if err := fetch(client, d, dir); err != nil {
			return fmt.Errorf("%s: %w", d.Name, err)
		}
	}
	return nil
}

func readLock(path string) ([]dep, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var file struct {
		Deps []dep `json:"deps"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return file.Deps, nil
}

func upToDate(dir string, d dep) bool {
	got, err := os.ReadFile(filepath.Join(dir, stamp))
	return err == nil && strings.TrimSpace(string(got)) == d.SHA256
}

// fetch downloads the archive, checks it and replaces dir with its content.
func fetch(client *http.Client, d dep, dir string) error {
	archive, err := download(client, d)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := unzip(archive, dir, d.Strip); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, stamp), []byte(d.SHA256+"\n"), 0o600)
}

// download returns the archive's bytes, or an error when the size or the
// checksum is not the one the lock file names.
func download(client *http.Client, d dep) ([]byte, error) {
	resp, err := client.Get(d.URL)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", d.URL, resp.Status)
	}
	// One byte more than expected is read, so a longer answer is noticed
	// without being held in memory.
	raw, err := io.ReadAll(io.LimitReader(resp.Body, d.Size+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) != d.Size {
		return nil, fmt.Errorf("size is not the %d bytes of the lock file", d.Size)
	}
	if sum := sha256.Sum256(raw); hex.EncodeToString(sum[:]) != d.SHA256 {
		return nil, errors.New("SHA-256 is not the one in the lock file")
	}
	return raw, nil
}

func unzip(archive []byte, dir string, strip int) error {
	r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}
	for _, f := range r.File {
		name, ok := stripped(f.Name, strip)
		if !ok || f.FileInfo().IsDir() {
			continue
		}
		if !filepath.IsLocal(filepath.FromSlash(name)) {
			return fmt.Errorf("the archive names a file outside its folder: %s", f.Name)
		}
		if err := unzipFile(f, filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			return err
		}
	}
	return nil
}

// stripped drops the first n parts of a path in the archive. ok is false for
// an entry that has no more parts than that.
func stripped(name string, n int) (string, bool) {
	parts := strings.Split(strings.Trim(name, "/"), "/")
	if len(parts) <= n {
		return "", false
	}
	return strings.Join(parts[n:], "/"), true
}

func unzipFile(f *zip.File, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o750); err != nil {
		return err
	}
	in, err := f.Open()
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	// The archive's size and checksum are pinned, so its content is bounded.
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
