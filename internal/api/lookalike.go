package api

import "context"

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
	ReasonLayoutNotRead  = "layout_not_read" // none of the files asked about has its layout read yet (ADR 0077)
)

// SimilarQuery asks for the files most like some: one is "Find similar",
// several "Find images like these" (the mean of their vectors).
type SimilarQuery struct {
	Files []int64 `json:"files"`
	ScopeQuery
}

// SimilarResult is the files found, best first, the files asked about
// left out.
type SimilarResult struct {
	Files []FileRow `json:"files"`
	// Similarity is each file's cosine similarity to the query, from -1 to
	// 1, in the order of Files.
	Similarity []float64 `json:"similarity"`
	// InScope is how many files the scope holds, the files asked about
	// left out; Read is how many of them the model has read, the only ones
	// that can be found.
	InScope int `json:"inScope"`
	Read    int `json:"read"`
}

// SimilarReady says whether find similar can start from some files
// (ADR 0055 §1): an image similarity model is in use, and which of the
// files it has read. Without the model, Read is empty.
type SimilarReady struct {
	InUse bool    `json:"inUse"`
	Read  []int64 `json:"read"`
}

// SimilarFolder is the folder a file is in: the scope's folder of a find
// similar asked from a screen that has no open folder (board 71).
type SimilarFolder struct {
	Dir  int64  `json:"dir"`
	Name string `json:"name"`
}

// The orders of the look-alike groups.
const (
	LookalikesLargest = "largest" // the most files first; the default
	LookalikesAlike   = "alike"   // the most alike first
)

// LookalikeGroup is one look-alike group as the list shows it.
type LookalikeGroup struct {
	// ID is the group's medoid: the file most like the others. It names
	// the group until the groups are made again.
	ID int64 `json:"id"`
	// Size counts the group's files, each copy of one picture too.
	Size int     `json:"size"`
	Show FileRow `json:"show"` // the medoid's row, to show the group by
	// Others are the rows of two more of its files, shown beside Show.
	Others []FileRow `json:"others"`
	// Alike is the files' mean cosine similarity to the medoid.
	Alike float64 `json:"alike"`
	// Model is the embedding model the group was made with, by its
	// catalogue ID; ModelName is its name in the catalogue, the ID when
	// the catalogue does not know it.
	Model     string `json:"model"`
	ModelName string `json:"modelName"`
	// Tau is the similarity the group's files were joined at: the page's
	// Tau, or higher when the group was split from a larger one.
	Tau float64 `json:"tau"`
}

// The reasons a file is in a look-alike group (LookalikeMember.Reason),
// codes the UI words (ADR 0030).
const (
	LookalikeNamed  = "named"  // the file the group is named by, its medoid
	LookalikeMutual = "mutual" // joined by pairs within each other's 10 nearest at the group's τ or more
	LookalikeSplit  = "split"  // taken from a larger group that was split, at a higher τ
)

// LookalikeMember is one file of a look-alike group and why it is there,
// worked out when the group is opened.
type LookalikeMember struct {
	File FileRow `json:"file"`
	// Similarity is the file's cosine similarity to the medoid, from -1 to
	// 1, by the stored vectors; 1 for the medoid.
	Similarity float64 `json:"similarity"`
	// Mutual says the file and the medoid are within each other's 10
	// nearest at the group's τ or more; false for the medoid. A file
	// without it is joined through others of the group.
	Mutual bool `json:"mutual"`
	// Reason is LookalikeNamed, LookalikeSplit or LookalikeMutual.
	Reason string `json:"reason"`
	// Copies and CopyOf tell the copies of one picture in the group (one
	// duplicates group, exact or near; board 64): the copy shown, the one
	// Duplicates suggests keeping, lists the others in Copies; each of
	// them names it in CopyOf. Empty and 0 for a file with no copy here.
	Copies []int64 `json:"copies"`
	CopyOf int64   `json:"copyOf"`
	// Layout is the file's layout likeness to the medoid, from 0 to 1
	// (ADR 0077): a clue beside the model's, not why it is in the group;
	// -1 for the medoid and when either layout is not read yet.
	Layout float64 `json:"layout"`
}

// LookalikePage is one page of the groups, in the order asked, and how
// many there are in all.
type LookalikePage struct {
	Groups []LookalikeGroup `json:"groups"`
	Total  int              `json:"total"`
	// Files is how many files the groups hold in all.
	Files int `json:"files"`
	// Tau is the similarity two files need to be joined, as Tighter and
	// Looser left it.
	Tau float64 `json:"tau"`
	// MinTau and MaxTau are the bounds Looser and Tighter stop at.
	MinTau float64 `json:"minTau"`
	MaxTau float64 `json:"maxTau"`
}

// LookalikeAPI is find similar and the look-alike groups. Without an
// embedding model in use, each call fails with ReasonNoEmbedder; groups
// are listed once the background job has made them.
type LookalikeAPI interface {
	// FindSimilar is an exact scan of every vector of the model in use;
	// the vectors are loaded on the first call after a rest.
	FindSimilar(ctx context.Context, q SimilarQuery) (SimilarResult, error)
	// FindSimilarByLayout is find similar by layout (ADR 0077): every
	// stored layout in the scope compared with the files asked about,
	// the most alike first, Similarity from 0 to 1. It needs no model;
	// layout_not_read when none of the files asked about has a layout.
	FindSimilarByLayout(ctx context.Context, q SimilarQuery) (SimilarResult, error)
	// LayoutWhy is why file was found by layout from the files asked
	// about: the score, the two layouts and where they differ most.
	LayoutWhy(asked []int64, file int64) (LayoutWhy, error)
	// FindSimilarFace is "Find pictures with this face" (ADR 0065): an
	// exact scan of every face vector of the recogniser in use, read for
	// the call. It stores nothing. no_face_models without the two face
	// models, face_not_read for a face the recogniser has no vector of.
	FindSimilarFace(ctx context.Context, q FaceQuery) (FaceMatches, error)
	// SimilarReady says whether an image similarity model is in use and
	// which of the files it has read; Find similar on the others is
	// disabled with the reason (board 71).
	SimilarReady(files []int64) (SimilarReady, error)
	// SimilarFolder is the folder a file is in.
	SimilarFolder(file int64) (SimilarFolder, error)
	// LookalikeGroups lists the groups in an order of LookalikesLargest
	// (also for an empty or unknown one) or LookalikesAlike, ties by size,
	// then by ID; from offset, at most limit of them (20 when limit is 0
	// or less, 100 at most).
	LookalikeGroups(ctx context.Context, order string, offset, limit int) (LookalikePage, error)
	// LookalikeGroupFiles lists a group's files, by ID, each with its
	// likeness to the medoid, why it is in the group, and its copies of
	// one picture in the group.
	LookalikeGroupFiles(id int64) ([]LookalikeMember, error)
	// LookalikesTighter and LookalikesLooser move τ by one step and make
	// the groups again from the stored neighbours; they return τ.
	LookalikesTighter() (float64, error)
	LookalikesLooser() (float64, error)
	// NotAlike says a group's files are not alike: each is kept apart
	// from its medoid, one step of undo.
	NotAlike(id int64) error
	// TakeOutOfGroup takes files out of a group, all in one step of undo;
	// refused when one is the medoid or not in the group.
	TakeOutOfGroup(id int64, files []int64) error
}

// LayoutWhy is why a file is found by layout (ADR 0077, board 221): its
// layout likeness to the files asked about, and the two layouts as
// LayoutMap draws them.
type LayoutWhy struct {
	// Score is the layout likeness, from 0 to 1.
	Score float64 `json:"score"`
	// Asked and File are the 256 cells, 16 by 16 row by row, each from 0
	// to 1: darker where there is more edge. Asked is the mean of the
	// files asked about.
	Asked []float64 `json:"asked"`
	File  []float64 `json:"file"`
	// Marked are the cells that differ most, by number.
	Marked []int `json:"marked"`
}
