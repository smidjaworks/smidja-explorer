package api

// Tags and review

type TagDTO struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Parent int64  `json:"parent"` // a character's series; 0 = none
	Count  int    `json:"count"`  // files in the library that carry it, confirmed
	// Suggested is, in Managed only, the library files that have it only
	// suggested, as the review screen counts them (ADR 0045 §9).
	Suggested int      `json:"suggested"`
	Aliases   []string `json:"aliases"`
	// Description says what an image with the tag shows (ADR 0036).
	Description string `json:"description"`
}

// TagCount is how many files of a set carry a tag, confirmed.
type TagCount struct {
	Tag   int64 `json:"tag"`
	Count int   `json:"count"`
}

// TagPairDTO is two tags that may be the same (ADR 0045 §9), with why:
// "alike" (names alike), "kind" (the same name in two kinds) or "alias"
// (A's name is an other name of B). Otherwise A has the lower ID.
type TagPairDTO struct {
	A      int64  `json:"a"`
	B      int64  `json:"b"`
	Reason string `json:"reason"`
}

// TagAPI is tagging by hand (phase 1c) and the first tag manager (board 32),
// ADR 0034. The UI keeps the whole vocabulary and matches what is typed
// itself. Every change to the vocabulary sends tags.changed with reset, so
// every view reads its tags again. The review screen of phase 3 adds
// confirming and rejecting suggestions.
type TagAPI interface {
	// Tags lists every tag, most used first, then by name.
	Tags() ([]TagDTO, error)
	// Counts says how many of the files carry each tag; a tag none carries is left out.
	Counts(files []int64) ([]TagCount, error)
	// Add puts a tag on files by hand: confirmed at once.
	Add(files []int64, tag int64) error
	// AddNew puts a tag of the given name on files, making it, of the kind
	// General, when there is none of that name.
	AddNew(files []int64, name string) (TagDTO, error)
	// TakeOff takes a tag off files by hand. It is not suggested for them again.
	TakeOff(files []int64, tag int64) error
	// InView counts the tags of the files a filter matches, its own tag
	// filters left out: the sidebar's "Tags in this view".
	InView(f Filter) ([]TagCount, error)
	// SetDescription stores what an image with the tag shows (ADR 0036).
	SetDescription(tag int64, text string) error

	// Managed lists every tag for the tag manager, tags on no file among
	// them, counted over every file of the library, hidden ones too.
	Managed() ([]TagDTO, error)
	// Rename gives a tag another name of the same kind. A name another tag
	// of the kind has is refused with tag_name_taken, naming that tag.
	Rename(tag int64, name string) error
	// SetKind changes a tag's kind, with the same refusal. A tag that stops
	// being a character loses its series; a series that stops being one
	// loses its characters.
	SetKind(tag int64, kind string) error
	// SetSeries sets a character's series; 0 clears it.
	SetSeries(tag int64, series int64) error
	// AddAlias gives a tag another name, normalised (lower case, no '#',
	// spaces for '_'); an alias of another tag is refused with alias_taken.
	AddAlias(tag int64, alias string) error
	// RemoveAlias takes an alias off a tag.
	RemoveAlias(tag int64, alias string) error
	// Merge folds one tag into another: its files, its name and aliases as
	// aliases, its description if into has none. A file that has both keeps
	// the stronger state: confirmed, then rejected, then suggested.
	Merge(from, into int64) error
	// Delete removes a tag from every file, with its aliases. Files stay.
	Delete(tag int64) error
	// DeleteEmpty deletes every tag no file carries, confirmed or
	// suggested, and says how many went: a tag with suggestions alone stays.
	DeleteEmpty() (int, error)
	// Duplicates lists the possible duplicates, by reason, leaving out the
	// pairs answered "Not the same".
	Duplicates() ([]TagPairDTO, error)
	// NotDuplicates keeps the answer "Not the same" for two tags, until
	// either is deleted or merged.
	NotDuplicates(a, b int64) error
	// AnsweredFiles says, by tag type ("general", "character", ...), how
	// many files carry a tag of it the owner confirmed or rejected: what
	// the comparison of taggers needs (board 47, ADR 0047 §3).
	AnsweredFiles() (map[string]int, error)
}
