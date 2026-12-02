package api

import "context"

// The colour palettes (ADR 0057): a file's palette for the viewer, and
// the files with a palette like it. The search by a colour is the color:
// key of Filter.Text. The screens come with their boards.

// PaletteSwatch is one colour of a palette: "#rrggbb", and the share of
// the image it covers in thousandths.
type PaletteSwatch struct {
	Hex   string `json:"hex"`
	Share int    `json:"share"`
}

// FilePalette is a file's palette, the largest share first. Made is false
// while the file has none yet (its thumbnail is not made, or the job has
// not reached it); Swatches is then empty. A transparent image has a
// palette with no colour.
type FilePalette struct {
	File     int64           `json:"file"`
	Made     bool            `json:"made"`
	Swatches []PaletteSwatch `json:"swatches"`
}

// PaletteQuery asks for the files whose palette is like a file's.
type PaletteQuery struct {
	File int64 `json:"file"`
	// Scope is where to look, a Scope constant; empty is ScopeLibrary.
	// ScopeFolder and ScopeBelow need Dir, the open folder.
	Scope string `json:"scope"`
	Dir   int64  `json:"dir"`
	// Limit is how many files at most: 0 is 200, 1000 at most.
	Limit int `json:"limit"`
}

// PaletteResult is the files found, the most alike first, the file asked
// about left out. Distance is each one's distance from its palette, in
// thousandths of OKLab (0 the same), in the order of Files. Made is false
// when the file asked about has no palette yet: nothing is found.
type PaletteResult struct {
	Made     bool      `json:"made"`
	Files    []FileRow `json:"files"`
	Distance []int     `json:"distance"`
}

// PaletteAPI is the colour palettes.
type PaletteAPI interface {
	// Palette is the file's palette; an unknown file is ReasonFileUnknown.
	Palette(file int64) (FilePalette, error)
	// PaletteLike lists the files whose palette is like the file's, in the
	// scope, hidden files only while they are shown; an unknown file is
	// ReasonFileUnknown.
	PaletteLike(ctx context.Context, q PaletteQuery) (PaletteResult, error)
}
