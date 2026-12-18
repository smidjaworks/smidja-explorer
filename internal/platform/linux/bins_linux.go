package linux

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// trashDir is one trash: a folder holding info and files.
type trashDir struct {
	root string
	// top is the topdir its Paths may be relative to; empty for the home
	// trash, whose Paths are absolute.
	top string
}

func (d trashDir) infoPath(name string) string {
	return filepath.Join(d.root, "info", name+infoExt)
}

func (d trashDir) filePath(name string) string { return filepath.Join(d.root, "files", name) }

// pathOf is what the trash's .trashinfo says of a file at path: relative to
// the topdir when it is below it, as the specification has it, else as it is.
func (d trashDir) pathOf(path string) string {
	if d.top == "" {
		return path
	}
	rel, err := filepath.Rel(d.top, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return path
	}
	return rel
}

// placeOf is where a Path read from this trash's .trashinfo is.
func (d trashDir) placeOf(path string) string {
	if filepath.IsAbs(path) || d.top == "" {
		return filepath.Clean(path)
	}
	return filepath.Join(d.top, path)
}

// homeFor is the home trash, made when missing, if it is on dev: the trash
// of a file on the home's device.
func (b bin) homeFor(dev uint64) (trashDir, bool) {
	root, err := b.home()
	if err != nil {
		return trashDir{}, false
	}
	if d, err := b.vols.device(root); err != nil || d != dev {
		return trashDir{}, false
	}
	if os.MkdirAll(filepath.Dir(root), 0o700) != nil || !b.usable(root, dev) {
		return trashDir{}, false
	}
	return trashDir{root: root}, true
}

// topFor is the trash of the mount a file on dev at path is under: the
// shared $topdir/.Trash/$uid where the administrator made .Trash for it,
// else $topdir/.Trash-$uid, made when missing.
func (b bin) topFor(path string, dev uint64) (trashDir, bool) {
	top, err := b.vols.top(path)
	if err != nil {
		return trashDir{}, false
	}
	for _, root := range b.topRoots(top) {
		if b.usable(root, dev) {
			return trashDir{root: root, top: top}, true
		}
	}
	return trashDir{}, false
}

// topRoots are the trashes a mount at top may have for this user, the
// shared one first where its .Trash passes the specification's checks: a
// folder, not a link, with the sticky bit.
func (b bin) topRoots(top string) []string {
	uid := strconv.Itoa(b.uid)
	own := filepath.Join(top, ".Trash-"+uid)
	shared := filepath.Join(top, ".Trash")
	info, err := os.Lstat(shared)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSticky == 0 {
		return []string{own}
	}
	return []string{filepath.Join(shared, uid), own}
}

// usable makes the trash at root where it is missing, and reports whether
// it, its info and its files are folders of this user's, none a link, and
// on dev: a file renamed into it then stays on its device.
func (b bin) usable(root string, dev uint64) bool {
	for _, dir := range []string{root, filepath.Join(root, "info"), filepath.Join(root, "files")} {
		if !b.ownDir(dir) {
			return false
		}
	}
	d, err := b.vols.device(root)
	return err == nil && d == dev
}

// ownDir makes a folder only this user may enter where none is, and
// reports whether what is there is a folder of this user's and no link.
func (b bin) ownDir(dir string) bool {
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return false
	}
	info, err := os.Lstat(dir)
	return err == nil && info.IsDir() && ownerOf(info) == b.uid
}
