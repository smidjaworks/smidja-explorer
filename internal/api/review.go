package api

import "context"

// The review screen of phase 3 (ADR 0045 §7, board 4): what the merge
// proposed, grouped across files, and the owner's answers. Kinds are
// "suggested", "unsure", "conflict", "unresolved" (a new name) and
// "recheck" (Check again, ADR 0049 §7).

// ReviewCount is how much waits in the review screen: suggestions, unsure
// items, conflicts, and new names (each name once), and Files, how many
// files have any of them, each once. It comes in counts.changed when it
// changes, and is what Counts returns (ADR 0051).
type ReviewCount struct {
	// AsOf is the library's write sequence the counts include.
	AsOf      int64 `json:"asOf"`
	Suggested int   `json:"suggested"`
	Unsure    int   `json:"unsure"`
	Conflicts int   `json:"conflicts"`
	NewNames  int   `json:"newNames"`
	// NewNamesFromSites are the new names that came with a site: the tag
	// manager's "Names from sites".
	NewNamesFromSites int `json:"newNamesFromSites"`
	// Recheck are the Check again items: tags the owner confirmed that
	// lost their support when an other name was split off (ADR 0049 §7).
	Recheck int `json:"recheck"`
	Total   int `json:"total"`
	Files   int `json:"files"`
	// Waiting are the taggers' general names under the 20-file gate (ADR
	// 0047 §3): not in review until a tagger gives each on 20 files.
	Waiting int `json:"waiting"`
}

// IgnoredName is a name the merge drops, by key, and whether it is one
// of the built-in housekeeping names or the owner's.
type IgnoredName struct {
	Key     string `json:"key"`
	BuiltIn bool   `json:"builtIn"`
}

// ReviewGroup is one line of the review screen: the files of one kind
// that share a key.
type ReviewGroup struct {
	Kind string `json:"kind"`
	Key  string `json:"key"`
	// Tags is the tag of a suggestion or an unsure item, the candidates of
	// a conflict by ID; empty for a new name.
	Tags []int64 `json:"tags"`
	// Name and Type are a new name as found and the kind proposed for it;
	// Type is the tags' kind otherwise. For Check again, Name is the other
	// name that was split off.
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
	// KindSource says, for a new name, whether a source stated its kind
	// ("stated") or the merge guessed it ("guessed"); KindReason is the
	// guess's reason code (ADR 0049 §5), empty when stated or not known.
	KindSource string `json:"kindSource"`
	KindReason string `json:"kindReason"`
	// From is, for a new name, where it came from on the group's first
	// file: the first piece of evidence behind it, with no score; nil when
	// none is read.
	From *NameFrom `json:"from"`
	// Pair is, for a new name, the translated name it came with (a pixiv
	// tag and its translation), by key; empty when none.
	Pair string `json:"pair"`
}

// NameFrom is where a new name came from, in the codes of Evidence:
// its producer, the sidecar's format, what of it, and the text as written.
type NameFrom struct {
	Producer string `json:"producer"`
	Format   string `json:"format"`
	From     string `json:"from"`
	Text     string `json:"text"`
}

// ReviewGroupPage is a page of groups with how many there are.
type ReviewGroupPage struct {
	Groups []ReviewGroup `json:"groups"`
	Total  int           `json:"total"`
}

// ReviewFile is one file of a group: the item that put it there (0 for
// a suggestion), its confidence, 0 to 1, and the producers behind it,
// sorted (the codes of Evidence).
type ReviewFile struct {
	File      int64    `json:"file"`
	Item      int64    `json:"item"`
	Score     float64  `json:"score"`
	Producers []string `json:"producers"`
}

// Evidence is one piece of evidence behind a candidate ("Why"): its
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
//
// The match by face's (producer "face_match", ADR 0065 §7) is as the
// classifier's with Rule "centroid" or "linear": Model is the face
// recogniser's ID, Positives the example faces and Negatives the faces
// that are not the person, and Face the box of the face that matched, as
// fractions of the picture; no other producer sets Face.
type Evidence struct {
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
	// Source is, for the resolver's, the producer of the new name it read
	// (Text), Format that source's format: "sidecar" and "txt".
	Source string  `json:"source"`
	Face   FaceBox `json:"face"`
}

// Candidate is a tag an item proposes (0 for a new name) with its
// confidence and its evidence.
type Candidate struct {
	Tag      int64      `json:"tag"`
	Score    float64    `json:"score"`
	Evidence []Evidence `json:"evidence"`
}

// ReviewEntry is one thing waiting on a file: a suggestion, an unsure
// item, a conflict or a new name; or, of kind "ignored", a name of its
// evidence the merge drops as ignored, with Item and Score 0 and one
// candidate holding its evidence. Disagreed are the candidates of the same
// single-valued kind that lost to a suggestion or an unsure item.
type ReviewEntry struct {
	Kind       string      `json:"kind"`
	Key        string      `json:"key"`
	Item       int64       `json:"item"` // 0 for a suggestion
	Type       string      `json:"type"`
	Name       string      `json:"name"` // a new name as found
	Score      float64     `json:"score"`
	Candidates []Candidate `json:"candidates"`
	Disagreed  []Candidate `json:"disagreed"`
	// Series are, for a new character name a tagger gave, the series its
	// map proposes.
	Series []string `json:"series"`
}

// FileReview is everything waiting on one file. Due is true while the
// file waits for the merge: with no entries, it is not read yet rather
// than with nothing waiting.
type FileReview struct {
	File    int64         `json:"file"`
	Entries []ReviewEntry `json:"entries"`
	Due     bool          `json:"due"`
}

// NewTag makes a tag of a new name: its key, and the name and kind the
// owner settled on (ADR 0049 §3, §9). KeepKey keeps the key as the new
// tag's other name ("Keep … as another name"), when it differs from the
// name and the kind is not one a source stated otherwise. Series are a new
// character's series, by tag ID.
type NewTag struct {
	Key     string  `json:"key"`
	Name    string  `json:"name"`
	Kind    string  `json:"kind"`
	KeepKey bool    `json:"keepKey"`
	Series  []int64 `json:"series"`
}

// ReviewAPI is the review screen. Every answer is one call and one
// transaction, however many files it covers; the UI asks before one of
// more than 100 files until undo (phase 3b). An answer sends tags.changed
// for its files; the files are merged again at once, and counts.changed
// brings the review counts. An answer returns the sequence of its write:
// the review screen keeps its own number until counts.changed brings the
// counts as of it (ADR 0051 §4).
type ReviewAPI interface {
	// Counts says how much waits: the counts held, at once.
	Counts() (ReviewCount, error)
	// Seq is the library's write sequence now, for an answer that returns
	// something else (CreateTags, MapToNewTag).
	Seq() int64
	// Groups lists the groups of one kind that the query keeps, in its
	// order (the most files first without one), from offset, at most
	// limit; Total counts the groups kept.
	Groups(ctx context.Context, kind string, q ReviewQuery, offset, limit int) (ReviewGroupPage, error)
	// GroupFiles lists the files of one group, the most confident first.
	GroupFiles(kind, key string) ([]ReviewFile, error)
	// NameRead is what the description model in use read a new name as,
	// over the name's files (board 92, Q4).
	NameRead(key string) (NameRead, error)
	// FileReview lists everything waiting on one file, with its evidence.
	FileReview(file int64) (FileReview, error)
	// Confirm confirms a tag on files; Reject rejects it, and it is never
	// suggested for them again.
	Confirm(files []int64, tag int64) (int64, error)
	Reject(files []int64, tag int64) (int64, error)
	// ConfirmFile confirms tags on one file, in one call: the viewer's
	// "Confirm all" and the review pane's "Confirm N suggested".
	ConfirmFile(file int64, tags []int64) (int64, error)
	// Pick answers a conflict on files: chosen, one of the key's
	// candidates, is confirmed and the others rejected; 0 rejects them all
	// (Neither).
	Pick(files []int64, key string, chosen int64) (int64, error)
	// MapName makes a new name another name of a tag (an alias); every
	// file that has it then gets the tag suggested. A name whose kind a
	// source stated is refused for a tag of another kind with
	// alias_kind_mismatch (ADR 0049 §3); a guessed kind is no obstacle.
	MapName(key string, tag int64) (int64, error)
	// CreateTags makes a tag of each new name, of its kind, and returns
	// them, in one step. It never takes an existing tag: a name a tag of
	// that kind has is refused with tag_name_taken, and one that is a tag's
	// other name with tag_name_is_alias, unless the sources state it as this
	// kind and that tag is of another; both name the tag, and nothing is
	// made (ADR 0049 §3).
	CreateTags(names []NewTag) ([]Tag, error)
	// MapToNewTag is the last row of "Another name for…" (board 49): a
	// tag of the kind and name is made and the new name becomes its other
	// name, in one step. A name is refused as CreateTags refuses it.
	MapToNewTag(key, kind, name string) (Tag, error)
	// Recheck answers Check again for the tag on files: keep leaves it
	// confirmed, otherwise it is taken off them; the items go either way.
	Recheck(files []int64, tag int64, keep bool) (int64, error)
	// NotATag ignores names: the merge drops them from then on.
	NotATag(keys []string) (int64, error)
	// StopIgnoring takes a name off the ignored names; every library file
	// is merged again.
	StopIgnoring(key string) error
	// Ignored lists the ignored names: the owner's, then the built-in
	// ones, each by key. A name is ignored by hand with NotATag.
	Ignored() ([]IgnoredName, error)
}

// ReviewQuery narrows and orders the groups of one kind (board 50).
// FromSites keeps the new names that came with a site (the tag manager's
// "Names from sites"); Find matches, folded as search folds, a tag's name
// or other names, or a new name as found and the series proposed with it;
// Type keeps one kind of tag; Site the groups with a file from that site;
// From the groups with a file found from that source (From* codes). Sort
// is one of the ReviewSort* keys, "" for the most files first. The kinds
// of tag stay grouped in the kind order, except for new names, which are
// one table; the sort orders the groups within each kind.
type ReviewQuery struct {
	FromSites bool   `json:"fromSites"`
	Find      string `json:"find"`
	Type      string `json:"type"`
	Site      string `json:"site"`
	From      string `json:"from"`
	Sort      string `json:"sort"`
	Desc      bool   `json:"desc"`
}

// Where a group was found from (ReviewQuery.From).
const (
	FromSidecar  = "sidecar"  // a sidecar file
	FromKeyword  = "keyword"  // the file's embedded keywords
	FromFilename = "filename" // the file's name
	FromDownload = "download" // the download record: the recorded origin or the post
	FromTagger   = "tagger"   // an image tagger
	FromExamples = "examples" // the owner's examples (the classifier's centroid and linear rules)
	// FromDescription is the tags' descriptions (the classifier's phrase rule).
	FromDescription = "description"
	// FromCaptionMatch is the pictures' descriptions matched against the
	// tags (board 111): "Its description".
	FromCaptionMatch = "caption_match"
	// FromFace is a person's face, matched against the faces of the
	// owner's examples (ADR 0065 §7).
	FromFace = "face"
	// FromTaggerModel starts the code of one tagger: "tagger:" and its model's ID.
	FromTaggerModel = "tagger:"
	// FromMatcherModel and FromResolverModel start the codes of a
	// description model's two ways of finding (board 92): what it checked
	// against a tag's description, and the new names it read as a tag;
	// each followed by its model's ID.
	FromMatcherModel  = "matcher:"
	FromResolverModel = "resolver:"
)

// ReviewSources are the models "Found from" names (board 60): the
// taggers whose evidence the merge counts, by model ID, and the image
// model whose embedding the classifier's rules read, "" when none; the
// description model whose checks and readings of new names count, ""
// when none (board 92); the face recogniser whose vectors the match by
// face reads, "" when none (ADR 0065 §7).
type ReviewSources struct {
	Taggers    []string `json:"taggers"`
	Embedder   string   `json:"embedder"`
	Describer  string   `json:"describer"`
	Recogniser string   `json:"recogniser"`
}

// NameRead is what the description model read a new name as (board 92,
// Q4): the model, the tag it read it as on the most of the name's files,
// and on how many of them; Tag 0 when it read it as none of the tags.
type NameRead struct {
	Model string `json:"model"`
	Tag   int64  `json:"tag"`
	Files int    `json:"files"`
}

// The sort keys of a ReviewQuery.
const (
	ReviewSortName  = "name"
	ReviewSortType  = "type"
	ReviewSortScore = "score"
	ReviewSortFiles = "files"
	ReviewSortSite  = "site"
)
