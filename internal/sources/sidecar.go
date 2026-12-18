// Package sources reads where library files came from (ADR 0009, 0043):
// the origin Windows recorded, the name and the same-named sidecar files,
// matched against the site list, as evidence (ADR 0012), and groups the
// files into the batches they were saved in. Parsing, deriving and grouping
// are pure; Reader does the reading. An extension's claims kept as its
// results (Extra, extra.go) are weighed with the file's own; their
// evidence is the extensions'.
//
// Sidecar files are .txt, .json and .yaml, the image's whole name with the
// ending looked for before its name without its own; a batch ends at a
// 10-minute gap. A JSON sidecar that names itself smidja downloader's media
// source (ADR 0084) is read only in the version the app knows, and its
// tags' stated kinds are taken; one of another version is refused whole.
// The job and its service are internal/app/feature/origins.
package sources

import (
	"encoding/json"
	"slices"
	"strings"

	"reflib/internal/applog"
	c "reflib/internal/contracts"
)

var logger = applog.For("sources")

// The formats of sidecar files, by what follows the image's name.
const (
	FormatText = "txt"
	FormatJSON = "json"
	FormatYAML = "yaml"
)

// Sidecar is what a sidecar file says about the image beside it. Fields it
// does not give are empty.
type Sidecar struct {
	Format  string
	Tags    []c.RawTag // as written, with the namespace a key gives ("artist" for tag_string_artist)
	PostURL string
	Artist  string // the post's author as the first artist field spells it
	// Names are the artists and the people shown the fields name, each with
	// the kind it states (ADR 0049 §5), before the site's account role is
	// read (Derive); an artist's account proposed with it.
	Names []c.RawTag
	Site  string // as written: a site's ID or name, or an address
	// Refused is the version of a media source the app does not read, as
	// the file writes it (ADR 0084): the file gave nothing. "" for any
	// other file.
	Refused string
}

// Empty says whether the file gave nothing.
func (s Sidecar) Empty() bool {
	return len(s.Tags) == 0 && len(s.Names) == 0 && s.PostURL == "" && s.Artist == "" && s.Site == ""
}

// Parse reads a sidecar file's text. A text file is tags, separated by
// commas or, with no comma, by white space; JSON and YAML are objects whose
// well-known keys are read and the rest left out. Text that does not parse
// gives an empty Sidecar. No string of it holds a NUL character, which the
// store refuses: a JSON "\u0000" gives one.
func Parse(format, text string) Sidecar {
	return withoutNul(parse(format, strings.TrimPrefix(text, "\uFEFF")))
}

// parse is Parse before the NUL characters are taken out.
func parse(format, text string) Sidecar {
	s := parseFormat(format, text)
	if s.Tags != nil {
		s.Tags = withKinds(s.Tags)
	}
	return s
}

// parseFormat reads the text in its format.
func parseFormat(format, text string) Sidecar {
	switch format {
	case FormatText:
		return Sidecar{Format: format, Tags: textTags(text)}
	case FormatJSON:
		var v any
		if json.Unmarshal([]byte(text), &v) != nil {
			return Sidecar{Format: format}
		}
		return fromObject(format, v)
	case FormatYAML:
		return fromObject(format, parseYAML(text))
	}
	return Sidecar{Format: format}
}

// textTags splits a tag file: by commas and line ends when it has a comma,
// otherwise by any white space, as booru exports write them.
func textTags(text string) []c.RawTag {
	var parts []string
	if strings.Contains(text, ",") {
		parts = strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == '\n' || r == '\r' })
	} else {
		parts = strings.Fields(text)
	}
	return tagList(parts, "")
}

// tagList makes raw tags of the words, trimmed, each once, in order.

func tagList(words []string, ns string) []c.RawTag {
	out := []c.RawTag{}
	seen := map[string]bool{}
	for _, w := range words {
		w = strings.TrimSpace(w)
		if w == "" || seen[ns+"\x00"+w] {
			continue
		}
		seen[ns+"\x00"+w] = true
		out = append(out, c.RawTag{Text: w, Namespace: ns, Score: 1})
	}
	return out
}

// The keys read from an object, any case; the first one present wins.
var (
	postKeys = []string{"post_url", "posturl", "page_url", "pageurl", "permalink", "post", "link"}
	siteKeys = []string{"site", "category", "website", "source_site"}
	tagKeys  = []string{"tags", "tag_string", "keywords", "hashtags", "translated_tags", "translated-tags"}
	// tagStringPrefix starts Danbooru's tag lists by kind: tag_string_artist.
	tagStringPrefix = "tag_string_"
)

// The media source smidja downloader writes (ADR 0084): its format's name,
// the one version the app reads, and the kinds its tags may state.
const (
	mediaSourceFormat  = "smidja-media-source"
	mediaSourceVersion = 1
)

var mediaSourceKinds = []string{"general", "artist", "character", "copyright"}

// fromObject reads the well-known keys of a decoded object. A JSON media
// source of a version the app does not know gives nothing but its version:
// a new version is a change of meaning.
func fromObject(format string, v any) Sidecar {
	obj, ok := v.(map[string]any)
	if !ok {
		return Sidecar{Format: format}
	}
	low := map[string]any{}
	for k, val := range obj {
		low[strings.ToLower(k)] = val
	}
	media := format == FormatJSON && low["format"] == mediaSourceFormat
	if media {
		if version, known := mediaVersion(low); !known {
			return Sidecar{Format: format, Refused: version}
		}
	}
	s := Sidecar{
		Format:  format,
		PostURL: firstText(low, postKeys),
		Artist:  firstText(low, artistKeys),
		Site:    firstText(low, siteKeys),
		Names:   fieldNames(low),
	}
	s.Tags = objectTags(low, media)
	return s
}

// mediaVersion is a media source's version as the file writes it, and
// whether it is the JSON number the app reads; a missing one is "missing".
func mediaVersion(obj map[string]any) (string, bool) {
	v, there := obj["version"]
	if !there {
		return "missing", false
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "unreadable", false // a decoded JSON value always marshals
	}
	n, isNumber := v.(float64)
	return string(b), isNumber && n == mediaSourceVersion
}

// firstText is the text of the first key present that holds one; an object
// gives its name.
func firstText(obj map[string]any, keys []string) string {
	for _, k := range keys {
		if t := text(obj[k]); t != "" {
			return t
		}
	}
	return ""
}

// text is a value as text: a string, a number, or an object's name.
func text(v any) string {
	switch v := v.(type) {
	case string:
		return strings.TrimSpace(v)
	case json.Number:
		return v.String()
	case float64:
		b, _ := json.Marshal(v)
		return string(b)
	case map[string]any:
		for _, k := range []string{"name", "nick", "username", "account"} {
			if t := text(v[k]); t != "" {
				return t
			}
		}
	}
	return ""
}

// objectTags gathers the tags of every tag key, in a fixed order. A media
// source's tags list may state each tag's kind (statedKinds).
func objectTags(obj map[string]any, statedKinds bool) []c.RawTag {
	out := []c.RawTag{}
	for _, k := range tagKeys {
		if list, ok := obj[k].([]any); ok && statedKinds && k == "tags" {
			out = append(out, listTagsBy(list, statedKind)...)
			continue
		}
		out = append(out, valueTags(obj[k], "")...)
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		if strings.HasPrefix(k, tagStringPrefix) {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		out = append(out, valueTags(obj[k], strings.TrimPrefix(k, tagStringPrefix))...)
	}
	return dedupe(out)
}

// valueTags reads a tag value: a string of words, a list, or an object of
// lists by namespace.
func valueTags(v any, ns string) []c.RawTag {
	switch v := v.(type) {
	case string:
		return textTagsNS(v, ns)
	case []any:
		return listTags(v, ns)
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		out := []c.RawTag{}
		for _, k := range keys {
			out = append(out, valueTags(v[k], k)...)
		}
		return out
	}
	return nil
}

// listTags reads a list of tags: texts, objects with a name, and pixiv's
// tags with their translation ({name, translated_name}), which give both
// names, each the other's pair (ADR 0049 §3).
func listTags(items []any, ns string) []c.RawTag {
	return listTagsBy(items, func(any) string { return ns })
}

// listTagsBy is listTags with each tag's namespace given by nsOf.
func listTagsBy(items []any, nsOf func(item any) string) []c.RawTag {
	out := []c.RawTag{}
	for _, x := range items {
		name, translated := translatedPair(x)
		if name == "" {
			continue
		}
		ns := nsOf(x)
		t := c.RawTag{Text: name, Namespace: ns, Score: 1, Pair: translated}
		out = append(out, t)
		if translated != "" {
			out = append(out, c.RawTag{Text: translated, Namespace: ns, Score: 1, Pair: name})
		}
	}
	return dedupe(out)
}

// statedKind is the kind a media source's tag states, as its namespace:
// one of mediaSourceKinds, or "" for none or another.
func statedKind(item any) string {
	obj, _ := item.(map[string]any)
	if kind, _ := obj["kind"].(string); slices.Contains(mediaSourceKinds, kind) {
		return kind
	}
	return ""
}

// translatedPair is a tag of a list and its translation, if it has one
// that differs.
func translatedPair(x any) (name, translated string) {
	name = text(x)
	if obj, ok := x.(map[string]any); ok {
		translated = firstText(obj, []string{"translated_name", "translation"})
	}
	if strings.EqualFold(name, translated) {
		translated = ""
	}
	return name, translated
}

// textTagsNS is textTags with a namespace.
func textTagsNS(text, ns string) []c.RawTag {
	tags := textTags(text)
	for i := range tags {
		tags[i].Namespace = ns
	}
	return tags
}

// dedupe keeps the first of tags that say the same of the same text; a
// translation a later one came with is kept with the first.
func dedupe(tags []c.RawTag) []c.RawTag {
	first := map[c.RawTag]int{}
	out := tags[:0]
	for _, t := range tags {
		key := t
		key.Pair, key.Score = "", 0
		if i, ok := first[key]; ok {
			if out[i].Pair == "" {
				out[i].Pair = t.Pair
			}
			continue
		}
		first[key] = len(out)
		out = append(out, t)
	}
	return out
}

// withoutNul is the sidecar with the NUL characters taken out of its text.
func withoutNul(s Sidecar) Sidecar {
	s.PostURL, s.Artist, s.Site = noNul(s.PostURL), noNul(s.Artist), noNul(s.Site)
	s.Tags, s.Names = tagsWithoutNul(s.Tags), tagsWithoutNul(s.Names)
	return s
}

// tagsWithoutNul is the tags with the NUL characters taken out of their
// text, leaving out those that are empty then; nil stays nil.
func tagsWithoutNul(list []c.RawTag) []c.RawTag {
	if list == nil {
		return nil
	}
	out := make([]c.RawTag, 0, len(list))
	for _, t := range list {
		t.Text, t.Namespace, t.Of, t.Pair = noNul(t.Text), noNul(t.Namespace), noNul(t.Of), noNul(t.Pair)
		if t.Text != "" {
			out = append(out, t)
		}
	}
	return out
}

// noNul is the text without its NUL characters: no string the store is
// given may hold one, and a padded stream or an escaped "\u0000" has them.
func noNul(text string) string { return strings.ReplaceAll(text, "\x00", "") }
