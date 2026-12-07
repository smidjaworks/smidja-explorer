package metadata

import (
	"math"
	"testing"
	"time"
)

// The places of the tests are public landmarks: the Eiffel Tower, the
// Sydney Opera House, the shore of the Dead Sea.

const placePacket = `<x:xmpmeta xmlns:x="adobe:ns:meta/">
 <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
  <rdf:Description rdf:about=""
    xmlns:exif="http://ns.adobe.com/exif/1.0/"
    xmlns:photoshop="http://ns.adobe.com/photoshop/1.0/"
    xmlns:Iptc4xmpCore="http://iptc.org/std/Iptc4xmpCore/1.0/xmlns/"
    exif:GPSLatitude="33,51.4116S"
    exif:GPSLongitude="151,12,54.36E"
    exif:GPSAltitude="40/10"
    exif:GPSAltitudeRef="0"
    photoshop:City="Sydney"
    photoshop:Country="Australia">
   <Iptc4xmpCore:Location>Bennelong Point</Iptc4xmpCore:Location>
  </rdf:Description>
 </rdf:RDF>
</x:xmpmeta>`

func near(a, b float64) bool { return math.Abs(a-b) < 1e-4 }

func TestAPlaceFromEXIF(t *testing.T) {
	p := Read(map[string]string{
		"exif.GPSLatitude":     "48/1 51/1 2990/100",
		"exif.GPSLatitudeRef":  "N",
		"exif.GPSLongitude":    "2/1 17/1 4020/100",
		"exif.GPSLongitudeRef": "E",
		"exif.GPSAltitude":     "3520/100",
	}, time.UTC).Place
	if !p.HasPosition || !near(p.Lat, 48.858306) || !near(p.Lon, 2.2945) {
		t.Errorf("position: %+v", p)
	}
	if !p.HasAltitude || !near(p.Altitude, 35.2) {
		t.Errorf("altitude: %+v", p)
	}
	if p.Empty() || p.City != "" {
		t.Errorf("names: %+v", p)
	}
}

func TestAPlaceFromXMPAndIPTC(t *testing.T) {
	iptc := iptcBlock(iptcSet{90, "Sydney NSW"}, iptcSet{95, "New South Wales"}, iptcSet{101, "AU"}, iptcSet{92, "Opera House"})
	m := Read(map[string]string{"xmp.packet": placePacket, "iptc.data": iptc}, time.UTC)
	p := m.Place
	if !p.HasPosition || !near(p.Lat, -33.85686) || !near(p.Lon, 151.2151) {
		t.Errorf("position: %+v", p)
	}
	if !p.HasAltitude || !near(p.Altitude, 4) {
		t.Errorf("altitude: %+v", p)
	}
	want := Place{Sublocation: "Bennelong Point", City: "Sydney", State: "New South Wales", Country: "Australia"}
	if p.Sublocation != want.Sublocation || p.City != want.City || p.State != want.State || p.Country != want.Country {
		t.Errorf("XMP names first, then IPTC's: %+v", p)
	}
	var names []string
	for _, f := range m.Other {
		names = append(names, f.Name)
	}
	for _, name := range []string{"exif:GPSLatitude", "photoshop:City", "City", "Sub-location"} {
		found := false
		for _, n := range names {
			found = found || n == name
		}
		if !found {
			t.Errorf("%s is no longer among the other fields: %v", name, names)
		}
	}
}

func TestEXIFsPositionComesBeforeXMPs(t *testing.T) {
	p := Read(map[string]string{
		"exif.GPSLatitude":     "31/1 30/1 0/1",
		"exif.GPSLatitudeRef":  "N",
		"exif.GPSLongitude":    "35/1 28/1 0/1",
		"exif.GPSLongitudeRef": "E",
		"exif.GPSAltitude":     "430/1",
		"exif.GPSAltitudeRef":  "Sea level reference",
		"xmp.packet":           placePacket,
	}, time.UTC).Place
	if !near(p.Lat, 31.5) || !near(p.Lon, 35.466667) || !near(p.Altitude, -430) {
		t.Errorf("got %+v", p)
	}
}

func TestNamesWithoutAPosition(t *testing.T) {
	p := Read(map[string]string{"iptc.data": iptcBlock(iptcSet{90, "Paris"}), "exif.GPSAltitude": "35/1"}, time.UTC).Place
	if p.HasPosition || p.HasAltitude || p.City != "Paris" || p.Empty() {
		t.Errorf("got %+v", p)
	}
	if !Read(map[string]string{"exif.Make": "Canon"}, time.UTC).Place.Empty() {
		t.Error("a file without a place has one")
	}
}

func TestPositionsThatAreNone(t *testing.T) {
	for name, exif := range map[string]map[string]string{
		"no fix, zeros":      {"GPSLatitude": "0/1 0/1 0/1", "GPSLatitudeRef": "N", "GPSLongitude": "0/1 0/1 0/1", "GPSLongitudeRef": "E"},
		"zeros without refs": {"GPSLatitude": "0/1 0/1 0/1", "GPSLongitude": "0/1 0/1 0/1"},
		"zero denominators":  {"GPSLatitude": "0/0 0/0 0/0", "GPSLongitude": "2/1 17/1 0/1"},
		"past the pole":      {"GPSLatitude": "91/1 0/1 0/1", "GPSLongitude": "2/1 17/1 0/1"},
		"past the date line": {"GPSLatitude": "48/1 0/1 0/1", "GPSLongitude": "181/1"},
		"not a number":       {"GPSLatitude": "NaN", "GPSLongitude": "2/1"},
		"infinite":           {"GPSLatitude": "Inf/1", "GPSLongitude": "2/1"},
		"a negative part":    {"GPSLatitude": "48/1 -8/1 0/1", "GPSLongitude": "2/1"},
		"only a latitude":    {"GPSLatitude": "48/1 51/1 0/1", "GPSLatitudeRef": "N"},
	} {
		if lat, lon, ok := exifPosition(exif); ok {
			t.Errorf("%s: read as %v, %v", name, lat, lon)
		}
	}
}

func TestXMPDegrees(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want float64
		ok   bool
	}{
		{"48,51.4983N", 48.858305, true},
		{"48,51,29.9N", 48.858306, true},
		{"33,51.4116S", -33.85686, true},
		{"33,51.4116s", -33.85686, true},
		{" 48.8583 ", 48.8583, true},
		{"-33.8569", -33.8569, true},
		{"", 0, false},
		{"N", 0, false},
		{"48,51", 0, false},
		{"-48,51.4983N", 0, false},
		{"1,2,3,4N", 0, false},
		{"north", 0, false},
	} {
		got, ok := xmpDegrees(tc.in, "N", "S")
		if ok != tc.ok || !near(got, tc.want) {
			t.Errorf("%q: got %v, %v", tc.in, got, ok)
		}
	}
}

func TestAltitude(t *testing.T) {
	for _, tc := range []struct {
		value, ref string
		want       float64
		ok         bool
	}{
		{"1520/10", "", 152, true},
		{"1520/10", "0", 152, true},
		{"1520/10", "Sea level", 152, true},
		{"430/1", "1", -430, true},
		{"430/1", "Sea level reference", -430, true},
		{"430/1", "Below Sea Level", -430, true},
		{"-12/1", "", -12, true},
		{"0/1", "1", 0, true},
		{"", "0", 0, false},
		{"1/0", "0", 0, false},
		{"4000000/1", "0", 0, false},
		{"9000/1", "1", 0, false},
	} {
		got, ok := altitude(tc.value, tc.ref)
		if ok != tc.ok || !near(got, tc.want) {
			t.Errorf("%q %q: got %v, %v", tc.value, tc.ref, got, ok)
		}
	}
}

// FuzzPlace holds every place read to the globe, whatever the fields say.
func FuzzPlace(f *testing.F) {
	f.Add("48/1 51/1 2990/100", "N", "2/1 17/1 4020/100", "E", "3520/100", "0", placePacket)
	f.Add("0/0", "", "NaN", "W", "-1/0", "1", "<x")
	f.Add("1e308/1e-308", "S", "180/1", "W", "Inf", "", "")
	f.Fuzz(func(t *testing.T, lat, latRef, lon, lonRef, alt, altRef, packet string) {
		p := Read(map[string]string{
			"exif.GPSLatitude": lat, "exif.GPSLatitudeRef": latRef,
			"exif.GPSLongitude": lon, "exif.GPSLongitudeRef": lonRef,
			"exif.GPSAltitude": alt, "exif.GPSAltitudeRef": altRef, "xmp.packet": packet,
		}, time.UTC).Place
		if math.IsNaN(p.Lat) || math.IsNaN(p.Lon) || math.Abs(p.Lat) > 90 || math.Abs(p.Lon) > 180 {
			t.Fatalf("off the globe: %+v", p)
		}
		if !p.HasPosition && (p.Lat != 0 || p.Lon != 0 || p.HasAltitude) {
			t.Fatalf("a position without one: %+v", p)
		}
		if math.IsNaN(p.Altitude) || p.Altitude < lowestMetres || p.Altitude > highestMetres {
			t.Fatalf("altitude: %+v", p)
		}
	})
}
