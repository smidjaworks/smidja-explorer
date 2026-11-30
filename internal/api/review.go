package api

// The review screen of phase 3 (ADR 0045 §7, board 4): what the merge
// proposed, grouped across files, and the owner's answers. Kinds are
// "suggested", "unsure", "conflict" and "unresolved" (a new name).

// ReviewCount is how much waits in the review screen: suggestions, unsure
// items, conflicts, and new names (each name once), and Files, how many
// files have any of them, each once. It is the payload of review.count,
// sent when it changes, and what Counts returns.
type ReviewCount struct {
	Rev
	Suggested int `json:"suggested"`
	Unsure    int `json:"unsure"`
	Conflicts int `json:"conflicts"`
	NewNames  int `json:"newNames"`
	// NewNamesFromSites are the new names that came with a site: the tag
	// manager's "Names from sites".
	NewNamesFromSites int `json:"newNamesFromSites"`
	Total             int `json:"total"`
	Files             int `json:"files"`
	// Waiting are the taggers' general names under the 20-file gate (ADR
	// 0047 §3): not in review until a tagger gives each on 20 files.
	Waiting int `json:"waiting"`
}

// IgnoredNameDTO is a name the merge drops, by key, and whether it is one
// of the built-in housekeeping names or the owner's.
type IgnoredNameDTO struct {
	Key     string `json:"key"`
	BuiltIn bool   `json:"builtIn"`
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
	// Score is the group's typical confidence, the mean of its files', 0
	// to 1.
	Score float64 `json:"score"`
	// Site and SiteName are, for an item's group, the site most of its
	// files came from: its ID in the list and its own name. Empty when
	// none is known, and for suggestions.
	Site     string `json:"site"`
	SiteName string `json:"siteName"`
	// Series are, for a new character name a tagger gave, the series its
	// map proposes; created with it, unless a tag has them.
	Series []string `json:"series"`
}

// ReviewGroupPage is a page of groups with how many there are.
type ReviewGroupPage struct {
	Groups []ReviewGroupDTO `json:"groups"`
	Total  int              `json:"total"`
}

// ReviewFileDTO is one file of a group: the item that put it there (0 for
// a suggestion), its confidence, 0 to 1, and the producers behind it,
// sorted (the codes of EvidenceDTO).
type ReviewFileDTO struct {
	File      int64    `json:"file"`
	Item      int64    `json:"item"`
	Score     float64  `json:"score"`
	Producers []string `json:"producers"`
}

// EvidenceDTO is one piece of evidence behind a candidate ("Why"): its
// producer (a code: "sidecar", "embedded_metadata", "filename", "origin",
// "source_post"), the sidecar's format ("txt", "json", "yaml"), what of it
// ("tag", "keyword", "creator", "artist", "name_tag"), the text as written,
// and what it gives, 0 to 1.
//
// The models' evidence (producers "tagger" and "classifier", ADR 0047 §3,
// §8) adds Model, the model's ID, which the UI names by its catalogue
// entry, and Raw, the model's own score before its trust, 0 to 1. The
// classifier's adds its rule: Rule "phrase" is the tag's description,
// "centroid" and "linear" the owner's examples, with Positives confirmed
// and Negatives rejected.
type EvidenceDTO struct {
	Producer  string  `json:"producer"`
	Format    string  `json:"format"`
	From      string  `json:"from"`
	Text      string  `json:"text"`
	Score     float64 `json:"score"`
	Model     string  `json:"model"`
	Raw       float64 `json:"raw"`
	Rule      string  `json:"rule"`
	Positives int     `json:"positives"`
	Negatives int     `json:"negatives"`
}

// CandidateDTO is a tag an item proposes (0 for a new name) with its
// confidence and its evidence.
type CandidateDTO struct {
	Tag      int64         `json:"tag"`
	Score    float64       `json:"score"`
	Evidence []EvidenceDTO `json:"evidence"`
}

// ReviewEntryDTO is one thing waiting on a file: a suggestion, an unsure
// item, a conflict or a new name; or, of kind "ignored", a name of its
// evidence the merge drops as ignored, with Item and Score 0 and one
// candidate holding its evidence. Disagreed are the candidates of the same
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
	// Series are, for a new character name a tagger gave, the series its
	// map proposes.
	Series []string `json:"series"`
}

// FileReviewDTO is everything waiting on one file. Due is true while the
// file waits for the merge: with no entries, it is not read yet rather
// than with nothing waiting.
type FileReviewDTO struct {
	File    int64            `json:"file"`
	Entries []ReviewEntryDTO `json:"entries"`
	Due     bool             `json:"due"`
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
	// offset, at most limit. With fromSites, only the groups of new names
	// that came with a site.
	Groups(kind string, fromSites bool, offset, limit int) (ReviewGroupPage, error)
	// GroupFiles lists the files of one group, the most confident first.
	GroupFiles(kind, key string) ([]ReviewFileDTO, error)
	// FileReview lists everything waiting on one file, with its evidence.
	FileReview(file int64) (FileReviewDTO, error)
	// Confirm confirms a tag on files; Reject rejects it, and it is never
	// suggested for them again.
	Confirm(files []int64, tag int64) error
	Reject(files []int64, tag int64) error
	// ConfirmFile confirms tags on one file, in one call: the viewer's
	// "Confirm all" and the review pane's "Confirm N suggested".
	ConfirmFile(file int64, tags []int64) error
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
	// Ignored lists the ignored names: the owner's, then the built-in
	// ones, each by key. A name is ignored by hand with NotATag.
	Ignored() ([]IgnoredNameDTO, error)
}
