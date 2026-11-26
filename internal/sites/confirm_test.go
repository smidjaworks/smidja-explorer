package sites

import (
	"encoding/json"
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

// Every page test address in sites.json, recorded as the referrer, comes
// out as its site, post and artist.
func TestListPageTests(t *testing.T) {
	var f listFile
	if err := json.Unmarshal(listJSON, &f); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, s := range f.Sites {
		for _, p := range s.Pages {
			for _, tn := range p.Tests {
				count++
				r := Match(contracts.Origin{ReferrerURL: tn.Name}, "picture.png")
				if r.Site != s.ID || r.PostURL != tn.Post || r.Artist != tn.Artist {
					t.Errorf("%s: got %+v, want site %s post %s artist %q", tn.Name, r, s.ID, tn.Post, tn.Artist)
				}
			}
		}
	}
	if count == 0 {
		t.Fatal("no page tests")
	}
}

func TestCountryDomainsAndShortLinks(t *testing.T) {
	for host, want := range map[string]string{
		"www.pinterest.de": "pinterest", "pinterest.fr": "pinterest", "www.pinterest.co.uk": "pinterest",
		"pinterest.com.au": "pinterest", "jp.pinterest.jp": "pinterest", "pin.it": "pinterest", "i.pinimg.com": "pinterest",
		"t.co": "twitter", "pinterest.evil.de": "", "notpinterest.de": "", "pinterest.de.evil.test": "", "pinterest.info": "",
		"pinterest.c0": "", "xt.co": "",
	} {
		if got := OnSite("https://" + host + "/x"); got != want {
			t.Errorf("%s: got %q, want %q", host, got, want)
		}
	}
	// A t.co link says Twitter/X and no post.
	if r := Match(contracts.Origin{ReferrerURL: "https://t.co/AbCdEf123"}, "a.jpg"); r.Site != "twitter" || r.PostURL != "" || r.Artist != "" {
		t.Errorf("t.co: %+v", r)
	}
	// The page of a referrer that is not on the chosen site gives nothing.
	if r := Match(contracts.Origin{HostURL: "https://pbs.twimg.com/media/a.jpg", ReferrerURL: "https://example.test/u/status/1"}, "a.jpg"); r.PostURL != "" {
		t.Errorf("a page off the site: %+v", r)
	}
}

func TestBrokenHosts(t *testing.T) {
	for _, h := range []string{"a.b.*", "*.a.test", "a*", "*"} {
		if checkHosts([]string{h}) == nil {
			t.Errorf("%q passed", h)
		}
	}
	if err := checkHosts([]string{"pinterest.*", "pin.it"}); err != nil {
		t.Error(err)
	}
}
