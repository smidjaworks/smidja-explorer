// Package facts is the one model of what the library knows of a file that
// is the owner's work (ADR 0066): where and what it is, its tags with
// their kinds, its description, note, sources and origin, its batch and
// its place in a confirmed sequence. The app builds it once from the
// library; each format that carries a file's facts outside the app is a
// view of it: the export's file line and the JSON sidecar
// (internal/exchange), the XMP sidecar (internal/exchange/xmp) and the public JSON
// shape of smidja --json and MCP (internal/shape, through this package). A
// fact added here is added to every view that carries its kind, so the
// formats cannot drift apart. Pure: no reads, no writes.
//
// internal/app/facts.go builds it; shape.go here is the public shape's view
// (tags, sources, sequence).
package facts

import (
	"slices"
	"strings"
	"time"

	c "reflib/internal/contracts"
)

// File is one file's facts. A part not asked for when it was built is
// left empty.
type File struct {
	ID       c.FileID
	Path     string // the full path on this machine
	Size     int64
	MD5      string // empty when never read
	Width    int
	Height   int
	Created  time.Time
	Modified time.Time
	Note     string
	Turn     int
	// Tags are the file's tags the owner answered, confirmed and rejected,
	// in the library's order; a view sorts them as its format does.
	Tags        []Tag
	Description *Description
	Sources     []c.Source // in the order they were linked
	Origin      *c.Origin  // nil when none was recorded
	Batch       c.BatchID  // 0 when in none
	Sequence    *Place     // nil when in no confirmed sequence
}

// How a confirmed tag was put on (Tag.By).
const (
	ByHand     = "hand"     // by the owner alone
	ByAccepted = "accepted" // a suggestion or a source the owner confirmed
)

// Tag is a tag on a file: its ID in the library, its name and kind, the
// owner's answer, how it was put on, and a character's series by name.
type Tag struct {
	ID     c.TagID
	Name   string
	Kind   string
	State  c.TagState
	By     string
	Series []string
	// SeriesIDs are the tags Series names, in its order, for a view that
	// may not name every tag.
	SeriesIDs []c.TagID
}

// Who wrote a description (Description.By).
const (
	ByOwner = "owner" // the owner's own words
	ByModel = "model" // a description model's
)

// Description is a picture's description and who wrote it; Model names
// the model when By is ByModel.
type Description struct {
	Text  string
	By    string
	Model string
	At    time.Time // when the owner wrote it; zero when not read
}

// Place is a picture's place in a confirmed sequence: the sequence by its
// UID and name, its state, the step (1-based) of how many, its role, and
// the files and file names of every step in order.
type Place struct {
	UID   string
	Name  string
	State string
	Step  int
	Steps int
	Role  string
	Files []c.FileID
	Names []string
}

// Previous is the file name of the step before; empty for the first.
func (p Place) Previous() string {
	if p.Step < 2 || p.Step-2 >= len(p.Names) {
		return ""
	}
	return p.Names[p.Step-2]
}

// Next is the file name of the step after; empty for the last.
func (p Place) Next() string {
	if p.Step < 1 || p.Step >= len(p.Names) {
		return ""
	}
	return p.Names[p.Step]
}

// Others are the file names of the other steps, in order.
func (p Place) Others() []string {
	out := make([]string, 0, len(p.Names))
	for i, name := range p.Names {
		if i != p.Step-1 {
			out = append(out, name)
		}
	}
	return out
}

// Confirmed are the confirmed tags, in the order of their names.
func (f File) Confirmed() []Tag {
	var out []Tag
	for _, t := range f.Tags {
		if t.State == c.TagConfirmed {
			out = append(out, t)
		}
	}
	SortTags(out)
	return out
}

// SortTags puts tags in the order of their names, case ignored, then by
// kind, so every view lists them alike.
func SortTags(tags []Tag) {
	slices.SortStableFunc(tags, func(a, b Tag) int {
		if n := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); n != 0 {
			return n
		}
		return strings.Compare(a.Kind, b.Kind)
	})
}

// ByOf says how a confirmed tag was put on, from the producers that
// claim it: by hand when the owner's is the only one.
func ByOf(producers []string) string {
	if !slices.ContainsFunc(producers, func(p string) bool { return p != c.ProducerManual }) {
		return ByHand
	}
	return ByAccepted
}

// Path is a tag's path for tools that read a hierarchy: its kind with a
// capital, then its name ("Character|Shen He"). The kind is its code, the
// same in every language, as the files' other codes.
func (t Tag) Path() string {
	kind := t.Kind
	if kind == "" {
		kind = string(c.TagGeneral)
	}
	return strings.ToUpper(kind[:1]) + kind[1:] + "|" + t.Name
}
