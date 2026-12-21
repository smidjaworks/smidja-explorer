package contracts

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Merge (ADR 0012, 0045)

// AliasResolver maps a raw tag to a canonical one.
type AliasResolver interface {
	Resolve(raw RawTag) (tag Tag, ok bool)
}

// MergeResult is what the merge step proposes for one file.
type MergeResult struct {
	Assignments []TagAssignment // state is always TagSuggested
	Review      []ReviewItem    // conflicts, low-confidence picks, unresolved raw tags
}

// The leftover resolver (ADR 0012 step 3, 0045 §10): a file's leftovers
// are its new names, the names the merge left unresolved (review items of
// kind unresolved), each with the known tags it may be. The description
// model chooses for each one of its candidates or none, constrained by the
// answer's schema; it cannot name a tag it was not given. A leftover it
// does not map stays a new name for the owner.

// MaxLeftoverCandidates is the most candidates one leftover is given.
const MaxLeftoverCandidates = 8

// Leftover is one name the merge left unresolved on a file: its key, its
// spelling as found, its kind (stated or guessed), and the only tags it
// may be.
type Leftover struct {
	Key        string
	Name       string
	Kind       TagType
	Candidates []Tag
}

// ResolveInput is one file's leftovers, with its descriptions as context.
type ResolveInput struct {
	File      FileID
	Leftovers []Leftover
	Captions  []Caption
}

// LeftoverAnswer is the tag the model chose for a leftover, 0 for none of
// its candidates.
type LeftoverAnswer struct {
	Key string
	Tag TagID
}

// ResolveResult is the answer for one input, in the order given: one
// answer per leftover, in its order.
type ResolveResult struct {
	File    FileID
	Answers []LeftoverAnswer
	Err     error // this input only: an answer cut, unreadable or refused
}

// LeftoverResolver maps leftovers to tags on the description model's
// server. Its Info is the description model's, with Producer resolver.
type LeftoverResolver interface {
	Info() ModelInfo
	// Resolve answers a batch, one result per input in order. Its error is
	// for the whole batch (no server, ctx cancelled).
	Resolve(ctx context.Context, in []ResolveInput) ([]ResolveResult, error)
}

// Resolved is the resolver's evidence for a file (kind resolved): the
// leftovers' keys it was asked, and the tag it chose for each, 0 for none.
// The merge counts a choice only while its key is still a new name on the
// file, at the resolver's trust times that name's confidence.
type Resolved struct {
	Keys []string `json:"k"`
	Tags []TagID  `json:"t"`
}

// ReviewKind is why something needs the owner's attention.
type ReviewKind string

const (
	ReviewConflict   ReviewKind = "conflict"   // producers disagree on a single-valued type
	ReviewUnsure     ReviewKind = "unsure"     // best candidate is below the confidence threshold
	ReviewUnresolved ReviewKind = "unresolved" // raw tags no alias matched: a new name
	ReviewNewTag     ReviewKind = "new_tag"    // reserved: a tag proposed beside the merge; nothing writes it now
	// ReviewSuggested names the suggestions (file_tags rows, state
	// suggested) where the review screen lists them beside the items; no
	// review item has it.
	ReviewSuggested ReviewKind = "suggested"
	// ReviewRecheck is "Check again" (ADR 0049 §7): a tag the owner
	// confirmed on a file that lost its support when one of its other
	// names was split off. Raw holds that other name. Only the owner's
	// answer (PutRecheck, ResolveRecheck) writes or removes one; the merge
	// keeps it.
	ReviewRecheck ReviewKind = "recheck"
)

// Merged says whether the merge writes the items of a kind, and replaces
// them on every merge of their file: the resolver's new_tag items and
// Check again are kept.
func (k ReviewKind) Merged() bool { return k != ReviewNewTag && k != ReviewRecheck }

// KeptReviewKinds are the kinds the merge never replaces.
var KeptReviewKinds = []ReviewKind{ReviewNewTag, ReviewRecheck}

// ReviewItem is one entry of the review screen beyond plain suggestions.
type ReviewItem struct {
	ID   ReviewID
	File FileID
	Kind ReviewKind
	// Type is the kind of tag: of the candidates of a conflict or an
	// unsure item, the kind proposed for a new name.
	Type TagType
	// Candidates are the tags of a conflict or of an unsure item, each with
	// its confidence and producers. A new name has one, with Tag 0: its own
	// confidence and producers.
	Candidates []TagAssignment
	Raw        []RawTag // for unresolved: the raw tags that gave the name
	Proposed   *Tag     // for unresolved and new_tag: the tag it would be
	// Key is what the item is grouped by across files: the name's key for a
	// new name, ReviewKey of its tags otherwise. Score is its confidence,
	// the best candidate's.
	Key   string
	Score float32
	// KindSource says whether a source stated the kind of a new name or
	// the merge guessed it (ADR 0049 §5); empty on the other items.
	KindSource KindSource
}

// ReviewKey is the key of an item of these tags, unsure (one) or a
// conflict (several, by ID): ",3," or ",3,9,".
func ReviewKey(tags []TagID) string {
	var b strings.Builder
	b.WriteByte(',')
	for _, t := range tags {
		b.WriteString(strconv.FormatInt(int64(t), 10))
		b.WriteByte(',')
	}
	return b.String()
}

// ReviewKeyTags reads the tags of a ReviewKey; a key of a new name gives
// none.
func ReviewKeyTags(key string) []TagID {
	if !strings.HasPrefix(key, ",") || !strings.HasSuffix(key, ",") {
		return nil
	}
	var out []TagID
	for _, part := range strings.Split(strings.Trim(key, ","), ",") {
		n, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil
		}
		out = append(out, TagID(n))
	}
	return out
}

// MergeTicket is a file due for the merge with the mark it was taken with.
type MergeTicket struct {
	File FileID
	Mark int64
}

// MergeInput is what the merge reads of one file: its evidence and the
// tags the owner decided on it (confirmed or rejected), which it leaves
// alone.
type MergeInput struct {
	File     FileID
	Kind     MediaKind // what the file is: a tag for other files is not suggested on it (ADR 0053)
	Evidence []Evidence
	Decided  []TagAssignment
}

// MergeOutput is the merge of one file, for the mark it was taken with.
type MergeOutput struct {
	File   FileID
	Mark   int64
	Result MergeResult
}

// ReviewCounts is how much waits in the review screen, in the library
// folders' files that are on disk: suggestions (rows), unsure items,
// conflicts, and new names (keys, each counted once). Files is how many
// files have anything waiting, each once.
type ReviewCounts struct {
	Suggested int
	Unsure    int
	Conflicts int
	NewNames  int
	// NewNamesFromSites are the new names that came with a site: those
	// whose group has a site (ReviewGroup.Site).
	NewNamesFromSites int
	// Recheck are the Check again items (ADR 0049 §7).
	Recheck int
	Files   int
}

// ReviewFilter narrows the groups ReviewGroups lists. FromSites keeps the
// groups of review items whose files came from a known site, as
// ReviewGroup.Site says: the tag manager's "Names from sites" (ADR 0045 §4).
// Site keeps the groups of review items with a file from that site (a
// site's ID); From the groups with a file whose evidence has one of those
// producers (board 50, "Found from"). Models and Rules narrow From to
// some models' evidence (board 60): Models keeps the files with evidence
// of one of From's producers whose Model is one of them (a tagger's ID);
// Rules keeps the files whose classifier evidence by one of these rule
// kinds scores the group's tag. Each keeps whole groups.
type ReviewFilter struct {
	FromSites bool
	Site      string
	From      []string
	Models    []string
	Rules     []RuleKind
	Nsfw      NsfwChoice // which files count, as in ReviewCounts
}

// Total is everything that waits.
func (r ReviewCounts) Total() int {
	return r.Suggested + r.Unsure + r.Conflicts + r.NewNames + r.Recheck
}

// ReviewGroup is one line of the review screen: the files of one kind
// that share a key. For suggestions the key is ReviewKey of the tag.
type ReviewGroup struct {
	Kind  ReviewKind
	Key   string
	Type  TagType // the kind of tag; for a new name, the one proposed
	Name  string  // a new name, as it was found
	Files int
	// Score is the group's typical confidence: the mean of its files'.
	Score float32
	// Site is, for a review item's group, the site most of its files came
	// from (their last read of sources), the first by ID on a tie; empty
	// when none of them has a known site, and for suggestions.
	Site string
	// KindSource is, for a new name, whether its kind was stated by a
	// source or guessed (ADR 0049 §5): stated when any of its items says
	// so. Name is, for Check again, the other name that was split off.
	KindSource KindSource
	// Sample is a file of the group, the lowest ID: the one whose evidence
	// says where a new name came from.
	Sample FileID
}

// ReviewEntry is one file of a group, with the item that put it there (0
// for a suggestion), its confidence, and the producers behind it: the
// suggestion's, or those of every candidate of the item, each once, sorted.
type ReviewEntry struct {
	File      FileID
	Item      ReviewID
	Score     float32
	Producers []string
}

// ItemProducers are the producers behind a review item: those of every
// candidate, each once, sorted.
func ItemProducers(candidates []TagAssignment) []string {
	out := []string{}
	for _, cand := range candidates {
		for _, p := range cand.Producers {
			if !slices.Contains(out, p) {
				out = append(out, p)
			}
		}
	}
	slices.Sort(out)
	return out
}

// TagDecision is the owner's answer for one tag: confirmed or rejected.
type TagDecision struct {
	Tag   TagID
	State TagState
}

// IgnoredName is the owner's word on a name the merge drops: Ignored
// false keeps a name of the built-in list.
type IgnoredName struct {
	Key     string
	Ignored bool
	At      time.Time
}

// MergeStore keeps what the merge needs and writes (ADR 0045 §6, §7).
type MergeStore interface {
	// MarkMergeDue marks files due for the merge; front puts them before
	// the others. Every write of evidence marks its files itself, in its
	// transaction: PutEvidence, SaveSourceRead, UpsertScan dropping the
	// content evidence, AttachFile, MergeDuplicate. A file marked again
	// takes a new mark and keeps front once set. The files of one call are
	// marked in the order of their IDs. Unknown files are left out.
	MarkMergeDue(ctx context.Context, files []FileID, front bool) error
	// MarkMergeDueFor marks due, at the front, the files a change of the
	// vocabulary touches: those with a suggestion of one of the tags or a
	// review item naming one, and those with a new-name item of one of
	// the keys.
	MarkMergeDueFor(ctx context.Context, tags []TagID, keys []string) error
	// MarkAllMergeDue marks every file of the library folders (on disk, not
	// deleted) due: the rules changed.
	MarkAllMergeDue(ctx context.Context) error
	// MergeDue lists up to limit files due, front first, then in the order
	// they were marked. A mark of a file outside the library folders,
	// missing or deleted is dropped instead: it is merged once its
	// evidence is written again.
	MergeDue(ctx context.Context, limit int) ([]MergeTicket, error)
	// IsMergeDue says whether a file waits for the merge: it has a mark
	// and is one the merge reads (in a library folder, on disk, not
	// deleted). It drops no mark; an unknown file is not due.
	IsMergeDue(ctx context.Context, file FileID) (bool, error)
	// CountMergeDue says how many files wait for the merge, as IsMergeDue
	// says of each: what the Queue's line counts as due (board 6).
	CountMergeDue(ctx context.Context) (int, error)
	// MergeInputs reads what the merge needs of each file, in the order
	// given; an unknown file is left out.
	MergeInputs(ctx context.Context, files []FileID) ([]MergeInput, error)
	// SaveMerges stores merges in one transaction. For each file, its
	// suggested rows and its review items but new_tag ones are replaced by
	// the result's; a confirmed or rejected row is never changed. Its mark
	// is cleared when it is still the one taken. It returns the files whose
	// suggestions or items changed, in order of ID. An unknown file is
	// left out.
	SaveMerges(ctx context.Context, out []MergeOutput) ([]FileID, error)

	// ReviewCounts says how much waits in the review screen, on the files
	// nsfw takes.
	ReviewCounts(ctx context.Context, nsfw NsfwChoice) (ReviewCounts, error)
	// ReviewGroups lists the groups of one kind, the most files first, then
	// by key, from offset, at most limit, with how many there are. Only the
	// library folders' files on disk count, as in ReviewCounts.
	// The filter keeps, for new names, the groups that came with a site.
	ReviewGroups(ctx context.Context, kind ReviewKind, f ReviewFilter, offset, limit int) ([]ReviewGroup, int, error)
	// ReviewGroupFiles lists the files of one group, as ReviewGroups counts
	// them, the most confident first, then by ID.
	ReviewGroupFiles(ctx context.Context, kind ReviewKind, key string) ([]ReviewEntry, error)
	// ReviewOf lists the review items of one file, by ID.
	ReviewOf(ctx context.Context, file FileID) ([]ReviewItem, error)
	// SettleTags is the owner's answer in review, for every file at once,
	// in one transaction. Each decision sets its tag's row on each file: a
	// confirmed one gains the producer manual, and both keep their
	// confidence and producers; a file without the row gets one, from the
	// candidate of its review item when it has one. The unsure and conflict
	// items of the files naming one of the tags go, and the files are
	// marked due at the front. Unknown files are left out; an unknown tag
	// is ErrNoRow.
	SettleTags(ctx context.Context, step StepID, files []FileID, decisions []TagDecision) error

	// IgnoredNames lists the owner's words on ignored names, by key.
	IgnoredNames(ctx context.Context) ([]IgnoredName, error)
	// SetIgnored stores the owner's word on a name, keyed by the caller
	// (tagkey.Alias).
	SetIgnored(ctx context.Context, step StepID, key string, ignored bool) error
}
