// Package dbcopy names and lists the copies of a database file, kept beside
// it or, the scheduled ones, in a folder the owner chose (places.go), and
// keeps the restore the owner chose for the next start (board 122).
// Standard library and smallfile only: smidja lists the copies and writes a restore with it
// when the app is not running.
package dbcopy

import (
	"cmp"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"reflib/internal/contracts"
)

// The kinds of copy, each named <file><infix><when>.bak beside the file,
// <when> in UTC to the millisecond, so the names of a kind sort in the
// order the copies were made.
const (
	// Update is the copy made before a schema change; the last few are kept.
	Update = "update"
	// Scheduled is the copy made on the schedule while the app runs; as
	// many are kept as the setting says.
	Scheduled = "scheduled"
	// BeforeRestore is the file as it was before a restore took its place;
	// the newest few are kept, and always the oldest (sqlitedb.KeepBeforeRestore).
	BeforeRestore = "before_restore"
)

// Kinds are every kind of copy, in the order of the table above.
var Kinds = []string{Update, Scheduled, BeforeRestore}

// infixes are the kinds' parts of a name.
var infixes = map[string]string{
	Update:        ".before-migration-",
	Scheduled:     ".scheduled-",
	BeforeRestore: ".before-restore-",
}

const (
	ext    = ".bak"
	layout = "20060102T150405.000Z"
	// legacySuffix is the one copy before a schema change older builds
	// made; it counts as the oldest of its kind.
	legacySuffix = ".before-migration.bak"
)

// Copy is one copy of a file.
type Copy struct {
	Path  string
	Kind  string
	Made  time.Time // the time in its name; the modified time of the legacy copy
	Bytes int64
}

// Name is the name of the copy of the file at path of a kind made at a time.
func Name(path, kind string, at time.Time) string {
	return path + infixes[kind] + at.UTC().Format(layout) + ext
}

// Parse says whether name is, by its file's name, a copy of the file at
// path, of which kind and when it was made. The legacy copy is not parsed.
func Parse(path, name string) (kind string, made time.Time, ok bool) {
	base, file := filepath.Base(path), filepath.Base(name)
	for _, k := range Kinds {
		if at, ok := stampIn(base, file, infixes[k]); ok {
			return k, at, true
		}
	}
	return "", time.Time{}, false
}

// stampIn is the time in name when it is <base><infix><when>.bak.
func stampIn(base, name, infix string) (time.Time, bool) {
	when, ok := strings.CutPrefix(name, base+infix)
	if !ok {
		return time.Time{}, false
	}
	when, ok = strings.CutSuffix(when, ext)
	if !ok {
		return time.Time{}, false
	}
	t, err := time.Parse(layout, when)
	return t, err == nil
}

// List lists the copies of the file at path of the kinds named, the oldest
// first: by the time in their names, the legacy copy first. A missing
// folder holds none. The scheduled copies are those beside the file and in
// the folders the owner chose for them, as far as those can be reached.
func List(path string, kinds ...string) ([]Copy, error) {
	legacy, stamped, err := listIn(filepath.Dir(path), path, kinds...)
	if err != nil {
		return nil, err
	}
	if slices.Contains(kinds, Scheduled) {
		stamped = append(stamped, elsewhere(path)...)
	}
	slices.SortFunc(stamped, func(a, b Copy) int {
		return cmp.Or(a.Made.Compare(b.Made), strings.Compare(a.Path, b.Path))
	})
	return append(legacy, stamped...), nil
}

// Beside lists only the copies in the folder of the file at path.
func Beside(path string, kinds ...string) ([]Copy, error) {
	legacy, stamped, err := listIn(filepath.Dir(path), path, kinds...)
	slices.SortFunc(stamped, func(a, b Copy) int { return a.Made.Compare(b.Made) })
	return append(legacy, stamped...), err
}

// listIn lists the copies in folder of the file at path: the legacy copy,
// and those with a time in their name, in no order.
func listIn(folder, path string, kinds ...string) (legacy, stamped []Copy, err error) {
	legacy, stamped = []Copy{}, []Copy{}
	entries, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return legacy, stamped, nil
	}
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		name := filepath.Join(folder, e.Name())
		if e.Name() == filepath.Base(path)+legacySuffix && slices.Contains(kinds, Update) {
			legacy = append(legacy, described(name, Update, time.Time{}))
		} else if kind, at, ok := Parse(path, name); ok && slices.Contains(kinds, kind) {
			stamped = append(stamped, described(name, kind, at))
		}
	}
	return legacy, stamped, nil
}

// described is a copy with its size, and the modified time when its name
// gives none.
func described(path, kind string, made time.Time) Copy {
	c := Copy{Path: path, Kind: kind, Made: made}
	if info, err := os.Stat(path); err == nil {
		c.Bytes = info.Size()
		if made.IsZero() {
			c.Made = info.ModTime()
		}
	}
	return c
}

// Infix is a kind's part of a copy's name: <file><infix><when>.bak.
func Infix(kind string) string { return infixes[kind] }

// Newest is the last of a list; the zero Copy when it is empty.
func Newest(all []Copy) Copy {
	if len(all) == 0 {
		return Copy{}
	}
	return all[len(all)-1]
}

// Of is the copy at path, a copy of the file at file, of the kinds named;
// false when there is no such copy.
func Of(file, path string, kinds ...string) (Copy, bool) {
	all, err := List(file, kinds...)
	if err != nil {
		return Copy{}, false
	}
	i := slices.IndexFunc(all, func(c Copy) bool { return contracts.SamePath(c.Path, path) })
	if i < 0 {
		return Copy{}, false
	}
	return all[i], true
}
