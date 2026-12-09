// Package facebench measures a face pipeline on labelled public photos
// (ADR 0074 §5): WIDER FACE's boxes read from its ground-truth file, a
// detector's faces matched against them, and the faces found and missed
// by size, with the false ones. Pure: the test that runs it reads the
// photos and runs the models; never the owner's folders.
package facebench

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// Box is a face's box in a picture's pixels.
type Box struct{ X, Y, W, H float64 }

// Side is the box's shorter side.
func (b Box) Side() float64 { return min(b.W, b.H) }

// Overlap is the boxes' shared area over their joined area.
func (b Box) Overlap(o Box) float64 {
	w := min(b.X+b.W, o.X+o.W) - max(b.X, o.X)
	h := min(b.Y+b.H, o.Y+o.H) - max(b.Y, o.Y)
	if w <= 0 || h <= 0 {
		return 0
	}
	shared := w * h
	return shared / (b.W*b.H + o.W*o.H - shared)
}

// Scaled is the box with every number times k.
func (b Box) Scaled(k float64) Box { return Box{b.X * k, b.Y * k, b.W * k, b.H * k} }

// Truth is a face the set names. An invalid one (WIDER FACE's flag) is
// neither looked for nor a false face when found.
type Truth struct {
	Box
	Invalid bool
}

// Picture is one labelled photo: its path under the set's images folder
// and its faces.
type Picture struct {
	Path  string
	Faces []Truth
}

// ReadWider reads WIDER FACE's ground-truth file (wider_face_val_bbx_gt.txt):
// for each picture its path, the count of its faces, then a line a face,
// x y w h and six flags, the seventh number the invalid flag. A picture
// with no face has one line of zeros, which is left out.
func ReadWider(r io.Reader) ([]Picture, error) {
	sc := bufio.NewScanner(r)
	var out []Picture
	for sc.Scan() {
		path := strings.TrimSpace(sc.Text())
		if path == "" {
			continue
		}
		p, err := readPicture(sc, path)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, sc.Err()
}

// readPicture reads the count and the face lines after a picture's path.
func readPicture(sc *bufio.Scanner, path string) (Picture, error) {
	if !sc.Scan() {
		return Picture{}, fmt.Errorf("facebench: %s has no count", path)
	}
	n, err := strconv.Atoi(strings.TrimSpace(sc.Text()))
	if err != nil {
		return Picture{}, fmt.Errorf("facebench: %s: %w", path, err)
	}
	p := Picture{Path: path}
	for range max(n, 1) {
		if !sc.Scan() {
			return Picture{}, fmt.Errorf("facebench: %s ends early", path)
		}
		t, ok, err := readTruth(sc.Text())
		if err != nil {
			return Picture{}, fmt.Errorf("facebench: %s: %w", path, err)
		}
		if ok {
			p.Faces = append(p.Faces, t)
		}
	}
	return p, nil
}

// readTruth reads one face line; ok is false for a box with no area.
func readTruth(line string) (Truth, bool, error) {
	f := strings.Fields(line)
	if len(f) < 8 {
		return Truth{}, false, fmt.Errorf("a face line of %d numbers", len(f))
	}
	var v [8]float64
	for i := range v {
		x, err := strconv.ParseFloat(f[i], 64)
		if err != nil {
			return Truth{}, false, err
		}
		v[i] = x
	}
	t := Truth{Box: Box{v[0], v[1], v[2], v[3]}, Invalid: v[7] != 0}
	return t, t.W > 0 && t.H > 0, nil
}

// Found is a face a detector found, in the picture's pixels.
type Found struct {
	Box
	Score float64
}

// Bins are the sizes the faces looked for are counted by: a face of
// shorter side s is in the last bin whose edge is s or less.
var Bins = []float64{40, 64, 128, 256}

// MatchAt is the overlap from which a face found is a face of the set.
const MatchAt = 0.5

// Tally is what a detector found across pictures. Only the faces that
// count are looked for and counted false: a shorter side of Least or more,
// as the app counts them.
type Tally struct {
	Least    float64
	Pictures int
	Truths   []int // the faces looked for, by bin
	Hits     []int // of them, found
	False    int   // faces found that count and match no face of the set
}

// NewTally counts faces from least pixels.
func NewTally(least float64) *Tally {
	return &Tally{Least: least, Truths: make([]int, len(Bins)), Hits: make([]int, len(Bins))}
}

// Add matches one picture's faces found against its truths, best score
// first, each truth once, at MatchAt or more.
func (t *Tally) Add(truths []Truth, found []Found) {
	t.Pictures++
	taken := make([]bool, len(truths))
	sorted := slices.Clone(found)
	slices.SortStableFunc(sorted, func(a, b Found) int { return cmp.Compare(b.Score, a.Score) })
	for _, f := range sorted {
		at := bestTruth(truths, taken, f.Box)
		if at >= 0 {
			taken[at] = true
			continue
		}
		if f.Side() >= t.Least {
			t.False++
		}
	}
	for i, tr := range truths {
		bin := t.bin(tr)
		if bin < 0 {
			continue
		}
		t.Truths[bin]++
		if taken[i] {
			t.Hits[bin]++
		}
	}
}

// bestTruth is the free truth the box overlaps most, at MatchAt or more;
// -1 for none.
func bestTruth(truths []Truth, taken []bool, b Box) int {
	best, at := MatchAt, -1
	for i, tr := range truths {
		if o := tr.Overlap(b); !taken[i] && o >= best {
			best, at = o, i
		}
	}
	return at
}

// bin is the bin a truth is looked for in; -1 when it is not.
func (t *Tally) bin(tr Truth) int {
	if tr.Invalid || tr.Side() < t.Least {
		return -1
	}
	at := -1
	for i, edge := range Bins {
		if tr.Side() >= max(edge, t.Least) {
			at = i
		}
	}
	return at
}

// Recall is the share of the faces looked for that were found, all bins.
func (t *Tally) Recall() float64 {
	var n, hit int
	for i := range t.Truths {
		n += t.Truths[i]
		hit += t.Hits[i]
	}
	if n == 0 {
		return 0
	}
	return float64(hit) / float64(n)
}

// String is the tally on one line: recall by bin, all, and the false faces
// per picture.
func (t *Tally) String() string {
	var b strings.Builder
	for i, edge := range Bins {
		if t.Truths[i] == 0 {
			continue
		}
		fmt.Fprintf(&b, "≥%.0fpx %.1f%% (%d) ", edge, 100*float64(t.Hits[i])/float64(t.Truths[i]), t.Truths[i])
	}
	perPicture := 0.0
	if t.Pictures > 0 {
		perPicture = float64(t.False) / float64(t.Pictures)
	}
	fmt.Fprintf(&b, "| all %.1f%% | false %d (%.3f a picture)", 100*t.Recall(), t.False, perPicture)
	return b.String()
}
