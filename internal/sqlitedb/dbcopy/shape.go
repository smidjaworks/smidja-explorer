package dbcopy

import (
	"errors"
	"path/filepath"
	"slices"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/shape"
)

// The copies as smidja restore and the app's pipe answer them (ADR 0062).

// ErrNoCopy says no copy matches what smidja restore named.
var ErrNoCopy = errors.New("no copy of the library matches")

// ErrSeveral says several copies match what smidja restore named.
var ErrSeveral = errors.New("several copies of the library match; name one by its time to the second or its file")

// Shaped is every copy of the library at lib, newest first, and the restore
// that waits, in the public shape.
func Shaped(lib string) (shape.Copies, error) {
	all, err := List(lib, Kinds...)
	if err != nil {
		return shape.Copies{}, err
	}
	out := shape.Copies{Copies: make([]shape.Copy, 0, len(all))}
	for _, c := range slices.Backward(all) {
		out.Copies = append(out.Copies, shapeOf(c))
	}
	p, err := ReadPending(filepath.Dir(lib))
	if err != nil {
		return out, err
	}
	if c, ok := Of(lib, p.Path, Kinds...); p.Waiting() && ok {
		s := shapeOf(c)
		out.Pending = &s
	}
	return out, nil
}

// shapeOf is a copy in the public shape.
func shapeOf(c Copy) shape.Copy {
	return shape.Copy{Made: c.Made.UTC().Format(time.RFC3339), Kind: c.Kind, Bytes: c.Bytes, FullPath: c.Path}
}

// whenLayouts are the ways smidja restore takes a time, in the local zone.
var whenLayouts = []string{"2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02T15:04", "2006-01-02 15:04"}

// Find is the one copy of the library at lib that named names: its file,
// full or by name, or the time it was made in the local zone, to the
// minute or the second, as smidja restore --list shows it.
func Find(lib, named string) (Copy, error) {
	all, err := List(lib, Kinds...)
	if err != nil {
		return Copy{}, err
	}
	var found []Copy
	for _, c := range all {
		if matches(c, named) {
			found = append(found, c)
		}
	}
	switch len(found) {
	case 0:
		return Copy{}, ErrNoCopy
	case 1:
		return found[0], nil
	}
	return Copy{}, ErrSeveral
}

// matches says whether named names the copy.
func matches(c Copy, named string) bool {
	if contracts.SamePath(c.Path, named) || contracts.SameName(filepath.Base(c.Path), named) {
		return true
	}
	local := c.Made.Local()
	for _, layout := range whenLayouts {
		if local.Format(layout) == named {
			return true
		}
	}
	return false
}
