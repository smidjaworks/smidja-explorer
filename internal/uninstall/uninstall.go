// Package uninstall finds and removes the app's own files in the data
// folder and the models folder, by name, for the uninstaller when the
// owner ticks them (ADR 0058, board 121). It never removes a file it does
// not know by name or a folder that is not empty, never follows a link,
// and never touches a library folder: those are not in either folder.
// ADR 0033 is about the owner's files; these are the app's, and they are
// deleted for good, after the uninstaller asked once more.
package uninstall

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Found is what one folder holds of the app's: its files, the folders
// that are the app's, and their size.
type Found struct {
	Root  string
	Files []string
	// Dirs are taken out when they are left empty, the deepest first;
	// Root last.
	Dirs  []string
	Bytes int64
}

// Removed is what a removal did: how many files went, and the files and
// folders that stayed, the root among them while it holds anything.
type Removed struct {
	Files int
	Left  []string
}

// Remove deletes f's files, then its folders that are left empty, deepest
// first, then the root when it is left empty. A file that cannot be
// removed is listed and the rest go on.
func Remove(f Found) Removed {
	var out Removed
	for _, p := range f.Files {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
			out.Left = append(out.Left, p)
			continue
		}
		out.Files++
	}
	dirs := slices.Clone(f.Dirs)
	slices.SortStableFunc(dirs, func(a, b string) int { return len(b) - len(a) })
	for _, d := range append(dirs, f.Root) {
		removeEmptyDir(d)
	}
	if exists(f.Root) {
		out.Left = append(out.Left, f.Root)
	}
	return out
}

// removeEmptyDir takes out a folder that holds nothing; one that holds
// anything stays: os.Remove does not remove a folder with contents.
func removeEmptyDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) > 0 {
		return
	}
	_ = os.Remove(dir)
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// collector gathers files and folders with their sizes.
type collector struct{ f *Found }

// file adds a regular file; a link or anything else is not taken.
func (c collector) file(path string) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return
	}
	c.f.Files = append(c.f.Files, path)
	c.f.Bytes += info.Size()
}

// tree adds a folder that is the app's with everything below it. A link
// inside is neither followed nor taken, so its folder stays.
func (c collector) tree(dir string) {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return
	}
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return filepath.SkipDir // a folder that cannot be read is left as it is
		}
		switch {
		case d.Type()&fs.ModeSymlink != 0 || d.Type()&fs.ModeIrregular != 0:
			return skip(d)
		case d.IsDir():
			c.f.Dirs = append(c.f.Dirs, path)
		default:
			c.file(path)
		}
		return nil
	})
}

// skip does not go into a folder link.
func skip(d fs.DirEntry) error {
	if d.IsDir() {
		return filepath.SkipDir
	}
	return nil
}

// names lists a folder's entries; none when it cannot be read.
func names(dir string) []fs.DirEntry {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	return entries
}

// lower is a name as compared: Windows' names are not case-sensitive.
func lower(name string) string { return strings.ToLower(name) }
