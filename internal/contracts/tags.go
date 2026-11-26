package contracts

import (
	"slices"
	"time"
)

// Tags (ADR 0010, 0013)

// TagType separates the kinds of thing a tag can name. Medium and subject are
// the two categorisation facets.
type TagType string

const (
	TagCharacter TagType = "character"
	TagSeries    TagType = "series"
	TagArtist    TagType = "artist"
	TagGeneral   TagType = "general"
	TagMedium    TagType = "medium"  // photo, illustration, sketch, 3d, ... exactly one per file
	TagSubject   TagType = "subject" // cosplay, portrait, nature, ... several per file
)

// Tag is a canonical tag. Names are stored once and referenced by ID.
type Tag struct {
	ID     TagID
	Type   TagType
	Name   string
	Parent TagID // a character's series; 0 if none
	// Description says what an image with the tag shows (ADR 0036). PutTag
	// stores it with a new tag and never changes it; SetTagDescription does.
	Description string
}

// Alias maps a raw spelling (another language, a hashtag, a booru tag, a typo)
// to a canonical tag.
type Alias struct {
	Text string // normalised by tagkey.Alias: NFKC, lower case, no leading '#', spaces for underscores
	Tag  TagID
}

// TagPair is two tags, the lower ID first (NewTagPair): a pair the tag
// manager points out as possible duplicates, or one the owner answered
// "Not the same" (ADR 0045 §9).
type TagPair struct {
	A, B TagID
}

// NewTagPair is the pair of two tags with the lower ID first.
func NewTagPair(x, y TagID) TagPair {
	if y < x {
		x, y = y, x
	}
	return TagPair{A: x, B: y}
}

// TagState is where a tag on a file stands. Only the owner can confirm or
// reject; the merge step only ever writes suggestions.
type TagState string

const (
	TagSuggested TagState = "suggested"
	TagConfirmed TagState = "confirmed"
	TagRejected  TagState = "rejected"
)

// OnlyTheOwner reports whether the owner alone put a tag on a file: no
// producer but the hand supports it.
func OnlyTheOwner(producers []string) bool {
	for _, p := range producers {
		if p != ProducerManual {
			return false
		}
	}
	return true
}

// TagAssignment is a tag on a file.
type TagAssignment struct {
	File       FileID
	Tag        TagID
	State      TagState
	Confidence float32  // 0..1; 1 for manual tags
	Producers  []string // which evidence producers support it
	UpdatedAt  time.Time
}

// Answered is the producers of a tag the owner answered for in review: a
// confirmed tag gains ProducerManual beside the evidence that suggested
// it (ADR 0045 §7); a rejected one keeps its producers.
func Answered(producers []string, s TagState) []string {
	out := append([]string{}, producers...)
	if s == TagConfirmed && !slices.Contains(out, ProducerManual) {
		out = append(out, ProducerManual)
	}
	if len(out) == 0 {
		out = append(out, ProducerManual)
	}
	return out
}
