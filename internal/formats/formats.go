// Package formats is the registry of file formats: what kind of file a name
// is, whether it gets a picture, and which adapter makes the picture of a
// format the worker does not decode (ADR 0056). The scanner, the
// thumbnails, the hasher and the file operations all ask it, so a format is
// added in one place.
//
// Two register here. The app's own formats are put in by New: those the
// worker decodes, those of internal/standin's adapters, and the kinds of
// the rest. An extension's come while the app runs, by Register, and go
// when it is removed; their pictures are those it made (internal/previews),
// not an adapter's. Register holds the rule that the app's formats are the
// app's: none is ever taken over (ADR 0072).
//
// Files:
//   - formats.go: Registry, New, App and the lookups.
//   - register.go: Register, what it refuses and why.
package formats

import (
	"maps"
	"slices"
	"strings"
	"sync"

	"reflib/internal/standin"

	c "reflib/internal/contracts"
)

// decoded are the extensions the worker decodes itself.
const decoded = "jpg jpeg jpe jfif png gif webp avif tif tiff svg"

// known are the kinds of the extensions the app knows, beside those the
// worker or an adapter reads, which are images. An image here is listed as
// one and has no picture.
var known = map[c.MediaKind]string{
	c.KindImage:    "bmp heic heif jxl ico tga dds exr hdr raw",
	c.KindVideo:    "mp4 m4v mkv webm mov avi wmv flv mpg mpeg ts",
	c.KindDocument: "pdf epub djvu doc docx odt rtf xls xlsx ppt pptx",
	c.KindText:     "txt md json yaml yml xml csv log ini toml html htm",
}

// format is what the registry knows of one extension.
type format struct {
	kind    c.MediaKind
	drawn   bool            // it gets a picture
	adapter standin.Adapter // makes it; nil when the worker decodes the file, or an extension makes it
	owner   string          // the extension that registered it; "" for the app
}

// Registry is the formats by extension, lower case without the dot, as
// contracts.FileExt gives it. Safe for use by several goroutines.
type Registry struct {
	mu    sync.RWMutex
	byExt map[string]format
}

// New is a registry with the app's own formats.
func New() *Registry {
	r := &Registry{byExt: map[string]format{}}
	for kind, exts := range known {
		for _, ext := range strings.Fields(exts) {
			r.byExt[ext] = format{kind: kind}
		}
	}
	for _, ext := range strings.Fields(decoded) {
		r.byExt[ext] = format{kind: c.KindImage, drawn: true}
	}
	for _, a := range standin.Adapters() {
		for _, ext := range a.Extensions() {
			r.byExt[ext] = format{kind: c.KindImage, drawn: true, adapter: a}
		}
	}
	return r
}

var app = New()

// App is the registry the running app asks.
func App() *Registry { return app }

func (r *Registry) of(ext string) (format, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	f, ok := r.byExt[ext]
	return f, ok
}

// KindOf sorts a file by its name's extension. The worker corrects this
// later from the content of the files it reads.
func (r *Registry) KindOf(name string) c.MediaKind {
	if f, ok := r.of(c.FileExt(name)); ok {
		return f.kind
	}
	return c.KindOther
}

// Draws says whether a file of this name gets a picture: the worker
// decodes it, or an adapter makes a stand-in.
func (r *Registry) Draws(name string) bool {
	f, _ := r.of(c.FileExt(name))
	return f.drawn
}

// Framed says whether a file of this name gets one of its frames for a
// thumbnail: a video (ADR 0082). It is not Drawn, whose pictures the models,
// the palettes and the look-alikes read too.
func (r *Registry) Framed(name string) bool { return r.KindOf(name) == c.KindVideo }

// Adapter is what makes the stand-in of a file of this name; false for one
// the worker decodes itself, one an extension makes the picture of (Owner)
// and one without a picture.
func (r *Registry) Adapter(name string) (standin.Adapter, bool) {
	f, _ := r.of(c.FileExt(name))
	return f.adapter, f.adapter != nil
}

// Owner is the ID of the extension that makes the pictures of files of this
// name; "" for the app's own formats and those without a picture.
func (r *Registry) Owner(name string) string {
	f, _ := r.of(c.FileExt(name))
	return f.owner
}

// Drawn are the extensions that get a picture, sorted: those the worker's
// probe reads, itself or through a stand-in or an extension's picture.
func (r *Registry) Drawn() []string { return r.list(func(f format) bool { return f.drawn }) }

// AppDrawn are those of Drawn the app reads itself, with no extension's
// help: their files are read whatever is installed.
func (r *Registry) AppDrawn() []string {
	return r.list(func(f format) bool { return f.drawn && f.owner == "" })
}

// list are the extensions keep takes, sorted.
func (r *Registry) list(keep func(format) bool) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []string
	for _, ext := range slices.Sorted(maps.Keys(r.byExt)) {
		if keep(r.byExt[ext]) {
			out = append(out, ext)
		}
	}
	return out
}
