package sources

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// mediaSource is a sample of smidja downloader's media-source.v1 (ADR
// 0084), with its version left to the test.
func mediaSource(version string) string {
	return `{"format":"smidja-media-source",` + version + `"site":"pixiv","postUrl":"https://www.pixiv.net/artworks/9",
		"postId":"9","author":{"username":"painter","displayName":"Painter P.","url":"https://www.pixiv.net/users/1"},
		"title":"Sea","tags":[{"name":"海","translation":"sea","kind":"general"},{"name":"painter","kind":"artist"},
		{"name":"miku","kind":"character"},{"name":"vocaloid","kind":"copyright"},{"name":"wave"},{"name":"odd","kind":"meta"},
		{"name":"seven","kind":7}],"media":{"index":0,"url":"https://i.pximg.net/9_p0.png"},
		"savedAt":1700000000000,"savedBy":{"name":"smidja downloader","version":"1.0.0"}}`
}

// kinded is a tag of a namespace, with the kind it states, and its pair.
func kinded(ns, text, pair string) c.RawTag {
	t := tags(ns, text)[0]
	t.Pair = pair
	return t
}

func TestAMediaSourceIsReadWithItsKinds(t *testing.T) {
	got := Parse(FormatJSON, mediaSource(`"version":1,`))
	want := Sidecar{
		Format: FormatJSON, Site: "pixiv", PostURL: "https://www.pixiv.net/artworks/9", Artist: "painter",
		Names: []c.RawTag{artist("painter")},
		Tags: []c.RawTag{
			kinded("general", "海", "sea"), kinded("general", "sea", "海"), kinded("artist", "painter", ""),
			kinded("character", "miku", ""), kinded("copyright", "vocaloid", ""),
			kinded("", "wave", ""), kinded("", "odd", ""), kinded("", "seven", ""),
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	if got.Tags[4].Kind != c.TagSeries || got.Tags[0].KindSource != c.KindStated {
		t.Errorf("copyright is a series, stated: %+v", got.Tags[4])
	}
}

// A media source of a version the app does not know gives nothing, not
// even its well-known keys, and says its version as written.
func TestAMediaSourceOfAnotherVersionIsRefused(t *testing.T) {
	for version, refused := range map[string]string{
		`"version":2,`: "2", `"version":0,`: "0", `"version":-1,`: "-1", `"version":1.5,`: "1.5",
		`"version":"1",`: `"1"`, ``: "missing", `"version":null,`: "null",
	} {
		got := Parse(FormatJSON, mediaSource(version))
		if !got.Empty() || got.Refused != refused || got.Tags != nil || got.Names != nil {
			t.Errorf("%s: %+v, want refused %s", version, got, refused)
		}
	}
	if got := Parse(FormatJSON, mediaSource(`"version":1.0,`)); got.Refused != "" || got.Empty() {
		t.Errorf("1.0 is the number 1: %+v", got)
	}
}

// Only a media source states its tags' kinds; any other JSON is read as
// before, and a format of another spelling is any other JSON.
func TestOtherJSONStatesNoKinds(t *testing.T) {
	for _, text := range []string{
		`{"category":"pixiv","tags":[{"name":"miku","kind":"character"}]}`,
		`{"format":"Smidja-Media-Source","version":2,"tags":[{"name":"miku","kind":"character"}]}`,
	} {
		got := Parse(FormatJSON, text)
		if got.Refused != "" || !reflect.DeepEqual(got.Tags, tags("", "miku")) {
			t.Errorf("%s: %+v", text, got)
		}
	}
}

// A tag a media source states general is not guessed as its artist; one
// with no kind still is, and the author's username is the artist's account.
func TestAStatedGeneralTagIsNoArtistGuess(t *testing.T) {
	s := Parse(FormatJSON, `{"format":"smidja-media-source","version":1,"site":"example.test","postUrl":"https://example.test/p/1",
		"author":{"username":"painter"},"tags":[{"name":"painter","kind":"general"}]}`)
	r := Derive(Input{File: 1, Name: "a.png", Sidecars: []Sidecar{s}})
	cl, _ := claimOf(t, r, c.ProducerSidecar)
	if len(cl.Names) != 1 || cl.Names[0].Text != "painter" || cl.Names[0].Kind != c.TagArtist || cl.Artist != "painter" {
		t.Fatalf("names %+v", cl.Names)
	}
	if got := rawTags(t, r); len(got) != 1 || got[0].Kind != c.TagGeneral || got[0].Rule != "" {
		t.Errorf("stated general: %+v", got)
	}
	s.Tags = tags("", "painter")
	if got := rawTags(t, Derive(Input{File: 1, Name: "a.png", Sidecars: []Sidecar{s}})); got[0].Rule != c.RuleSameFileArtist {
		t.Errorf("no kind: %+v", got)
	}
}

// rawTags are the sidecar's tags a read keeps.
func rawTags(t *testing.T, r c.SourceRead) []c.RawTag {
	t.Helper()
	for _, e := range r.Evidence {
		if e.Kind == c.EvidenceRawTags {
			var out []c.RawTag
			testkit.Must(t, json.Unmarshal(e.Payload, &out))
			return out
		}
	}
	return nil
}

// The image's whole name is looked for before its name without its
// ending; a refused media source is still its format's one file, and is
// logged once a pass for each version.
func TestTheWholeNameComesFirst(t *testing.T) {
	ctx := c.WithActor(context.Background(), c.Actor{By: "test", Action: "a1-1"})
	dir := t.TempDir()
	put := func(name, body string) {
		testkit.Must(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600))
	}
	put("sea.jpg", "x")
	put("sea.json", `{"tags":["stray"]}`)
	put("sea.jpg.json", `{"tags":["mine"]}`)
	put("sea.txt", "stem")
	p := Reader{Files: platformtest.NewFake()}.NewPass()
	got := p.Sidecars(ctx, filepath.Join(dir, "sea.jpg"))
	if len(got) != 2 || got[0].Name != "sea.txt" || got[1].Name != "sea.jpg.json" || got[1].Tags[0].Text != "mine" {
		t.Fatalf("sidecars %+v", got)
	}
	put("sea.jpg.json", mediaSource(`"version":2,`))
	put("wave.jpg", "x")
	put("wave.jpg.json", mediaSource(`"version":2,`))
	put("foam.jpg", "x")
	put("foam.jpg.json", mediaSource(`"version":3,`))
	p = Reader{Files: platformtest.NewFake()}.NewPass() // a pass lists a folder once
	for _, name := range []string{"sea.jpg", "wave.jpg", "foam.jpg"} {
		for _, s := range p.Sidecars(ctx, filepath.Join(dir, name)) {
			if s.Format == FormatJSON {
				t.Errorf("%s: a refused file or the stem's read: %+v", name, s)
			}
		}
	}
	if want := map[string]bool{"2": true, "3": true}; !reflect.DeepEqual(p.refused, want) {
		t.Errorf("logged %v", p.refused)
	}
}
