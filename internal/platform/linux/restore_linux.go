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
	path       string // where the file was
	deleted    time.Time
}

// restore puts back the newest entry whose file was at path and left at
// after or later (to the second, as a .trashinfo has it), by the trash's
// own rename; a name taken at path is ErrNameTaken and nothing moves.
func (b bin) restore(ctx context.Context, path string, after time.Time) error {
	return b.restoreAll(ctx, []contracts.Binned{{Path: path, After: after}})[0]
}

// restoreAll is restore of many files, each trash read once.
func (b bin) restoreAll(_ context.Context, items []contracts.Binned) []error {
	errs := make([]error, len(items))
	read := map[string][]entry{}
	for i, it := range items {
		errs[i] = b.restoreOne(it, read)
	}
	return errs
}

// restoreOne puts one file back; read are the trashes read so far, by their
// folder.
func (b bin) restoreOne(it contracts.Binned, read map[string][]entry) error {
	abs, err := filepath.Abs(it.Path)
	if err != nil {
		return err
	}
	real, err := realPath(abs)
	if err != nil {
		return err
	}
	found, ok := b.newest(real, it.After.Truncate(time.Second), read)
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

// newest is the newest entry for path left at after or later, its file
// still there, in the trashes it can be in: the home trash and those of
// path's mount.
func (b bin) newest(path string, after time.Time, read map[string][]entry) (entry, bool) {
	var best entry
	found := false
	for _, dir := range b.trashesOf(path) {
		list, ok := read[dir.root]
		if !ok {
			list = dir.entries()
			read[dir.root] = list
		}
		for _, e := range list {
			if e.path != path || e.deleted.Before(after) || (found && !e.deleted.After(best.deleted)) {
				continue
			}
			if _, err := os.Lstat(e.file); err == nil {
				best, found = e, true
			}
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

// entries are this trash's entries, those whose .trashinfo can be read.
func (d trashDir) entries() []entry {
	list, err := os.ReadDir(filepath.Join(d.root, "info"))
	if err != nil {
		return nil
	}
	out := make([]entry, 0, len(list))
	for _, item := range list {
		if e, ok := d.entryOf(item.Name()); ok {
			out = append(out, e)
		}
	}
	return out
}

// entryOf reads the .trashinfo called name.
func (d trashDir) entryOf(name string) (entry, bool) {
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
	if err != nil {
		return entry{}, false
	}
	e.path, e.deleted = d.placeOf(info.Path), info.Deleted
	return e, true
}
