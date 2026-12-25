package extensions

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/contracts"
	"reflib/internal/datafiles"
	"reflib/internal/extensions"
	"reflib/internal/extensions/pack"
)

// A package's files in the data folder (docs/design/extensions.md §14,
// smidja-extensions' distribution.md §4): each version unpacked side by
// side into extensions\<id>\<version>\, the app's own files, which only
// this file writes and removes (named in .golangci.yml). One version is
// in use, the row's Path; one more is kept for Go back.

// versionMark ends a version's folder when the version's own name is the
// folder in use: the same version installed again goes beside it.
const versionMark = "~"

// unpack writes files, a package's by path with /, into a new folder of
// the extension id's version below dataDir, never active, the folder in
// use. A folder of that name not in use is replaced. It returns the folder.
func unpack(dataDir, id, version, active string, files map[string][]byte) (string, error) {
	if !datafiles.ExtensionID(id) || !pack.Semantic(version) {
		return "", fmt.Errorf("unpack: %q %q is not an extension's id and version", id, version)
	}
	dir := versionDir(dataDir, id, version, active)
	if err := removeTree(dataDir, dir, nil); err != nil {
		return "", err
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int { // a manifest last: without one a version is not whole
		return cmp.Or(cmp.Compare(manifestLast(a), manifestLast(b)), strings.Compare(a, b))
	})
	for _, name := range names {
		if err := writeInside(dir, name, files[name]); err != nil {
			removeQuietly(dataDir, dir)
			return "", err
		}
	}
	return dir, nil
}

// manifestLast is 1 for a manifest's file, at the package's root, 0 for another.
func manifestLast(name string) int {
	if slices.Contains(extensions.ManifestNames(), name) {
		return 1
	}
	return 0
}

// whole says whether a version's folder was unpacked to its end: its
// manifest, written last and removed first, is there.
func whole(dir string) bool {
	return slices.ContainsFunc(extensions.ManifestNames(), func(name string) bool {
		_, err := os.Stat(filepath.Join(dir, name))
		return err == nil
	})
}

// versionDir is the folder version is unpacked into: named by it, or by it
// and a mark when that is the folder in use.
func versionDir(dataDir, id, version, active string) string {
	base := filepath.Join(dataDir, datafiles.ExtensionDir(id))
	dir := filepath.Join(base, version)
	for n := 1; samePath(dir, active); n++ {
		dir = filepath.Join(base, fmt.Sprintf("%s%s%d", version, versionMark, n))
	}
	return dir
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

// versionFolders are the folders of the extension id's versions unpacked
// below dataDir, by path; none is no error.
func versionFolders(dataDir, id string) []string {
	base := filepath.Join(dataDir, datafiles.ExtensionDir(id))
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil
	}
	var out []string
	for _, d := range entries {
		if d.IsDir() && pack.Semantic(versionOfFolder(d.Name())) {
			out = append(out, filepath.Join(base, d.Name()))
		}
	}
	return out
}

// versionFolder says whether name is one of versionDir's: a version, and
// maybe a mark and a number after it.
func versionFolder(name string) bool {
	version, n, marked := strings.Cut(name, versionMark)
	return pack.Semantic(version) && (!marked || n != "" && strings.Trim(n, "0123456789") == "")
}

// versionOfFolder is the version a version's folder holds, by its name.
func versionOfFolder(name string) string {
	v, _, _ := strings.Cut(filepath.Base(name), versionMark)
	return v
}

// previousFolder is the version of e kept for Go back beside the one in use,
// unpacked whole; "" for none. It is the one e remembers, by its name, as
// another may be an update a crash cut short; for an e that remembers none,
// replaced before it was, any other version there.
func previousFolder(dataDir string, e contracts.Extension) string {
	kept := e.Previous.Path
	for _, dir := range versionFolders(dataDir, e.ID) {
		if kept != "" && !contracts.SameName(filepath.Base(dir), filepath.Base(kept)) {
			continue
		}
		if !samePath(dir, e.Path) && whole(dir) {
			return dir
		}
	}
	return ""
}

// keepVersions removes the extension id's files below dataDir but the
// folders keep: the versions before them, and what an earlier form of the
// data folder left beside them.
func keepVersions(dataDir, id string, keep ...string) error {
	return removeTree(dataDir, filepath.Join(dataDir, datafiles.ExtensionDir(id)), keep)
}

// removeUnpacked removes everything of the extension id unpacked below
// dataDir.
func removeUnpacked(dataDir, id string) error {
	return keepVersions(dataDir, id)
}

// removeTree removes dir below dataDir's extensions folder but the folders
// keep: every file the data folder's list names as an extension's, then
// its folders, deepest first, when empty. Nothing there is no error.
func removeTree(dataDir, dir string, keep []string) error {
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
		case d.IsDir() && slices.ContainsFunc(keep, func(k string) bool { return samePath(k, path) }):
			return filepath.SkipDir
		case d.IsDir():
			dirs = append(dirs, path)
		case datafiles.In(datafiles.ExtensionsFolder, rel) == datafiles.Extension:
			files = append(files, path)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove an extension's files: %w", err)
	}
	slices.SortStableFunc(files, func(a, b string) int {
		return cmp.Compare(manifestLast(filepath.Base(b)), manifestLast(filepath.Base(a)))
	})
	for _, f := range files {
		if err := os.Remove(f); err != nil {
			return fmt.Errorf("remove an extension's files: %w", err)
		}
	}
	slices.Reverse(dirs)
	for _, d := range dirs {
		_ = os.Remove(d) // a folder holding a file the list does not name, or one kept, stays
	}
	return nil
}

// removeQuietly removes a folder of an extension's files below dataDir,
// logging what stays.
func removeQuietly(dataDir, dir string) {
	if err := removeTree(dataDir, dir, nil); err != nil {
		logger.Error("remove an extension's files", "folder", dir, "err", err)
	}
}

// samePath says whether two paths name the same folder.
func samePath(a, b string) bool {
	return a != "" && b != "" && contracts.SamePath(filepath.Clean(a), filepath.Clean(b))
}
