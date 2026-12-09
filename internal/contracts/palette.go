package contracts

import "context"

// Colour palettes (ADR 0057): each image's dominant colours, made in Go
// from its stored thumbnail, kept in library.db so a colour joins tags and
// words in one query. internal/palette makes them, compares them and
// holds the thresholds.

// Lab is a colour in OKLab, in thousandths: L from 0 (black) to 1000
// (white), A and B within about ±400. Whole numbers, so both stores
// compare them exactly.
type Lab struct{ L, A, B int }

// Swatch is one colour of a palette and the share of the image it covers,
// in thousandths.
type Swatch struct {
	Lab
	Share int
}

// Palette is a file's dominant colours, the largest share first, and the
// version of the extraction that made them (palette.Version). An image
// with no opaque pixel, or a thumbnail that could not be read, has none.
type Palette struct {
	Version  int
	Swatches []Swatch
}

// ColourTerm is a colour a search names (color:): a file has it when one
// of its swatches is near it and covers enough of the image, as
// palette.ColourMatch says. Negated: files without it.
type ColourTerm struct {
	Lab
	Negated bool
}

// PaletteHit is a file found by its palette, with its distance from the
// palette asked about (palette.Distance; 0 is the same).
type PaletteHit struct {
	File     FileID
	Distance int
}

// PaletteStore keeps a palette per file (ADR 0057). A file's palette goes
// with the file.
type PaletteStore interface {
	// SetPalette stores the file's palette in place of the one it had;
	// ErrNoRow when there is no such file.
	SetPalette(ctx context.Context, file FileID, p Palette) error
	// Palettes reads the palettes of the files that have one, of any
	// version.
	Palettes(ctx context.Context, files []FileID) (map[FileID]Palette, error)
	// CountPalettesIn counts the files the query matches that have a
	// palette, of any version.
	CountPalettesIn(ctx context.Context, q Query) (int, error)
	// Unpaletted lists up to limit files with no palette of the version:
	// images with one of the extensions (as FileExt gives them) the worker
	// has read, in the library as sites count it (hidden ones too), on
	// disk and not deleted; newest (highest ID) first, below the ID before
	// (0 starts at the newest).
	Unpaletted(ctx context.Context, version int, exts []string, before FileID, limit int) ([]File, error)
	// CountUnpaletted counts every page of Unpaletted.
	CountUnpaletted(ctx context.Context, version int, exts []string) (int, error)
	// PalettesLike lists the files q matches whose palette is like p, the
	// most alike first, then by ID; at most limit. A file is looked at only
	// when it has p's first colour (palette.LikeMatch); p with no swatch
	// finds none.
	PalettesLike(ctx context.Context, p Palette, q Query, limit int) ([]PaletteHit, error)
}
