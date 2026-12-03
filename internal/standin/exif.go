package standin

import (
	"maps"
	"strconv"
	"strings"
	"unicode/utf8"
)

// A raw file's own EXIF, read by the TIFF walker for the viewer's panel
// (ADR 0056): the stand-in carries none of it, so the probe keeps this in
// its place. The fields are the probe's, as the worker writes them of a
// JPEG (docs/design/protocol.md, worker/src/vips_shim.c): "exif." and
// libexif's name of the tag; text as written, a rational as "1/250",
// several separated by spaces, a whole number as itself. Only tags whose
// value libexif writes the same way are read, so the panel shows a raw's
// fields as it shows a JPEG's; a tag libexif turns into words (metering
// mode, flash, orientation) is left out.

// ExifPrefix is the probe's prefix of an EXIF field.
const ExifPrefix = "exif."

// maxText is the longest text a field may have, the worker's own bound
// (RL_META_VALUE_MAX).
const maxText = 1 << 16

// ifd0Fields are read from the first IFD of the file's chain.
var ifd0Fields = map[uint16]string{
	0x010E: "ImageDescription",
	0x010F: "Make",
	0x0110: "Model",
	0x0131: "Software",
	0x0132: "DateTime",
	0x013B: "Artist",
	0x8298: "Copyright",
}

// exifFields are read from the EXIF IFD.
var exifFields = map[uint16]string{
	0x829A: "ExposureTime",
	0x829D: "FNumber",
	0x8827: "ISOSpeedRatings",
	0x9003: "DateTimeOriginal",
	0x9004: "DateTimeDigitized",
	0x9010: "OffsetTime",
	0x9011: "OffsetTimeOriginal",
	0x9012: "OffsetTimeDigitized",
	0x9204: "ExposureBiasValue",
	0x920A: "FocalLength",
	0xA405: "FocalLengthIn35mmFilm",
	0xA432: "LensSpecification",
	0xA433: "LensMake",
	0xA434: "LensModel",
}

// gpsFields are read from the GPS IFD.
var gpsFields = map[uint16]string{
	0x0001: "GPSLatitudeRef",
	0x0002: "GPSLatitude",
	0x0003: "GPSLongitudeRef",
	0x0004: "GPSLongitude",
	0x0006: "GPSAltitude",
	0x0007: "GPSTimeStamp",
	0x001D: "GPSDateStamp",
}

// fields adds the IFD's tags named in names to the file's EXIF. A field
// read before stays: the file's own IFD comes before any other.
func (w *tiffWalk) fields(es map[uint16]entry, names map[uint16]string) {
	for tag, name := range names {
		e, ok := es[tag]
		if !ok {
			continue
		}
		key := ExifPrefix + name
		if _, had := w.facts.meta[key]; had {
			continue
		}
		if v := w.field(e); v != "" {
			if w.facts.meta == nil {
				w.facts.meta = map[string]string{}
			}
			w.facts.meta[key] = v
		}
	}
}

// field is an entry's value as the probe writes it; empty for a type not
// read or a value that does not read.
func (w *tiffWalk) field(e entry) string {
	switch e.typ {
	case 2:
		return cleanText(w.data(e))
	case 3, 4:
		if v := w.values(e); len(v) > 0 {
			return strconv.FormatInt(v[0], 10)
		}
	case 5, 10:
		return w.rationals(e)
	}
	return ""
}

// rationals are a RATIONAL or SRATIONAL entry's values, "1/250", separated
// by spaces.
func (w *tiffWalk) rationals(e entry) string {
	d := w.data(e)
	parts := make([]string, 0, len(d)/8)
	for i := 0; i+8 <= len(d); i += 8 {
		n, m := w.bo.Uint32(d[i:]), w.bo.Uint32(d[i+4:])
		if e.typ == 10 {
			parts = append(parts, strconv.Itoa(int(int32(n)))+"/"+strconv.Itoa(int(int32(m))))
		} else {
			parts = append(parts, strconv.FormatUint(uint64(n), 10)+"/"+strconv.FormatUint(uint64(m), 10))
		}
	}
	return strings.Join(parts, " ")
}

// cleanText is an ASCII value's text: up to its first NUL, valid UTF-8,
// without the spaces cameras pad an empty field with.
func cleanText(d []byte) string {
	s := string(d)
	if i := strings.IndexByte(s, 0); i >= 0 {
		s = s[:i]
	}
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "�")
	}
	return strings.TrimSpace(s)
}

// mergeMeta is the raw's EXIF with the fields only its preview's own EXIF
// gives (a RAF's, a Panasonic JpgFromRaw's); nil when neither has any.
func mergeMeta(raw, preview map[string]string) map[string]string {
	if len(preview) == 0 {
		return raw
	}
	out := make(map[string]string, len(raw)+len(preview))
	maps.Copy(out, preview)
	maps.Copy(out, raw)
	return out
}
