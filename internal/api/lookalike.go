package api

// Find similar and look-alike groups (ADR 0047 §5, §7). The screens come
// with the agreed boards (WP11); this is what they call.

// EvLookalikesChanged says the groups were made again: by the background
// job, Tighter or Looser, or the owner's answers. Payload: Rev.
const EvLookalikesChanged = "lookalikes.changed"

// The reasons of find similar and the groups.
const (
	ReasonNoEmbedder     = "no_embedder"     // no embedding model is in use
	ReasonNotEmbedded    = "not_embedded"    // none of the files asked about has a vector yet
	ReasonLookalikeGroup = "lookalike_group" // a group that is no longer there; the groups were made again
)

// SimilarQuery asks for the files most like some: one is "Find similar",
// several "Find images like these" (the mean of their vectors).
type SimilarQuery struct {
	Files []int64 `json:"files"`
	// Scope is where to look, a Scope constant; empty is ScopeLibrary.
	// ScopeFolder and ScopeBelow need Dir, the open folder.
	Scope string `json:"scope"`
	Dir   int64  `json:"dir"`
	// Limit is how many files at most: 0 is 200, 1000 at most.
	Limit int `json:"limit"`
}

// SimilarResult is the files found, best first, the files asked about
// left out.
type SimilarResult struct {
	Files []FileRow `json:"files"`
	// Similarity is each file's cosine similarity to the query, from -1 to
	// 1, in the order of Files.
	Similarity []float64 `json:"similarity"`
}

// LookalikeGroup is one look-alike group as the list shows it.
type LookalikeGroup struct {
	// ID is the group's medoid: the file most like the others. It names
	// the group until the groups are made again.
	ID   int64   `json:"id"`
	Size int     `json:"size"`
	Show FileRow `json:"show"` // the medoid's row, to show the group by
}

// LookalikePage is one page of the groups, largest first, and how many
// there are in all.
type LookalikePage struct {
	Groups []LookalikeGroup `json:"groups"`
	Total  int              `json:"total"`
	// Tau is the similarity two files need to be joined, as Tighter and
	// Looser left it.
	Tau float64 `json:"tau"`
}

// LookalikeAPI is find similar and the look-alike groups. Without an
// embedding model in use, each call fails with ReasonNoEmbedder; groups
// are listed once the background job has made them.
type LookalikeAPI interface {
	// FindSimilar is an exact scan of every vector of the model in use;
	// the vectors are loaded on the first call after a rest.
	FindSimilar(q SimilarQuery) (SimilarResult, error)
	// LookalikeGroups lists the groups from offset, at most limit of them
	// (20 when limit is 0 or less, 100 at most).
	LookalikeGroups(offset, limit int) (LookalikePage, error)
	// LookalikeGroupFiles lists a group's files, by ID.
	LookalikeGroupFiles(id int64) ([]FileRow, error)
	// LookalikesTighter and LookalikesLooser move τ by one step and make
	// the groups again from the stored neighbours; they return τ.
	LookalikesTighter() (float64, error)
	LookalikesLooser() (float64, error)
	// NotAlike says a group's files are not alike: each is kept apart
	// from its medoid, one step of undo.
	NotAlike(id int64) error
	// TakeOutOfGroup takes one file out of a group, one step of undo.
	TakeOutOfGroup(id, file int64) error
}
