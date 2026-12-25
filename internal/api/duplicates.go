package api

import "context"

// Duplicates (ADR 0043, design board 12).

// DuplicateGroup is files offered as copies of one picture.
type DuplicateGroup struct {
	// Exact: every file has the same size and MD5. Otherwise the pictures
	// are near: their perceptual hashes are close.
	Exact bool      `json:"exact"`
	Files []FileRow `json:"files"` // by ID
	// Copies is what the screen shows of each file beside its row, in the
	// order of Files.
	Copies []DuplicateCopy `json:"copies"`
	// Keep is the copy suggested to keep: the largest; then one with tags
	// or a note; then the oldest.
	Keep int64 `json:"keep"`
	// KeepReason is the rule that chose Keep: KeepLargest, KeepOwned or
	// KeepOldest.
	KeepReason string `json:"keepReason"`
}

// DuplicateCopy is one file of a group, as its card shows it.
type DuplicateCopy struct {
	ID int64 `json:"id"`
	// Place is its folder inside its library folder: the library folder's
	// name and the path below it (Refs\Armor).
	Place string `json:"place"`
	// Note is the owner's note on the file, shown as it is; empty for none.
	Note string `json:"note"`
	// Site is the ID of the site its sources named; SiteName the site's own
	// name. Both empty when no site is known or the sources are not read.
	Site     string `json:"site"`
	SiteName string `json:"siteName"`
	// Pairs are the other files of the group it is a pair of: alike, and
	// the pair not answered. Only these go when it is the copy kept; in a
	// chain of near copies, A like B like C, A and C are no pair. A pair
	// the owner keeps (Keep all, or Keep on a copy) is not one.
	Pairs []int64 `json:"pairs"`
	// AllPairs: it is a pair of every other file of the group, and Pairs is
	// empty; thousands of copies of one file would each list all others.
	AllPairs bool `json:"allPairs"`
	// Kept: the owner keeps this copy beside the others (Keep on its card,
	// board 51): every pair it has in the group is answered "keep all".
	Kept bool `json:"kept"`
}

// Why the copy suggested to keep was chosen (DuplicateGroup.KeepReason).
const (
	KeepLargest = "largest"      // the largest file
	KeepOwned   = "tags_or_note" // as large as another, and it has tags or a note
	KeepOldest  = "oldest"       // as large and as owned: the longest on this disk
)

// DuplicateQuery narrows and orders the list of groups (board 50): the
// find text, matched against the name of any copy as search folds it; the
// kind; a library folder that one copy at least is in, or below; and the
// sort, within each kind.
type DuplicateQuery struct {
	Find string `json:"find"`
	// Kind is DuplicatesExact, DuplicatesNear or "" for both.
	Kind string `json:"kind"`
	// Folder is the path of a library folder; "" for all of them.
	Folder string `json:"folder"`
	// Sort is DuplicateSortName (the copy suggested to keep), DuplicateSortCopies,
	// DuplicateSortSize (the largest copy) or "" for the order found.
	Sort string `json:"sort"`
	Desc bool   `json:"desc"`
}

// The kinds and sort keys of a DuplicateQuery.
const (
	DuplicatesExact     = "exact"
	DuplicatesNear      = "near"
	DuplicateSortName   = "name"
	DuplicateSortCopies = "copies"
	DuplicateSortSize   = "size"
)

// DuplicatePage is one page of the groups, and how many there are in all.
type DuplicatePage struct {
	Groups []DuplicateGroup `json:"groups"`
	Total  int              `json:"total"`
}

// DuplicateRemoval says what became of one copy the owner removed.
type DuplicateRemoval struct {
	ID       int64 `json:"id"`
	Recycled bool  `json:"recycled"` // the file is in the recycle bin and its row hidden
	// Reason is a Reason code: why the file was left where it is, or, with
	// Recycled, that its tags and note could not be moved to the copy kept.
	// Empty when all went well.
	Reason string `json:"reason,omitempty"`
}

// DuplicateBulk is what keeping the suggested copy in every exact group
// the query shows would do (board 173): the groups with a copy to go, the
// copies that go and their bytes, and the copies marked Keep that stay.
type DuplicateBulk struct {
	Groups int   `json:"groups"`
	Copies int   `json:"copies"`
	Bytes  int64 `json:"bytes"`
	Left   int   `json:"left"`
}

// DuplicateBulkResult is what KeepSuggestedInExact did: the groups a copy
// went from, the copies in the recycle bin and their bytes, and the copies
// that stayed (refused by the bin, changed on disk, or the copy kept of
// their group did).
type DuplicateBulkResult struct {
	Groups   int   `json:"groups"`
	Recycled int   `json:"recycled"`
	Bytes    int64 `json:"bytes"`
	Left     int   `json:"left"`
}

// RemoveDuplicatesResult is a DuplicateRemoval for each copy, in the order
// asked.
type RemoveDuplicatesResult struct {
	Files []DuplicateRemoval `json:"files"`
}

// The reasons of a DuplicateRemoval, besides those of a delete
// (delete_off, no_recycle_bin, too_large_for_bin, too_long_for_bin,
// delete_failed) and file_unknown.
const (
	ReasonNotDuplicate  = "not_duplicate"   // the file is not a copy of the one kept
	ReasonChangedOnDisk = "changed_on_disk" // gone, changed or not a plain file since it was listed
	ReasonKeptChanged   = "kept_changed"    // the copy to keep is gone from the disk or changed: no copy of it goes
	ReasonFoldFailed    = "fold_failed"     // recycled, but its tags and note stayed on its hidden row
	ReasonTooFewFiles   = "too_few_files"   // an answer needs two different files
	ReasonNotInGroup    = "not_in_group"    // the copy is in no group now
	ReasonExactCopy     = "exact_copy"      // a copy of the same file is a duplicate by definition
	ReasonEveryCopy     = "every_copy"      // the answer would leave no copy of the group for the tags
)

// DuplicatesAPI is the duplicates screen. Removing a copy is a delete
// (ADR 0033): it needs the switch in the settings and goes only to the
// recycle bin.
type DuplicatesAPI interface {
	// DuplicateGroups lists the groups not answered yet that the query keeps,
	// exact ones first, each kind in the query's order, from offset, at
	// most limit of them (20 when limit is 0 or less, 100 at most). Total
	// counts the groups the query keeps.
	DuplicateGroups(ctx context.Context, q DuplicateQuery, offset, limit int) (DuplicatePage, error)
	// DuplicateCount is how many groups DuplicateGroups has, for the
	// sidebar. It finds them all, about a quarter of a second for 150,000
	// files, so the UI counts after walks and actions, not on every event.
	DuplicateCount() (int, error)
	// KeepAllDuplicates remembers that the owner keeps every one of the
	// files, so they are not offered together again.
	KeepAllDuplicates(ids []int64) error
	// KeepCopy remembers that the owner keeps one copy beside the others of
	// its group as it is found now: every pair it has in the group is
	// answered "keep all" (board 51). One step of undo.
	KeepCopy(id int64) error
	// UnkeepCopy takes KeepCopy back: the pairs of the copy kept in its
	// group are forgotten. One step of undo.
	UnkeepCopy(id int64) error
	// NotADuplicate takes one copy out of its group for good: every pair
	// it has in the group is answered "not the same", so a later search
	// does not bring it back. Not for a group of the same file
	// (ReasonExactCopy). One step of undo.
	NotADuplicate(id int64) error
	// KeepCopies is KeepCopy on several copies of one group (board 107):
	// every copy must be in the group of the first as it is found now
	// (ReasonNotInGroup). One step of undo for them all.
	KeepCopies(ids []int64) error
	// NotDuplicates is NotADuplicate on several copies of one group (board
	// 107); not for a group of the same file (ReasonExactCopy), nor for
	// every copy of the group (ReasonEveryCopy). One step of undo.
	NotDuplicates(ids []int64) error
	// KeepOnlyCopies keeps the copies picked of one group beside each other
	// and moves every other copy that is an open pair of mark to the
	// recycle bin, as RemoveDuplicates with mark kept; copies the owner
	// kept before stay. mark is one of keep. The answers, the moves and
	// the folds are one step of undo. Fails as a whole while deleting is
	// off.
	KeepOnlyCopies(mark int64, keep []int64) (RemoveDuplicatesResult, error)
	// RemoveDuplicates keeps one file and moves each of the others to the
	// recycle bin, one at a time; the tags, note and sources of each one
	// that went move to the file kept. Each must be in the kept file's
	// group as it is found now and a pair of it (DuplicateCopy.Pairs, or a
	// pair the owner keeps), or it stays with ReasonNotDuplicate. A file
	// the bin refuses stays as it is, with its row. The call fails as a
	// whole only when deleting is off or the file kept is not on disk as
	// it was listed (ReasonKeptChanged).
	// When a copy's row was folded, tags.changed names the file kept and
	// sources.changed is sent. The copies moved, with what was folded, are
	// one step of undo: undone, they come back from the recycle bin with
	// their tags, note, batch and collections.
	RemoveDuplicates(keep int64, remove []int64) (RemoveDuplicatesResult, error)
	// ExactBulk is what KeepSuggestedInExact would do for the query: the
	// totals its question names (board 173).
	ExactBulk(ctx context.Context, q DuplicateQuery) (DuplicateBulk, error)
	// KeepSuggestedInExact keeps the suggested copy (DuplicateGroup.Keep)
	// in every exact group the query shows, whatever its kind, and moves
	// the other copies that are open pairs of it to the recycle bin, as
	// RemoveDuplicates; copies marked Keep stay. Near groups never take
	// part. One step of undo for them all. Fails as a whole while deleting
	// is off.
	KeepSuggestedInExact(q DuplicateQuery) (DuplicateBulkResult, error)
}
