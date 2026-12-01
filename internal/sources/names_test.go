package sources

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// sidecarTags are the raw tags of a read's sidecars, as the evidence has them.
func sidecarTags(t *testing.T, r c.SourceRead) []c.RawTag {
	t.Helper()
	var out []c.RawTag
	for _, e := range r.Evidence {
		if e.Kind == c.EvidenceRawTags && e.Producer == c.ProducerSidecar {
			var tags []c.RawTag
			if err := json.Unmarshal(e.Payload, &tags); err != nil {
				t.Fatal(err)
			}
			out = append(out, tags...)
		}
	}
	return out
}

// readSidecar derives a read of a file with one sidecar.
func readSidecar(format, text string) c.SourceRead {
	return Derive(Input{File: 1, Name: "x.jpg", Sidecars: []Sidecar{Parse(format, text)}})
}

// The old misreading: a booru's uploader or owner is no artist.
func TestUploaderAndOwnerAreNotTheArtist(t *testing.T) {
	s := Parse(FormatJSON, `{"uploader":"bob","owner":"carol","tag_string_general":"sky"}`)
	if s.Artist != "" || len(s.Names) != 0 {
		t.Errorf("sidecar %+v", s)
	}
	r := Derive(Input{File: 1, Name: "x.jpg", Sidecars: []Sidecar{s}})
	if _, ok := claimOf(t, r, c.ProducerSidecar); ok {
		t.Errorf("a claim of a sidecar that names no post: %+v", r.Evidence)
	}
	s = Parse(FormatYAML, "uploader: bob\nauthor: painter\n")
	if s.Artist != "painter" || !reflect.DeepEqual(s.Names, []c.RawTag{artist("painter")}) {
		t.Errorf("author beside an uploader: %+v", s)
	}
}

// gallery-dl's pixiv user is the artist, its account and number proposed
// as its other names; the artist's name among the tags is guessed as the
// artist; translated tags come in pairs.
func TestPixivUserAndTranslatedTags(t *testing.T) {
	r := readSidecar(FormatJSON, `{
		"category": "pixiv",
		"user": {"id": 123, "name": "xyz", "account": "xyz_art"},
		"tags": [{"name": "申鶴", "translated_name": "Shenhe"}, {"name": "原神", "translated_name": null}, "XYZ", {"name": "sky", "translated_name": "Sky"}]
	}`)
	cl, _ := claimOf(t, r, c.ProducerSidecar)
	want := []c.RawTag{
		{Text: "xyz", Kind: c.TagArtist, KindSource: c.KindStated, From: c.FromArtistField, Site: "pixiv", Score: 0.8},
		{Text: "xyz_art", Kind: c.TagArtist, KindSource: c.KindStated, From: c.FromAccount, Site: "pixiv", Of: "xyz", Score: 0.8},
		{Text: "123", Kind: c.TagArtist, KindSource: c.KindStated, From: c.FromAccount, Site: "pixiv", Of: "xyz", Score: 0.8},
	}
	if cl.Artist != "xyz" || !reflect.DeepEqual(cl.Names, want) {
		t.Errorf("claim %+v", cl)
	}
	tag := func(text, pair string) c.RawTag {
		return c.RawTag{Text: text, Score: 1, From: c.FromSidecarTag, Pair: pair}
	}
	guessed := tag("XYZ", "")
	guessed.Kind, guessed.KindSource, guessed.Rule = c.TagArtist, c.KindGuessed, c.RuleSameFileArtist
	wantTags := []c.RawTag{tag("申鶴", "Shenhe"), tag("Shenhe", "申鶴"), tag("原神", ""), guessed, tag("sky", "")}
	if got := sidecarTags(t, r); !reflect.DeepEqual(got, wantTags) {
		t.Errorf("tags\n got %+v\nwant %+v", got, wantTags)
	}
}

// The person fields give people; a generated image's model is no person.
func TestPersonFields(t *testing.T) {
	s := Parse(FormatJSON, `{"cosplayer":"Alice","model":["Bea"],"people":"Cleo, Dana","performer":{"name":"Eve"},"person":"Alice"}`)
	want := []c.RawTag{person("Alice"), person("Bea"), person("Cleo"), person("Dana"), person("Eve")}
	if s.Artist != "" || !reflect.DeepEqual(s.Names, want) {
		t.Errorf("names %+v", s.Names)
	}
	for _, text := range []string{
		`{"model":"ponyDiffusion","prompt":"a cat"}`,
		`{"model":"sdxl","category":"civitai"}`,
	} {
		if s := Parse(FormatJSON, text); len(s.Names) != 0 {
			t.Errorf("%s: names %+v", text, s.Names)
		}
	}
	// A person and an artist of the same name are two names (ADR 0049 §1).
	s = Parse(FormatYAML, "artist: Alice\ncosplayer: Alice\n")
	if !reflect.DeepEqual(s.Names, []c.RawTag{artist("Alice"), person("Alice")}) {
		t.Errorf("both roles %+v", s.Names)
	}
}

// Namespaces state kinds: meta is meta, no longer general; cosplayer,
// model and person are a person; copyright a series. A text sidecar's
// prefix is read the same way; an unknown one stays text.
func TestNamespacesStateKinds(t *testing.T) {
	s := Parse(FormatJSON, `{"tag_string_meta":"official_art highres","tag_string_copyright":"genshin_impact"}`)
	want := join(tags("copyright", "genshin_impact"), tags("meta", "official_art", "highres"))
	if !reflect.DeepEqual(s.Tags, want) || s.Tags[0].Kind != c.TagSeries || s.Tags[1].Kind != c.TagMeta {
		t.Errorf("danbooru %+v", s.Tags)
	}
	s = Parse(FormatText, "meta:scan, Cosplayer:Alice, model: Bea, person:Cleo, artist:xyz, wip:coat, character:, sky")
	want = join(tags("meta", "scan"), tags("cosplayer", "Alice"), tags("model", "Bea"), tags("person", "Cleo"),
		tags("artist", "xyz"), tags("", "wip:coat", "character:", "sky"))
	if !reflect.DeepEqual(s.Tags, want) {
		t.Errorf("text\n got %+v\nwant %+v", s.Tags, want)
	}
	for _, i := range []int{1, 2, 3} {
		if s.Tags[i].Kind != c.TagPerson {
			t.Errorf("%q is %q", s.Tags[i].Text, s.Tags[i].Kind)
		}
	}
	if s := Parse(FormatText, "artist:xyz, artist:xyz"); len(s.Tags) != 1 {
		t.Errorf("twice %+v", s.Tags)
	}
}

// A cosplay photo's sidecar: the cosplayer is a person, the character and
// series are stated, the photographer is the artist.
func TestCosplaySidecar(t *testing.T) {
	r := readSidecar(FormatYAML, "cosplayer: Alice\nphotographer: ignored\ncreator: Lens Person\n"+
		"tags:\n  - character:shenhe\n  - copyright:genshin impact\n  - cosplay\n")
	cl, ok := claimOf(t, r, c.ProducerSidecar)
	want := []c.RawTag{artist("Lens Person"), person("Alice")}
	if !ok || cl.Artist != "Lens Person" || !reflect.DeepEqual(cl.Names, want) {
		t.Errorf("claim %+v", cl)
	}
	wantTags := join(tags("character", "shenhe"), tags("copyright", "genshin impact"), tags("", "cosplay"))
	if got := sidecarTags(t, r); !reflect.DeepEqual(got, wantTags) {
		t.Errorf("tags %+v", got)
	}
}

// A site's account has the site's role: an artist on pixiv, Twitter/X at
// 0.7, a bare account on Reddit, where it is whoever posted.
func TestAccountRoles(t *testing.T) {
	tweet := Derive(Input{File: 1, Name: "G1a.jpg", HasOrigin: true, Origin: c.Origin{ReferrerURL: "https://x.com/Painter/status/42"}})
	cl, _ := claimOf(t, tweet, c.ProducerOrigin)
	want := []c.RawTag{{Text: "Painter", Kind: c.TagArtist, KindSource: c.KindStated, From: c.FromAccount, Site: "twitter", Score: 0.7}}
	if !reflect.DeepEqual(cl.Names, want) || cl.Confidence != 0.9 {
		t.Errorf("tweet page %+v", cl)
	}
	cl, _ = claimOf(t, readSidecar(FormatJSON, `{"category":"twitter","author":{"name":"painter","nick":"The Painter"}}`), c.ProducerSidecar)
	want = []c.RawTag{{Text: "painter", Kind: c.TagArtist, KindSource: c.KindStated, From: c.FromArtistField, Site: "twitter", Score: 0.7}}
	if !reflect.DeepEqual(cl.Names, want) {
		t.Errorf("tweet sidecar %+v", cl.Names)
	}
	cl, _ = claimOf(t, readSidecar(FormatJSON, `{"category":"reddit","author":"u_poster","subreddit":"art"}`), c.ProducerSidecar)
	want = []c.RawTag{{Text: "u_poster", From: c.FromAccount, Site: "reddit", Score: 0.8}}
	if !reflect.DeepEqual(cl.Names, want) {
		t.Errorf("reddit sidecar %+v", cl.Names)
	}
	cl, _ = claimOf(t, readSidecar(FormatJSON, `{"author":"someone"}`), c.ProducerSidecar)
	want = []c.RawTag{artist("someone")}
	if !reflect.DeepEqual(cl.Names, want) || cl.Site != "" {
		t.Errorf("no site %+v", cl)
	}
}

// Danbooru's drawn_by_a_and_b is two artists only when both are known.
func TestCollaborationName(t *testing.T) {
	known := map[string]bool{"painter": true, "other artist": true, "salt and pepper": true, "duo and co": true}
	tests := []struct {
		artist string
		want   []string
	}{
		{"painter_and_other_artist", []string{"painter", "other_artist"}},
		{"painter_and_stranger", []string{"painter_and_stranger"}},
		{"salt_and_pepper_and_painter", []string{"salt_and_pepper", "painter"}},
		{"duo_and_co", []string{"duo_and_co"}},
		{"painter", []string{"painter"}},
	}
	for _, tt := range tests {
		name := "__hatsune_miku_drawn_by_" + tt.artist + "__" + md5 + ".png"
		r := Derive(Input{File: 1, Name: name, Artists: known})
		cl, _ := claimOf(t, r, c.ProducerFilename)
		var got []string
		for _, n := range cl.Names {
			if n.Kind != c.TagArtist || n.KindSource != c.KindStated || n.From != c.FromNameArtist || n.Score != 0.7 {
				t.Errorf("%s: name %+v", tt.artist, n)
			}
			got = append(got, n.Text)
		}
		if !reflect.DeepEqual(got, tt.want) || cl.Artist != tt.artist {
			t.Errorf("%s: got %q (author %q), want %q", tt.artist, got, cl.Artist, tt.want)
		}
	}
	cl, _ := claimOf(t, Derive(Input{File: 1, Name: "__miku_drawn_by_painter_and_other_artist__" + md5 + ".png"}), c.ProducerFilename)
	if len(cl.Names) != 1 {
		t.Errorf("nothing known splits: %+v", cl.Names)
	}
}

func TestKnownArtists(t *testing.T) {
	tags := []c.Tag{{ID: 1, Type: c.TagArtist, Name: "Other_Artist"}, {ID: 2, Type: c.TagCharacter, Name: "Shenhe"}}
	aliases := []c.Alias{{Text: "painter", Tag: 1}, {Text: "xyz", Tag: 2}}
	want := map[string]bool{"other artist": true, "painter": true}
	if got := KnownArtists(tags, aliases); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

type noOrigins struct{}

func (noOrigins) ReadOrigin(context.Context, string) (c.Origin, bool, error) {
	return c.Origin{}, false, nil
}

// A pass reads the library's artists once and splits a collaboration by them.
func TestPassSplitsByTheLibrarysArtists(t *testing.T) {
	ctx := context.Background()
	lib := memlib.New()
	root := t.TempDir()
	name := "__miku_drawn_by_painter_and_other_artist__" + md5 + ".png"
	if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := lib.EnsureDir(ctx, root)
	must(t, err)
	must(t, lib.SetLibrary(ctx, d.ID, true))
	at := time.Unix(1, 0)
	must(t, lib.UpsertScan(ctx, root, []c.ScanEntry{{Name: name, Kind: c.KindImage, Size: 1, CreatedAt: at, ModifiedAt: at}}))
	ids, err := lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}})
	must(t, err)
	_, err = lib.PutTag(ctx, 0, c.Tag{Type: c.TagArtist, Name: "painter"})
	must(t, err)
	other, err := lib.PutTag(ctx, 0, c.Tag{Type: c.TagArtist, Name: "o. artist"})
	must(t, err)
	must(t, lib.PutAlias(ctx, 0, c.Alias{Text: "other artist", Tag: other, Origin: c.AliasManual}))
	tally, err := Reader{Lib: lib, Origins: noOrigins{}}.NewPass().Read(ctx, ids)
	must(t, err)
	if tally.Read != 1 {
		t.Fatalf("tally %+v", tally)
	}
	ev, err := lib.EvidenceFor(ctx, ids[0])
	must(t, err)
	cl, _ := claimOf(t, c.SourceRead{Evidence: ev}, c.ProducerFilename)
	if len(cl.Names) != 2 || cl.Names[0].Text != "painter" || cl.Names[1].Text != "other_artist" {
		t.Errorf("names %+v", cl.Names)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
