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
