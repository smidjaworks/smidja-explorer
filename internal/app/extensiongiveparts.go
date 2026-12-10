package app

import (
	"bytes"
	"context"
	"image"
	"image/jpeg"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // the thumbnails

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/metadata"

	c "reflib/internal/contracts"
)

// The given file's parts that cost a read or a picture (step 2.3;
// profiles/explorer.md §2): the metadata without the place, the place, the
// stored thumbnail and a preview, each made only when granted. A part the
// app cannot make now is left out, as one not known.

// previewMost is the long side of a preview given to an extension.
const previewMost = 2048

// moreParts puts into out the parts of f the grant names that cost a read.
func (g *giving) moreParts(ctx context.Context, out *extensions.GivenFile, f c.File, path string) {
	if extensions.Allowed(g.grant, extensions.PermMetadata) || extensions.Allowed(g.grant, extensions.PermLocation) {
		g.metadataOf(out, f)
	}
	if g.k.Thumbs == nil {
		return
	}
	if extensions.Allowed(g.grant, extensions.PermThumbnail) {
		if data, err := g.k.Thumbs.Get(ctx, f, path, c.ThumbNormal); err == nil && len(data) > 0 {
			out.Thumbnail = fitGiven(data, "image/webp", previewMost)
		}
	}
	if extensions.Allowed(g.grant, extensions.PermPreview) && f.Kind == c.KindImage {
		if data, err := g.k.Thumbs.Preview(ctx, f, path); err == nil && len(data) > 0 {
			out.Preview = fitGiven(data, "image/jpeg", previewMost)
		}
	}
}

// metadataOf puts into out the file's metadata, its place apart.
func (g *giving) metadataOf(out *extensions.GivenFile, f c.File) {
	m, err := (&LibraryService{core: g.k}).FileMetadata(int64(f.ID))
	if err != nil {
		return
	}
	for _, p := range m.Parts {
		part := extensions.MetadataPart{Part: p.Code}
		for _, field := range p.Fields {
			if field.Code == metadata.Location {
				out.Location = &extensions.Location{Lat: field.Lat, Lon: field.Lon}
				continue
			}
			if value := metadataValue(field); value != "" {
				part.Fields = append(part.Fields, extensions.MetadataField{Label: field.Name, Value: value})
			}
		}
		if len(part.Fields) > 0 {
			out.Metadata = append(out.Metadata, part)
		}
	}
}

// metadataValue is a field's value as text: as written, else its date.
func metadataValue(f api.MetadataField) string {
	if f.Text != "" || f.AtMs == 0 {
		return f.Text
	}
	return shapeTime(f.AtMs)
}

// fitGiven is a picture as given: as it is when its long side fits most,
// else made smaller as a JPEG; nil when it does not decode.
func fitGiven(data []byte, mime string, most int) *extensions.Picture {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil
	}
	b := src.Bounds()
	if max(b.Dx(), b.Dy()) <= most {
		return &extensions.Picture{MIME: mime, Width: b.Dx(), Height: b.Dy(), Data: data}
	}
	w, h := most, max(1, b.Dy()*most/b.Dx())
	if b.Dy() > b.Dx() {
		w, h = max(1, b.Dx()*most/b.Dy()), most
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: thumbQuality}); err != nil {
		return nil
	}
	return &extensions.Picture{MIME: "image/jpeg", Width: w, Height: h, Data: buf.Bytes()}
}
