package extensions

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/datafiles"
)

// An archive's files in the data folder (docs/design/extensions.md §14):
// unpacked into extensions\<id>\, the app's own files, which only this
// file writes and removes (named in .golangci.yml).

// unpack writes files, a package's by path with /, into the folder of the
// extension id below dataDir, which must not hold anything of another
// extension's: what an earlier unpack left there is removed first. It
// returns the folder.
func unpack(dataDir, id string, files map[string][]byte) (string, error) {
	if !datafiles.ExtensionID(id) {
		return "", fmt.Errorf("unpack: %q is not an extension's id", id)
	}
	dir := filepath.Join(dataDir, datafiles.ExtensionDir(id))
	if err := removeUnpacked(dataDir, id); err != nil {
		return "", err
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if err := writeInside(dir, name, files[name]); err != nil {
			removeQuietly(dataDir, id)
			return "", err
		}
	}
	return dir, nil
}

// writeInside writes one file below dir, its path checked to stay inside
// and to name the file it says: no part ends in a dot or a space, which
// Windows drops (the package check refuses them too).
func writeInside(dir, name string, data []byte) error {
	rel := filepath.FromSlash(name)
	if !filepath.IsLocal(rel) {
		return fmt.Errorf("unpack: %q leaves the folder", name)
	}
	for _, part := range strings.Split(name, "/") {
		if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return fmt.Errorf("unpack: %q has a part ending in a dot or a space", name)
		}
	}
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("unpack: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("unpack: %w", err)
	}
	return nil
}

// removeUnpacked removes the archive of the extension id unpacked below
// dataDir: every file the data folder's list names as an extension's, then
// its folders, deepest first, when empty. Nothing there is no error.
func removeUnpacked(dataDir, id string) error {
	dir := filepath.Join(dataDir, datafiles.ExtensionDir(id))
	folder := filepath.Join(dataDir, datafiles.ExtensionsFolder)
	var files, dirs []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(folder, path)
		switch {
		case err != nil:
			return err
		case d.IsDir():
			dirs = append(dirs, path)
		case datafiles.In(datafiles.ExtensionsFolder, rel) == datafiles.Extension:
			files = append(files, path)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove the unpacked archive: %w", err)
	}
	for _, f := range files {
		if err := os.Remove(f); err != nil {
			return fmt.Errorf("remove the unpacked archive: %w", err)
		}
	}
	slices.Reverse(dirs)
	for _, d := range dirs {
		_ = os.Remove(d) // a folder holding a file the list does not name stays
	}
	return nil
}

// removeQuietly removes an unpack that failed, logging what stays.
func removeQuietly(dataDir, id string) {
	if err := removeUnpacked(dataDir, id); err != nil {
		logger.Error("remove a failed unpack", "extension", id, "err", err)
	}
}
