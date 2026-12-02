package api

import "context"

// The colour palettes (ADR 0057; boards 78, 79, 80): a file's palette for
// the viewer, the palettes of the rows a colour search shows, the files
// with a palette like a file's, and how many images have theirs. The
// search by a colour is the color: key of Filter.Text.

// PaletteSwatch is one colour of a palette: "#rrggbb", and the share of
// the image it covers in thousandths.
type PaletteSwatch struct {
	Hex   string `json:"hex"`
	Share int    `json:"share"`
}

// FilePalette is a file's palette, the largest share first. Made is false
// while the file has none yet (its thumbnail is not made, or the job has
// not reached it); Swatches is then empty. A transparent image has a
// palette with no colour. Matched, given by Palettes for a search, is the
// hex of the colour nearest the first colour searched that the palette
// has: the band its tile's strip marks; "" for none.
type FilePalette struct {
	File     int64           `json:"file"`
	Made     bool            `json:"made"`
	Swatches []PaletteSwatch `json:"swatches"`
	Matched  string          `json:"matched"`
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

// How alike a file found is to the palette asked about (board 80), by its
// distance: the tooltip words it.
const (
	CloseVery     = "very_close"
	CloseNear     = "close"
	CloseSomewhat = "somewhat"
)

// PaletteResult is the files found, the most alike first, the file asked
// about left out. Distance is each one's distance from its palette, in
// thousandths of OKLab (0 the same), Closeness the same as a Close code,
// and Palettes each one's palette for its tile's strip, all in the order
// of Files. Made is false when the file asked about has no palette yet:
// nothing is found.
type PaletteResult struct {
	Made      bool          `json:"made"`
	Files     []FileRow     `json:"files"`
	Distance  []int         `json:"distance"`
	Closeness []string      `json:"closeness"`
	Palettes  []FilePalette `json:"palettes"`
}

// PaletteCoverage is how many library images get a palette, and how many
// have theirs of the current extraction: "the colours of 98,400 of
// 148,212 images are read so far".
type PaletteCoverage struct {
	Images int `json:"images"`
	Read   int `json:"read"`
}

// PaletteAPI is the colour palettes.
type PaletteAPI interface {
	// Palette is the file's palette; an unknown file is ReasonFileUnknown.
	Palette(file int64) (FilePalette, error)
	// Palettes are the palettes of the rows on screen, one for each file
	// in their order, Made false for a file with none; with the text of a
	// search, each one's Matched band for the colours it names.
	Palettes(files []int64, text string) ([]FilePalette, error)
	// PaletteLike lists the files whose palette is like the file's, in the
	// scope, hidden files only while they are shown; an unknown file is
	// ReasonFileUnknown.
	PaletteLike(ctx context.Context, q PaletteQuery) (PaletteResult, error)
	// Coverage is how many images have their palette.
	Coverage() (PaletteCoverage, error)
}
