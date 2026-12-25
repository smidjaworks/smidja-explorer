package metadata

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCreditsAreTheKeywordsAndTheCreators(t *testing.T) {
	keywords, creators := Credits(cameraSample())
	if want := []string{"portrait", "studio light", "Coat", "winter"}; !slices.Equal(keywords, want) {
		t.Errorf("keywords %q, want %q", keywords, want)
	}
	if want := []string{"M. Ilves"}; !slices.Equal(creators, want) {
		t.Errorf("creators %q, want %q", creators, want)
	}
	_, creators = Credits(map[string]string{"iptc.data": iptcBlock(iptcSet{80, "alpha"}, iptcSet{80, "beta"})})
	if want := []string{"alpha", "beta"}; !slices.Equal(creators, want) {
		t.Errorf("two creators %q, want %q", creators, want)
	}
	if k, cr := Credits(nil); len(k) != 0 || len(cr) != 0 {
		t.Errorf("nothing gave %q %q", k, cr)
	}
}

// A name keeps the comma in it, whatever source it is from, and the text
// shown joins the names as before.
func TestACreatorsNameIsNotCutAtItsComma(t *testing.T) {
	packet := `<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"><rdf:Description xmlns:dc="http://purl.org/dc/elements/1.1/">
<dc:creator><rdf:Seq><rdf:li>Studio Example, Inc.</rdf:li><rdf:li>Doe, Jane</rdf:li></rdf:Seq></dc:creator></rdf:Description></rdf:RDF>`
	two := []string{"Studio Example, Inc.", "Doe, Jane"}
	for _, tc := range []struct {
		origin string
		raw    map[string]string
		want   []string
	}{
		{FromXMP, map[string]string{"xmp.packet": packet}, two},
		{FromIPTC, map[string]string{"iptc.data": iptcBlock(iptcSet{80, two[0]}, iptcSet{80, two[1]})}, two},
		{FromEXIF, map[string]string{"exif.Artist": two[1]}, two[1:]},
	} {
		if _, creators := Credits(tc.raw); !slices.Equal(creators, tc.want) {
			t.Errorf("%s: creators %q, want %q", tc.origin, creators, tc.want)
		}
		if got := Read(tc.raw, time.UTC).Parts[0].Fields[0]; got.Text != strings.Join(tc.want, ", ") {
			t.Errorf("%s: shown as %q", tc.origin, got.Text)
		}
	}
}

func TestPersonsShown(t *testing.T) {
	packet := `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
<rdf:Description xmlns:Iptc4xmpExt="http://iptc.org/std/Iptc4xmpExt/2008-02-29/" xmlns:dc="http://purl.org/dc/elements/1.1/">
<Iptc4xmpExt:PersonInImage><rdf:Bag><rdf:li>Alice</rdf:li><rdf:li> Bea </rdf:li><rdf:li>Alice</rdf:li></rdf:Bag></Iptc4xmpExt:PersonInImage>
<dc:creator><rdf:Seq><rdf:li>Lens Person</rdf:li></rdf:Seq></dc:creator>
</rdf:Description></rdf:RDF></x:xmpmeta>`
	raw := map[string]string{"xmp.packet": packet}
	if got, want := PersonsShown(raw), []string{"Alice", "Bea"}; !slices.Equal(got, want) {
		t.Errorf("persons %q, want %q", got, want)
	}
	if _, creators := Credits(raw); !slices.Equal(creators, []string{"Lens Person"}) {
		t.Errorf("the photographer is still the creator: %q", creators)
	}
	if got := PersonsShown(cameraSample()); len(got) != 0 {
		t.Errorf("none shown: %q", got)
	}
}
