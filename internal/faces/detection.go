package faces

import (
	"cmp"
	"context"
	"errors"
	"slices"

	c "reflib/internal/contracts"
)

// Detection is a detector's part of the pipeline (ADR 0074 §2): the
// views it looks through, then the faces of all of them joined and
// filtered.
type Detection struct {
	Views   []Planner
	Filters []Filter
	Overlap float64 // the shared area from which two faces are one
	Most    int     // the most faces of a picture kept
}

// Signature names the detection's steps, for its model's marker.
func (d Detection) Signature() string {
	return Signature(d.Views) + "|" + Signature(d.Filters)
}

// Look is one look of the detector through a view: the faces it found
// placed in the picture, best first, those a view's edge cuts left out,
// and the size of the picture after its orientation.
type Look func(ctx context.Context, v View) (found []c.Face, width, height int, err error)

// ErrNoWhole is a detection whose first view is not Whole.
var ErrNoWhole = errors.New("faces: the first view is not whole")

// Detect looks through every view and returns the picture's faces, best
// first, and its size. The first view, Whole, gives the size the others
// are planned by; a planner that looks only when none was found is passed
// over once a face is.
func (d Detection) Detect(ctx context.Context, size int, look Look) ([]c.Face, int, int, error) {
	if len(d.Views) == 0 {
		return nil, 0, 0, ErrNoWhole
	}
	if _, ok := d.Views[0].(Whole); !ok {
		return nil, 0, 0, ErrNoWhole
	}
	found, width, height, err := look(ctx, View{Fit: true})
	if err != nil {
		return nil, 0, 0, err
	}
	for _, p := range d.Views[1:] {
		if p.IfNone() && len(d.kept(found, width, height)) > 0 {
			continue
		}
		for _, v := range p.Views(width, height, size) {
			more, _, _, err := look(ctx, v)
			if err != nil {
				return nil, 0, 0, err
			}
			found = append(found, more...)
		}
	}
	return d.kept(found, width, height), width, height, nil
}

// kept are the faces of every view joined, the overlaps of a better one
// dropped, and those the filters keep, best first, at most Most.
func (d Detection) kept(found []c.Face, width, height int) []c.Face {
	var out []c.Face
	for _, f := range KeepFaces(found, d.Overlap, len(found)) {
		if d.passes(f, width, height) {
			out = append(out, f)
		}
		if len(out) == d.Most {
			break
		}
	}
	return out
}

// passes says whether every filter keeps the face.
func (d Detection) passes(f c.Face, width, height int) bool {
	for _, flt := range d.Filters {
		if !flt.Keep(f, width, height) {
			return false
		}
	}
	return true
}

// KeepFaces is Keep for faces placed in a picture: by score, highest
// first, a face is kept unless it overlaps one already kept by more than
// overlap. At most limit are kept; equal scores keep the order given.
func KeepFaces(found []c.Face, overlap float64, limit int) []c.Face {
	sorted := slices.Clone(found)
	slices.SortStableFunc(sorted, func(a, b c.Face) int { return cmp.Compare(b.Score, a.Score) })
	var kept []c.Face
	for _, f := range sorted {
		if len(kept) >= limit {
			break
		}
		if !slices.ContainsFunc(kept, func(k c.Face) bool { return k.Box().Overlap(f.Box()) > overlap }) {
			kept = append(kept, f)
		}
	}
	return kept
}
