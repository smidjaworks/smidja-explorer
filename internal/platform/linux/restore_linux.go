package linux

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/contracts"
)

// entry is one item of a trash: its .trashinfo, its file and what it says.
type entry struct {
	info, file string
	deleted    time.Time
}

// restore puts back the newest entry whose file was at path and left at
// after or later (to the second, as a .trashinfo has it), by the trash's
// own rename; a name taken at path is ErrNameTaken and nothing moves.
func (b bin) restore(_ context.Context, path string, after time.Time) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	real, err := realPath(abs)
	if err != nil {
		return err
	}
	found, ok := b.newest(real, after.Truncate(time.Second))
	if !ok {
		return fmt.Errorf("%s: %w", abs, contracts.ErrNotInBin)
	}
	if _, err := os.Lstat(abs); err == nil {
		return fmt.Errorf("%s: %w", abs, contracts.ErrNameTaken)
	}
	return b.putBack(found, abs)
}

// putBack moves an entry's file to path, making the folders it was in when
// they are gone, then drops its .trashinfo.
func (b bin) putBack(found entry, path string) error {
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err == nil {
		err = b.move(found.file, path)
	}
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s: %w", path, contracts.ErrNameTaken)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", path, errors.Join(contracts.ErrNotRestored, err))
	}
	dropInfo(found.info)
	return nil
}

// newest is the newest entry for path in the trashes it can be in: the
// home trash and those of path's mount.
func (b bin) newest(path string, after time.Time) (entry, bool) {
	var best entry
	found := false
	for _, dir := range b.trashesOf(path) {
		e, ok := dir.newest(path, after)
		if ok && (!found || e.deleted.After(best.deleted)) {
			best, found = e, true
		}
	}
	return best, found
}

// trashesOf lists the trashes that may hold a file that was at path,
// without making any.
func (b bin) trashesOf(path string) []trashDir {
	var out []trashDir
	if home, err := b.home(); err == nil {
		out = append(out, trashDir{root: home})
	}
	if top, err := b.vols.top(path); err == nil {
		for _, root := range b.topRoots(top) {
			out = append(out, trashDir{root: root, top: top})
		}
	}
	return out
}

// newest is this trash's newest entry for path left at after or later, its
// file still there.
func (d trashDir) newest(path string, after time.Time) (entry, bool) {
	list, err := os.ReadDir(filepath.Join(d.root, "info"))
	if err != nil {
		return entry{}, false
	}
	var best entry
	found := false
	for _, item := range list {
		e, ok := d.entryFor(item.Name(), path, after)
		if ok && (!found || e.deleted.After(best.deleted)) {
			best, found = e, true
		}
	}
	return best, found
}

// entryFor reads the .trashinfo called name, and is its entry when it is
// for path, left at after or later, with its file there.
func (d trashDir) entryFor(name, path string, after time.Time) (entry, bool) {
	stem, ok := strings.CutSuffix(name, infoExt)
	if !ok {
		return entry{}, false
	}
	e := entry{info: filepath.Join(d.root, "info", name), file: d.filePath(stem)}
	text, err := os.ReadFile(e.info)
	if err != nil {
		return entry{}, false
	}
	info, err := parseInfo(text, time.Local)
	if err != nil || d.placeOf(info.Path) != path || info.Deleted.Before(after) {
		return entry{}, false
	}
	if _, err := os.Lstat(e.file); err != nil {
		return entry{}, false
	}
	e.deleted = info.Deleted
	return e, true
}
