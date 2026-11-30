package api

// Search (ADR 0045, board 37). The text of Filter is parsed in Go; Query
// says in QueryResult.Search what it searched for, Matches where each row
// on screen matched, SearchIndex how much of the library the index covers.

// Where a search looks: Filter.Scope.
const (
	ScopeFolder  = "folder"  // the open folder
	ScopeBelow   = "below"   // the open folder and every folder below it; the default
	ScopeLibrary = "library" // every library folder
)

// SortMatch is the order key "Best match": offered while words are
// searched (SearchState.Words), and only as the first key.
const SortMatch = "match"

// SortPosition is "Your order", the owner's order of a collection's files
// (ADR 0046 §2): only first, and only with Filter.Collection.
const SortPosition = "position"

// SearchState is what the text of a filter searched for.
type SearchState struct {
	// Active says the filter is a search: the scope strip shows.
	Active bool `json:"active"`
	// Words says words are searched: "Best match" is offered.
	Words bool `json:"words"`
	// Scope is the scope used, a Scope constant; empty when none is.
	Scope string `json:"scope"`
	// What the text names that the library does not have: tags (tag:,
	// artist:, ...), batch labels and kinds, as typed. Any of them makes
	// the search find nothing; the field shows an error.
	UnknownTags    []string `json:"unknownTags"`
	UnknownBatches []string `json:"unknownBatches"`
	UnknownKinds   []string `json:"unknownKinds"`
}

// RowMatch is where one row matched the words searched.
type RowMatch struct {
	ID int64 `json:"id"`
	// Field is where the text came from: "name", "note", "tag", "caption",
	// "author", "hashtag", "site_tag", "title", "description", "keyword",
	// "creator", "comment", "prompt", "sidecar_tag", "sidecar_artist". The
	// UI names it.
	Field string `json:"field"`
	// Excerpt is a short piece of the field's text, on one line; CutStart
	// and CutEnd say text was left out before or after it.
	Excerpt  string `json:"excerpt"`
	CutStart bool   `json:"cutStart"`
	CutEnd   bool   `json:"cutEnd"`
	// Marks are the words found in Excerpt, by UTF-16 offsets as a
	// JavaScript string counts them, in order.
	Marks []TextSpan `json:"marks"`
}

// TextSpan is a piece of a text: Start included, End not.
type TextSpan struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// EvSearchIndex says how much of the library the index covers, while the
// indexer works and when it is done. It carries the whole state.
const EvSearchIndex = "search.index" // SearchIndex

// SearchIndex is how many library files there are, on disk, and how many
// of them the search index covers: "the index covers N of M files".
type SearchIndex struct {
	Rev
	Files   int `json:"files"`
	Indexed int `json:"indexed"`
}
