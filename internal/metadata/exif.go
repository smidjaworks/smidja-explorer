package metadata

import (
	"math"
	"strconv"
	"strings"
	"time"
)

// The EXIF fields arrive as libvips writes them, without its description
// in brackets (worker/src/vips_shim.c): text as written, a rational as
// "1/250", several components separated by spaces ("48/1 8/1 5496/100").

// exifReader makes one well-known field from the EXIF fields, with the
// names it used; ok is false when the file does not give it.
type exifReader func(exif map[string]string, loc *time.Location) (f Field, used []string, ok bool)

// cameraTable is the camera part, in the order the panel shows it.
var cameraTable = []exifReader{
	readCamera,
	exifText(Lens, "LensModel"),
	exifDate(Taken, "DateTimeOriginal", "OffsetTimeOriginal"),
	exifDate(Edited, "DateTime", "OffsetTime"),
	readExposure,
	exifText(Software, "Software"),
	readLocation,
}

// rightsTable is what EXIF says about the picture's author and rights. It
// fills the rights part where XMP and IPTC say nothing.
var rightsTable = []exifReader{
	exifText(Creator, "Artist"),
	exifText(Rights, "Copyright"),
	exifText(Description, "ImageDescription"),
}

// cameraFields is the camera part, with the set of names it used.
func cameraFields(exif map[string]string, loc *time.Location) ([]Field, map[string]bool) {
	used := map[string]bool{}
	return readTable(cameraTable, exif, loc, used), used
}

// exifRights is the rights fields EXIF gives; it adds their names to used.
func exifRights(exif map[string]string, used map[string]bool) []Field {
	return readTable(rightsTable, exif, time.UTC, used)
}

func readTable(table []exifReader, exif map[string]string, loc *time.Location, used map[string]bool) []Field {
	var out []Field
	for _, read := range table {
		f, names, ok := read(exif, loc)
		if !ok {
			continue
		}
		f.Origin = FromEXIF
		out = append(out, f)
		for _, n := range names {
			used[n] = true
		}
	}
	return out
}

// exifOther is every EXIF field no well-known one used, by name.
func exifOther(exif map[string]string, used map[string]bool) []Field {
	var out []Field
	for _, name := range sortedKeys(exif) {
		if !used[name] {
			out = append(out, Field{Origin: FromEXIF, Name: name, Text: exif[name]})
		}
	}
	return out
}

// exifText reads one field of text under a code.
func exifText(code, name string) exifReader {
	return func(exif map[string]string, _ *time.Location) (Field, []string, bool) {
		v := strings.TrimSpace(exif[name])
		return Field{Code: code, Name: name, Text: v}, []string{name}, v != ""
	}
}

// readCamera is the make and the model, the make once: "Canon" and
// "Canon EOS R6" give "Canon EOS R6", "SONY" and "ILCE-7M3" give
// "SONY ILCE-7M3".
func readCamera(exif map[string]string, _ *time.Location) (Field, []string, bool) {
	maker, model := strings.TrimSpace(exif["Make"]), strings.TrimSpace(exif["Model"])
	f := Field{Code: Camera, Name: "Model", Text: model}
	switch {
	case maker == "" && model == "":
		return f, nil, false
	case model == "":
		f.Name, f.Text = "Make", maker
	case maker != "" && !strings.HasPrefix(strings.ToLower(model), strings.ToLower(strings.Fields(maker)[0])):
		f.Text = maker + " " + model
	}
	return f, []string{"Make", "Model"}, true
}

// exifDate reads a date "2024:09:03 14:22:05", in the offset the file gives
// for it ("+02:00") or else in loc. A date that does not read keeps its
// text with a zero At.
func exifDate(code, name, offset string) exifReader {
	return func(exif map[string]string, loc *time.Location) (Field, []string, bool) {
		v := strings.TrimSpace(exif[name])
		if v == "" {
			return Field{}, nil, false
		}
		f := Field{Code: code, Name: name, Text: v}
		if zone, ok := exifOffset(exif[offset]); ok {
			loc = zone
		}
		if len(v) >= len(exifDateLayout) {
			if t, err := time.ParseInLocation(exifDateLayout, v[:len(exifDateLayout)], loc); err == nil {
				f.At = t
			}
		}
		return f, []string{name, offset}, true
	}
}

const exifDateLayout = "2006:01:02 15:04:05"

// exifOffset reads an offset from UTC such as "+02:00".
func exifOffset(s string) (*time.Location, bool) {
	t, err := time.Parse("-07:00", strings.TrimSpace(s))
	if err != nil {
		return nil, false
	}
	_, secs := t.Zone()
	return time.FixedZone(strings.TrimSpace(s), secs), true
}

// exposureNames are the fields an exposure is made of. ISOSpeedRatings is
// libexif's name of the tag EXIF 2.3 calls PhotographicSensitivity.
var exposureNames = []string{"ExposureTime", "FNumber", "ISOSpeedRatings", "PhotographicSensitivity", "FocalLength"}

// readExposure is the exposure time, the aperture, the ISO and the focal
// length, each when the file gives it.
func readExposure(exif map[string]string, _ *time.Location) (Field, []string, bool) {
	var e ExposureParts
	e.Seconds, _ = number(exif["ExposureTime"])
	e.FNumber, _ = number(exif["FNumber"])
	e.FocalMm, _ = number(exif["FocalLength"])
	iso, ok := number(exif["ISOSpeedRatings"])
	if !ok {
		iso, _ = number(exif["PhotographicSensitivity"])
	}
	e.ISO = int(iso)
	if e == (ExposureParts{}) {
		return Field{}, nil, false
	}
	return Field{Code: Exposure, Name: "ExposureTime", Exposure: e}, exposureNames, true
}

// readLocation is the GPS position in degrees.
func readLocation(exif map[string]string, _ *time.Location) (Field, []string, bool) {
	lat, lon, ok := exifPosition(exif)
	if !ok {
		return Field{}, nil, false
	}
	used := []string{gpsLatitude, gpsLatitudeRef, gpsLongitude, gpsLongitudeRef}
	return Field{Code: Location, Name: gpsLatitude, Lat: lat, Lon: lon}, used, true
}

// degrees reads "48/1 8/1 5496/100", degrees, minutes and seconds, as
// degrees; negative when ref is the negative side. No part is negative:
// the side is the reference's to say.
func degrees(dms, ref, negative string) (float64, bool) {
	parts := strings.Fields(dms)
	if len(parts) == 0 || len(parts) > 3 {
		return 0, false
	}
	total, scale := 0.0, 1.0
	for _, p := range parts {
		n, ok := number(p)
		if !ok || n < 0 {
			return 0, false
		}
		total += n / scale
		scale *= 60
	}
	if strings.EqualFold(strings.TrimSpace(ref), negative) {
		total = -total
	}
	return total, true
}

// number reads the first component of a field: "1/250", "400", "2.8". What
// is no finite number ("NaN", "1/0") does not read.
func number(s string) (float64, bool) {
	parts := strings.Fields(s)
	if len(parts) == 0 {
		return 0, false
	}
	num, den, isRational := strings.Cut(parts[0], "/")
	n, err := strconv.ParseFloat(num, 64)
	if err != nil || !finite(n) {
		return 0, false
	}
	if !isRational {
		return n, true
	}
	d, err := strconv.ParseFloat(den, 64)
	if err != nil || d == 0 || !finite(d) {
		return 0, false
	}
	return n / d, true
}

func finite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}
