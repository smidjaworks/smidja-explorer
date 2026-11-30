package contracts

import (
	"context"
	"slices"
	"time"
)

// Pins: folders and files at the top of the sidebar (ADR 0041)

type PinID int64

// PinKind says whether a pin is a folder or a file.
type PinKind string

const (
	PinDir  PinKind = "dir"
	PinFile PinKind = "file"
)

// Pin is one folder or file the owner keeps at hand. It follows the row of
// its target, so a rename or a move made in the app keeps it; when that row
// is gone, Path is where the target was last known to be.
type Pin struct {
	ID   PinID
	Kind PinKind
	// Dir is the folder pinned and File the file pinned: one of the two, or
	// neither when the target's row is gone or was never stored.
	Dir  DirID
	File FileID
	// Path is the target's path: from its row while there is one, else the
	// last one known.
	Path string
	// Label is the pin's own name; empty shows the target's name.
	Label string
	// Icon is a design-system icon name, and Tint "ink", "cool" or "warm".
	Icon     string
	Tint     string
	Position int // from 0, in the owner's order
	Created  time.Time
}

// PinStore keeps the pins in the owner's order. Positions are always 0 to
// n-1: every change that adds, moves or removes one numbers them again.
type PinStore interface {
	// Pins lists every pin by position.
	Pins(ctx context.Context) ([]Pin, error)
	// AddPin stores a pin of p.Kind at p.Path with its label, icon and tint,
	// at position at (held between 0 and the end), and returns it. It is
	// linked to the row of the folder or file at that path when there is
	// one: a folder by its path, a file by its folder and name.
	AddPin(ctx context.Context, p Pin, at int) (Pin, error)
	// UpdatePin writes a pin's label, icon and tint, and its kind and path.
	// A new path, or a pin without a row, is linked again to the row at its
	// path, as AddPin does: Look again and "Point it at another folder".
	// ErrNoRow for a pin it does not know.
	UpdatePin(ctx context.Context, p Pin) error
	// MovePin puts a pin at another position, held between 0 and the end.
	MovePin(ctx context.Context, id PinID, to int) error
	// RemovePin removes a pin; never its folder or file.
	RemovePin(ctx context.Context, id PinID) error
}

// Reordered is ids with id taken out and put back at position to, held
// between 0 and the end. ids without id comes back unchanged.
func Reordered[T comparable](ids []T, id T, to int) []T {
	at := slices.Index(ids, id)
	if at < 0 {
		return ids
	}
	out := slices.Delete(slices.Clone(ids), at, at+1)
	return slices.Insert(out, max(0, min(to, len(out))), id)
}

// ReorderedBlock is ids with the elements of block taken out and put back
// together, in block's order, at position to of what is left, held between
// 0 and the end. Elements of block not in ids are left out.
func ReorderedBlock[T comparable](ids, block []T, to int) []T {
	in := map[T]bool{}
	for _, id := range ids {
		in[id] = true
	}
	moved := []T{}
	taken := map[T]bool{}
	for _, id := range block {
		if in[id] && !taken[id] {
			moved, taken[id] = append(moved, id), true
		}
	}
	rest := make([]T, 0, len(ids))
	for _, id := range ids {
		if !taken[id] {
			rest = append(rest, id)
		}
	}
	return slices.Insert(rest, max(0, min(to, len(rest))), moved...)
}
