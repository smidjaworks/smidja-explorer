package standin

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"testing"
)

// Generated .kra-shaped files: the entries Krita writes that the adapter
// reads, a layer it does not, in a zip as Krita writes it (the mimetype
// first and stored).

// kra is what goes in a generated .kra; a nil entry is left out.
type kra struct {
	mimetype        string
	doc             []byte
	merged, preview []byte
}

// kraOf is a document of w by h with its merged image and a preview.
func kraOf(t testing.TB, w, h int) kra {
	return kra{mimetype: kritaType, doc: kritaDocOf(w, h), merged: tinyPNG(t, w, h), preview: tinyPNG(t, 4, 3)}
}

func kritaDocOf(w, h int) []byte {
	return fmt.Appendf(nil, `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE DOC PUBLIC '-//KDE//DTD krita 2.0//EN' 'http://www.calligra.org/DTD/krita-2.0.dtd'>
<DOC xmlns="http://www.calligra.org/DTD/krita" syntaxVersion="2" kritaVersion="5.2.2" editor="Krita">
 <IMAGE name="Unnamed" x-res="300" y-res="300" mime="application/x-kra" width="%d" height="%d" colorspacename="RGBA">
  <layers/>
 </IMAGE>
</DOC>`, w, h)
}

func (k kra) file(t testing.TB) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	put := func(name string, data []byte, method uint16) {
		if data == nil {
			return
		}
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if err == nil {
			_, err = w.Write(data)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	put("mimetype", []byte(k.mimetype), zip.Store)
	put(kritaDoc, k.doc, zip.Deflate)
	put("Unnamed/layers/layer2", bytes.Repeat([]byte{9}, 300), zip.Deflate)
	put(kritaPreview, k.preview, zip.Store)
	put(kritaMerged, k.merged, zip.Store)
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func extractKrita(t *testing.T, data []byte) (Picture, error) {
	t.Helper()
	return Extract(ctx, Krita{}, bytes.NewReader(data), int64(len(data)))
}

func TestKritaMergedImage(t *testing.T) {
	k := kraOf(t, 30, 20)
	p, err := extractKrita(t, k.file(t))
	if err != nil {
		t.Fatal(err)
	}
	want := About{Width: 30, Height: 20, Source: SourceMergedPNG, PreviewWidth: 30, PreviewHeight: 20}
	if p.About != want || !bytes.Equal(p.Data, k.merged) {
		t.Errorf("about %+v, want %+v", p.About, want)
	}
}

func TestKritaPreviewWhenNoMergedImage(t *testing.T) {
	for name, merged := range map[string][]byte{"none": nil, "not a picture": []byte("not a png")} {
		k := kraOf(t, 300, 200)
		k.merged = merged
		p, err := extractKrita(t, k.file(t))
		want := About{Width: 300, Height: 200, Source: SourceDocumentPreview, PreviewWidth: 4, PreviewHeight: 3}
		if err != nil || p.About != want {
			t.Errorf("%s: %+v, %v; want %+v", name, p.About, err, want)
		}
	}
}

func TestKritaSizeWithoutTheDocument(t *testing.T) {
	k := kraOf(t, 30, 20)
	k.doc = []byte("<DOC><IMAGE width='-1' height='x'/></DOC>")
	if p, err := extractKrita(t, k.file(t)); err != nil || p.Width != 30 || p.Height != 20 {
		t.Errorf("from the merged image: %+v, %v", p.About, err)
	}
	k.doc, k.merged = nil, nil
	if p, err := extractKrita(t, k.file(t)); err != nil || p.Width != 0 || p.Height != 0 || p.PreviewWidth != 4 {
		t.Errorf("only the preview: %+v, %v; want the size unknown", p.About, err)
	}
}

func TestKritaWithoutAPicture(t *testing.T) {
	k := kraOf(t, 30, 20)
	k.merged, k.preview = nil, nil
	if _, err := extractKrita(t, k.file(t)); !errors.Is(err, ErrNoPreview) {
		t.Errorf("got %v, want ErrNoPreview", err)
	}
}

func TestKritaBroken(t *testing.T) {
	other := kraOf(t, 3, 2)
	other.mimetype = "application/vnd.oasis.opendocument.text"
	whole := kraOf(t, 3, 2).file(t)
	for name, data := range map[string][]byte{
		"not a zip":         []byte("PK not really"),
		"another document":  other.file(t),
		"cut short":         whole[:len(whole)/2],
		"an empty file":     {},
		"no mimetype entry": (kra{merged: tinyPNG(t, 3, 2)}).file(t),
	} {
		if _, err := extractKrita(t, data); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: %v, want ErrMalformed", name, err)
		}
	}
}
