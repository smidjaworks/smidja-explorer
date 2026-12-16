// Command fetchdeps downloads the prebuilt libraries the build needs and
// unpacks them. deps.lock.json names each one with its address, size and
// SHA-256; nothing is unpacked unless all three match (docs/build.md).
//
//	go run ./cmd/fetchdeps            fetch what is missing or out of date
//	go run ./cmd/fetchdeps -lock f    use another lock file
//	go run ./cmd/fetchdeps -system s  the libraries of another system ("linux"), not of this one
//	go run ./cmd/fetchdeps -check-zig fail unless zig is the release the lock file names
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
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/platform/program"
)

// dep is one entry of the lock file.
type dep struct {
	Name string `json:"name"`
	// System is the system the library is built for, by Go's name for it
	// ("windows", "linux"); one name may have an entry per system, each
	// unpacked into the same folder.
	System  string `json:"system"`
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
	Size    int64  `json:"size"`
	Dir     string `json:"dir"`   // where it is unpacked, from the lock file's folder
	Strip   int    `json:"strip"` // leading path parts of the archive to drop
	// Keep lists the folders of the archive (after Strip) that are unpacked;
	// empty means all. A package for many systems is cut to the one used.
	Keep []string `json:"keep"`
}

// stamp is the file in a dep's folder that records what was unpacked there.
const stamp = ".fetched"

func main() {
	lock := flag.String("lock", "deps.lock.json", "the lock file")
	system := flag.String("system", program.System(), "the system whose libraries are fetched")
	checkZig := flag.Bool("check-zig", false, "only check that zig is the pinned release")
	flag.Parse()
	var err error
	if *checkZig {
		err = checkZigVersion(*lock, installedZig)
	} else {
		err = run(*lock, *system, &http.Client{Timeout: 10 * time.Minute})
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "fetchdeps:", err)
		os.Exit(1)
	}
}

// on is the libraries built for a system; an error when the lock file has
// some but none for it, as the worker cannot be built there.
func on(system string, deps []dep) ([]dep, error) {
	var out []dep
	for _, d := range deps {
		if d.System == system {
			out = append(out, d)
		}
	}
	if len(deps) > 0 && len(out) == 0 {
		return nil, fmt.Errorf("no libraries for %s", system)
	}
	return out, nil
}

// run fetches a system's libraries that are missing or out of date.
func run(lock, system string, client *http.Client) error {
	file, err := readLock(lock)
	if err != nil {
		return err
	}
	deps, err := on(system, file.Deps)
	if err != nil {
		return fmt.Errorf("%s: %w", lock, err)
	}
	root := filepath.Dir(lock)
	for _, d := range deps {
		rel, err := depDir(d.Dir)
		if err != nil {
			return fmt.Errorf("%s: %w", d.Name, err)
		}
		dir := filepath.Join(root, rel)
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

// depsRoot is the folder every dep is unpacked below, from the lock file's
// folder. Nothing else is ever emptied.
const depsRoot = "worker/deps"

// depDir checks the lock file's dir and returns it as a path from the lock
// file's folder. The folder is emptied before it is filled, so it must be
// strictly below depsRoot: not depsRoot itself, not absolute, not reaching
// out with "..".
func depDir(dir string) (string, error) {
	bad := fmt.Errorf("dir must be a folder below %s/, not %q", depsRoot, dir)
	if dir == "" || strings.Contains(dir, "\\") || filepath.IsAbs(filepath.FromSlash(dir)) {
		return "", bad
	}
	clean := path.Clean(dir)
	rest, ok := strings.CutPrefix(clean, depsRoot+"/")
	if !ok || rest == "" || rest == "." || rest == ".." || strings.HasPrefix(rest, "../") {
		return "", bad
	}
	rel := filepath.FromSlash(clean)
	if !filepath.IsLocal(rel) {
		return "", bad
	}
	return rel, nil
}

// lockFile is deps.lock.json: the Zig release the worker is written for and
// the prebuilt libraries.
type lockFile struct {
	Zig  string `json:"zig"`
	Deps []dep  `json:"deps"`
}

func readLock(path string) (lockFile, error) {
	var file lockFile
	raw, err := os.ReadFile(path)
	if err != nil {
		return file, err
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return file, fmt.Errorf("%s: %w", path, err)
	}
	return file, nil
}

// checkZigVersion fails unless the installed zig is the release the lock
// file pins: Zig is before 1.0 and the worker builds with one release only.
func checkZigVersion(lock string, installed func() (string, error)) error {
	file, err := readLock(lock)
	if err != nil {
		return err
	}
	if file.Zig == "" {
		return fmt.Errorf("%s names no zig release", lock)
	}
	got, err := installed()
	if err != nil {
		return fmt.Errorf("zig not found (%w); install zig %s, see docs/build.md", err, file.Zig)
	}
	if got != file.Zig {
		return fmt.Errorf("zig %s is installed, the worker needs zig %s (docs/build.md)", got, file.Zig)
	}
	return nil
}

// installedZig is the output of `zig version`.
func installedZig() (string, error) {
	out, err := exec.Command("zig", "version").Output()
	return strings.TrimSpace(string(out)), err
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
	if err := unzip(archive, dir, d.Strip, d.Keep); err != nil {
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

func unzip(archive []byte, dir string, strip int, keep []string) error {
	r, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}
	for _, f := range r.File {
		name, ok := stripped(f.Name, strip)
		if !ok || f.FileInfo().IsDir() || !kept(name, keep) {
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

// kept says whether a file of the archive is unpacked: keep is empty, or
// the name is one of its entries or inside one of its folders.
func kept(name string, keep []string) bool {
	if len(keep) == 0 {
		return true
	}
	for _, k := range keep {
		folder := strings.TrimSuffix(k, "/")
		if name == folder || strings.HasPrefix(name, folder+"/") {
			return true
		}
	}
	return false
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
