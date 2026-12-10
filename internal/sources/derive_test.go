package sources

import (
	"encoding/json"
	"math"
	"testing"

	c "reflib/internal/contracts"
)

const md5 = "0123456789abcdef0123456789abcdef"

// claimOf is the claim a producer made in a read, and whether there is one.
func claimOf(t *testing.T, r c.SourceRead, producer string) (c.SourceClaim, bool) {
	t.Helper()
	for _, e := range r.Evidence {
		if e.Producer == producer && e.Kind == c.EvidenceSource {
			var cl c.SourceClaim
			if err := json.Unmarshal(e.Payload, &cl); err != nil {
				t.Fatal(err)
			}
			return cl, true
		}
	}
	return c.SourceClaim{}, false
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestDeriveOriginAndName(t *testing.T) {
	o := c.Origin{Zone: 3, ReferrerURL: "https://www.pixiv.net/artworks/5", HostURL: "https://i.pximg.net/img-original/5_p0.png"}
	r := Derive(Input{File: 1, Name: "5_p0.png", Origin: o, HasOrigin: true})
	if r.Site != "pixiv" || !near(r.Confidence, 1-0.1*0.2*0.3) || r.Version != Version() || !r.HasOrigin {
		t.Fatalf("read %+v", r)
	}
	if len(r.Sources) != 1 || r.Sources[0].PostURL != "https://www.pixiv.net/artworks/5" || r.Sources[0].MediaURL != o.HostURL {
		t.Errorf("sources %+v", r.Sources)
	}
	origin, _ := claimOf(t, r, c.ProducerOrigin)
	if origin.Site != "pixiv" || origin.Zone != 3 || origin.ReferrerURL != o.ReferrerURL || !near(origin.Confidence, 1-0.1*0.2) {
		t.Errorf("origin claim %+v", origin)
	}
	name, _ := claimOf(t, r, c.ProducerFilename)
	if name.Site != "pixiv" || !near(name.Confidence, 0.7) {
		t.Errorf("name claim %+v", name)
	}
}

func TestDeriveOriginOffTheList(t *testing.T) {
	o := c.Origin{Zone: 3, HostURL: "https://example.test/a.png"}
	r := Derive(Input{File: 1, Name: "a.png", Origin: o, HasOrigin: true})
	cl, ok := claimOf(t, r, c.ProducerOrigin)
	if r.Site != "" || len(r.Sources) != 0 || !ok || cl.Site != "" || cl.HostURL != o.HostURL || cl.Confidence != 0 {
		t.Errorf("read %+v, claim %+v", r, cl)
	}
	if r := Derive(Input{File: 1, Name: "a.png"}); r.Site != "" || len(r.Evidence) != 0 || r.HasOrigin {
		t.Errorf("nothing known: %+v", r)
	}
}

// The file's own MD5 confirms a name that is its hash and weakens one that is not.
func TestDeriveWeighsTheMD5(t *testing.T) {
	name := "__miku_drawn_by_painter__" + md5 + ".png"
	unknown := Derive(Input{File: 1, Name: name})
	same := Derive(Input{File: 1, Name: name, MD5: md5})
	other := Derive(Input{File: 1, Name: name, MD5: "ffffffffffffffffffffffffffffffff"})
	if unknown.Site != "danbooru" || !near(unknown.Confidence, 0.7) {
		t.Errorf("not known: %+v", unknown)
	}
	if !near(same.Confidence, 0.95) || !near(other.Confidence, 0.35) {
		t.Errorf("same %v, other %v", same.Confidence, other.Confidence)
	}
	if same.Sources[0].Author != "painter" || same.Sources[0].PostURL != "https://danbooru.donmai.us/posts?md5="+md5 {
		t.Errorf("source %+v", same.Sources[0])
	}
	if cl, _ := claimOf(t, same, c.ProducerFilename); cl.MD5 != md5 {
		t.Errorf("claim %+v", cl)
	}
}

func TestDeriveSidecars(t *testing.T) {
	side := []Sidecar{
		{Format: FormatText, Tags: tags("", "sky")},
		{Format: FormatJSON, Site: "ArtStation", Artist: "someone", PostURL: "https://www.artstation.com/artwork/x", Tags: tags("", "cloud")},
	}
	r := Derive(Input{File: 1, Name: "x.jpg", Sidecars: side})
	if r.Site != "artstation" || !near(r.Confidence, weightSidecar) || len(r.Sources) != 1 || r.Sources[0].Author != "someone" {
		t.Fatalf("read %+v", r)
	}
	raw := 0
	for _, e := range r.Evidence {
		if e.Kind == c.EvidenceRawTags && e.Producer == c.ProducerSidecar {
			raw++
		}
	}
	if raw != 2 || len(r.Evidence) != 3 {
		t.Errorf("evidence %+v", r.Evidence)
	}
	// A sidecar's site from its post address; a recorded origin wins a tie-free contest.
	r = Derive(Input{
		File: 1, Name: "x.jpg", Origin: c.Origin{ReferrerURL: "https://x.com/a/status/1"}, HasOrigin: true,
		Sidecars: []Sidecar{{Format: FormatYAML, PostURL: "https://www.pinterest.com/pin/1/"}},
	})
	if r.Site != "twitter" || len(r.Sources) != 1 || r.Sources[0].PostURL != "https://x.com/a/status/1" {
		t.Errorf("read %+v", r)
	}
	if cl, _ := claimOf(t, r, c.ProducerSidecar); cl.Site != "pinterest" {
		t.Errorf("sidecar claim %+v", cl)
	}
}

// A recorded tweet page gives the post and the artist.
func TestDeriveTweetPage(t *testing.T) {
	r := Derive(Input{File: 1, Name: "G1a.jpg", HasOrigin: true, Origin: c.Origin{ReferrerURL: "https://twitter.com/Painter/status/42/photo/1", HostURL: "https://pbs.twimg.com/media/G1a.jpg"}})
	if r.Site != "twitter" || len(r.Sources) != 1 || r.Sources[0].PostURL != "https://x.com/Painter/status/42" || r.Sources[0].Author != "Painter" {
		t.Errorf("read %+v", r)
	}
	if cl, _ := claimOf(t, r, c.ProducerOrigin); cl.PostURL != "https://x.com/Painter/status/42" || cl.Artist != "Painter" {
		t.Errorf("origin claim %+v", cl)
	}
}

// TestDeriveExtensionClaims: an extension's kept claims settle a site and
// a post, at most at their cap; the read writes no evidence of them, so a
// read again leaves the extension's own row as it is (SaveSourceRead
// replaces only c.SourceProducers').
func TestDeriveExtensionClaims(t *testing.T) {
	extra := Extra{Model: ExtraModel("lookup", "1.0.0"), Claims: []c.SourceClaim{
		{
			Site: "pixiv", PostURL: "https://www.pixiv.net/artworks/9", Artist: "ink", Confidence: 0.99,
			Names: []c.RawTag{{Text: "ink", Kind: c.TagArtist, KindSource: c.KindStated, Score: 0.99}},
		},
	}}
	r := Derive(Input{File: 1, Name: "a.png", Extra: []Extra{extra}})
	if r.Site != "pixiv" || !near(r.Confidence, c.ExtensionCapDefault) {
		t.Fatalf("read %+v", r)
	}
	if len(r.Sources) != 1 || r.Sources[0].PostURL != "https://www.pixiv.net/artworks/9" || r.Sources[0].Author != "ink" {
		t.Errorf("sources %+v", r.Sources)
	}
	if _, ok := claimOf(t, r, c.ProducerExtension); ok || len(r.Evidence) != 0 {
		t.Errorf("a read wrote the extension's evidence: %+v", r.Evidence)
	}
	if again := Derive(Input{File: 1, Name: "a.png", Extra: []Extra{extra}}); again.Site != r.Site || !near(again.Confidence, r.Confidence) {
		t.Errorf("read again %+v", again)
	}
}

// TestDeriveExtensionLosesToASidecar: a sidecar's 0.8 beats an
// extension's claim at the default cap; raised, it may count to 0.9.
func TestDeriveExtensionLosesToASidecar(t *testing.T) {
	extra := Extra{Model: "lookup@1", Claims: []c.SourceClaim{{Site: "danbooru", Confidence: 1}}}
	side := Sidecar{Format: FormatJSON, PostURL: "https://www.pixiv.net/artworks/9"}
	if r := Derive(Input{File: 1, Name: "a.png", Sidecars: []Sidecar{side}, Extra: []Extra{extra}}); r.Site != "pixiv" {
		t.Errorf("default cap: site %q", r.Site)
	}
	extra.Cap = 1
	if r := Derive(Input{File: 1, Name: "a.png", Sidecars: []Sidecar{side}, Extra: []Extra{extra}}); r.Site != "danbooru" || !near(r.Confidence, c.ExtensionCapMost) {
		t.Errorf("raised cap: site %q at %v", r.Site, r.Confidence)
	}
}

func TestExtraEvidenceFoldsTheClaims(t *testing.T) {
	extra := Extra{Model: "lookup@1", Claims: []c.SourceClaim{
		{Site: "danbooru", Confidence: 0.4, Names: []c.RawTag{{Text: "b", Kind: c.TagCharacter}}},
		{Site: "pixiv", Confidence: 0.95, Names: []c.RawTag{{Text: "a", Kind: c.TagArtist}}},
	}}
	ev, ok := ExtraEvidence(7, extra)
	var cl c.SourceClaim
	if !ok || ev.Producer != c.ProducerExtension || ev.Model != "lookup@1" || json.Unmarshal(ev.Payload, &cl) != nil {
		t.Fatalf("evidence %+v", ev)
	}
	if cl.Site != "pixiv" || !near(cl.Confidence, c.ExtensionCapDefault) || len(cl.Names) != 2 || cl.Names[1].Score != 0.4 {
		t.Errorf("folded %+v", cl)
	}
	if _, ok := ExtraEvidence(7, Extra{Model: "lookup@1"}); ok {
		t.Error("no claim made a row")
	}
	if v := VersionWith([]string{"b@1", "a@2"}); v != Version()+"+a@2,b@1" || VersionWith(nil) != Version() {
		t.Errorf("version %q", v)
	}
}
