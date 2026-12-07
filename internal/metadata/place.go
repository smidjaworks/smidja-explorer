package metadata

import (
	"math"
	"strings"
)

// Place is where a picture was taken, as its metadata says (ADR 0067): the
// position its GPS fields give and the names written into it. Nothing is
// looked up: a name is shown as the file has it, and a position without a
// name stays one.
type Place struct {
	HasPosition bool
	Lat, Lon    float64 // degrees; south and west are negative
	HasAltitude bool
	Altitude    float64 // metres; below sea level is negative
	Sublocation string  // the place within the city
	City        string
	State       string // the province or state
	Country     string
}

// Empty says the file names no place and gives no position.
func (p Place) Empty() bool {
	return !p.HasPosition && p.Sublocation == "" && p.City == "" && p.State == "" && p.Country == ""
}

// The parts of a place's name.
const (
	placeSublocation = "sublocation"
	placeCity        = "city"
	placeState       = "state"
	placeCountry     = "country"
)

// The namespaces of the XMP properties a place is read from.
const (
	exifNS      = "http://ns.adobe.com/exif/1.0/"
	photoshopNS = "http://ns.adobe.com/photoshop/1.0/"
	iptcCoreNS  = "http://iptc.org/std/Iptc4xmpCore/1.0/xmlns/"
)

// xmpPlaceNames are the XMP properties that name a place.
var xmpPlaceNames = map[string]map[string]string{
	photoshopNS: {"City": placeCity, "State": placeState, "Country": placeCountry},
	iptcCoreNS:  {"Location": placeSublocation},
}

// iptcPlaceNames are the IPTC datasets that name a place.
var iptcPlaceNames = map[byte]string{90: placeCity, 92: placeSublocation, 95: placeState, 101: placeCountry}

// The names of a position's fields, in EXIF and in XMP's exif namespace.
const (
	gpsLatitude     = "GPSLatitude"
	gpsLatitudeRef  = "GPSLatitudeRef"
	gpsLongitude    = "GPSLongitude"
	gpsLongitudeRef = "GPSLongitudeRef"
	gpsAltitude     = "GPSAltitude"
	gpsAltitudeRef  = "GPSAltitudeRef"
)

// xmpGPS are the XMP properties of a position, under EXIF's names.
var xmpGPS = map[string]bool{gpsLatitude: true, gpsLongitude: true, gpsAltitude: true, gpsAltitudeRef: true}

// notePlace keeps what p says of a place; the property is shown under its
// own name all the same.
func (r *read) notePlace(p xmpProp) {
	switch {
	case p.space == exifNS && xmpGPS[p.local]:
		r.keepGPS(p.local, joinValues(p.values))
	case xmpPlaceNames[p.space][p.local] != "":
		r.keepName(xmpPlaceNames[p.space][p.local], joinValues(p.values))
	}
}

func (r *read) keepGPS(name, value string) {
	if r.gps == nil {
		r.gps = map[string]string{}
	}
	r.gps[name] = value
}

// keepName keeps the first value a source gives for a part of the name.
func (r *read) keepName(part, value string) {
	if r.names == nil {
		r.names = map[string]string{}
	}
	if value = strings.TrimSpace(value); value != "" && r.names[part] == "" {
		r.names[part] = value
	}
}

// readPlace is the place of a file: its position from EXIF, or else from
// XMP; each part of its name from XMP, or else from IPTC.
func readPlace(exif map[string]string, x, i read) Place {
	var p Place
	p.Lat, p.Lon, p.HasPosition = exifPosition(exif)
	p.Altitude, p.HasAltitude = altitude(exif[gpsAltitude], exif[gpsAltitudeRef])
	if !p.HasPosition {
		p.Lat, p.Lon, p.HasPosition = xmpPosition(x.gps)
		p.Altitude, p.HasAltitude = altitude(x.gps[gpsAltitude], x.gps[gpsAltitudeRef])
	}
	if !p.HasPosition {
		p.Altitude, p.HasAltitude = 0, false // a height alone says nothing of where
	}
	name := func(part string) string {
		if v := x.names[part]; v != "" {
			return v
		}
		return i.names[part]
	}
	p.Sublocation, p.City, p.State, p.Country = name(placeSublocation), name(placeCity), name(placeState), name(placeCountry)
	return p
}

// exifPosition is the position EXIF's GPS fields give, in degrees.
func exifPosition(exif map[string]string) (lat, lon float64, ok bool) {
	lat, okLat := degrees(exif[gpsLatitude], exif[gpsLatitudeRef], "S")
	lon, okLon := degrees(exif[gpsLongitude], exif[gpsLongitudeRef], "W")
	if !okLat || !okLon || !onEarth(lat, lon) {
		return 0, 0, false
	}
	return lat, lon, true
}

// onEarth says a position is one: within the globe, and not the 0, 0 a
// camera without a fix writes.
func onEarth(lat, lon float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lon) || lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return false
	}
	return lat != 0 || lon != 0
}

// xmpPosition is the position XMP gives.
func xmpPosition(gps map[string]string) (lat, lon float64, ok bool) {
	lat, okLat := xmpDegrees(gps[gpsLatitude], "N", "S")
	lon, okLon := xmpDegrees(gps[gpsLongitude], "E", "W")
	if !okLat || !okLon || !onEarth(lat, lon) {
		return 0, 0, false
	}
	return lat, lon, true
}

// xmpDegrees reads XMP's form of a coordinate: "48,8.916N" (degrees and
// minutes) or "48,8,54.96N" (and seconds), the side as its last letter;
// without a letter, the degrees with their sign.
func xmpDegrees(s, positive, negative string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	sign, lettered := 1.0, true
	switch last := strings.ToUpper(s[len(s)-1:]); last {
	case positive:
	case negative:
		sign = -1
	default:
		lettered = false
	}
	if lettered {
		s = s[:len(s)-1]
	}
	parts := strings.Split(s, ",")
	if len(parts) > 3 || (!lettered && len(parts) != 1) {
		return 0, false
	}
	total, ok := sexagesimal(parts, lettered)
	return sign * total, ok
}

// sexagesimal adds degrees, minutes and seconds. Only a lone number may be
// negative, where it carries its side as its sign.
func sexagesimal(parts []string, unsigned bool) (float64, bool) {
	total, scale := 0.0, 1.0
	for _, p := range parts {
		n, ok := number(strings.TrimSpace(p))
		if !ok || (n < 0 && unsigned) {
			return 0, false
		}
		total += n / scale
		scale *= 60
	}
	return total, true
}

// highest and lowest are the heights taken as true: above any flight a
// camera is carried on, below the deepest mine.
const (
	highestMetres = 30000
	lowestMetres  = -5000
)

// altitude reads a height in metres ("1520/10") and its reference: 1, or
// libexif's "Sea level reference", is below sea level.
func altitude(value, ref string) (float64, bool) {
	m, ok := number(value)
	if !ok {
		return 0, false
	}
	if belowSeaLevel(ref) && m > 0 {
		m = -m
	}
	if m < lowestMetres || m > highestMetres {
		return 0, false
	}
	return m, true
}

// belowSeaLevel reads GPSAltitudeRef: the number 1, or the words libexif
// and other readers write for it.
func belowSeaLevel(ref string) bool {
	ref = strings.ToLower(strings.TrimSpace(ref))
	return ref == "1" || strings.Contains(ref, "reference") || strings.Contains(ref, "below")
}
