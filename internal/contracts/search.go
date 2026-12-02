package contracts

import (
	"context"
	"strings"
	"unicode"
)

// Search (ADR 0045): the contentless FTS5 table `search` over the text of
// each library file, kept in step by a background indexer.

// SortMatch orders by how well a file matches the words searched (FTS5's
// bm25), best first unless Ascending. It is offered only while words are
// searched, and only as the first key: the keys after it break its ties.
const SortMatch SortKey = "match"

// SortPosition orders a collection's files in the owner's order ("Your
// order", ADR 0046 §2). It counts only first, and only with
// Query.Collection; the keys after it break no ties, positions being
// distinct, but are kept.
const SortPosition SortKey = "position"

// SearchWord is one term of a search: a word, a phrase (several words in
// Text) or, with Prefix, the words starting with it. Text is folded as the
// index is: NFKC, then lower case.
type SearchWord struct {
	Text    string
	Prefix  bool // arm*: words starting with Text
	Negated bool // -word: files without it
}

// Match is the word as one FTS5 string: its Terms in double quotes, a
// quote in it doubled, with * after it for a prefix. It is "" when the
// word holds no letter or digit: the index has no token for it, and only
// names are searched for it.
func (w SearchWord) Match() string {
	if !strings.ContainsFunc(w.Text, isTokenRune) {
		return ""
	}
	text, prefix := w.Terms()
	quoted := `"` + strings.ReplaceAll(text, `"`, `""`) + `"`
	if prefix {
		quoted += "*"
	}
	return quoted
}

// isTokenRune is a character the index's tokenizer (unicode61) keeps in a
// word: a letter, a digit or a private-use character.
func isTokenRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.Is(unicode.Co, r)
}

// RankMatch is the FTS5 expression a best-match order ranks by: the words
// that are not negated, any of them. It is "" when there is none.
func RankMatch(words []SearchWord) string {
	var parts []string
	for _, w := range words {
		if m := w.Match(); m != "" && !w.Negated {
			parts = append(parts, m)
		}
	}
	return strings.Join(parts, " OR ")
}

// Ranked says whether the query searches words the index can rank by.
func (q Query) Ranked() bool { return RankMatch(q.Words) != "" }

// Coloured says whether the query searches a colour a file must have
// (ADR 0057): without words, "Best match" orders by how much of each image
// the colours cover (palette.Covered), the most first.
func (q Query) Coloured() bool {
	for _, t := range q.Colours {
		if !t.Negated {
			return true
		}
	}
	return false
}

// CleanSearchOrder is CleanOrder for the order of a query: a leading
// SortMatch or SortPosition is kept, the keys after it cleaned. A folder's stored order
// never holds SortMatch; CleanOrder drops it.
func CleanSearchOrder(order []SortBy) []SortBy {
	if len(order) > 0 && (order[0].Key == SortMatch || order[0].Key == SortPosition) {
		return append([]SortBy{order[0]}, CleanOrder(order[1:])...)
	}
	return CleanOrder(order)
}

// SearchDoc is what the index holds of one file, a text per column, each
// folded (NFKC, lower case). The columns are ADR 0045's.
type SearchDoc struct {
	File    FileID
	Name    string // the name, split at case changes
	Note    string
	Tags    string // names and aliases of the confirmed tags
	Source  string // caption, author, hashtags and site tags of the posts
	Meta    string // title, description, keywords, creator; PNG text, a prompt without its negative part
	Sidecar string // raw tags and text fields of the sidecar files
	Caption string // empty until the captioner (phase 5)
}

// DueFile is a file whose row in the index is to be written again (it is
// in the library) or to go (it is not, or no longer exists). Mark says
// when it was marked; a mark made after it keeps the file due.
type DueFile struct {
	File      FileID
	Mark      int64
	InLibrary bool
}

// SearchCoverage is how many library files there are, on disk and not
// deleted, and how many of them the index covers: those not due.
type SearchCoverage struct {
	Files   int
	Indexed int
}

// SearchStore keeps the full-text index (ADR 0045). Every write of text it
// indexes marks the file due in the same transaction: a name, a note, a
// confirmed tag, a tag's name or alias, a sidecar's or the probe's
// evidence, a source; so does a folder coming into or going out of the
// library. A file's row goes with the file.
type SearchStore interface {
	// SearchDue lists up to limit due files, the earliest marked first. It
	// may list a file outside the library that has no row.
	SearchDue(ctx context.Context, limit int) ([]DueFile, error)
	// SaveSearch writes the rows of docs and deletes the rows of the other
	// files of done, then takes off the marks of done, in one transaction.
	// A file marked again since its DueFile was listed stays due.
	SaveSearch(ctx context.Context, done []DueFile, docs []SearchDoc) error
	// ResetSearch empties the index and marks every file due: the columns
	// or the way the text is made changed.
	ResetSearch(ctx context.Context) error
	SearchCoverage(ctx context.Context) (SearchCoverage, error)
}
