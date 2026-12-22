// Package tagkey is the one form a tag's name, an alias and a raw tag are
// compared in (ADR 0045 §3). It is pure and has no state.
//
// Fold is NFKC and lower case, shared with search; Alias is an alias's key,
// with _ as a space and a leading # off; NamespaceKind and SplitNamespace
// are the namespaces a raw tag may carry and their kinds, shared by search,
// merge and sources.
package tagkey

import (
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Fold is a name as tags are told apart by: Unicode NFKC (full-width Latin
// and digits to their usual form, half-width katakana to full-width), then
// lower case as Go writes it. Hiragana and katakana stay apart.
func Fold(text string) string {
	return strings.ToLower(norm.NFKC.String(text))
}

// Alias is the form an alias is stored and looked up in, and the key of a
// raw tag: Fold, without a leading '#', '_' read as a space, one space
// between words.
func Alias(text string) string {
	text = strings.TrimPrefix(strings.TrimSpace(Fold(text)), "#")
	return strings.Join(strings.Fields(strings.ReplaceAll(text, "_", " ")), " ")
}
