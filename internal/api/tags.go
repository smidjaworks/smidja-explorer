package api

// Tags and review

type TagDTO struct {
	ID      int64    `json:"id"`
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Parent  int64    `json:"parent"` // a character's series; 0 = none
	Count   int      `json:"count"`  // files in the library that carry it, confirmed
	Aliases []string `json:"aliases"`
	// Description says what an image with the tag shows (ADR 0036).
	Description string `json:"description"`
}

// TagCount is how many files of a set carry a tag, confirmed.
type TagCount struct {
	Tag   int64 `json:"tag"`
	Count int   `json:"count"`
}

// TagAPI is tagging by hand (phase 1c, ADR 0034). The UI keeps the whole
// vocabulary and matches what is typed itself. The tag manager of phase 3
// adds renaming, merging, kinds and aliases; the review screen adds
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
}

type ReviewItemDTO struct {
	ID      int64   `json:"id"`
	Kind    string  `json:"kind"` // "conflict", "unsure", "unresolved", "new_tag"
	File    int64   `json:"file"`
	Tag     int64   `json:"tag"`
	RawText string  `json:"rawText"`
	Score   float64 `json:"score"`
	Detail  string  `json:"detail"`
}

// ReviewGroup is one line of the review screen: a tag and the files it is
// suggested for.
type ReviewGroup struct {
	Tag   TagDTO  `json:"tag"`
	Files []int64 `json:"files"`
}

type ReviewAPI interface {
	Groups(limit int) ([]ReviewGroup, error)
	Items(kind string, limit int) ([]ReviewItemDTO, error)
	Resolve(id int64, accept bool) error
}
