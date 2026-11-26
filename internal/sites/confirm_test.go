package sites

import (
	"testing"

	"reflib/internal/contracts"
)

func TestVersionIsTheListsHash(t *testing.T) {
	if len(Version()) != 16 || Version() != version {
		t.Errorf("version %q", Version())
	}
}

func TestWithFileMD5(t *testing.T) {
	md5 := "0123456789abcdef0123456789abcdef"
	bare := Match(contracts.Origin{}, md5+".jpg")
	if r := bare.WithFileMD5(""); r != bare {
		t.Errorf("an unknown MD5 changed %+v", r)
	}
	if r := bare.WithFileMD5("0123456789ABCDEF0123456789ABCDEF"); !near(r.Confidence, 0.95) || !near(r.NameConfidence, 0.95) {
		t.Errorf("the same MD5: %+v", r)
	}
	if r := bare.WithFileMD5("ffffffffffffffffffffffffffffffff"); !near(r.Confidence, 0.15) {
		t.Errorf("another MD5: %+v", r)
	}
	withHost := Match(contracts.Origin{HostURL: "https://cdn.donmai.us/original/" + md5 + ".jpg"}, md5+".jpg")
	if r := withHost.WithFileMD5("ffffffffffffffffffffffffffffffff"); !near(r.Confidence, 1-0.2*0.85) || !near(r.OriginConfidence, 0.8) {
		t.Errorf("another MD5 with a host: %+v", r)
	}
	pixiv := Match(contracts.Origin{}, "1_p0.png")
	if r := pixiv.WithFileMD5(md5); r != pixiv {
		t.Errorf("a name without an MD5 changed: %+v", r)
	}
}

func TestLookup(t *testing.T) {
	for text, want := range map[string]string{
		"pixiv": "pixiv", "Twitter/X": "twitter", " DANBOORU ": "danbooru", "https://www.artstation.com/artwork/1": "artstation",
		"x.com": "twitter", "": "", "example.test": "", "nobody": "",
	} {
		s, ok := Lookup(text)
		if s.ID != want || ok != (want != "") {
			t.Errorf("%q: got %q %v", text, s.ID, ok)
		}
	}
	if OnSite("https://i.pximg.net/a.png") != "pixiv" || OnSite("https://example.test/") != "" {
		t.Error("OnSite")
	}
	if !near(Combine(0.5, 0.5), 0.75) || Combine() != 0 {
		t.Error("Combine")
	}
}

func near(a, b float64) bool { return roundTo(a) == roundTo(b) }
