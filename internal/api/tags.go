package api

// Tags and review

type TagDTO struct {
	ID      int64    `json:"id"`
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Parent  int64    `json:"parent"` // a character's series; 0 = none
	Count   int      `json:"count"`
	Aliases []string `json:"aliases"`
}

type TagAPI interface {
	Tags(tagType string) ([]TagDTO, error)
	// Complete is the type-ahead: matches names and aliases by prefix.
	Complete(prefix string, limit int) ([]TagDTO, error)
	Create(name, tagType string, parent int64) (TagDTO, error)
	// SetState confirms, rejects or adds a tag on many files at once.
	SetState(files []int64, tag int64, state string) error
	Remove(files []int64, tag int64) error
	Rename(tag int64, name string) error
	Merge(from, into int64) error
	AddAlias(tag int64, alias string) error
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
