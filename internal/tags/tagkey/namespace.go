package tagkey

import (
	"strings"

	c "reflib/internal/contracts"
)

// namespaceKinds are the namespaces a raw tag may carry that state its
// kind (ADR 0049 §5): copyright is a series; cosplayer, model and person a
// person. The one table of them: the merge, the read of sources and the
// search keys read it.
var namespaceKinds = map[string]c.TagType{
	"artist":    c.TagArtist,
	"character": c.TagCharacter,
	"copyright": c.TagSeries,
	"series":    c.TagSeries,
	"cosplayer": c.TagPerson,
	"model":     c.TagPerson,
	"person":    c.TagPerson,
	"general":   c.TagGeneral,
	"meta":      c.TagMeta,
}

// NamespaceKind is the kind a namespace states, read without regard to
// case.
func NamespaceKind(ns string) (c.TagType, bool) {
	kind, ok := namespaceKinds[strings.ToLower(ns)]
	return kind, ok
}

// SplitNamespace reads a namespace a tag carries in its text, as a text
// sidecar's "artist:name": a known namespace before the first ':', in lower
// case, and the rest, trimmed. ok is false without a known namespace or
// with nothing after it: the whole text is then the name.
func SplitNamespace(text string) (ns, rest string, ok bool) {
	prefix, rest, found := strings.Cut(text, ":")
	if !found {
		return "", "", false
	}
	if _, known := NamespaceKind(prefix); !known {
		return "", "", false
	}
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return "", "", false
	}
	return strings.ToLower(prefix), rest, true
}
