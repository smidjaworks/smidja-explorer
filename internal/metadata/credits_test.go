package metadata

import (
	"slices"
	"testing"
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
