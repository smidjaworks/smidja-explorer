package sites

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"reflib/internal/contracts"
)

// Every test name in sites.json comes out as its site, post, artist and
// tag, from the name alone.
func TestListTestNames(t *testing.T) {
	var f listFile
	if err := json.Unmarshal(listJSON, &f); err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, s := range f.Sites {
		for _, p := range s.Patterns {
			for _, tn := range p.Tests {
				count++
				r := Match(contracts.Origin{}, tn.Name)
				if r.Site != s.ID || r.PostURL != tn.Post || r.Artist != tn.Artist || r.Tag != tn.Tag || r.From != FromName {
					t.Errorf("%s: got %+v, want site %s post %s artist %q tag %q", tn.Name, r, s.ID, tn.Post, tn.Artist, tn.Tag)
				}
			}
		}
	}
	if count == 0 {
		t.Fatal("no test names")
	}
}

func TestEverySiteAndHost(t *testing.T) {
	for _, s := range All() {
		for _, h := range s.Hosts {
			h = strings.Replace(h, ".*", ".co.uk", 1) // a country domain
			for _, host := range []string{h, "sub." + h, strings.ToUpper(h)} {
				r := Match(contracts.Origin{HostURL: "https://" + host + "/a/b.png"}, "junk.png")
				if r.Site != s.ID || r.From != FromHost || r.MediaURL == "" {
					t.Errorf("host %s: got %+v, want %s", host, r, s.ID)
				}
			}
		}
	}
	if len(All()) != 11 {
		t.Errorf("%d sites", len(All()))
	}
}

func TestLookAlikeAndJunk(t *testing.T) {
	origins := []string{
		"https://notpixiv.net/a.png", "https://pixiv.net.evil.test/a.png", "https://x.company.test/",
		"https://xx.com/", "https://evilpinimg.com/a.jpg", "about:internet", "", "not a url", "pixiv.net/artworks/1",
		"https://danbooru.donmai.us.example.test/", "https://notzerochan.net/", "https://fanbox.cc.evil.test/", "https://xredd.it/",
		"https://reddit.company.test/", "https://civitai.co/",
	}
	for _, u := range origins {
		if r := Match(contracts.Origin{HostURL: u, ReferrerURL: u}, "picture.png"); r.Site != "" {
			t.Errorf("origin %q: got %+v", u, r)
		}
	}
	names := []string{
		"", ".png", "picture.png", "IMG_20240101_123456.jpg", "123456789.png", "123456789_p.png", "p0_123.png",
		"0123456789abcdef0123456789abcde.png", "0123456789abcdef0123456789abcdefa.png", "0123456789abcdeg0123456789abcdef.png",
		"__no_hash__.png", "title_by_artist.png", "title_by_art_ist_d1.png", "title_by_artist_d.png",
		"title_by_artist_dzzzzzzzzzzzzz.png", ".full.123.png", "Yae.Miko.full.png", "Yae.Miko.full.12a.png",
		"Yae.Miko.sample.123.png", "Yae.Miko.full.12345678901.png",
	}
	for _, n := range names {
		if r := Match(contracts.Origin{}, n); r.Site != "" {
			t.Errorf("name %q: got %+v", n, r)
		}
	}
}

func TestMatch(t *testing.T) {
	pixivPost := "https://www.pixiv.net/artworks/123456789"
	md5 := "0123456789abcdef0123456789abcdef"
	tests := []struct {
		name   string
		origin contracts.Origin
		file   string
		want   Result
	}{
		{
			"referrer, host and name agree",
			contracts.Origin{Zone: 3, ReferrerURL: "https://www.pixiv.net/", HostURL: "https://i.pximg.net/img-original/123456789_p0.png"},
			"123456789_p0.png",
			Result{Site: "pixiv", PostURL: pixivPost, Page: "0", MediaURL: "https://i.pximg.net/img-original/123456789_p0.png", From: FromReferrer | FromHost | FromName, Confidence: 1 - 0.1*0.2*0.3},
		},
		{
			"a recorded origin beats the name",
			contracts.Origin{ReferrerURL: "https://x.com/someone/status/1"},
			"123456789_p0.png",
			Result{Site: "twitter", PostURL: "https://x.com/someone/status/1", Artist: "someone", From: FromReferrer, Confidence: 0.9},
		},
		{
			"the referrer beats the host",
			contracts.Origin{ReferrerURL: "https://www.pinterest.com/pin/1/", HostURL: "https://pbs.twimg.com/media/a.jpg"},
			"a.jpg",
			Result{Site: "pinterest", PostURL: "https://www.pinterest.com/pin/1/", From: FromReferrer, Confidence: 0.9},
		},
		{
			"an unknown referrer leaves the host",
			contracts.Origin{ReferrerURL: "https://www.google.com/", HostURL: "https://cdn.donmai.us/original/01/23/" + md5 + ".jpg"},
			md5 + ".jpg",
			Result{Site: "danbooru", PostURL: "https://danbooru.donmai.us/posts?md5=" + md5, MD5: md5, MediaURL: "https://cdn.donmai.us/original/01/23/" + md5 + ".jpg", From: FromHost | FromName, Confidence: 1 - 0.2*0.7},
		},
		{
			"a bare MD5 name alone is weak",
			contracts.Origin{},
			strings.ToUpper(md5) + ".JPG",
			Result{Site: "danbooru", PostURL: "https://danbooru.donmai.us/posts?md5=" + md5, MD5: md5, From: FromName, Confidence: 0.3},
		},
		{
			"a copy suffix and a folder are cut",
			contracts.Origin{},
			`C:\Downloads\art\123456789_p0 (1).png`,
			Result{Site: "pixiv", PostURL: pixivPost, Page: "0", From: FromName, Confidence: 0.7},
		},
		{
			"a DeviantArt name with its CDN",
			contracts.Origin{HostURL: "https://images-wixmp-abc.wixmp.com/f/x/evening_light_by_some_artist_d9ab0f8-fullview.jpg"},
			"Evening_Light_by_Some-Artist_d9ab0f8-fullview.jpg",
			Result{Site: "deviantart", PostURL: "https://www.deviantart.com/Some-Artist/art/561505508", Artist: "Some-Artist", MediaURL: "https://images-wixmp-abc.wixmp.com/f/x/evening_light_by_some_artist_d9ab0f8-fullview.jpg", From: FromHost | FromName, Confidence: 1 - 0.2*0.3},
		},
		{
			"a Zerochan name gives the post and its one tag, dots as spaces",
			contracts.Origin{Zone: 3, ReferrerURL: "https://www.zerochan.net/", HostURL: "https://static.zerochan.net/Jean.%28Genshin.Impact%29.full.1234567.png"},
			"Jean.(Genshin.Impact).full.1234567.png",
			Result{Site: "zerochan", PostURL: "https://www.zerochan.net/1234567", Tag: "Jean (Genshin Impact)", MediaURL: "https://static.zerochan.net/Jean.%28Genshin.Impact%29.full.1234567.png", From: FromReferrer | FromHost | FromName, Confidence: 1 - 0.1*0.2*0.3},
		},
		{
			"a FANBOX download names the site only: a post's address needs its creator",
			contracts.Origin{ReferrerURL: "https://www.fanbox.cc/", HostURL: "https://downloads.fanbox.cc/images/post/1234567/AbCdEf123.jpeg"},
			"AbCdEf123.jpeg",
			Result{Site: "fanbox", MediaURL: "https://downloads.fanbox.cc/images/post/1234567/AbCdEf123.jpeg", From: FromReferrer | FromHost, Confidence: 1 - 0.1*0.2},
		},
		{
			"a Reddit preview names the site only",
			contracts.Origin{ReferrerURL: "https://www.reddit.com/", HostURL: "https://preview.redd.it/abcdef123456.png?width=640"},
			"abcdef123456.png",
			Result{Site: "reddit", MediaURL: "https://preview.redd.it/abcdef123456.png?width=640", From: FromReferrer | FromHost, Confidence: 1 - 0.1*0.2},
		},
		{
			"a Civitai image names the site only",
			contracts.Origin{ReferrerURL: "https://civitai.com/", HostURL: "https://image.civitai.com/abcDEF/0a1b2c3d-0000/width=1024/12345678.jpeg"},
			"12345678.jpeg",
			Result{Site: "civitai", MediaURL: "https://image.civitai.com/abcDEF/0a1b2c3d-0000/width=1024/12345678.jpeg", From: FromReferrer | FromHost, Confidence: 1 - 0.1*0.2},
		},
		{"nothing", contracts.Origin{ReferrerURL: "https://example.test/"}, "photo.jpg", Result{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Match(tt.origin, tt.file)
			conf := got.Confidence
			got.Confidence, tt.want.Confidence = 0, roundTo(tt.want.Confidence)
			got.OriginConfidence, got.NameConfidence = 0, 0
			if got != (Result{Site: tt.want.Site, PostURL: tt.want.PostURL, Artist: tt.want.Artist, Tag: tt.want.Tag, MediaURL: tt.want.MediaURL, MD5: tt.want.MD5, Page: tt.want.Page, From: tt.want.From}) || roundTo(conf) != tt.want.Confidence {
				t.Errorf("got %+v (confidence %v), want %+v", got, conf, tt.want)
			}
		})
	}
}

func roundTo(f float64) float64 { return math.Round(f*1e9) / 1e9 }

func TestFind(t *testing.T) {
	if s, ok := Find("35photo"); !ok || s.Name != "35photo" || s.Hosts[0] != "35photo.pro" {
		t.Errorf("got %+v %v", s, ok)
	}
	if _, ok := Find("nope"); ok {
		t.Error("found an unknown site")
	}
}

func TestParseRejectsBrokenLists(t *testing.T) {
	broken := map[string]string{
		"not json":       `{`,
		"no id":          `{"sites":[{"name":"A","hosts":["a.test"]}]}`,
		"twice":          `{"sites":[{"id":"a","name":"A","hosts":["a.test"]},{"id":"a","name":"A","hosts":["b.test"]}]}`,
		"no hosts":       `{"sites":[{"id":"a","name":"A"}]}`,
		"host with url":  `{"sites":[{"id":"a","name":"A","hosts":["https://a.test"]}]}`,
		"upper host":     `{"sites":[{"id":"a","name":"A","hosts":["A.test"]}]}`,
		"bad regex":      `{"sites":[{"id":"a","name":"A","hosts":["a.test"],"patterns":[{"name":"(","post":"x","weight":0.5,"tests":[{"name":"x"}]}]}]}`,
		"no tests":       `{"sites":[{"id":"a","name":"A","hosts":["a.test"],"patterns":[{"name":"^(?P<id>1)$","post":"x/{id}","weight":0.5}]}]}`,
		"bad weight":     `{"sites":[{"id":"a","name":"A","hosts":["a.test"],"patterns":[{"name":"^(?P<id>1)$","post":"x/{id}","weight":2,"tests":[{"name":"1"}]}]}]}`,
		"unknown group":  `{"sites":[{"id":"a","name":"A","hosts":["a.test"],"patterns":[{"name":"^(?P<id>1)$","post":"x/{md5}","weight":0.5,"tests":[{"name":"1"}]}]}]}`,
		"no account":     `{"sites":[{"id":"a","name":"A","hosts":["a.test"]}]}`,
		"unknown role":   `{"sites":[{"id":"a","name":"A","hosts":["a.test"],"account":{"role":"uploader"}}]}`,
		"bad trust":      `{"sites":[{"id":"a","name":"A","hosts":["a.test"],"account":{"role":"artist","trust":1.5}}]}`,
		"unknown decode": `{"sites":[{"id":"a","name":"A","hosts":["a.test"],"patterns":[{"name":"^(?P<id>1)$","post":"x/{id}","decode":{"id":"hex"},"weight":0.5,"tests":[{"name":"1"}]}]}]}`,
	}
	for name, data := range broken {
		if _, err := parse([]byte(data)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// Every site says what its accounts are (ADR 0049 §5): the artist where the
// account made the post, none where it is whoever posted; Twitter/X's is
// capped at 0.7.
func TestAccountRoles(t *testing.T) {
	want := map[string]Account{
		"pixiv": {Role: contracts.TagArtist}, "twitter": {Role: contracts.TagArtist, Trust: 0.7},
		"danbooru": {Role: contracts.TagArtist}, "artstation": {Role: contracts.TagArtist},
		"deviantart": {Role: contracts.TagArtist}, "pinterest": {}, "35photo": {Role: contracts.TagArtist},
		"zerochan": {}, "fanbox": {Role: contracts.TagArtist}, "reddit": {}, "civitai": {},
	}
	for _, s := range All() {
		if got, ok := want[s.ID]; !ok || s.Account != got || AccountOf(s.ID) != got {
			t.Errorf("%s: account %+v, want %+v", s.ID, s.Account, got)
		}
	}
	if (AccountOf("nope") != Account{}) {
		t.Error("an unknown site has an account role")
	}
	if _, err := parse([]byte(`{"sites":[{"id":"a","name":"A","hosts":["a.test"],"account":{"role":"person"}}]}`)); err != nil {
		t.Errorf("a person role: %v", err)
	}
}
