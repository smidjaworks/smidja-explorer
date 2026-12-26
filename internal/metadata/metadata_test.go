package metadata

import (
	"encoding/base64"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The samples are maps as the worker's probe returns them
// (docs/design/protocol.md): EXIF values without libvips' description.

const cameraXMP = `<?xpacket begin="` + "\ufeff" + `" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/" x:xmptk="Adobe XMP Core 7.0">
 <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
  <rdf:Description rdf:about=""
    xmlns:xmp="http://ns.adobe.com/xap/1.0/"
    xmlns:dc="http://purl.org/dc/elements/1.1/"
    xmlns:xmpMM="http://ns.adobe.com/xap/1.0/mm/"
    xmlns:stEvt="http://ns.adobe.com/xap/1.0/sType/ResourceEvent#"
    xmp:CreatorTool="Adobe Photoshop 25.1 (Windows)"
    xmp:Rating="4">
   <dc:creator><rdf:Seq><rdf:li>M. Ilves</rdf:li></rdf:Seq></dc:creator>
   <dc:rights><rdf:Alt><rdf:li xml:lang="sk">© 2024 M. Ilves. Len na štúdium.</rdf:li><rdf:li xml:lang="x-default">© 2024 M. Ilves. For study only.</rdf:li></rdf:Alt></dc:rights>
   <dc:description><rdf:Alt><rdf:li xml:lang="x-default">Costume test, winter coat, three-quarter view.</rdf:li></rdf:Alt></dc:description>
   <dc:subject><rdf:Bag><rdf:li>portrait</rdf:li><rdf:li>Coat</rdf:li><rdf:li>winter</rdf:li></rdf:Bag></dc:subject>
   <xmpMM:History><rdf:Seq><rdf:li stEvt:action="saved" stEvt:when="2024-09-03T15:00:00+02:00"/><rdf:li><rdf:Description stEvt:action="derived"/></rdf:li></rdf:Seq></xmpMM:History>
  </rdf:Description>
 </rdf:RDF>
</x:xmpmeta>
<?xpacket end="w"?>`

// iptcBlock builds an IPTC block of record 2 datasets, with a record 1
// dataset first as writers put it.
func iptcBlock(sets ...iptcSet) string {
	b := []byte{0x1C, 1, 90, 0, 3, 0x1B, '%', 'G'}
	for _, s := range sets {
		b = append(b, 0x1C, 2, s.number, byte(len(s.value)>>8), byte(len(s.value)))
		b = append(b, s.value...)
	}
	return base64.StdEncoding.EncodeToString(b)
}

func cameraSample() map[string]string {
	return map[string]string{
		"exif.Make":               "Canon",
		"exif.Model":              "Canon EOS R6",
		"exif.LensModel":          "RF 50mm F1.8 STM",
		"exif.DateTimeOriginal":   "2024:09:03 14:22:05",
		"exif.OffsetTimeOriginal": "+02:00",
		"exif.DateTime":           "2024:09:04 09:00:00",
		"exif.ExposureTime":       "1/250",
		"exif.FNumber":            "4/1",
		"exif.ISOSpeedRatings":    "400",
		"exif.FocalLength":        "50/1",
		"exif.Software":           "Adobe Photoshop 25.1 (Windows)",
		"exif.GPSLatitude":        "48/1 8/1 5496/100",
		"exif.GPSLatitudeRef":     "N",
		"exif.GPSLongitude":       "17/1 6/1 2772/100",
		"exif.GPSLongitudeRef":    "E",
		"exif.Orientation":        "1",
		"exif.Artist":             "M. Ilves",
		"exif.Copyright":          "M. Ilves",
		"exif.UserComment":        "  ",
		"xmp.packet":              cameraXMP,
		"iptc.data": iptcBlock(
			iptcSet{25, "portrait"}, iptcSet{25, "studio light"}, iptcSet{80, "M. Ilves"},
			iptcSet{90, "Bratislava"}, iptcSet{120, "Costume test."},
		),
	}
}

func TestACameraFileFillsEveryPart(t *testing.T) {
	m := Read(cameraSample(), time.UTC)

	if got := codes(m.Parts); !reflect.DeepEqual(got, []string{PartCamera, PartRights}) {
		t.Fatalf("parts: %v", got)
	}
	camera := m.Parts[0].Fields
	if got := fieldCodes(camera); !reflect.DeepEqual(got, []string{Camera, Lens, Taken, Edited, Exposure, Software, Location}) {
		t.Errorf("camera fields: %v", got)
	}
	if camera[0].Text != "Canon EOS R6" || camera[1].Text != "RF 50mm F1.8 STM" {
		t.Errorf("camera and lens: %+v %+v", camera[0], camera[1])
	}
	taken := time.Date(2024, 9, 3, 12, 22, 5, 0, time.UTC)
	if !camera[2].At.Equal(taken) || camera[2].Text != "2024:09:03 14:22:05" {
		t.Errorf("taken, in the file's offset: %v %q", camera[2].At, camera[2].Text)
	}
	if !camera[3].At.Equal(time.Date(2024, 9, 4, 9, 0, 0, 0, time.UTC)) {
		t.Errorf("edited, in the given zone: %v", camera[3].At)
	}
	if e := camera[4].Exposure; e != (ExposureParts{Seconds: 0.004, FNumber: 4, ISO: 400, FocalMm: 50}) {
		t.Errorf("exposure: %+v", e)
	}
	if l := camera[6]; math.Abs(l.Lat-48.1486) > 1e-4 || math.Abs(l.Lon-17.1077) > 1e-4 {
		t.Errorf("location: %v, %v", l.Lat, l.Lon)
	}

	rights := m.Parts[1].Fields
	want := []Field{
		{Code: Creator, Origin: FromXMP, Name: "dc:creator", Text: "M. Ilves", Names: []string{"M. Ilves"}},
		{Code: Rights, Origin: FromXMP, Name: "dc:rights", Text: "© 2024 M. Ilves. For study only."},
		{Code: Description, Origin: FromXMP, Name: "dc:description", Text: "Costume test, winter coat, three-quarter view."},
	}
	if !reflect.DeepEqual(rights, want) {
		t.Errorf("rights:\n got %+v\nwant %+v", rights, want)
	}
	if want := []string{"portrait", "studio light", "Coat", "winter"}; !reflect.DeepEqual(m.Keywords, want) {
		t.Errorf("keywords, IPTC first, each once: %v", m.Keywords)
	}
}

func TestWhatHasNoPlaceIsInOtherUnderItsName(t *testing.T) {
	m := Read(cameraSample(), time.UTC)
	got := map[string]string{}
	for _, f := range m.Other {
		got[f.Origin+":"+f.Name] = f.Text
	}
	want := map[string]string{
		"exif:Orientation":      "1",
		"exif:Copyright":        "M. Ilves", // says something other than the XMP rights
		"iptc:Caption-Abstract": "Costume test.",
		"xmp:xmp:CreatorTool":   "Adobe Photoshop 25.1 (Windows)",
		"xmp:xmp:Rating":        "4",
		"iptc:City":             "Bratislava",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("other:\n got %v\nwant %v", got, want)
	}
	if m.Other[0].Origin != FromEXIF {
		t.Errorf("EXIF comes first: %+v", m.Other[0])
	}
}

func TestTheProbesOwnSample(t *testing.T) {
	// docs/design/protocol/golden/thumbnail.jsonl
	m := Read(map[string]string{
		"exif.DateTimeOriginal": "2026:03:14 21:07:55",
		"exif.Software":         "Adobe Photoshop 27.1",
		"xmp.packet":            `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"><rdf:Description xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:creator><rdf:Seq><rdf:li>someartist</rdf:li></rdf:Seq></dc:creator></rdf:Description></rdf:RDF></x:xmpmeta>`,
	}, time.UTC)
	want := Metadata{Parts: []Part{
		{PartCamera, []Field{
			{Code: Taken, Origin: FromEXIF, Name: "DateTimeOriginal", Text: "2026:03:14 21:07:55", At: time.Date(2026, 3, 14, 21, 7, 55, 0, time.UTC)},
			{Code: Software, Origin: FromEXIF, Name: "Software", Text: "Adobe Photoshop 27.1"},
		}},
		{PartRights, []Field{{Code: Creator, Origin: FromXMP, Name: "dc:creator", Text: "someartist", Names: []string{"someartist"}}}},
	}, Keywords: []string{}, Other: []Field{}}
	if !reflect.DeepEqual(m, want) {
		t.Errorf("got  %+v\nwant %+v", m, want)
	}
}

func TestAPNGShowsItsTextAsWritten(t *testing.T) {
	prompt := "full body, long coat, winter street,\nsoft rim light\nSteps: 30, Sampler: Euler a"
	m := Read(map[string]string{
		"png.parameters": prompt,
		"png.Software":   "ComfyUI",
		"png.Author":     "me",
	}, time.UTC)
	want := []Part{{PartText, []Field{
		{Code: Creator, Origin: FromPNG, Name: "Author", Text: "me"},
		{Origin: FromPNG, Name: "parameters", Text: prompt},
		{Code: Software, Origin: FromPNG, Name: "Software", Text: "ComfyUI"},
	}}}
	if !reflect.DeepEqual(m.Parts, want) || len(m.Other) != 0 {
		t.Errorf("got %+v, other %+v", m.Parts, m.Other)
	}
}

func TestWhatDoesNotReadIsKeptAsText(t *testing.T) {
	m := Read(map[string]string{
		"xmp.packet":            "not xml at all",
		"iptc.data":             "%%%",
		"exif.DateTimeOriginal": "    :  :     :  :  ",
		"exif.GPSLatitude":      "0/0 0/0 0/0",
		"exif.GPSLongitude":     "17/1 6/1 2772/100",
		"heic.Something":        "from a newer worker",
		"exif.Empty":            "",
	}, time.UTC)
	taken := m.Parts[0].Fields[0]
	if taken.Code != Taken || !taken.At.IsZero() || taken.Text != ":  :     :  :" {
		t.Errorf("a blank date: %+v", taken)
	}
	var names []string
	for _, f := range m.Other {
		names = append(names, f.Origin+"."+f.Name)
	}
	want := []string{"exif.GPSLatitude", "exif.GPSLongitude", "xmp.packet", "iptc.data", "heic.Something"}
	if !reflect.DeepEqual(names, want) {
		t.Errorf("other: %v", names)
	}
}

func TestNothingIsEmpty(t *testing.T) {
	if !Read(nil, time.UTC).Empty() || !Read(map[string]string{"exif.Make": " "}, time.UTC).Empty() {
		t.Error("a map with nothing in it is not empty")
	}
	if Read(map[string]string{"exif.Make": "Canon"}, time.UTC).Empty() {
		t.Error("a make is something")
	}
}

func TestCamera(t *testing.T) {
	for _, tc := range []struct{ maker, model, want string }{
		{"Canon", "Canon EOS R6", "Canon EOS R6"},
		{"NIKON CORPORATION", "NIKON Z 6_2", "NIKON Z 6_2"},
		{"SONY", "ILCE-7M3", "SONY ILCE-7M3"},
		{"FUJIFILM", "", "FUJIFILM"},
		{"", "iPhone 15", "iPhone 15"},
		{"", "", ""},
	} {
		f, _, ok := readCamera(map[string]string{"Make": tc.maker, "Model": tc.model}, time.UTC)
		if ok != (tc.want != "") || (ok && f.Text != tc.want) {
			t.Errorf("%q %q: got %q, %v", tc.maker, tc.model, f.Text, ok)
		}
	}
}

func TestNumbers(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want float64
		ok   bool
	}{
		{"1/250", 0.004, true},
		{"400", 400, true},
		{"400 400", 400, true},
		{"2.8", 2.8, true},
		{"28/10", 2.8, true},
		{"0/0", 0, false},
		{"", 0, false},
		{"abc", 0, false},
		{"1/x", 0, false},
	} {
		got, ok := number(tc.in)
		if ok != tc.ok || math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%q: got %v, %v", tc.in, got, ok)
		}
	}
}

func TestDegrees(t *testing.T) {
	for _, tc := range []struct {
		dms, ref string
		want     float64
		ok       bool
	}{
		{"48/1 8/1 5496/100", "N", 48.1486, true},
		{"33/1 51/1 3156/100", "S", -33.8588, true},
		{"48.1486/1", "N", 48.1486, true},
		{"48/1 30/1", "s", -48.5, true},
		{"", "N", 0, false},
		{"1/1 2/1 3/1 4/1", "N", 0, false},
	} {
		got, ok := degrees(tc.dms, tc.ref, "S")
		if ok != tc.ok || math.Abs(got-tc.want) > 1e-4 {
			t.Errorf("%q %q: got %v, %v", tc.dms, tc.ref, got, ok)
		}
	}
}

func TestDates(t *testing.T) {
	local := time.FixedZone("here", 3600)
	read := exifDate(Taken, "DateTimeOriginal", "OffsetTimeOriginal")
	for _, tc := range []struct {
		date, offset string
		want         time.Time
	}{
		{"2024:09:03 14:22:05", "", time.Date(2024, 9, 3, 14, 22, 5, 0, local)},
		{"2024:09:03 14:22:05", "-05:00", time.Date(2024, 9, 3, 19, 22, 5, 0, time.UTC)},
		{"2024:09:03 14:22:05.123", "bad", time.Date(2024, 9, 3, 14, 22, 5, 0, local)},
		{"2024-09-03", "", time.Time{}},
	} {
		f, _, ok := read(map[string]string{"DateTimeOriginal": tc.date, "OffsetTimeOriginal": tc.offset}, local)
		if !ok || !f.At.Equal(tc.want) || f.Text != tc.date {
			t.Errorf("%q %q: got %v %q", tc.date, tc.offset, f.At, f.Text)
		}
	}
}

func TestXMPValues(t *testing.T) {
	head := `<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"><rdf:Description xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:p="urn:p">`
	for _, tc := range []struct{ body, want string }{
		{`<dc:title><rdf:Alt><rdf:li xml:lang="de">Mantel</rdf:li><rdf:li xml:lang="en">Coat</rdf:li></rdf:Alt></dc:title>`, "dc:title=Mantel"},
		{`<dc:creator><rdf:Seq><rdf:li>A</rdf:li><rdf:li>B</rdf:li></rdf:Seq></dc:creator>`, "dc:creator=A, B"},
		{`<p:Plain> text </p:Plain>`, "p:Plain=text"},
		{`<p:Struct><rdf:Description p:x="1"/></p:Struct>`, ""},
		{`<p:Cut>half of a val`, "p:Cut=half of a val"},
	} {
		var got []string
		for _, p := range xmpProps(head + tc.body) {
			got = append(got, p.name+"="+joinValues(p.values))
		}
		if strings.Join(got, ";") != tc.want {
			t.Errorf("%s: got %v", tc.body, got)
		}
	}
}

func TestIPTCStopsWhereTheBlockIsCut(t *testing.T) {
	full := iptcBlock(iptcSet{80, "A"}, iptcSet{80, "B"}, iptcSet{105, "Headline"}, iptcSet{200, "x"})
	r := readIPTC(full)
	want := []Field{{Code: Creator, Origin: FromIPTC, Name: "By-line", Text: "A, B", Names: []string{"A", "B"}}}
	if !reflect.DeepEqual(r.fields, want) || len(r.other) != 2 || r.other[1].Name != "2:200" {
		t.Errorf("fields %+v, other %+v", r.fields, r.other)
	}
	raw, _ := base64.StdEncoding.DecodeString(full)
	cut := base64.StdEncoding.EncodeToString(raw[:len(raw)-1])
	if sets := iptcSets(cut); len(sets) != 3 {
		t.Errorf("a cut block: %+v", sets)
	}
	latin := base64.StdEncoding.EncodeToString([]byte{0x1C, 2, 80, 0, 3, 'J', 0xE1, 'n'})
	if sets := iptcSets(latin); len(sets) != 1 || sets[0].value != "Ján" {
		t.Errorf("Latin-1: %+v", sets)
	}
}

func codes(parts []Part) []string {
	var out []string
	for _, p := range parts {
		out = append(out, p.Code)
	}
	return out
}

func fieldCodes(fields []Field) []string {
	var out []string
	for _, f := range fields {
		out = append(out, f.Code)
	}
	return out
}

func TestIPTCInsidePhotoshopResources(t *testing.T) {
	// As libvips hands on a JPEG's APP13: written by the test images of the
	// viewer check, a resource 0x03ED before the IPTC one.
	sets := []byte{0x1C, 2, 25, 0, 8}
	sets = append(sets, "portrait"...)
	sets = append(sets, 0x1C, 2, 90, 0, 3)
	sets = append(sets, "Ba."...)
	block := []byte("Photoshop 3.0\x00")
	block = append(block, "8BIM\x03\xED\x03abc\x00\x00\x00\x03xyz\x00"...)
	block = append(block, "8BIM\x04\x04\x00\x00"...)
	block = append(block, 0, 0, 0, byte(len(sets)))
	block = append(block, sets...)
	r := readIPTC(base64.StdEncoding.EncodeToString(block))
	if !reflect.DeepEqual(r.keywords, []string{"portrait"}) || len(r.other) != 1 || r.other[0].Text != "Ba." {
		t.Errorf("keywords %v, other %+v", r.keywords, r.other)
	}
	probed := "UGhvdG9zaG9wIDMuMAA4QklNBAQAAAAAAC0cAhkACHBvcnRyYWl0HAIZAAxzdHVkaW8gbGlnaHQcAloACkJyYXRpc2xhdmEA"
	if r := readIPTC(probed); !reflect.DeepEqual(r.keywords, []string{"portrait", "studio light"}) {
		t.Errorf("the probe's block: %v %+v", r.keywords, r.other)
	}
}

// A file that carries nothing gives empty lists, never nil ones, so the UI
// reads [] and not null.
func TestNothingReadGivesEmptyLists(t *testing.T) {
	m := Read(nil, time.UTC)
	if m.Parts == nil || m.Keywords == nil || m.Other == nil {
		t.Errorf("Read(nil) = %#v, want empty lists", m)
	}
}
