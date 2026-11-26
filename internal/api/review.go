package api

// The review screen of phase 3 (ADR 0045 §7, board 4): what the merge
// proposed, grouped across files, and the owner's answers. Kinds are
// "suggested", "unsure", "conflict" and "unresolved" (a new name).

// ReviewCount is how much waits in the review screen: suggestions, unsure
// items, conflicts, and new names (each name once). It is the payload of
// review.count, sent when it changes, and what Counts returns.
type ReviewCount struct {
	Rev
	Suggested int `json:"suggested"`
	Unsure    int `json:"unsure"`
	Conflicts int `json:"conflicts"`
	NewNames  int `json:"newNames"`
	Total     int `json:"total"`
}

// ReviewGroupDTO is one line of the review screen: the files of one kind
// that share a key.
type ReviewGroupDTO struct {
	Kind string `json:"kind"`
	Key  string `json:"key"`
	// Tags is the tag of a suggestion or an unsure item, the candidates of
	// a conflict by ID; empty for a new name.
	Tags []int64 `json:"tags"`
	// Name and Type are a new name as found and the kind proposed for it;
	// Type is the tags' kind otherwise.
	Name  string `json:"name"`
	Type  string `json:"type"`
	Files int    `json:"files"`
}

// ReviewGroupPage is a page of groups with how many there are.
type ReviewGroupPage struct {
	Groups []ReviewGroupDTO `json:"groups"`
	Total  int              `json:"total"`
}

// ReviewFileDTO is one file of a group: the item that put it there (0 for
// a suggestion) and its confidence, 0 to 1.
type ReviewFileDTO struct {
	File  int64   `json:"file"`
	Item  int64   `json:"item"`
	Score float64 `json:"score"`
}

// EvidenceDTO is one piece of evidence behind a candidate ("Why"): its
// producer (a code: "sidecar", "embedded_metadata", "filename", "origin",
// "source_post"), the sidecar's format ("txt", "json", "yaml"), what of it
// ("tag", "keyword", "creator", "artist", "name_tag"), the text as written,
// and what it gives, 0 to 1.
type EvidenceDTO struct {
	Producer string  `json:"producer"`
	Format   string  `json:"format"`
	From     string  `json:"from"`
	Text     string  `json:"text"`
	Score    float64 `json:"score"`
}

// CandidateDTO is a tag an item proposes (0 for a new name) with its
// confidence and its evidence.
type CandidateDTO struct {
	Tag      int64         `json:"tag"`
	Score    float64       `json:"score"`
	Evidence []EvidenceDTO `json:"evidence"`
}

// ReviewEntryDTO is one thing waiting on a file: a suggestion, an unsure
// item, a conflict or a new name. Disagreed are the candidates of the same
// single-valued kind that lost to a suggestion or an unsure item.
type ReviewEntryDTO struct {
	Kind       string         `json:"kind"`
	Key        string         `json:"key"`
	Item       int64          `json:"item"` // 0 for a suggestion
	Type       string         `json:"type"`
	Name       string         `json:"name"` // a new name as found
	Score      float64        `json:"score"`
	Candidates []CandidateDTO `json:"candidates"`
	Disagreed  []CandidateDTO `json:"disagreed"`
}

// FileReviewDTO is everything waiting on one file.
type FileReviewDTO struct {
	File    int64            `json:"file"`
	Entries []ReviewEntryDTO `json:"entries"`
}

// NewTagDTO makes a tag of a new name: its key, and the name and kind the
// owner settled on.
type NewTagDTO struct {
	Key  string `json:"key"`
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// ReviewAPI is the review screen. Every answer is one call and one
// transaction, however many files it covers; the UI asks before one of
// more than 100 files until undo (phase 3b). An answer sends tags.changed
// for its files and review.count; the files are merged again at once.
type ReviewAPI interface {
	// Counts says how much waits.
	Counts() (ReviewCount, error)
	// Groups lists the groups of one kind, the most files first, from
	// offset, at most limit.
	Groups(kind string, offset, limit int) (ReviewGroupPage, error)
	// GroupFiles lists the files of one group, the most confident first.
	GroupFiles(kind, key string) ([]ReviewFileDTO, error)
	// FileReview lists everything waiting on one file, with its evidence.
	FileReview(file int64) (FileReviewDTO, error)
	// Confirm confirms a tag on files; Reject rejects it, and it is never
	// suggested for them again.
	Confirm(files []int64, tag int64) error
	Reject(files []int64, tag int64) error
	// Pick answers a conflict on files: chosen, one of the key's
	// candidates, is confirmed and the others rejected; 0 rejects them all
	// (Neither).
	Pick(files []int64, key string, chosen int64) error
	// MapName makes a new name another name of a tag (an alias); every
	// file that has it then gets the tag suggested.
	MapName(key string, tag int64) error
	// CreateTags makes a tag of each new name, of its kind, and returns
	// them; a name a tag of that kind has takes that tag.
	CreateTags(names []NewTagDTO) ([]TagDTO, error)
	// NotATag ignores names: the merge drops them from then on.
	NotATag(keys []string) error
	// StopIgnoring takes a name off the ignored names; every library file
	// is merged again.
	StopIgnoring(key string) error
	// Ignored lists the ignored names, the built-in ones among them, by key.
	Ignored() ([]string, error)
}
