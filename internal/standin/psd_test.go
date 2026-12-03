package standin

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"runtime"
	"testing"
)

// extractPSD runs the PSD adapter over data.
func extractPSD(t *testing.T, data []byte) (Picture, error) {
	t.Helper()
	return Extract(ctx, PSD{}, bytes.NewReader(data), int64(len(data)))
}

// mustPSD runs the PSD adapter and decodes the stand-in.
func mustPSD(t *testing.T, data []byte) (Picture, image.Image, string) {
	t.Helper()
	p, err := extractPSD(t, data)
	if err != nil {
		t.Fatal(err)
	}
	img, format, err := image.Decode(bytes.NewReader(p.Data))
	if err != nil {
		t.Fatalf("the stand-in does not decode: %v", err)
	}
	if b := img.Bounds(); b.Dx() != p.PreviewWidth || b.Dy() != p.PreviewHeight {
		t.Errorf("the stand-in is %v, About says %dx%d", b, p.PreviewWidth, p.PreviewHeight)
	}
	return p, img, format
}

// composite decodes the merged image of data as the adapter does.
func composite(t *testing.T, data []byte) *image.NRGBA {
	t.Helper()
	f, ok := readPSD(&source{r: bytes.NewReader(data), size: int64(len(data))})
	if !ok {
		t.Fatal("the sections do not read")
	}
	img, err := f.composite(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// near says whether two colours are within d of each other in each part.
func near(a, b color.NRGBA, d int) bool {
	diff := func(x, y uint8) bool { return int(x)-int(y) <= d && int(y)-int(x) <= d }
	return diff(a.R, b.R) && diff(a.G, b.G) && diff(a.B, b.B) && diff(a.A, b.A)
}

// halves is an RGB document red on its left half and blue on its right.
func halves(w, h int) psdSpec {
	left := func(on, off byte) []byte {
		return plane8(w, h, func(x, _ int) byte {
			if x < w/2 {
				return on
			}
			return off
		})
	}
	return psdOf(w, h, left(255, 0), flat8(w, h, 0), left(0, 255))
}

func TestTheMergedImageIsTheStandIn(t *testing.T) {
	for _, comp := range []int{compRaw, compRLE} {
		spec := halves(8, 4)
		spec.comp = comp
		p, img, format := mustPSD(t, spec.bytes())
		want := About{Width: 8, Height: 4, Source: SourceMergedImage, PreviewWidth: 8, PreviewHeight: 4}
		if p.About != want || format != "jpeg" {
			t.Errorf("compression %d: %+v as %s, want %+v as jpeg", comp, p.About, format, want)
		}
		got := composite(t, spec.bytes())
		if got.NRGBAAt(0, 0) != (color.NRGBA{255, 0, 0, 255}) || got.NRGBAAt(7, 3) != (color.NRGBA{0, 0, 255, 255}) {
			t.Errorf("compression %d: %v and %v, want red and blue", comp, got.NRGBAAt(0, 0), got.NRGBAAt(7, 3))
		}
		if c := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA); !near(c, color.NRGBA{255, 0, 0, 255}, 40) {
			t.Errorf("compression %d: the JPEG's first pixel is %v", comp, c)
		}
	}
}

func TestEachModeAndDepth(t *testing.T) {
	const w, h = 4, 2
	cases := map[string]struct {
		spec psdSpec
		want color.NRGBA
	}{
		"RGB 16":           {psdSpec{mode: modeRGB, depth: 16, planes: [][]byte{flat16(w, h, 0xFFFF), flat16(w, h, 0x8080), flat16(w, h, 0)}}, color.NRGBA{255, 128, 0, 255}},
		"RGB 32 is linear": {psdSpec{mode: modeRGB, depth: 32, planes: [][]byte{flat32(w, h, 1), flat32(w, h, 0.5), flat32(w, h, -1)}}, color.NRGBA{255, 188, 0, 255}},
		"grey 8":           {psdSpec{mode: modeGrey, depth: 8, planes: [][]byte{flat8(w, h, 77)}}, color.NRGBA{77, 77, 77, 255}},
		"duotone as grey":  {psdSpec{mode: modeDuotone, depth: 8, planes: [][]byte{flat8(w, h, 9)}}, color.NRGBA{9, 9, 9, 255}},
		"CMYK, inverted":   {psdSpec{mode: modeCMYK, depth: 8, planes: [][]byte{flat8(w, h, 255), flat8(w, h, 0), flat8(w, h, 0), flat8(w, h, 255)}}, color.NRGBA{255, 0, 0, 255}},
		"CMYK 16 with K":   {psdSpec{mode: modeCMYK, depth: 16, planes: [][]byte{flat16(w, h, 0xFFFF), flat16(w, h, 0xFFFF), flat16(w, h, 0xFFFF), flat16(w, h, 0x8080)}}, color.NRGBA{128, 128, 128, 255}},
		"Lab white":        {psdSpec{mode: modeLab, depth: 8, planes: [][]byte{flat8(w, h, 255), flat8(w, h, 128), flat8(w, h, 128)}}, color.NRGBA{255, 255, 255, 255}},
		"Lab mid grey":     {psdSpec{mode: modeLab, depth: 8, planes: [][]byte{flat8(w, h, 136), flat8(w, h, 128), flat8(w, h, 128)}}, color.NRGBA{127, 127, 127, 255}},
		"bitmap, 1 black":  {psdSpec{mode: modeBitmap, depth: 1, planes: [][]byte{bytes.Repeat([]byte{0xF0}, h)}}, color.NRGBA{0, 0, 0, 255}},
	}
	for name, tc := range cases {
		spec := tc.spec
		spec.w, spec.h, spec.comp, spec.version, spec.transIndex = w, h, compRLE, 1, -1
		got := composite(t, spec.bytes()).NRGBAAt(0, 0)
		if !near(got, tc.want, 2) {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
		mustPSD(t, spec.bytes())
	}
}

func TestBitmapWhiteIsZero(t *testing.T) {
	spec := psdSpec{mode: modeBitmap, depth: 1, w: 4, h: 1, planes: [][]byte{{0x50}}, comp: compRaw, version: -1, transIndex: -1}
	img := composite(t, spec.bytes())
	for x, want := range []uint8{255, 0, 255, 0} {
		if got := img.NRGBAAt(x, 0).R; got != want {
			t.Errorf("pixel %d: %d, want %d", x, got, want)
		}
	}
}

func TestAGreyDocumentGivesAGreyJPEG(t *testing.T) {
	spec := psdOf(4, 4, flat8(4, 4, 50))
	spec.mode, spec.profile = modeGrey, fakeProfile("GRAY", 200)
	p, img, _ := mustPSD(t, spec.bytes())
	if _, ok := img.(*image.Gray); !ok {
		t.Errorf("a grey document's stand-in is %T", img)
	}
	if !bytes.Contains(p.Data, spec.profile) {
		t.Error("the grey profile was not carried")
	}
}

func TestIndexedThroughItsPalette(t *testing.T) {
	spec := indexedSpec()
	img := composite(t, spec.bytes())
	if got := img.NRGBAAt(0, 0); got != (color.NRGBA{255, 0, 0, 255}) {
		t.Errorf("index 0: %v, want red", got)
	}
	if got := img.NRGBAAt(3, 1); got.A != 0 {
		t.Errorf("the transparent index: %v", got)
	}
	if _, _, format := mustPSD(t, spec.bytes()); format != "png" {
		t.Errorf("a stand-in with transparency is %s, want png", format)
	}
}

func TestTransparencyGivesAPNG(t *testing.T) {
	half := plane8(4, 2, func(x, _ int) byte { return byte(255 * (x % 2)) })
	spec := psdOf(4, 2, flat8(4, 2, 10), flat8(4, 2, 20), flat8(4, 2, 30), half)
	spec.layers = -1
	p, img, format := mustPSD(t, spec.bytes())
	if format != "png" {
		t.Fatalf("got %s, want png", format)
	}
	if a := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA).A; a != 0 {
		t.Errorf("alpha at 0: %d", a)
	}
	if p.Source != SourceMergedImage {
		t.Errorf("source %s", p.Source)
	}

	spec.layers, spec.alphaIDs = 2, []uint32{7} // a saved selection, not transparency
	if _, _, format := mustPSD(t, spec.bytes()); format != "jpeg" {
		t.Errorf("a named alpha channel made a %s", format)
	}
}

func TestTheProfileGoesWithColoursItDescribes(t *testing.T) {
	rgb := halves(4, 2)
	rgb.profile = fakeProfile("RGB ", 70000) // two APP2 segments
	p, _, _ := mustPSD(t, rgb.bytes())
	segs, _, _ := header(p.Data)
	if !hasProfile(p.Data, segs) || !bytes.Contains(p.Data, rgb.profile[:60000]) {
		t.Error("the RGB profile was not carried")
	}
	cmyk := psdSpec{
		mode: modeCMYK, depth: 8, w: 2, h: 2, comp: compRaw, version: 1, transIndex: -1, profile: fakeProfile("CMYK", 300),
		planes: [][]byte{flat8(2, 2, 255), flat8(2, 2, 255), flat8(2, 2, 255), flat8(2, 2, 255)},
	}
	p, _, _ = mustPSD(t, cmyk.bytes())
	if segs, _, _ := header(p.Data); hasProfile(p.Data, segs) {
		t.Error("a CMYK profile was put on an sRGB stand-in")
	}
	seeThrough := halves(2, 2)
	seeThrough.planes = append(seeThrough.planes, flat8(2, 2, 0))
	seeThrough.layers, seeThrough.profile = -1, fakeProfile("RGB ", 300)
	p, _, _ = mustPSD(t, seeThrough.bytes())
	if !bytes.Contains(p.Data, []byte("iCCPicc")) {
		t.Error("no iCCP chunk in the PNG")
	}
}

func TestAPSBSampledDownWithBoxes(t *testing.T) {
	const w, h = 2 * DrawnSide, 6
	stripes := plane8(w, h, func(x, _ int) byte { return byte(255 * (x % 2)) })
	spec := psdOf(w, h, stripes, stripes, stripes)
	spec.psb = true
	img := composite(t, spec.bytes())
	if b := img.Bounds(); b.Dx() != DrawnSide || b.Dy() != 3 {
		t.Fatalf("sampled to %v", b)
	}
	if got := img.NRGBAAt(100, 1); got != (color.NRGBA{128, 128, 128, 255}) {
		t.Errorf("a box of black and white: %v, want mid grey", got)
	}
	p, _, _ := mustPSD(t, spec.bytes())
	if p.Width != w || p.Height != h || p.PreviewWidth != DrawnSide {
		t.Errorf("%+v", p.About)
	}
}

func TestAHugeMergedImageIsNeverHeldWhole(t *testing.T) {
	if testing.Short() {
		t.Skip("decodes 144 million samples")
	}
	const side = 12000
	row := packBits(bytes.Repeat([]byte{90}, side))
	spec := psdSpec{psb: true, mode: modeGrey, depth: 8, w: side, h: side, comp: compRLE, version: 1, transIndex: -1}
	var b bytes.Buffer
	b.Write(spec.bytes()[:len(spec.bytes())-2]) // everything before the image data
	b.Write([]byte{0, compRLE})
	for range side {
		b.Write([]byte{0, 0, byte(len(row) >> 8), byte(len(row))})
	}
	for range side {
		b.Write(row)
	}
	data := b.Bytes()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	img := composite(t, withChannels(data, 1))
	runtime.ReadMemStats(&after)
	if got := after.TotalAlloc - before.TotalAlloc; got > 40<<20 {
		t.Errorf("allocated %d MB for a %d MB picture", got>>20, side*side>>20)
	}
	if img.Bounds().Dx() != DrawnSide || img.NRGBAAt(5, 5).R != 90 {
		t.Errorf("%v, %v", img.Bounds(), img.NRGBAAt(5, 5))
	}
}

// withChannels sets the header's channel count.
func withChannels(data []byte, n int) []byte {
	data[12], data[13] = 0, byte(n)
	return data
}

func TestTheThumbnailWhenTheMergedImageIsNotReal(t *testing.T) {
	spec := halves(400, 300)
	spec.version, spec.thumb = 0, tinyJPEG(t, 160, 120)
	p, _, format := mustPSD(t, spec.bytes())
	want := About{Width: 400, Height: 300, Source: SourceEmbeddedThumbnail, PreviewWidth: 160, PreviewHeight: 120}
	if p.About != want || format != "jpeg" {
		t.Errorf("%+v as %s, want %+v", p.About, format, want)
	}
	if !bytes.Equal(p.Data, spec.thumb) {
		t.Error("the thumbnail was changed")
	}
}

func TestTheThumbnailWhenTheMergedImageCannotBeRead(t *testing.T) {
	zip := halves(4, 2)
	zip.comp, zip.thumb = 2, tinyJPEG(t, 16, 8)
	multi := halves(4, 2)
	multi.mode, multi.thumb = modeMultichannel, tinyJPEG(t, 16, 8)
	cut := halves(64, 64)
	cut.thumb = tinyJPEG(t, 16, 16)
	short := cut.bytes()
	for name, data := range map[string][]byte{"zip": zip.bytes(), "multichannel": multi.bytes(), "cut short": short[:len(short)-40]} {
		p, err := extractPSD(t, data)
		if err != nil || p.Source != SourceEmbeddedThumbnail {
			t.Errorf("%s: %+v, %v; want the thumbnail", name, p.About, err)
		}
	}
}

func TestAPSDWithNothingUsableIsNoPreview(t *testing.T) {
	blank := halves(4, 2)
	blank.version = 0
	zip := halves(4, 2)
	zip.comp = 3
	badRLE := halves(4, 2).bytes()
	badRLE[len(badRLE)-5] = 0x7F // the last row: a literal run past its end
	header := halves(4, 2).bytes()[:26]
	for name, data := range map[string][]byte{
		"not real, no thumbnail": blank.bytes(), "zip, no thumbnail": zip.bytes(),
	} {
		if _, err := extractPSD(t, data); !errors.Is(err, ErrNoPreview) {
			t.Errorf("%s: got %v, want ErrNoPreview", name, err)
		}
	}
	// Not a PSD, or one cut short or broken with nothing else to show: damaged, not without a preview.
	for name, data := range map[string][]byte{
		"a row that does not fill": badRLE, "only the header": header,
		"not a PSD": []byte("8BPX and then some text that is not one"), "empty": {},
	} {
		if _, err := extractPSD(t, data); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: got %v, want ErrMalformed", name, err)
		}
	}
}

func TestPSDSizesAndLengthsAreChecked(t *testing.T) {
	good := halves(4, 2).bytes()
	cases := map[string]func(d []byte){
		"too wide for a PSD":        func(d []byte) { d[18], d[19] = 0x01, 0x00 }, // 16.7 million
		"no channels":               func(d []byte) { d[12], d[13] = 0, 0 },
		"colour mode data too long": func(d []byte) { d[26] = 0x7F },
		"resources too long":        func(d []byte) { d[30] = 0x7F },
	}
	for name, change := range cases {
		d := bytes.Clone(good)
		change(d)
		if _, err := extractPSD(t, d); !errors.Is(err, ErrMalformed) {
			t.Errorf("%s: got %v, want ErrMalformed", name, err)
		}
	}
}

func TestUnpackBits(t *testing.T) {
	src := []byte{1, 2, 3, 2, 4, 4, 4, 4, 5, 9, 9, 9, 9, 9, 9, 6, 7, 1, 2, 3}
	for _, row := range [][]byte{src, bytes.Repeat([]byte{7}, 300), {}} {
		got := make([]byte, len(row))
		if !unpackBits(packBits(row), got) || !bytes.Equal(got, row) {
			t.Errorf("%v came back as %v", row, got)
		}
	}
	dst := make([]byte, 4)
	for name, packed := range map[string][]byte{
		"short":        {1, 9, 9},
		"past the row": {0xFC, 9},
		"run cut":      {0xFE},
		"literal cut":  {3, 1, 2},
	} {
		if unpackBits(packed, dst) {
			t.Errorf("%s: read as a row", name)
		}
	}
	if !unpackBits([]byte{0x80, 0xFD, 5}, dst) || !bytes.Equal(dst, []byte{5, 5, 5, 5}) {
		t.Errorf("-128 is a no-op: %v", dst)
	}
}

func TestEncodedStandInsDecode(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for i := range img.Pix {
		img.Pix[i] = 200
		if i%4 == 3 {
			img.Pix[i] = 255
		}
	}
	data, err := encodePicture(img, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
		t.Error(err)
	}
	img.Pix[3] = 0
	data, err = encodePicture(img, false, fakeProfile("RGB ", 500))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Errorf("the PNG with its iCCP chunk: %v", err)
	}
}
