package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"reflib/internal/api"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// metadataGiven is what an extension is given of a file whose metadata is
// raw, checked by the schema's own given file.
func metadataGiven(t *testing.T, raw map[string]string) extensions.GivenFile {
	t.Helper()
	r, _, _ := photoRig(t)
	payload, err := json.Marshal(raw)
	must(t, err)
	file := r.files[0]
	must(t, r.lib.SetProbe(tctx, file, c.ProbeInfo{Width: 10, Height: 10, MD5: "x"}))
	must(t, r.lib.PutEvidence(tctx, []c.Evidence{{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: payload,
	}}))
	out := extensions.GivenFile{Ref: int64(file), Kind: "image", Size: 1}
	(&giving{k: r.core}).metadataOf(tctx, &out, c.File{ID: file})
	b, err := json.Marshal(out)
	must(t, err)
	if problems := extensions.Validate("givenFile", b); len(problems) > 0 {
		t.Errorf("the schema refuses it: %+v", problems)
	}
	return out
}

// A picture's long texts are cut to what the schema takes, at a character's
// end, so its call is not refused.
func TestLongMetadataIsCutToTheSchema(t *testing.T) {
	t.Parallel()
	raw := map[string]string{"png.parameters": strings.Repeat("ž", 30_000), "png." + strings.Repeat("k", 300): "v"}
	for i := range givenFields + 20 {
		raw[fmt.Sprintf("png.key%d", i)] = "v"
	}
	out := metadataGiven(t, raw)
	if len(out.Metadata) != 1 || len(out.Metadata[0].Fields) != givenFields {
		t.Fatalf("%d parts, want one of %d fields", len(out.Metadata), givenFields)
	}
	out = metadataGiven(t, map[string]string{"png.parameters": raw["png.parameters"], "png." + strings.Repeat("k", 300): "v"})
	if len(out.Metadata) != 1 || len(out.Metadata[0].Fields) != 2 {
		t.Fatalf("given %d parts, want one of the two texts", len(out.Metadata))
	}
	for _, f := range out.Metadata[0].Fields {
		cut := f.Value
		if f.Value == "v" {
			cut = f.Label
		}
		if !strings.HasSuffix(cut, "…") || !utf8.ValidString(cut) {
			t.Errorf("a long text of %d characters is not cut with an ellipsis", utf8.RuneCountInString(cut))
		}
	}
}

// The names of a place are given with its position; names alone are not a
// location, which the schema wants a position in.
func TestAPlaceIsGivenWithItsNames(t *testing.T) {
	t.Parallel()
	const names = `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">` +
		`<rdf:Description xmlns:photoshop="http://ns.adobe.com/photoshop/1.0/" photoshop:City="Sydney" photoshop:Country="Australia"/></rdf:RDF></x:xmpmeta>`
	raw := map[string]string{"xmp.packet": names}
	if out := metadataGiven(t, raw); out.Location != nil {
		t.Errorf("names alone are given as %+v", out.Location)
	}
	raw["exif.GPSLatitude"], raw["exif.GPSLatitudeRef"] = "33/1 51/1 2470/100", "S"
	raw["exif.GPSLongitude"], raw["exif.GPSLongitudeRef"] = "151/1 12/1 5436/100", "E"
	if out := metadataGiven(t, raw); out.Location == nil || out.Location.Place != "Sydney, Australia" || out.Location.Lat > -33.8 || out.Location.Lon < 151.2 {
		t.Errorf("the place %+v, want Sydney, Australia at -33.86, 151.22", out.Location)
	}
	if at := givenLocation(api.MetadataPlace{HasPosition: true}); at == nil || at.Place != "" {
		t.Errorf("a position without names is given as %+v", at)
	}
}

// A text is cut by characters and only past its limit.
func TestAGivenTextIsCutByCharacters(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{"": "", "žluť": "žluť", "žluťo": "žlu…"} {
		if got := cutGiven(text, 4); got != want {
			t.Errorf("%q in 4 characters is %q, want %q", text, got, want)
		}
	}
}

// An address too long is given without its query, else as its site, else
// not at all; never cut in the middle.
func TestAGivenAddressIsNeverCutInTheMiddle(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("x", 60)
	for address, want := range map[string]string{
		"":                                  "",
		"https://a.example/p?id=1":          "https://a.example/p?id=1",
		"https://a.example/p?id=" + long:    "https://a.example/p",
		"https://a.example/" + long:         "https://a.example/",
		"https://" + long + ".example/p":    "",
		"data:image/png;base64," + long:     "",
		"https://a.example/%2Fp?id=" + long: "https://a.example/%2Fp",
	} {
		if got := givenAddress(address, 40); got != want {
			t.Errorf("%q is given as %q, want %q", address, got, want)
		}
	}
	if o := givenOrigin("https://a.example/?"+strings.Repeat("x", 500), ""); o == nil || o.Host != "https://a.example/" {
		t.Errorf("a long host address is given as %+v", o)
	}
	if o := givenOrigin("data:"+strings.Repeat("x", 500), ""); o != nil {
		t.Errorf("an address that cannot be given makes %+v", o)
	}
}

// An MD5 is given as the schema has it, or not at all.
func TestAnMD5IsGivenOnlyWhenItIsOne(t *testing.T) {
	t.Parallel()
	const md5 = "0123456789abcdef0123456789abcdef"
	if got := givenMD5(md5); got != md5 {
		t.Errorf("%q is given as %q", md5, got)
	}
	for _, not := range []string{"", "x", strings.ToUpper(md5)} {
		if got := givenMD5(not); got != "" {
			t.Errorf("%q is given as %q", not, got)
		}
	}
}
