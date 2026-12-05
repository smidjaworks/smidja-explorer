package standin

import (
	"encoding/binary"
	"maps"
	"strings"
	"testing"
)

func TestARawsOwnEXIFIsItsMetadata(t *testing.T) {
	p := mustExtract(t, exifRawLike(t))
	want := map[string]string{
		"exif.Make":               "Canon",
		"exif.Model":              "Canon EOS R6",
		"exif.Copyright":          strings.TrimSpace(strings.Repeat("(c) M. Ilves. ", 10)),
		"exif.ExposureTime":       "1/250",
		"exif.FNumber":            "28/10",
		"exif.ISOSpeedRatings":    "400",
		"exif.DateTimeOriginal":   "2024:09:03 14:22:05",
		"exif.OffsetTimeOriginal": "+02:00",
		"exif.ExposureBiasValue":  "-1/3",
		"exif.FocalLength":        "50/1",
		"exif.LensModel":          "RF 50mm F1.8 STM",
		"exif.GPSLatitudeRef":     "N",
		"exif.GPSLatitude":        "48/1 8/1 5496/100",
		"exif.GPSLongitudeRef":    "E",
		"exif.GPSLongitude":       "17/1 6/1 2772/100",
		"exif.GPSAltitudeRef":     "Sea level reference",
		"exif.GPSAltitude":        "4300/10",
	}
	if !maps.Equal(p.Metadata, want) {
		t.Errorf("got %v\nwant %v: IFD0's, not IFD1's; no padded artist; no metering mode, which libexif names in words", p.Metadata, want)
	}
}

func TestCR3sEXIFIsInItsCMTBoxes(t *testing.T) {
	p := mustExtract(t, cr3Like(t))
	want := map[string]string{"exif.Make": "Canon", "exif.ISOSpeedRatings": "800", "exif.GPSLatitudeRef": "S"}
	if !maps.Equal(p.Metadata, want) {
		t.Errorf("got %v, want %v", p.Metadata, want)
	}
}

func TestARAFsEXIFIsItsPreviews(t *testing.T) {
	p := mustExtract(t, rafLike(t))
	if want := map[string]string{"exif.Make": "FUJIFILM"}; !maps.Equal(p.Metadata, want) {
		t.Errorf("got %v, want %v", p.Metadata, want)
	}
}

func TestARawWithoutEXIFHasNoMetadata(t *testing.T) {
	if p := mustExtract(t, dngLike(t)); p.Metadata != nil {
		t.Errorf("got %v", p.Metadata)
	}
}

// A field whose value lies outside the file, or is longer than maxText, is
// left out; the preview is still read.
func TestAFieldThatDoesNotReadIsLeftOut(t *testing.T) {
	f := newTIFF(binary.LittleEndian, 42)
	pic := tinyJPEG(t, 16, 12)
	picAt := f.blob(pic)
	tooLong := f.blob(append([]byte(strings.Repeat("a", maxText)), 0))
	ifd0 := f.ifd(0,
		f.text(0x010F, "Make"), ent{0x0110, 2, 40, 1 << 30}, ent{0x8298, 2, maxText + 1, tooLong},
		ent{0x0131, 5, 2, 1 << 30}, long(tagJPEGOffset, picAt), long(tagJPEGLength, uint32(len(pic))),
	)
	p := mustExtract(t, f.first(ifd0))
	if want := map[string]string{"exif.Make": "Make"}; !maps.Equal(p.Metadata, want) {
		t.Errorf("got %v, want %v", p.Metadata, want)
	}
}

func TestEXIFTextIsValidUTF8(t *testing.T) {
	if got := cleanText([]byte("Ilves \xff\x00rest")); got != "Ilves �" {
		t.Errorf("got %q", got)
	}
}
