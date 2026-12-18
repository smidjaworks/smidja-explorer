package standin

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"strconv"
)

// Krita reads Krita's .kra (ADR 0056): a zip whose mimetype entry says
// "application/x-krita", with mergedimage.png, the whole picture with its
// layers merged at the document's size, and preview.png, a small one. The
// stand-in is the merged image as it is, else the preview when the merged
// image is missing, above MaxPreview or does not read. The original's size
// is maindoc.xml's (its IMAGE element's width and height), else the merged
// image's; unknown (0) when only the preview is there and maindoc.xml does
// not say. Only the central directory, those three entries and the
// mimetype are read, never the layers.
type Krita struct{}

func (Krita) Name() string { return "krita" }

func (Krita) Version() int { return 1 }

func (Krita) Extensions() []string { return []string{"kra"} }

// What a .kra holds, and how much of maindoc.xml is read for the size.
const (
	kritaType    = "application/x-krita"
	kritaMerged  = "mergedimage.png"
	kritaPreview = "preview.png"
	kritaDoc     = "maindoc.xml"
	maxKritaDoc  = 4 << 20
)

func (Krita) Extract(ctx context.Context, r io.ReaderAt, size int64) (Picture, error) {
	s := &source{r: r, size: size}
	z, err := zip.NewReader(r, size)
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return Picture{}, zipFailed(s, err)
	}
	entries := map[string]*zip.File{}
	for _, f := range z.File {
		if _, ok := entries[f.Name]; !ok {
			entries[f.Name] = f
		}
	}
	if t := zipEntry(s, entries["mimetype"], int64(len(kritaType))); string(t) != kritaType {
		return Picture{}, s.broken()
	}
	w, h := kritaSize(s, entries[kritaDoc])
	for _, try := range []struct {
		name   string
		source Source
	}{{kritaMerged, SourceMergedPNG}, {kritaPreview, SourceDocumentPreview}} {
		if err := ctx.Err(); err != nil {
			return Picture{}, err
		}
		if p, ok := kritaPicture(s, entries[try.name], try.source, w, h); ok {
			return p, nil
		}
	}
	return Picture{}, s.failed()
}

// kritaPicture is the PNG of entry f as the stand-in, when it reads.
func kritaPicture(s *source, f *zip.File, src Source, w, h int) (Picture, bool) {
	data := zipEntry(s, f, MaxPreview)
	pw, ph, ok := pictureSize(data)
	if !ok {
		return Picture{}, false
	}
	if w == 0 && src == SourceMergedPNG {
		w, h = pw, ph
	}
	return Picture{Data: data, About: About{Width: w, Height: h, Source: src, PreviewWidth: pw, PreviewHeight: ph}}, true
}

// zipEntry is the content of f, at most limit bytes; nil for an entry that
// is not there, is longer or does not read.
func zipEntry(s *source, f *zip.File, limit int64) []byte {
	if f == nil || f.UncompressedSize64 > uint64(limit) {
		return nil
	}
	rc, err := f.Open()
	if err != nil {
		_ = zipFailed(s, err)
		return nil
	}
	defer func() { _ = rc.Close() }()
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil || int64(len(data)) > limit {
		_ = zipFailed(s, err)
		return nil
	}
	return data
}

// zipFailed is broken for an archive that is not one or is damaged; any
// other error is a read of the file that failed, kept as its own.
func zipFailed(s *source, err error) error {
	switch {
	case err == nil, errors.Is(err, zip.ErrFormat), errors.Is(err, zip.ErrAlgorithm), errors.Is(err, zip.ErrChecksum):
		return s.broken()
	}
	return s.readError(err)
}

// kritaSize is the document's size from maindoc.xml's IMAGE element; 0
// when it does not say.
func kritaSize(s *source, f *zip.File) (w, h int) {
	data := zipEntry(s, f, maxKritaDoc)
	if data == nil {
		return 0, 0
	}
	d := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := d.Token()
		if err != nil {
			return 0, 0
		}
		if e, ok := tok.(xml.StartElement); ok && e.Name.Local == "IMAGE" {
			return imageSize(e.Attr)
		}
	}
}

// imageSize is the width and height attributes, when both are sane.
func imageSize(attrs []xml.Attr) (w, h int) {
	for _, a := range attrs {
		n, _ := strconv.Atoi(a.Value)
		switch a.Name.Local {
		case "width":
			w = n
		case "height":
			h = n
		}
	}
	if !sane(int64(w), int64(h)) {
		return 0, 0
	}
	return w, h
}
