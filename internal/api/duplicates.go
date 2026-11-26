package api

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
	// chain of near copies, A like B like C, A and C are no pair.
	Pairs []int64 `json:"pairs"`
}

// Why the copy suggested to keep was chosen (DuplicateGroup.KeepReason).
const (
	KeepLargest = "largest"      // the largest file
	KeepOwned   = "tags_or_note" // as large as another, and it has tags or a note
	KeepOldest  = "oldest"       // as large and as owned: the longest on this disk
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
	ReasonFoldFailed    = "fold_failed"     // recycled, but its tags and note stayed on its hidden row
	ReasonTooFewFiles   = "too_few_files"   // an answer needs two different files
)

// DuplicatesAPI is the duplicates screen. Removing a copy is a delete
// (ADR 0033): it needs the switch in the settings and goes only to the
// recycle bin.
type DuplicatesAPI interface {
	// DuplicateGroups lists the groups not answered yet, exact ones first,
	// from offset, at most limit of them (20 when limit is 0 or less, 100
	// at most).
	DuplicateGroups(offset, limit int) (DuplicatePage, error)
	// DuplicateCount is how many groups DuplicateGroups has, for the
	// sidebar. It finds them all, about a quarter of a second for 150,000
	// files, so the UI counts after walks and actions, not on every event.
	DuplicateCount() (int, error)
	// KeepAllDuplicates remembers that the owner keeps every one of the
	// files, so they are not offered together again.
	KeepAllDuplicates(ids []int64) error
	// NotTheSamePicture remembers that two files only look alike.
	NotTheSamePicture(a, b int64) error
	// RemoveDuplicates keeps one file and moves each of the others to the
	// recycle bin, one at a time; the tags, note and sources of each one
	// that went move to the file kept. Each must be in the kept file's
	// group as it is found now and a pair of it (DuplicateCopy.Pairs), or
	// it stays with ReasonNotDuplicate. A file the bin refuses stays as it
	// is, with its row. The call fails as a whole only when deleting is
	// off or the file kept is not on disk. When a copy's row was folded,
	// tags.changed names the file kept and sources.changed is sent.
	RemoveDuplicates(keep int64, remove []int64) (RemoveDuplicatesResult, error)
}
