package api

import "context"

// Tags and review

type Tag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	// Series are a character's series by ID, the lowest first; empty for
	// none (ADR 0049 §4). Characters is, for a series, how many characters
	// it has.
	Series     []int64 `json:"series"`
	Characters int     `json:"characters"`
	Count      int     `json:"count"` // files in the library that carry it, confirmed
	// Suggested is, in Managed only, the library files that have it only
	// suggested, as the review screen counts them (ADR 0045 §9).
	Suggested int `json:"suggested"`
	// Aliases are the texts of its other names, by text; OtherNames the
	// same with where each came from and whether it is under suspicion.
	Aliases    []string `json:"aliases"`
	OtherNames []Alias  `json:"otherNames"`
	// Description says what an image with the tag shows (ADR 0036).
	Description string `json:"description"`
	// Media says which files the tag is for (ADR 0053): "any", "image" or
	// "video".
	Media string `json:"media"`
	// Links are the web pages the owner keeps about the tag, in their
	// order (board 111); empty for none.
	Links []TagLink `json:"links"`
	// Picture is the picture the owner gave it (ADR 0078); nil for none.
	Picture *TagPicture `json:"picture,omitempty"`
	// ByFace says the tag, a person, is also matched by face: its switch
	// Recognise by face (ADR 0065 §6).
	ByFace bool `json:"byFace"`
	// Builtin names a tag that comes with the app: "nsfw" (ADR 0079). It
	// takes no other name, kind or tag to be merged into, and is not
	// deleted (ReasonTagBuiltin). "" for the owner's.
	Builtin string `json:"builtin"`
	// FoundByFace is, for a person recognised by face while the face
	// models are there, the library files the match by face suggests it on
	// and that are not tagged: the search's list says it (board 159).
	FoundByFace int `json:"foundByFace"`
}

// FaceBox is a face's box as fractions of the picture after orientation:
// the top left corner, the width and the height, each 0 to 1.
type FaceBox struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// TagFace is the owner's answer for one face of a file and a person tag
// (board 147): Answer is "yes" (this face is the tag's person) or "no"
// (it is not). The box is as it was stored, to a millionth of the picture.
type TagFace struct {
	File   int64   `json:"file"`
	Tag    int64   `json:"tag"`
	Box    FaceBox `json:"box"`
	Answer string  `json:"answer"`
}

// TagLink is a web page about a tag: its http or https address and the
// owner's title for it, "" for none. It is opened with OpenURL, never
// fetched.
type TagLink struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

// Alias is an other name of a tag (ADR 0049 §3): its text, how it was
// made ("" before ADR 0049, "manual", "review", "merge", "import",
// "split"), the site it came from if any, and Suspect when Other names to
// check lists it: what it resolves is at most Not sure until the owner
// answers.
type Alias struct {
	Text    string `json:"text"`
	Origin  string `json:"origin"`
	Site    string `json:"site"`
	Suspect bool   `json:"suspect"`
}

// AliasCheck is a row of Other names to check (ADR 0049 §7): an other
// name, its tag, why it is listed and the count behind the reason. Reason
// is "stated_kind" (sources state the text as Kind on Count files),
// "other_kind_name" (the text is the name of Other, a tag of Kind),
// "site_account" (a site account or author the sources recorded) or
// "legacy" (made before ADR 0049, of a character or series the census
// states as an artist on Count files). Kind is the kind the dialog of
// "This is a different tag" is preset to.
type AliasCheck struct {
	Text   string `json:"text"`
	Tag    int64  `json:"tag"`
	Reason string `json:"reason"`
	Kind   string `json:"kind"`
	Count  int    `json:"count"`
	Other  int64  `json:"other"`
}

// The reasons of AliasCheck.
const (
	AliasCheckStatedKind    = "stated_kind"
	AliasCheckOtherKindName = "other_kind_name"
	AliasCheckSiteAccount   = "site_account"
	AliasCheckLegacy        = "legacy"
)

// Relation is one relation of a tag (ADR 0049 §4): the other tags of
// one kind, the most files first, at most 50; More says how many more
// there are. Relation names the row: "series" and "characters" (stored),
// "drawn_by", "cosplayed_by", "appears_with", "draws", "cosplays",
// "photographed_by" (computed from the files that have both confirmed).
type Relation struct {
	Relation string    `json:"relation"`
	Kind     string    `json:"kind"`
	Tags     []Related `json:"tags"`
	More     int       `json:"more"`
}

// Related is a tag of a relation and the files it shares with the tag;
// 0 for the stored relations.
type Related struct {
	Tag   int64 `json:"tag"`
	Files int   `json:"files"`
}

// TagCompletion is what the tag field's list shows for the text typed
// (ADR 0049 §6).
type TagCompletion struct {
	Kind string `json:"kind"` // the kind the prefix names; "" for none
	Name string `json:"name"` // the name after the prefix, one space between words
	// Tags are the tags found, of Kind if given: an exact name first, then
	// names starting with the text, holding it, other names holding it; at
	// most 50. A kind with no name lists that kind's tags.
	Tags []int64 `json:"tags"`
	// Match is the tag AddNew would put on: by name, else by an other name;
	// 0 for a new one, of Kind or else General.
	Match int64 `json:"match"`
	// Choose are the tags an other name typed belongs to when they are
	// several, of several kinds: AddNew makes nothing, it refuses with
	// tag_name_ambiguous, and the field shows them to choose from. Empty
	// otherwise.
	Choose []int64 `json:"choose"`
}

// TagCount is how many files of a set carry a tag, confirmed.
type TagCount struct {
	Tag   int64 `json:"tag"`
	Count int   `json:"count"`
}

// TagInView is a tag of the sidebar's "Tags in this view" (board 53): on
// how many files of the view it is confirmed, and on how many only
// suggested or Not sure, rejected ones left out; and its kind.
type TagInView struct {
	Tag       int64  `json:"tag"`
	Kind      string `json:"kind"`
	Count     int    `json:"count"`
	Suggested int    `json:"suggested"`
}

// MediumInView is a group of the medium filter (board 58) with how many
// files of a view are in it, by their medium confirmed or, while none is,
// suggested; and the group's medium tags the library has, each with its
// own count, in the group's order. Video, the last, is the files of that
// kind and has no tags (ADR 0082 §4).
type MediumInView struct {
	Key   string            `json:"key"` // in the syntax, medium:<key>: photo, art, ai, screenshot, video
	Count int               `json:"count"`
	Tags  []MediumTagInView `json:"tags"`
}

// MediumTagInView is a medium tag of a group with how many files of a
// view have it as their medium.
type MediumTagInView struct {
	Tag   int64 `json:"tag"`
	Count int   `json:"count"`
}

// TagPair is two tags that may be the same (ADR 0045 §9), with why:
// "alike" (names alike), "kind" (the same name in two kinds) or "alias"
// (A's name is an other name of B). Otherwise A has the lower ID. Across
// says the two are of two kinds: the tag manager offers "Not the same"
// and "Change the kind and merge", never a plain merge (ADR 0049 §10).
type TagPair struct {
	A      int64  `json:"a"`
	B      int64  `json:"b"`
	Reason string `json:"reason"`
	Across bool   `json:"across"`
}

// How a tag is scored by the classifier (board 38, ADR 0044): its rule
// for the embedding model in use. Rule is "" (not scored: fewer than
// MinExamples confirmed and no description), "phrase" (from its
// description; at most "Not sure"), "trained" (by the media's trained rule,
// ADR 0085), "centroid", "linear" or "taught" (from its examples, the last
// beside the trained rule).
type TagScoring struct {
	Tag       int64  `json:"tag"`
	Rule      string `json:"rule"`
	Positives int    `json:"positives"` // the examples the rule was fitted on: confirmed
	Negatives int    `json:"negatives"` // and rejected
	FittedMs  int64  `json:"fittedMs"`  // 0 when not fitted
	// SuggestsAt is the classifier's score from which the tag is
	// suggested, 0 to 1: the merge's suggestion floor over the
	// classifier's trust.
	SuggestsAt float64 `json:"suggestsAt"`
	// Due says the rule is being fitted again after an answer.
	Due bool `json:"due"`
}

// TagScoringState is how every tag is scored. Embedder is the embedding
// model in use, by ID, empty when there is none: then the tag manager
// shows neither the column nor "Find images for this tag". MinExamples is
// how many confirmed files make a rule (5). A tag not listed is not
// scored. Faces is how the tags with Recognise by face on stand (board
// 146), with or without an embedding model.
type TagScoringState struct {
	Embedder    string       `json:"embedder"`
	MinExamples int          `json:"minExamples"`
	Tags        []TagScoring `json:"tags"`
	Faces       FaceScoring  `json:"faces"`
}

// How a tag recognised by face stands (TagFaceScoring.State).
const (
	// FaceStateModels: a face model is missing from its role, or the image
	// model the match runs beside; nothing is found or matched.
	FaceStateModels = "models"
	// FaceStateFinding: fewer than MinFaces example faces, and some of
	// the tag's pictures are still to be looked at or read.
	FaceStateFinding = "finding"
	// FaceStateFew: every picture of the tag is looked at, and they gave
	// fewer than MinFaces example faces.
	FaceStateFew = "few"
	// FaceStateMatching: the tag has its rule; Rule says which.
	FaceStateMatching = "matching"
)

// FaceScoring is how recognising by face stands (board 146). Detector and
// Recogniser are the face models in their roles, by ID, "" when missing.
// MinFaces is how many example faces make a rule (5). Looked is how many
// pictures the detector has looked at, WithFaces how many of them have a
// face, Faces how many faces they have; Waiting is how many pictures wait
// to be looked at or read now, at least: the photos not yet reached are
// not counted before their turn. Due is how many pictures the detector
// has still to look at: the photos by its condition and the pictures
// confirmed for a tag with the switch on, less those looked at and those
// it failed on for good; a picture the image model has not read is not
// known to be a photo and not counted yet. ToRead is how many pictures
// looked at the recogniser has still to read, those without a face among
// them, which it passes over in no time. Both are 0 while no tag has the
// switch on, counted at most every few seconds. SuggestsAt is the score from which a face
// alone suggests its tag, 0 to 1: the merge's suggestion floor over the
// recogniser's trust. Tags has an entry for each tag with the switch on.
type FaceScoring struct {
	Detector   string           `json:"detector"`
	Recogniser string           `json:"recogniser"`
	MinFaces   int              `json:"minFaces"`
	Looked     int              `json:"looked"`
	WithFaces  int              `json:"withFaces"`
	Faces      int              `json:"faces"`
	Waiting    int              `json:"waiting"`
	Due        int              `json:"due"`
	ToRead     int              `json:"toRead"`
	SuggestsAt float64          `json:"suggestsAt"`
	Tags       []TagFaceScoring `json:"tags"`
}

// TagFaceScoring is how one tag is recognised by face. State is one of
// the FaceState values. Pictures is how many files the tag is confirmed
// on; Gave how many of them gave an example face and Examples how many
// faces they gave; the others gave none: NoFace have no face that counts,
// Several have several faces while the tag has too few examples to tell
// which is the person, Unclear have several with none clearly the person,
// Pending are still to be looked at or read. Negatives is how many faces
// are known not to be the person. Rule is the fitted rule's kind,
// "centroid" or "linear", "" before one; Positives and Negatives of the
// rule in use are RulePositives and RuleNegatives, and FittedMs when it
// was fitted. Due says the rule is being fitted again. The numbers of the
// pictures and faces are those of the tag's last fit, so reading them
// gathers nothing: while Due is set a newer fit is on its way and they
// may be behind; a tag not fitted yet has only Pictures, all Pending.
type TagFaceScoring struct {
	Tag           int64  `json:"tag"`
	State         string `json:"state"`
	Pictures      int    `json:"pictures"`
	Gave          int    `json:"gave"`
	Examples      int    `json:"examples"`
	NoFace        int    `json:"noFace"`
	Several       int    `json:"several"`
	Unclear       int    `json:"unclear"`
	Pending       int    `json:"pending"`
	Negatives     int    `json:"negatives"`
	Rule          string `json:"rule"`
	RulePositives int    `json:"rulePositives"`
	RuleNegatives int    `json:"ruleNegatives"`
	FittedMs      int64  `json:"fittedMs"`
	Due           bool   `json:"due"`
}

// TagMatches are the images "Find images for this tag" found (board 27):
// the library's images most like the tag, best first, without the files
// that have it confirmed or rejected. From is what they were ranked by:
// "examples" (the tag's rule from its confirmed files), "description", or
// "faces" for a person recognised by face (ADR 0065 §7): each file's score
// is then its best face's, and Faces that face's box, in the order of
// Files; empty otherwise. Embedded and Images say how much of the library
// image similarity has read, both 0 when ranked by faces, and Looking how
// many photos the face models have still to look at or read then: the
// others are not in the results yet.
type TagMatches struct {
	Files      []FileRow `json:"files"`
	Similarity []float64 `json:"similarity"` // each file's score, 0 to 1, in the order of Files
	From       string    `json:"from"`
	Faces      []FaceBox `json:"faces"`
	Embedded   int       `json:"embedded"`
	Images     int       `json:"images"`
	Looking    int       `json:"looking"`
}

// AutoRule is a rule of the owner's that puts a tag on every file the image
// model is at least Percent sure of, 50 to 99, while On (board 262, ADR
// 0085). Sure asks each of the two scores of a trained rule to be 80 too
// (board 263).
type AutoRule struct {
	Tag     int64 `json:"tag"`
	Percent int   `json:"percent"`
	On      bool  `json:"on"`
	Sure    bool  `json:"sure"`
}

// AutoWould is what a tag's rule would do now. Counts is how many files it
// would tag from each percentage, the first from 50, the last from 99.
// Files are some of those it would tag from the percentage asked for, the
// least sure first, without the files hidden now, and Scores how sure the
// image model is of each, 0 to 1, in their order.
type AutoWould struct {
	Counts []int     `json:"counts"`
	Files  []FileRow `json:"files"`
	Scores []float64 `json:"scores"`
}

// AutoRun is one run of a tag's rule: when it began, which names it, and how
// many files still have the tag from it, unanswered by the owner.
type AutoRun struct {
	AtMs  int64 `json:"atMs"`
	Files int   `json:"files"`
}

// The reasons of "Find images for this tag" besides ReasonNoEmbedder.
const (
	// ReasonTagNotDescribed: the tag has no description and too few
	// examples for a rule.
	ReasonTagNotDescribed = "tag_not_described" // values: tag
)

// TagAPI is tagging by hand (phase 1c) and the first tag manager (board 32),
// ADR 0034. The UI keeps the whole vocabulary and matches what is typed
// itself. Every change to the vocabulary sends tags.changed with reset, so
// every view reads its tags again. The review screen of phase 3 adds
// confirming and rejecting suggestions.
type TagAPI interface {
	// Tags lists every tag, most used first, then by name.
	Tags() ([]Tag, error)
	// Counts says how many of the files carry each tag; a tag none carries is left out.
	Counts(files []int64) ([]TagCount, error)
	// Add puts a tag on files by hand: confirmed at once.
	Add(files []int64, tag int64) error
	// AddMany puts several tags on files by hand, confirmed at once, as
	// one step of undo: the tag field taking several tags. No tag does
	// nothing; an unknown one refuses them all, writing nothing.
	AddMany(files []int64, tags []int64) error
	// AddNew puts the tag typed in the tag field on files. A kind prefix
	// (artist:Name, ADR 0049 §6) finds the tag of that kind by name, then by
	// an other name, else makes one of that kind; without one, the tag of
	// the name in any kind, else a new General tag. An unknown prefix is
	// part of the name.
	AddNew(files []int64, text string) (Tag, error)
	// Complete reads what is typed in the tag field: the kind its prefix
	// names, the tags found, and the one AddNew would put on.
	Complete(text string) (TagCompletion, error)
	// TakeOff takes a tag off files by hand. It is not suggested for them again.
	TakeOff(files []int64, tag int64) error
	// SetMedium makes a tag of the medium kind the files' medium by hand,
	// in place of what it was (board 104): confirmed on them, every other
	// medium rejected, as one step of undo. A tag of another kind is
	// ReasonTagNotMedium. A video is its own medium and is left as it is;
	// videos alone are ReasonMediumVideo.
	SetMedium(files []int64, tag int64) error
	// InView counts the tags of the files a filter matches, its own tag
	// filters left out: the sidebar's "Tags in this view", confirmed and
	// suggested (board 53), by kind in the kind order, then the most files
	// first, confirmed and suggested together.
	InView(f Filter) ([]TagInView, error)
	// MediaInView counts the files a filter matches in each group of the
	// medium filter and each of its tags (board 58), its own tag and medium
	// filters left out: the sidebar's Medium section. Every group is
	// there, at 0 when no file is in it.
	MediaInView(f Filter) ([]MediumInView, error)
	// SetDescription stores what an image with the tag shows (ADR 0036).
	SetDescription(tag int64, text string) error
	// SetMedia stores which files the tag is for, "Applies to" in the UI
	// (ADR 0053): "any", "image" or "video". The merge then suggests it
	// only on those files.
	SetMedia(tag int64, media string) error
	// SetByFace switches Recognise by face on or off for a tag (ADR 0065
	// §6); on, for a tag that is not a person, is tag_face_not_person. One
	// step of undo.
	SetByFace(tag int64, on bool) error
	// SetFace stores the owner's answer for a face of a file (board 147):
	// "yes", this face is the tag's person, which also confirms the tag on
	// the file, or "no", it is not, which leaves the file's tags as they
	// are. The face is named by its box; an answer of the file and tag for
	// a box that overlaps it by half or more is replaced. A tag that is not
	// a person is tag_face_not_person, one with Recognise by face off
	// tag_face_off, a box outside the picture or another answer
	// tag_face_refused. One step of undo.
	SetFace(file int64, tag int64, box FaceBox, answer string) error
	// ClearFace takes the owner's answer for a face of a file and a tag
	// away; the tag stays on the file as it is. One step of undo.
	ClearFace(file int64, tag int64, box FaceBox) error
	// FacesOf lists the owner's answers for the faces of a file, by tag
	// and then by box, the top one first.
	FacesOf(file int64) ([]TagFace, error)
	// FileFaces is what the detector found in a file, each face with the
	// owner's answers and what the match by face suggests for it, or why
	// there is nothing to show (board 147).
	FileFaces(file int64) (FileFaces, error)
	// FacesUsed are the faces a tag is recognised by, a page of them (0 is
	// 60, 500 at most), and the confirmed files that gave none, by why
	// (board 146).
	FacesUsed(tag int64, offset, limit int) (FacesUsed, error)
	// SetLinks replaces the tag's links, in the order given (board 111):
	// each address trimmed, http or https, at most ten, one given twice
	// kept once. Another address is refused with tag_link_refused. One
	// step of undo.
	SetLinks(tag int64, links []TagLink) error
	// SetPicture gives the tag a picture cut from a file of the library or
	// from the file held, in place of the one it had (board 231). The file
	// gets no tag and is not changed. One step of undo.
	SetPicture(tag int64, cut TagPictureCut) error
	// ClearPicture takes the owner's picture away: the tag shows its face
	// again, or its kind's icon. One step of undo.
	ClearPicture(tag int64) error
	// ChoosePicture asks for a picture on disk with the system's dialog
	// and holds it to place the square; a file the library has is given by
	// its ID and not held. One file is held at a time. Nothing is copied
	// or moved.
	ChoosePicture(title, filter string) (HeldPicture, error)
	// HoldPictureOf holds again the file on disk the tag's picture was cut
	// from, to change its square; tag_picture_gone when it is not there.
	HoldPictureOf(tag int64) (HeldPicture, error)
	// HowSuggested says how the tag is suggested from the pictures'
	// descriptions (board 111): whether the text model read it, and the
	// phrases matched in a description's words.
	HowSuggested(tag int64) (TagSuggestedBy, error)

	// Managed lists every tag for the tag manager, tags on no file among
	// them, counted over every file of the library, hidden ones too.
	Managed() ([]Tag, error)
	// Create makes a tag on no file (board 49): the text takes a kind
	// prefix as the tag field reads it (ADR 0049 §6), else the kind given.
	// A name a tag of the kind has is refused with tag_name_taken, a name
	// that is another tag's other name, in any kind, with
	// tag_name_is_alias. One step of undo.
	Create(kind, text string) (Tag, error)
	// RenameKeeping is "Merge into" a name no tag has (board 49): the tag
	// takes the name and keeps its old one as an other name, in one step. A
	// name is refused as Rename refuses it.
	RenameKeeping(tag int64, name string) error
	// Rename gives a tag another name of the same kind. A name another tag
	// of the kind has is refused with tag_name_taken, naming that tag, and one
	// that is another tag's other name with tag_name_is_alias; an other name
	// of the tag's own may be taken, and is its other name no more.
	Rename(tag int64, name string) error
	// SetKind changes a tag's kind, with the same refusal. A tag that stops
	// being a character loses its series; a series that stops being one
	// loses its characters.
	SetKind(tag int64, kind string) error
	// SetSeries replaces a character's series (ADR 0049 §4); none clears
	// them. A tag that is not a character is refused with
	// tag_not_character, a series that is not one with tag_not_series.
	SetSeries(tag int64, series []int64) error
	// AddAlias gives a tag another name, normalised (lower case, no '#',
	// spaces for '_'). An alias of another tag is refused with
	// alias_taken; the name of a tag of another kind with alias_is_tag; a
	// text the library's sources state as another kind with
	// alias_kind_stated, which anyway overrides (ADR 0049 §3).
	AddAlias(tag int64, alias string, anyway bool) error
	// RemoveAlias takes an alias off a tag.
	RemoveAlias(tag int64, alias string) error
	// SplitAlias is "This is a different tag" (ADR 0049 §7), one step: the
	// alias comes off the tag; a tag of the kind and name is made or
	// found, with the alias as its other name when the name's key differs;
	// the files of the old tag are merged again, and where it is confirmed
	// and lost its support a Check again item is written. It returns the
	// new tag. A tag is not made under a name that is a tag's other name:
	// tag_name_is_alias.
	SplitAlias(tag int64, alias, kind, name string) (Tag, error)
	// AliasesToCheck lists Other names to check (ADR 0049 §7), by tag and
	// text.
	AliasesToCheck() ([]AliasCheck, error)
	// KeepAlias is "It is the same": the alias is kept as checked, and not
	// listed again until its reason's count doubles.
	KeepAlias(tag int64, alias string) error
	// Related lists the relations of a tag (ADR 0049 §4): a character's
	// series and a series' characters as stored, the rest computed from
	// the confirmed tags of the library's files.
	Related(tag int64) ([]Relation, error)
	// Merge folds one tag into another of the same kind: its files, its
	// name and aliases as aliases, its description if into has none. A
	// file that has both keeps the stronger state: confirmed, then
	// rejected, then suggested. Two kinds are refused with tag_merge_kind.
	Merge(from, into int64) error
	// ChangeKindAndMerge folds a tag of another kind into a tag, in one
	// step: "Change the kind and merge" of Possible duplicates.
	ChangeKindAndMerge(from, into int64) error
	// MergeMany folds several tags of one kind into one (board 74), each
	// as Merge does, the next on most files first, in one step. A name
	// that is not into's renames it after and keeps its old name as an
	// other name, as RenameKeeping; the name of another tag in from keeps
	// that tag instead. Everything is checked first: tags of two kinds
	// are refused with tag_merge_kind, a name another tag of the kind has
	// with tag_name_taken, fewer than two tags with tag_merge_self.
	MergeMany(from []int64, into int64, name string) error
	// Delete removes a tag from every file, with its aliases. Files stay.
	Delete(tag int64) error
	// DeleteEmpty deletes those of the tags no file carries, confirmed or
	// suggested, and says how many went: a tag with suggestions alone stays.
	DeleteEmpty(tags []int64) (int, error)
	// Duplicates lists the possible duplicates, by reason, leaving out the
	// pairs answered "Not the same".
	Duplicates() ([]TagPair, error)
	// NotDuplicates keeps the answer "Not the same" for two tags, until
	// either is deleted or merged.
	NotDuplicates(a, b int64) error

	// Scoring says how each tag is scored (board 38).
	Scoring() (TagScoringState, error)
	// FindImages ranks the library's images for a tag, at most limit (0
	// is 200, 1000 at most): by the faces in them for a person recognised
	// by face with enough example faces, else from its rule when it has
	// one, else its description. It writes nothing.
	FindImages(ctx context.Context, tag int64, limit int) (TagMatches, error)
	// AutoRules lists the owner's rules that put tags on (board 262).
	AutoRules() ([]AutoRule, error)
	// AutoWould says what a rule of the tag would do now, with at most limit
	// files from the percentage (0 is 6, 1000 at most). It writes nothing.
	AutoWould(ctx context.Context, tag int64, percent int, sure bool, limit int) (AutoWould, error)
	// SetAutoRule stores the tag's rule; one that is on is carried out in
	// the background. A percentage out of range is refused.
	SetAutoRule(rule AutoRule) error
	// AutoRuns lists the runs of the tag's rule with files left, newest
	// first, 20 at most.
	AutoRuns(tag int64) ([]AutoRun, error)
	// TakeBackAutoRun takes the tag off the files a run put it on, but those
	// the owner answered for since, as one step of undo; it is a suggestion
	// on them again, and no rule puts it on them again.
	TakeBackAutoRun(tag, atMs int64) error
	// AnsweredFiles says, by tag type ("general", "character", ...), how
	// many files carry a tag of it the owner confirmed or rejected: what
	// the comparison of taggers needs (board 47, ADR 0047 §3).
	AnsweredFiles() (map[string]int, error)
	// CaptionCalibration says what the tags from descriptions are scored
	// by (board 134): the owner's answers, the model's own scale, or the
	// cosine as it is.
	CaptionCalibration() (CaptionCalibration, error)
}

// What the tags from descriptions are scored by (CaptionCalibration.Using).
const (
	CalibratedByAnswers = "answers" // a scale fitted on the owner's answers
	CalibratedByModel   = "model"   // the text model's own scale, from its catalogue entry
	CalibratedByCosine  = "cosine"  // the cosine kept to 0 to 1
)

// CaptionCalibration is how the tags matched against the descriptions are
// scored (board 134). Using is one of the CalibratedBy values, "" while no
// text model is in use. Answers is how many of the match's suggestions
// the owner has confirmed or rejected, counted at the last look; Needed is
// how many a fit wants. FittedOn and FittedMs are the answers the scale in
// use was fitted on and when, 0 before a fit.
type CaptionCalibration struct {
	Using    string `json:"using"`
	Answers  int    `json:"answers"`
	Needed   int    `json:"needed"`
	FittedOn int    `json:"fittedOn"`
	FittedMs int64  `json:"fittedMs"`
}

// TagSuggestedBy is how a tag is suggested from the pictures' descriptions
// (board 111, "How it is suggested").
type TagSuggestedBy struct {
	// Describes is false for a kind never matched against a description:
	// a character, series, person or artist.
	Describes bool `json:"describes"`
	// Model is the text model in use, "" for none: then only the words
	// are matched.
	Model string `json:"model"`
	// Read says the text model has read the tag as it is now.
	Read bool `json:"read"`
	// Phrases are the words matched in a description: the name, the other
	// names and the description's quoted phrases.
	Phrases []string `json:"phrases"`
}
