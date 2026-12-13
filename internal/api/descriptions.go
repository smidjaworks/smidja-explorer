package api

import "context"

// Descriptions (ADR 0008, 0059; boards 83, 85, 96 and 97): a description
// model writes what each picture shows, for the pictures, folders and tags
// the owner asks for, and for the whole library only while its switch is
// on. The owner may put their own words in place of the model's.

// EvDescriptions is sent when descriptions are written, with the files:
// IDsChanged. The viewer reads a file's Description again.
const EvDescriptions = "descriptions.changed"

// The states of a file's description (Description.State), in the
// Queue's words (board 83).
const (
	DescriptionNone    = "none"     // not described yet; the backlog comes to it
	DescriptionPending = "pending"  // in the line
	DescriptionWorking = "working"  // being described now
	DescriptionHeld    = "held"     // Reason: what holds the models
	DescriptionPaused  = "paused"   // the owner paused the models
	DescriptionWaiting = "waiting"  // Reason: what the model server waits for (ReasonServerDown, ...)
	DescriptionFailed  = "failed"   // Reason: the job's code (cut, unreadable, refused, ...)
	DescriptionDone    = "done"     // described by the description model in use
	DescriptionNoModel = "no_model" // no description model is in use
	// DescriptionNotAsked: not described yet, and nothing describes it
	// until the owner asks: the whole-library switch is off (board 97).
	DescriptionNotAsked = "not_asked"
)

// Description is a file's description, for the viewer's panel (board
// 83) and the side of the descriptions' tab (board 96): the owner's own
// words when they edited it (Edited, with the model's under Earlier),
// else the model's, in English as the model wrote it. Text is empty when
// the file has none.
type Description struct {
	Text string `json:"text"`
	// Fields are the other fields the model's schema asks for, by name
	// (subject, setting, style, text, people), in that order, then the
	// others by name.
	Fields []DescriptionField `json:"fields"`
	Model  string             `json:"model"`  // the model's ID; its catalogue entry names it
	Prompt int                `json:"prompt"` // the prompt's version
	MadeMs int64              `json:"madeMs"`
	// Current says the description model in use wrote it; an earlier
	// model's stays, as earlier, until the new one is written.
	Current bool   `json:"current"`
	State   string `json:"state"`  // a Description constant
	Reason  string `json:"reason"` // the code State names
	// Edited says the text is the owner's (Model empty, Fields none);
	// Earlier is then the model's description, kept under it, its Text
	// empty when there is none.
	Edited  bool               `json:"edited"`
	Earlier EarlierDescription `json:"earlier"`
}

// EarlierDescription is the model's description kept under the owner's.
type EarlierDescription struct {
	Text    string             `json:"text"`
	Fields  []DescriptionField `json:"fields"`
	Model   string             `json:"model"`
	Prompt  int                `json:"prompt"`
	MadeMs  int64              `json:"madeMs"`
	Current bool               `json:"current"`
}

// DescriptionField is one field of a description.
type DescriptionField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// DescribeNow is what "Describe now" did.
type DescribeNow struct {
	// Queued is how many pictures were put first in the line: the images
	// of the selection the worker decodes.
	Queued int `json:"queued"`
	// Ask is the hold the owner is asked to run past first, ReasonGame or
	// ReasonBattery: the pictures are queued, and wait for it unless Now
	// is called again with pastHolds.
	Ask string `json:"ask"`
}

// DescribeAPI is the description model's call surface.
type DescribeAPI interface {
	// Now puts the files first in the description model's line ("Describe
	// now", and "Describe again" on a described one), as an ask of the
	// picked files. While a full-screen program or the battery holds the
	// models it asks first (Ask); with pastHolds the models run past those
	// holds until the picked files are described, or the run-now limit.
	// Without a description model it is refused with
	// ReasonNoDescriptionModel.
	Now(files []int64, pastHolds bool) (DescribeNow, error)
	// Plan says what Ask would do with a scope (board 97's dialog): the
	// pictures, those described already, the time.
	Plan(scope DescribeScope) (DescribePlan, error)
	// Ask asks for the scope's pictures to be described: the picked ones
	// first, then folders and tags in the order asked. Over 100 pictures,
	// a folder or a tag, the UI asks first with Plan.
	Ask(scope DescribeScope) (DescribeAsked, error)
	// Asks are the asks of this run and those kept from before, for the
	// Queue's "Asked for" (board 97).
	Asks() ([]DescribeAsk, error)
	// Cancel takes the ask's pictures not described yet out of the line;
	// what is described stays. A folder kept open for new pictures stops.
	Cancel(ask int64) error
	// Library is the whole-library switch (Settings › Models, the description model's card):
	// on or off, how much is described and what is left would take.
	Library() (DescribeLibrary, error)
	// SetLibrary switches describing the whole library on or off.
	SetLibrary(on bool) error
}

// ReasonNoDescriptionModel refuses "Describe now" while no description
// model is in use.
const ReasonNoDescriptionModel = "no_description_model"

// ReasonAskUnknown refuses Cancel of an ask that ended or never was.
const ReasonAskUnknown = "ask_unknown"

// The kinds of a DescribeScope.
const (
	ScopeFiles = "files" // Files, the pictures picked
	ScopeDir   = "dir"   // Dir, with Below its subfolders
	ScopeTag   = "tag"   // Tag: by you or confirmed, with Suggested its suggestions
)

// DescribeScope is what an ask is about, and how (board 97).
type DescribeScope struct {
	Kind  string  `json:"kind"`
	Files []int64 `json:"files"`
	Dir   int64   `json:"dir"`
	Below bool    `json:"below"`
	Tag   int64   `json:"tag"`
	// Suggested takes the tag's suggestions too.
	Suggested bool `json:"suggested"`
	// Again describes those already described by the model in use too.
	Again bool `json:"again"`
	// Follow keeps a folder's ask open: its new pictures are described as
	// they arrive.
	Follow bool `json:"follow"`
	// PastHolds runs past a full-screen program or the battery, as Now.
	PastHolds bool `json:"pastHolds"`
}

// DescribePlan is what an ask would do: Pictures in the scope that the
// worker decodes, Described of them described already by the model in
// use, Seconds about how long the rest take at today's pace; Name names
// the folder (its path) or the tag.
type DescribePlan struct {
	Pictures  int    `json:"pictures"`
	Described int    `json:"described"`
	Seconds   int    `json:"seconds"`
	Name      string `json:"name"`
}

// DescribeAsked is what an ask did: its ID (0 when nothing was asked: the
// pictures are described already), the pictures it queued, those left as
// they are (described already), and the hold to ask about first, as
// DescribeNow.
type DescribeAsked struct {
	ID      int64  `json:"id"`
	Queued  int    `json:"queued"`
	Already int    `json:"already"`
	Name    string `json:"name"`
	Ask     string `json:"ask"`
}

// The states of an ask.
const (
	AskWorking   = "working"   // its pictures are being described
	AskWaiting   = "waiting"   // waiting its turn
	AskDone      = "done"      // every picture described or failed
	AskFollowing = "following" // done for now; new pictures of its folder are described as they arrive
)

// DescribeAsk is one ask, for the Queue's "Asked for" (board 97).
type DescribeAsk struct {
	ID    int64         `json:"id"`
	Scope DescribeScope `json:"scope"`
	// Name names the folder (its path) or the tag; "" for picked pictures.
	Name    string `json:"name"`
	AskedMs int64  `json:"askedMs"`
	Total   int    `json:"total"`
	Done    int    `json:"done"` // failed ones counted
	Failed  int    `json:"failed"`
	Seconds int    `json:"seconds"` // about how long the rest take
	State   string `json:"state"`
}

// DescribeLibrary is the whole-library switch (board 97): off at first;
// on, the description model describes every library picture, newest
// first, after what is asked, and new pictures as they arrive.
type DescribeLibrary struct {
	On        bool `json:"on"`
	Described int  `json:"described"`
	Images    int  `json:"images"`
	Seconds   int  `json:"seconds"` // about how long those not described take
	// Reason says why it cannot run: ReasonNoDescriptionModel; "" when it
	// can.
	Reason string `json:"reason"`
}

// ---- the descriptions' tab (board 96) ----

// The states the tab shows (DescriptionQuery.State).
const (
	ShowDescribed = "described" // by the model in use, or in your words
	ShowEarlier   = "earlier"   // by an earlier model only
	ShowFailed    = "failed"    // could not be described
	ShowNone      = "none"      // not described yet
)

// The orders of the tab.
const (
	SortBestMatch = "best"
	SortNewest    = "newest"
	SortName      = "name"
)

// ModelByYou, as DescriptionQuery.Model, keeps the descriptions in your
// own words.
const ModelByYou = "you"

// DescriptionQuery is the tab's search and filters.
type DescriptionQuery struct {
	Text string `json:"text"`
	// Meaning searches Text by its meaning, as the search line does: the
	// image model over the pictures and the text model over the
	// descriptions, joined (board 135); otherwise its words in the
	// descriptions.
	Meaning bool   `json:"meaning"`
	Model   string `json:"model"`   // "" all, a model's ID, or ModelByYou
	SinceMs int64  `json:"sinceMs"` // 0 any time
	Dir     int64  `json:"dir"`     // 0 the whole library; else the folder and below
	State   string `json:"state"`   // a Show constant; "" is ShowDescribed
	Sort    string `json:"sort"`    // SortBestMatch, SortNewest or SortName
	// Group keeps the pictures of the description group named by this
	// file, its medoid (ADR 0080); 0 keeps all. A group no longer there
	// is refused with ReasonLookalikeGroup.
	Group int64 `json:"group"`
}

// DescriptionRow is one picture of the tab's list.
type DescriptionRow struct {
	File    int64  `json:"file"`
	Name    string `json:"name"`
	DirPath string `json:"dirPath"`
	// Text is the description shown, on one line: while words are searched
	// an excerpt of at most 320 characters that starts a few words before
	// the first one found (search.Lines; CutStart, CutEnd say text was left
	// out), the words in Marks by UTF-16 offsets.
	Text     string     `json:"text"`
	CutStart bool       `json:"cutStart"`
	CutEnd   bool       `json:"cutEnd"`
	Marks    []TextSpan `json:"marks"`
	Model    string     `json:"model"`
	Current  bool       `json:"current"`
	Edited   bool       `json:"edited"`
	MadeMs   int64      `json:"madeMs"`
	State    string     `json:"state"`  // a Show constant
	Reason   string     `json:"reason"` // a failed one's code
	// Score is the text model's estimate that the sentence describes it,
	// 0 to 1, with Meaning; 0 otherwise.
	Score float64 `json:"score"`
}

// DescriptionPage is a page of the list and how many there are in all.
type DescriptionPage struct {
	Rows  []DescriptionRow `json:"rows"`
	Total int              `json:"total"`
}

// DescriptionModel is a model that described library pictures, and how
// many.
type DescriptionModel struct {
	Model   string `json:"model"`
	Count   int    `json:"count"`
	Current bool   `json:"current"`
}

// DescriptionCounts are the tab's heading and its menus: the library's
// images, how many are in each state, the models that described them,
// the model in use ("" none), and whether Meaning can be searched.
type DescriptionCounts struct {
	Images    int                `json:"images"`
	Described int                `json:"described"`
	Earlier   int                `json:"earlier"`
	Failed    int                `json:"failed"`
	None      int                `json:"none"`
	Edited    int                `json:"edited"`
	Models    []DescriptionModel `json:"models"`
	Model     string             `json:"model"`
	Meaning   bool               `json:"meaning"`
}

// The views of the tab's list (Settings.DescriptionsView, board 239).
const (
	DescriptionsCards = "cards"
	DescriptionsLines = "lines"
)

// DescriptionsAPI is the descriptions' tab (boards 96 and 239).
type DescriptionsAPI interface {
	// List is a page of the pictures the query finds.
	List(ctx context.Context, q DescriptionQuery, offset, limit int) (DescriptionPage, error)
	// Files are the IDs of every picture the query finds, in the list's
	// order: what Ctrl+A picks (board 113, D6).
	Files(ctx context.Context, q DescriptionQuery) ([]int64, error)
	// RowsOf is the rows of these files, in their order, as List gives
	// them but without a score: Reading walks the list as it was when it
	// opened (board 239).
	RowsOf(ctx context.Context, q DescriptionQuery, files []int64) ([]DescriptionRow, error)
	// Counts are the heading's and the menus' counts.
	Counts() (DescriptionCounts, error)
	// Of is a file's whole description, for Reading.
	Of(file int64) (Description, error)
	// Edit puts the owner's words in place of the model's description,
	// shown and searched; a text of spaces only is refused with
	// ReasonNameEmpty.
	Edit(file int64, text string) error
	// Remove takes the owner's words away: the model's description is
	// shown again.
	Remove(file int64) error
	// LikeTags are the tags whose descriptions read most like the sentence
	// by the text model (board 111, "Tags like this sentence"), at most
	// five, best first; none without a text model.
	LikeTags(sentence string) ([]TagLike, error)
	// SuggestedTags are the tags the file's description suggests (board
	// 111, "Tags it suggests"), and the words in its text that matched.
	SuggestedTags(file int64) (DescriptionTags, error)
	// Groups is a page of the description groups (ADR 0080), in the
	// order of LookalikesLargest or LookalikesAlike, each named by the
	// description of its medoid. Without a text model it fails with
	// ReasonNoTextModel; the groups are listed once the background line
	// has made them.
	Groups(ctx context.Context, order string, offset, limit int) (DescriptionGroupPage, error)
	// GroupsTighter and GroupsLooser move the groups' τ by one step and
	// make them again; they answer the new τ.
	GroupsTighter() (float64, error)
	GroupsLooser() (float64, error)
}

// EvDescriptionGroupsChanged says the description groups were made again:
// by the background line, Tighter or Looser. Payload: Rev.
const EvDescriptionGroupsChanged = "descgroups.changed"

// ReasonNoTextModel refuses the description groups while no text model
// (role embedder:text) is in use.
const ReasonNoTextModel = "no_text_model"

// DescriptionGroupPage is a page of the description groups: the page as
// the look-alikes' (each group by its medoid's row and two others), with
// the descriptions they are named by.
type DescriptionGroupPage struct {
	Page LookalikePage `json:"page"`
	// Texts are the descriptions of the groups' medoids on one line, at
	// most 160 characters, Texts[i] that of Page.Groups[i]; "" for none.
	Texts []string `json:"texts"`
}

// The ways a description suggests a tag (board 111).
const (
	TagByWords   = "words"      // it has the tag's name, other name or quoted phrase
	TagByReading = "reads_like" // it reads like the tag's description to the text model
	TagByBoth    = "both"
)

// TagLike is a tag and the text model's estimate, 0 to 1, that a text
// reads like it.
type TagLike struct {
	Tag   int64   `json:"tag"`
	Name  string  `json:"name"`
	Type  string  `json:"type"`
	Score float64 `json:"score"`
	// By is a TagBy constant: how the description suggests it; "" in
	// LikeTags.
	By string `json:"by"`
}

// DescriptionTags are the tags a description suggests, best first, and
// the words of its text (the description shown) that matched, by UTF-16
// offsets.
type DescriptionTags struct {
	Tags  []TagLike  `json:"tags"`
	Marks []TextSpan `json:"marks"`
}
