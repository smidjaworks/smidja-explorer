package pack

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"maps"
	"slices"
	"strings"
)

// The paths the packer adds.
const (
	FilesPath     = "META/files.sha256"
	SignaturePath = "META/signature"
)

// Limits bound a package.
type Limits struct {
	MaxSize     int64 // the zip's bytes
	MaxFiles    int   // its entries
	MaxUnpacked int64 // all its files unpacked
}

// DefaultLimits are the family's limits for an extension: 256 MiB, 5,000
// entries, 1 GiB unpacked.
var DefaultLimits = Limits{MaxSize: 256 << 20, MaxFiles: 5000, MaxUnpacked: 1 << 30}

// Package is a checked container.
type Package struct {
	SHA256 string            // of the whole file, hex
	Size   int64             // of the whole file
	Files  map[string][]byte // every regular file, META included, by path
	Key    ed25519.PublicKey // the signer; nil when not signed
}

// Check reads data as the family's container and checks it whole: its
// paths, its limits, every file's hash and the signature. It knows nothing
// of the manifests (Read does).
func Check(data []byte, limits Limits) (*Package, error) {
	if int64(len(data)) > limits.MaxSize {
		return nil, refuse(ReasonLimits, "%d bytes, the limit is %d", len(data), limits.MaxSize)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) { // an insecure path is refused below, as a path
		return nil, refuse(ReasonZip, "not a zip: %v", err)
	}
	files, err := readEntries(zr, limits)
	if err != nil {
		return nil, err
	}
	if err := checkHashes(files); err != nil {
		return nil, err
	}
	sum := sha256.Sum256(data)
	p := &Package{SHA256: hex.EncodeToString(sum[:]), Size: int64(len(data)), Files: files}
	if p.Key, err = signer(files); err != nil {
		return nil, err
	}
	return p, nil
}

// readEntries reads every regular file, checking each path and the limits.
func readEntries(zr *zip.Reader, limits Limits) (map[string][]byte, error) {
	if len(zr.File) > limits.MaxFiles {
		return nil, refuse(ReasonLimits, "%d entries, the limit is %d", len(zr.File), limits.MaxFiles)
	}
	files := map[string][]byte{}
	seen := map[string]bool{}
	var total int64
	for _, f := range zr.File {
		if err := checkPath(f, seen); err != nil {
			return nil, err
		}
		if f.FileInfo().IsDir() {
			continue
		}
		body, err := readFile(f, limits.MaxUnpacked-total)
		if err != nil {
			return nil, err
		}
		total += int64(len(body))
		files[f.Name] = body
	}
	return files, nil
}

// checkPath refuses a link, a path that is not relative with /, one with
// a part ending in a dot or a space (Windows drops those, so run.exe. is
// run.exe there), or one twice with letter case ignored.
func checkPath(f *zip.File, seen map[string]bool) error {
	name := f.Name
	mode := f.Mode()
	if mode&^(0o777|1<<31) != 0 && !mode.IsDir() {
		return refuse(ReasonLink, "%q is not a regular file", name)
	}
	trimmed := strings.TrimSuffix(name, "/")
	if trimmed == "" || strings.HasPrefix(name, "/") || strings.ContainsAny(name, "\\:\x00") {
		return refuse(ReasonPath, "path %q is not allowed", name)
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == "" || strings.HasSuffix(seg, ".") || strings.HasSuffix(seg, " ") {
			return refuse(ReasonPath, "path %q is not allowed", name)
		}
	}
	key := strings.ToLower(trimmed)
	if seen[key] {
		return refuse(ReasonCaseTwin, "path %q is in the zip twice (letter case ignored)", name)
	}
	seen[key] = true
	return nil
}

// readFile reads an entry, refusing it past room bytes.
func readFile(f *zip.File, room int64) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, refuse(ReasonZip, "%s: %v", f.Name, err)
	}
	defer func() { _ = rc.Close() }()
	body, err := io.ReadAll(io.LimitReader(rc, room+1))
	if err != nil {
		return nil, refuse(ReasonZip, "%s: %v", f.Name, err)
	}
	if int64(len(body)) > room {
		return nil, refuse(ReasonLimits, "unpacked, the files pass the limit")
	}
	return body, nil
}

// checkHashes checks META/files.sha256: sorted, LF, every other file listed
// once with its hash, nothing listed that is not there. Files are visited in
// path order, so a package wrong in two ways is always refused for the same.
func checkHashes(files map[string][]byte) error {
	list, ok := files[FilesPath]
	if !ok {
		return refuse(ReasonListFormat, "%s is missing", FilesPath)
	}
	listed, err := parseHashes(list)
	if err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if name == FilesPath || name == SignaturePath {
			continue
		}
		want, ok := listed[name]
		if !ok {
			return refuse(ReasonUnlisted, "%s is not listed in %s", name, FilesPath)
		}
		sum := sha256.Sum256(files[name])
		if hex.EncodeToString(sum[:]) != want {
			return refuse(ReasonHashMismatch, "%s does not match its hash", name)
		}
		delete(listed, name)
	}
	if len(listed) > 0 {
		return refuse(ReasonMissingFile, "%s is listed but not in the zip", slices.Sorted(maps.Keys(listed))[0])
	}
	return nil
}

// parseHashes reads the list: "<sha256>  <path>" lines, LF, sorted by path.
func parseHashes(list []byte) (map[string]string, error) {
	text := string(list)
	if text == "" || !strings.HasSuffix(text, "\n") || strings.Contains(text, "\r") {
		return nil, refuse(ReasonListFormat, "%s: lines end with LF, the last one too", FilesPath)
	}
	listed := map[string]string{}
	var order []string
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		sum, name, ok := strings.Cut(line, "  ")
		if !ok || len(sum) != 64 || strings.ToLower(sum) != sum || name == "" {
			return nil, refuse(ReasonListFormat, "%s: line %q is not \"<sha256>  <path>\"", FilesPath, line)
		}
		if _, err := hex.DecodeString(sum); err != nil {
			return nil, refuse(ReasonListFormat, "%s: %q is not hex", FilesPath, sum)
		}
		if _, dup := listed[name]; dup {
			return nil, refuse(ReasonListFormat, "%s: %s is listed twice", FilesPath, name)
		}
		listed[name] = sum
		order = append(order, name)
	}
	if !slices.IsSorted(order) {
		return nil, refuse(ReasonListFormat, "%s is not sorted by path", FilesPath)
	}
	return listed, nil
}
