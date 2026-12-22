package search

import (
	"strings"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// kindKeys are the keys that name a kind of tag in search and in the tag
// field (ADR 0049 §6) beyond the namespaces a tag carries
// (tagkey.NamespaceKind: character, series and copyright, person,
// cosplayer and model, artist, general, meta): the kinds no namespace
// states. A language adds its own keys here, beside the English ones.
// There are no one-letter forms.
var kindKeys = map[string]c.TagType{
	"medium":  c.TagMedium,
	"subject": c.TagSubject,
}

// TagKind is the kind of tag a key names, read without regard to case.
func TagKind(key string) (c.TagType, bool) {
	if kind, ok := kindKeys[strings.ToLower(key)]; ok {
		return kind, true
	}
	return tagkey.NamespaceKind(key)
}

// tagKey says whether a search key, lower case, names tags, and of which
// kind: tag: names any kind ("").
func tagKey(key string) (c.TagType, bool) {
	if key == "tag" {
		return "", true
	}
	return TagKind(key)
}

// SplitKind reads the kind prefix of what was typed in the tag field
// (ADR 0049 §6): the key before the first ':', then the name, trimmed and
// unquoted. Without a known key, kind is "" and the name is the whole
// text, trimmed: an unknown prefix is part of the name.
func SplitKind(text string) (kind c.TagType, name string) {
	text = strings.TrimSpace(text)
	key, rest, found := strings.Cut(text, ":")
	if !found {
		return "", text
	}
	kind, ok := TagKind(key)
	if !ok {
		return "", text
	}
	return kind, unquote(strings.TrimSpace(rest))
}

// unquote takes the quotes off a quoted name; a missing closing quote is
// forgiven, as in search.
func unquote(name string) string {
	if !strings.HasPrefix(name, `"`) {
		return name
	}
	name = strings.TrimPrefix(name, `"`)
	if i := strings.IndexByte(name, '"'); i >= 0 {
		name = name[:i]
	}
	return strings.TrimSpace(name)
}
