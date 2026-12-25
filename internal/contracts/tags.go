package contracts

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Tags (ADR 0010, 0013)

// TagType separates the kinds of thing a tag can name (ADR 0049 §1).
// Character, series, person and artist name one particular thing each;
// medium, subject, general and meta describe the image. Medium and subject
// are the two categorisation facets.
type TagType string

const (
	TagCharacter TagType = "character"
	TagSeries    TagType = "series"
	TagPerson    TagType = "person"  // a real person shown: a cosplayer, a model
	TagArtist    TagType = "artist"  // who made the image
	TagMedium    TagType = "medium"  // photo, illustration, sketch, 3d, ... exactly one per file
	TagSubject   TagType = "subject" // cosplay, portrait, nature, ... several per file
	TagGeneral   TagType = "general"
	TagMeta      TagType = "meta" // about the file, not its content: official art, a scan
)

// TagKinds are the kinds in the kind order, the order every list of kinds
// follows (ADR 0049 §1).
var TagKinds = []TagType{TagCharacter, TagSeries, TagPerson, TagArtist, TagMedium, TagSubject, TagGeneral, TagMeta}

// Tag is a canonical tag. Names are stored once and referenced by ID.
type Tag struct {
	ID   TagID
	Type TagType
	Name string
	// Series are a character's series by ID, nil if none (ADR 0049 §4).
	// Tags fills them; PutTag never writes them, SetSeries does.
	Series []TagID
	// Description says what an image with the tag shows (ADR 0036). PutTag
	// stores it with a new tag and never changes it; SetTagDescription does.
	Description string
	// Media says which files the tag is for (ADR 0053); "" reads as
	// TagForAny. PutTag stores it with a new tag and never changes it;
	// SetTagMedia does.
	Media TagMedia
	// ByFace says the tag is also matched by face (ADR 0065 §6): on a
	// person only, off on a new tag. PutTag never switches it on and
	// switches it off when a tag stops being a person; SetTagByFace
	// changes it.
	ByFace bool
	// Builtin names a tag that comes with the app: TagNsfw, or "" for any
	// other. It is never renamed, merged into another, given another kind
	// or deleted (ErrBuiltinTag), and it has its name in every kind: PutTag
	// and TagNamed give it for that name whatever the type, and no other
	// tag takes the name or has it as an alias. PutTag never writes it.
	Builtin string
}

// Alias maps a raw spelling (another language, a hashtag, a booru tag, a
// typo) to a canonical tag: another name of the same entity (ADR 0049 §3).
type Alias struct {
	Text string // normalised by tagkey.Alias: NFKC, lower case, no leading '#', spaces for underscores
	Tag  TagID
	// Origin says how the alias was made, Site the site it came from if
	// any; PutAlias keeps both as given.
	Origin AliasOrigin
	Site   string
	// CheckedAt is when the owner answered "It is the same" (CheckAlias);
	// zero if never.
	CheckedAt time.Time
}

// AliasOrigin is how an alias was made (ADR 0049 §3, §11).
type AliasOrigin string

const (
	AliasLegacy AliasOrigin = ""       // made before ADR 0049
	AliasManual AliasOrigin = "manual" // typed in the tag manager
	AliasReview AliasOrigin = "review" // answered in Review
	AliasMerge  AliasOrigin = "merge"  // kept by a merge of two tags
	AliasImport AliasOrigin = "import" // read from an export
	AliasSplit  AliasOrigin = "split"  // kept by "This is a different tag"
)

// AliasTakenError is ErrAliasTaken with the tag that has the text.
type AliasTakenError struct{ Tag TagID }

func (e *AliasTakenError) Error() string {
	return fmt.Sprintf("%v (tag %d)", ErrAliasTaken, e.Tag)
}

func (e *AliasTakenError) Is(target error) bool { return target == ErrAliasTaken }

// TagUse is how many files of a set carry a tag confirmed, and how many
// have it only suggested or as a Not sure item.
type TagUse struct {
	Confirmed int
	Suggested int
}

// TagCooccurrence is another tag confirmed on files that have a tag
// confirmed, with how many library files have both (ADR 0049 §4).
type TagCooccurrence struct {
	Tag   TagID
	Files int
}

// KindSource says whether a source stated the kind of a name or the merge
// guessed it (ADR 0049 §5).
type KindSource string

const (
	KindStated  KindSource = "stated"
	KindGuessed KindSource = "guessed"
)

// NameKind is a count of the name census: on how many files a source
// states the key as the kind (ADR 0049 §11).
type NameKind struct {
	Key   string // tagkey.Alias
	Kind  TagType
	Files int
}

// NamesDue is what a new name census changed: the tags of the aliases put
// under suspicion or taken out of it, and the new names whose guessed kind
// is another.
type NamesDue struct {
	Tags []TagID
	Keys []string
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

// TagState is where a tag on a file stands. Only the owner can reject, and
// confirm by answering or by a rule of theirs (RuleMade); the merge step
// only ever writes suggestions.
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

// SortNameKinds orders one key's stated kinds: the most files first, then
// by kind.
func SortNameKinds(kinds []NameKind) {
	slices.SortFunc(kinds, func(a, b NameKind) int {
		if a.Files != b.Files {
			return b.Files - a.Files
		}
		return strings.Compare(string(a.Kind), string(b.Kind))
	})
}

// TagLink is a web page about a tag the owner keeps with it (ADR 0036,
// board 111): its address, http or https, and a title in the owner's
// words, empty for none. The app opens it in the browser when the owner
// clicks it and never fetches it.
type TagLink struct {
	URL   string
	Title string
}

// MaxTagLinks is the most links a tag keeps.
const MaxTagLinks = 10

// CleanTagLinks are the links as stored: each address and title trimmed,
// an address given twice kept once, the first; false when an address is
// not http or https, or there are more than MaxTagLinks.
func CleanTagLinks(links []TagLink) ([]TagLink, bool) {
	out := make([]TagLink, 0, len(links))
	for _, l := range links {
		l = TagLink{URL: strings.TrimSpace(l.URL), Title: strings.TrimSpace(l.Title)}
		if !WebAddress(l.URL) {
			return nil, false
		}
		if !slices.ContainsFunc(out, func(o TagLink) bool { return o.URL == l.URL }) {
			out = append(out, l)
		}
	}
	return out, len(out) <= MaxTagLinks
}

// JoinTagLinks are into's links, then from's not already among them, at
// most MaxTagLinks: a merge of two tags (board 111, D4).
func JoinTagLinks(into, from []TagLink) []TagLink {
	out := slices.Clone(into)
	for _, l := range from {
		if !slices.ContainsFunc(out, func(o TagLink) bool { return o.URL == l.URL }) {
			out = append(out, l)
		}
	}
	return out[:min(len(out), MaxTagLinks)]
}

// TagMedia says which files a tag is for (ADR 0053): any file, images
// only or videos only. The UI calls it "Applies to".
type TagMedia string

const (
	TagForAny   TagMedia = "any"
	TagForImage TagMedia = "image"
	TagForVideo TagMedia = "video"
)

// TagMedias are the values of TagMedia, in the order the UI lists them.
var TagMedias = []TagMedia{TagForAny, TagForImage, TagForVideo}

// Or is the media, TagForAny if unset.
func (m TagMedia) Or() TagMedia {
	if m == "" {
		return TagForAny
	}
	return m
}

// Valid says whether m is one of TagMedias.
func (m TagMedia) Valid() bool { return slices.Contains(TagMedias, m) }

// Fits says whether a tag for m may be suggested on a file of kind k: a
// tag for images is not for a video, nor a tag for videos for an image.
// Every other pair fits.
func (m TagMedia) Fits(k MediaKind) bool {
	switch m {
	case TagForImage:
		return k != KindVideo
	case TagForVideo:
		return k != KindImage
	}
	return true
}
