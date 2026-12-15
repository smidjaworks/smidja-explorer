// Package standin turns a file of a format the worker cannot decode into a
// stand-in it can: a JPEG or PNG, usually the preview the format embeds
// (ADR 0056). One adapter per format, registered by extension. It reads
// bytes through an io.ReaderAt and checks no OS; every offset and length it
// reads from a file is checked against the file's size, and loops and
// depth are bounded, since the files are untrusted and are parsed in the
// app's process. It imports nothing from this module but
// internal/sqlitedb, which opens the database a .clip file embeds.
//
// The registry is For, Extensions and Extract, which catches a panic. Beside
// the bounded reader are the JPEG splice (orientation as EXIF, the Adobe RGB
// profile in profiles/, CC0), the TIFF walker and the encoder of a stand-in
// drawn in Go (encode.go). The adapters: camera raw (Raw: TIFF-based makes,
// CR3, RAF); PSD and PSB (PSD: the merged image decoded row by row and
// box-sampled, merged.go, colour.go, else the thumbnail resource); Clip
// Studio Paint (Clip: the CanvasPreview of its SQLite chunk through
// sqlitedb.OpenEmbedded); PureRef's boards (PureRef: the thumbnail in the
// header, pureref.go). Every adapter is fuzzed. The stand-in files and
// their sweep per adapter version are internal/app/feature/thumbwork.
package standin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
)

// Adapter turns a file of its format into a picture the worker decodes.
type Adapter interface {
	// Name is the format, the probe's Format of its files: "raw".
	Name() string
	// Extensions are the extensions it reads, lower case without the dot,
	// as contracts.FileExt gives them.
	Extensions() []string
	// Version is raised whenever the adapter would read a file
	// differently: the files of its extensions are read again.
	Version() int
	// Extract makes the stand-in of the file r of size bytes.
	Extract(ctx context.Context, r io.ReaderAt, size int64) (Picture, error)
}

// Source says where in the original a stand-in comes from.
type Source string

const (
	// SourceEmbeddedJPEG is a JPEG preview the file carries, as a camera
	// writes into its raw files.
	SourceEmbeddedJPEG Source = "embedded-jpeg"
	// SourceMergedImage is a PSD's merged image, decoded and sampled down
	// here.
	SourceMergedImage Source = "merged-image"
	// SourceEmbeddedThumbnail is a PSD's thumbnail resource, a JPEG of at
	// most 160 pixels, when its merged image is not the picture.
	SourceEmbeddedThumbnail Source = "embedded-thumbnail"
	// SourceCanvasPreview is the preview of the canvas a Clip Studio Paint
	// file keeps in its database.
	SourceCanvasPreview Source = "canvas-preview"
	// SourceBoardThumbnail is the thumbnail of the whole board a PureRef
	// file keeps, 256 pixels a side.
	SourceBoardThumbnail Source = "board-thumbnail"
)

// Picture is a stand-in and what the adapter knows of the original.
type Picture struct {
	Data []byte // JPEG or PNG
	About
	// Metadata is the original's own embedded metadata in the probe's
	// form ("exif.Make"), which the stand-in does not carry; nil when the
	// adapter reads none (the raw adapter reads EXIF, exif.go).
	Metadata map[string]string
}

// About is what a stand-in says of the original. Sizes are as the picture
// is shown: turned by its orientation, as the worker reports a JPEG's.
type About struct {
	// Width and Height are the original's: the camera's image. 0 when the
	// adapter does not know them (a PureRef board).
	Width, Height int
	Source        Source
	// PreviewWidth and PreviewHeight are the stand-in's, to tell a small
	// preview from the original.
	PreviewWidth, PreviewHeight int
}

// ErrNoPreview says the file is of its format but carries no picture an
// adapter can use: a raw file without a JPEG preview, a PSD without its
// merged image or a thumbnail, a .clip without a CanvasPreview, a .pur
// saved without its thumbnail or by PureRef 1. The app
// records it as the code no_preview (board 81).
var ErrNoPreview = errors.New("no embedded preview")

// ErrMalformed says the file is not of its extension's format, is cut short
// before its structure ends, or broke the adapter in a way the checks did
// not foresee; the app treats it as a file that cannot be decoded.
var ErrMalformed = errors.New("the file's structure cannot be read")

// MaxPreview is the largest stand-in an adapter reads into memory. Camera
// previews are a few megabytes; a length above it is a broken or crafted
// file.
const MaxPreview = 64 << 20

// adapters are every registered adapter (ADR 0056).
var adapters = []Adapter{Raw{}, PSD{}, Clip{}, PureRef{}}

// byExt is the registry, built once from adapters.
var byExt = func() map[string]Adapter {
	m := map[string]Adapter{}
	for _, a := range adapters {
		for _, ext := range a.Extensions() {
			m[ext] = a
		}
	}
	return m
}()

// For is the adapter of an extension, as contracts.FileExt gives it.
func For(ext string) (Adapter, bool) {
	a, ok := byExt[ext]
	return a, ok
}

// Adapters are the registered adapters, in their order.
func Adapters() []Adapter { return slices.Clone(adapters) }

// Extensions are every extension an adapter reads, sorted.
func Extensions() []string {
	out := make([]string, 0, len(byExt))
	for ext := range byExt {
		out = append(out, ext)
	}
	slices.Sort(out)
	return out
}

// Extract runs a's Extract, turning a panic in it into ErrMalformed: a
// crafted file must cost its own stand-in, never the app.
func Extract(ctx context.Context, a Adapter, r io.ReaderAt, size int64) (p Picture, err error) {
	if err := ctx.Err(); err != nil {
		return Picture{}, err
	}
	defer func() {
		if v := recover(); v != nil {
			p, err = Picture{}, fmt.Errorf("%w: %v", ErrMalformed, v)
		}
	}()
	return a.Extract(ctx, r, size)
}
