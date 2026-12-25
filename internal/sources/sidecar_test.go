package sources

import (
	"reflect"
	"testing"

	"reflib/internal/tags/tagkey"
	"reflib/internal/textenc"

	c "reflib/internal/contracts"
)

// tags makes a sidecar's raw tags of words in one namespace, with the
// kind it states.
func tags(ns string, words ...string) []c.RawTag {
	out := []c.RawTag{}
	for _, w := range words {
		t := c.RawTag{Text: w, Namespace: ns, Score: 1, From: c.FromSidecarTag}
		if kind, ok := tagkey.NamespaceKind(ns); ok {
			t.Kind, t.KindSource = kind, c.KindStated
		}
		out = append(out, t)
	}
	return out
}

// artist is a name an artist field states.
func artist(name string) c.RawTag {
	return c.RawTag{Text: name, Kind: c.TagArtist, KindSource: c.KindStated, From: c.FromArtistField}
}

// person is a name a person field states.
func person(name string) c.RawTag {
	return c.RawTag{Text: name, Kind: c.TagPerson, KindSource: c.KindStated, From: c.FromPersonField}
}

// accountOf is an account proposed as another name of an artist.
func accountOf(name, of string) c.RawTag {
	return c.RawTag{Text: name, Kind: c.TagArtist, KindSource: c.KindStated, From: c.FromAccount, Of: of}
}

func join(lists ...[]c.RawTag) []c.RawTag {
	out := []c.RawTag{}
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

func TestParseSidecar(t *testing.T) {
	tests := []struct {
		name, format, text string
		want               Sidecar
	}{
		{"commas", FormatText, "blue sky, long hair ,\r\nsmile,,", Sidecar{Tags: tags("", "blue sky", "long hair", "smile")}},
		{"white space", FormatText, "\uFEFF1girl  blue_sky\nsmile\tsmile", Sidecar{Tags: tags("", "1girl", "blue_sky", "smile")}},
		{"empty text", FormatText, " \n ", Sidecar{Tags: []c.RawTag{}}},
		{
			"gallery-dl json", FormatJSON,
			`{"category":"pixiv","user":{"name":"Some Artist","account":"some"},"tags":["sky","cloud","sky"],"post_url":"https://www.pixiv.net/artworks/1"}`,
			Sidecar{
				Site: "pixiv", Artist: "Some Artist", PostURL: "https://www.pixiv.net/artworks/1", Tags: tags("", "sky", "cloud"),
				Names: []c.RawTag{artist("Some Artist"), accountOf("some", "Some Artist")},
			},
		},
		{
			"danbooru json", FormatJSON,
			`{"tag_string":"1girl solo","tag_string_artist":"painter","Tag_String_Character":"miku","Site":"Danbooru"}`,
			Sidecar{Site: "Danbooru", Tags: join(tags("", "1girl", "solo"), tags("artist", "painter"), tags("character", "miku"))},
		},
		{"tags by kind", FormatJSON, `{"tags":{"general":["a","b"],"artist":"x y"}}`, Sidecar{Tags: join(tags("artist", "x", "y"), tags("general", "a", "b"))}},
		{"broken json", FormatJSON, `{"tags": [`, Sidecar{}},
		{"json list", FormatJSON, `["a","b"]`, Sidecar{}},
		{
			"flat yaml", FormatYAML,
			"# saved by hand\n---\nsite: DeviantArt\nartist: 'some-artist'\npost_url: https://www.deviantart.com/some-artist/art/1 # the post\ntags: [sky, \"tree\"]\n",
			Sidecar{
				Site: "DeviantArt", Artist: "some-artist", PostURL: "https://www.deviantart.com/some-artist/art/1", Tags: tags("", "sky", "tree"),
				Names: []c.RawTag{artist("some-artist")},
			},
		},
		{
			"yaml blocks", FormatYAML,
			"tags:\n  - a\n  - 'b'\nuser:\n  name: Painter\n  id: 7\nnested:\n  deeper:\n    - ignored\n",
			Sidecar{Artist: "Painter", Tags: tags("", "a", "b"), Names: []c.RawTag{artist("Painter"), accountOf("7", "Painter")}},
		},
		{
			"yaml lists not indented", FormatYAML,
			"tags:\n- sky\n- 'cloud'\nartist: Painter\n- of no key\n",
			Sidecar{Artist: "Painter", Tags: tags("", "sky", "cloud"), Names: []c.RawTag{artist("Painter")}},
		},
		{"yaml without pairs", FormatYAML, "just words\n- a list item at the top\n", Sidecar{Tags: []c.RawTag{}}},
		{"unknown format", "xml", "<a/>", Sidecar{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Parse(tt.format, tt.text)
			tt.want.Format = tt.format
			if tt.want.Tags == nil && got.Tags != nil && len(got.Tags) == 0 {
				got.Tags = nil
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got  %+v\nwant %+v", got, tt.want)
			}
		})
	}
}

func TestParseYAMLKeepsColonsInValues(t *testing.T) {
	got := parseYAML("url: https://x.com/a/status/1\nnote: a: b\nkey:value\n")
	want := map[string]any{"url": "https://x.com/a/status/1", "note": "a: b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestEmptySidecar(t *testing.T) {
	if !(Sidecar{Format: FormatText}).Empty() || (Sidecar{Artist: "a"}).Empty() {
		t.Error("Empty")
	}
}

// A sidecar's text keeps no NUL character, and a UTF-16 file is decoded.
func TestSidecarWithoutNul(t *testing.T) {
	got := Parse(FormatJSON, `{"site":"pixiv\u0000","user":"a\u0000b","post_url":"https://x/1\u0000","tags":["sky\u0000","\u0000"]}`)
	want := Sidecar{Format: FormatJSON, Site: "pixiv", Artist: "ab", PostURL: "https://x/1", Tags: tags("", "sky"), Names: []c.RawTag{artist("ab")}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("json: %+v", got)
	}
	text := textenc.Decode([]byte("\xff\xfes\x00k\x00y\x00,\x00 \x00c\x00l\x00o\x00u\x00d\x00"), textenc.Hint{})
	if got := Parse(FormatText, text); !reflect.DeepEqual(got.Tags, tags("", "sky", "cloud")) {
		t.Errorf("utf-16 text: %+v", got.Tags)
	}
	if got := textenc.Decode([]byte("\xfe\xff\x00o\x00k"), textenc.Hint{}); got != "ok" {
		t.Errorf("big endian: %q", got)
	}
}
