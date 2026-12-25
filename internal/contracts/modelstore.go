package contracts

import (
	"context"
	"encoding/json"
	"time"
)

// What library.db keeps for phase 4 (ADR 0047 §3, §8, §10, §17): the
// installed models and their roles, the folders' rules for a conditional
// role, the classifier's rules and condition scores, the census of the
// taggers' names, and the owner's look-alike answers.

// RoleRuntime is the role of the runtime pack's row: its download,
// acceptance and state are a model's (ADR 0047 §16).
const RoleRuntime ModelRole = "runtime"

// RoleServerRuntime is the role of llama-server's own download, the
// program the description and text models run in (ADR 0059 §2): a runtime
// like the GPU pack, never a model's role.
const RoleServerRuntime ModelRole = "runtime:llama-server"

// RoleVideoRuntime is the role of the video pack, the ffmpeg the app fetches
// to read videos with (ADR 0082): a runtime that no model runs on and that
// needs no graphics card.
const RoleVideoRuntime ModelRole = "runtime:ffmpeg"

// IsRuntime says whether a row's role is a runtime's: the GPU pack's,
// llama-server's or the video pack's, not a model's.
func IsRuntime(r ModelRole) bool {
	return r == RoleRuntime || r == RoleServerRuntime || r == RoleVideoRuntime
}

// ModelState is where an installed model is (ADR 0047 §16).
type ModelState string

const (
	ModelQueued      ModelState = "queued" // accepted, waiting for the download before it; state_detail orders the queue
	ModelDownloading ModelState = "downloading"
	ModelPaused      ModelState = "paused"
	ModelChecking    ModelState = "checking"
	ModelReady       ModelState = "ready"
	ModelFailedCheck ModelState = "failed_check" // its outputs differ from the expected ones: never used
	ModelFailed      ModelState = "failed"       // a download or a load that cannot succeed as things are
	ModelDisabled    ModelState = "disabled"     // it crashed the worker three times
)

// InstalledModel is a model's row: its manifest as installed, its labels,
// and its state. The row is written when a download starts.
type InstalledModel struct {
	ID       string
	Role     ModelRole
	Manifest json.RawMessage // the catalogue entry as installed; "{}" when empty
	// Labels are a tagger's names in its output order: a LabelScores
	// payload indexes them.
	Labels          []Label
	InstalledAt     time.Time
	State           ModelState
	StateDetail     string // a code: the worst cosine, a hash that differs
	LicenceSHA256   string
	LicenceAccepted time.Time // zero: not accepted
	BytesDone       int64
	BytesTotal      int64
	Crashes         int // worker exits during its load or its work
	// QueuedAt is a queued download's place in the queue (ADR 0047 §4):
	// when it was queued, in Unix milliseconds; 0 goes first.
	QueuedAt int64
}

// RoleSlot is a role with the model in use and the one being switched to
// (ADR 0014); empty for none.
type RoleSlot struct {
	Role    ModelRole
	Active  string
	Pending string
}

// ActiveIn is the model in use in a role, whether it runs now or not; ""
// for none.
func ActiveIn(slots []RoleSlot, role ModelRole) string {
	for _, s := range slots {
		if s.Role == role {
			return s.Active
		}
	}
	return ""
}

// ModelStore keeps the installed models and their roles (ADR 0047 §10).
type ModelStore interface {
	// PutModel writes a model's row as given: a new one, or every column of
	// the one with its ID. A zero InstalledAt is now; an empty State is
	// downloading.
	PutModel(ctx context.Context, m InstalledModel) error
	// Models lists every row, by ID.
	Models(ctx context.Context) ([]InstalledModel, error)
	// Model is the row with the ID; ErrNoRow when there is none.
	Model(ctx context.Context, id string) (InstalledModel, error)
	// SetModelState sets a model's state and its detail. A disabled model
	// set to another state starts again with no crashes ("Try again").
	SetModelState(ctx context.Context, id string, state ModelState, detail string) error
	// QueueModel sets a model queued at its place in the queue of
	// downloads (QueuedAt), its detail emptied; otherwise as SetModelState.
	QueueModel(ctx context.Context, id string, at int64) error
	// SetDownload stores a download's progress.
	SetDownload(ctx context.Context, id string, done, total int64) error
	// AcceptLicence records the owner's acceptance of the licence text with
	// this SHA-256, at a time.
	AcceptLicence(ctx context.Context, id, sha256 string, at time.Time) error
	// DeleteModel removes the row and, in the same transaction, every
	// evidence row of the model, marking those files for the merge, and the
	// model's jobs. The roles it held are left empty. Its files on disk are
	// the model manager's business.
	DeleteModel(ctx context.Context, id string) error

	// Roles lists the roles that have a row, by role.
	Roles(ctx context.Context) ([]RoleSlot, error)
	// SetActive puts a model in a role; "" empties it. SetPending does the
	// same for the model being switched to, and PromotePending makes the
	// pending model the active one, in one transaction (ADR 0014): ErrNoRow
	// when the role has none pending. An unknown model is ErrNoRow. A model
	// that, after the change, holds no role, active or pending, has its
	// pending describe jobs deleted.
	SetActive(ctx context.Context, role ModelRole, id string) error
	SetPending(ctx context.Context, role ModelRole, id string) error
	PromotePending(ctx context.Context, role ModelRole) error
}

// DescribeScan asks for the next files a model has not described yet: the
// lazy backlog's filler (ADR 0047 §17).
type DescribeScan struct {
	// Producer and Model are the model whose evidence makes a file not
	// due. An empty Producer keeps every file, whatever evidence it has:
	// the walk over the whole library.
	Producer string
	Model    string
	Kinds    []MediaKind // the file kinds the model reads
	// Exts are the extensions the worker decodes, as FileExt gives them:
	// a file of another is never due, since the worker would read it
	// wrongly or not at all. Empty, like empty Kinds, makes no file due.
	Exts  []string
	After FileID // the model's cursor: only files with a higher ID
	Limit int
	// Needs is a producer whose evidence a file must have to be due: the
	// captioner's for the text embedder, which reads the descriptions
	// (ADR 0059 §4); "" for none. The owner's own description
	// (EvidenceOwnCaption) stands for the captioner's.
	Needs string
	// NewNames keeps only files with a new name waiting (a review item of
	// kind unresolved): the leftover resolver's backlog.
	NewNames bool
}

// DescribeLeft asks how many files a model has still to read
// (CountDescribeLeft): what the tag's panel says of the face models (ADR
// 0065 §7).
type DescribeLeft struct {
	// Scan says which files the model reads, as for DescribeDue; its
	// After and Limit are not read.
	Scan DescribeScan
	// NeedsModel, with Scan.Needs, counts only that producer's evidence of
	// this model; "" counts any model's.
	NeedsModel string
	// Role and Cond are a conditional role and its condition: only the
	// files FilesMatching answers yes for are counted. A nil Cond counts
	// every file of the scan.
	Role ModelRole
	Cond *RoleCondition
	// Examples are tags whose confirmed files count whatever the
	// condition says of them.
	Examples []TagID
}

// BacklogStore serves the backlog of model work (ADR 0047 §17).
type BacklogStore interface {
	// DescribeDue lists, by ID, up to Limit files after the cursor that are
	// due for the model: in a library folder, on disk, not deleted, of one
	// of the kinds and one of the extensions, with no evidence of the producer and model (any, with no producer), and whose
	// new-file claim has settled (ADR 0043): no longer new, and with no
	// identity choice open; with Needs, only those with evidence of that
	// producer; with NewNames, only those with a new name waiting.
	DescribeDue(ctx context.Context, s DescribeScan) ([]FileID, error)
	// Unsettled are those of the files whose new-file claim has not settled
	// (ADR 0043), by ID, each once: Ensure makes no describe job of them.
	// A file not stored is left out.
	Unsettled(ctx context.Context, files []FileID) ([]FileID, error)
	// CountModelJobs says how many describe jobs of one producer and model
	// are in each state.
	CountModelJobs(ctx context.Context, producer, model string) (JobCounts, error)
	// CountDescribeLeft counts the files DescribeDue would list for the
	// scan from the first file to the last, that match the condition or
	// are an example, and have no describe job of the scan's producer and
	// model that failed for good. A file whose condition is not decided
	// yet is not counted. It is one pass over the files' rows, each
	// answered from the indexes; no scan, kinds or extensions count none.
	CountDescribeLeft(ctx context.Context, q DescribeLeft) (int, error)
}

// RoleMode is a folder's rule for a conditional role (ADR 0047 §3); no
// rule is "as the condition finds".
type RoleMode string

const (
	RoleAlways RoleMode = "always"
	RoleNever  RoleMode = "never"
)

// RoleRule is a folder's rule for a role, with the folder's path.
type RoleRule struct {
	Dir  DirID
	Path string
	Role ModelRole
	Mode RoleMode
}

// RoleCondition is a role's When as the store checks it: the tag named by
// its kind and name, the least score that matches, and the embedding model
// whose condition scores count.
type RoleCondition struct {
	TagType TagType
	TagName string
	Min     float64
	Model   string
}

// Matching is a file's answer to a role's condition.
type Matching int

const (
	MatchUndecided Matching = iota // not scored yet: the file waits
	MatchYes
	MatchNo
)

// RoutingStore holds what decides which files a conditional role runs on.
type RoutingStore interface {
	// SetRoleRule stores a folder's rule for a role, inherited by the
	// folders below; "" removes it. An unknown folder is ErrNoRow.
	SetRoleRule(ctx context.Context, step StepID, dir DirID, role ModelRole, mode RoleMode) error
	// RoleRules lists every folder's rule, by path, then role.
	RoleRules(ctx context.Context) ([]RoleRule, error)
	// FilesMatching answers the condition for each file, in this order
	// (board 48): the tag of the condition confirmed on the file (yes) or
	// rejected (no); the rule of the nearest folder for the role, the
	// file's own folder first (always: yes; never: no); its condition score
	// for the model (at Min or more: yes; below: no); no score is
	// undecided. A condition whose tag does not exist matches only by a
	// folder's rule. An unknown file is left out.
	FilesMatching(ctx context.Context, files []FileID, role ModelRole, cond RoleCondition) (map[FileID]Matching, error)
	// PutConditionScores stores the classifier's scores of files for a tag
	// under one embedding model, replacing what was stored for them. An
	// unknown file is left out; an unknown tag is ErrNoRow.
	PutConditionScores(ctx context.Context, tag TagID, model string, scores map[FileID]float32) error
	// ConditionScores reads them for the files; a file not scored is left
	// out of the map.
	ConditionScores(ctx context.Context, tag TagID, model string, files []FileID) (map[FileID]float32, error)
}

// RuleKind is the kind of a classifier rule (ADR 0044, 0047 §8): by the
// tag's description, ready made for its model (ADR 0085), or learned from
// the owner's examples.
type RuleKind string

const (
	RulePhrase   RuleKind = "phrase"
	RuleReady    RuleKind = "ready"
	RuleTrained  RuleKind = "trained" // taught beforehand, for the media
	RuleTaught   RuleKind = "taught"  // the same with the owner's examples beside it
	RuleCentroid RuleKind = "centroid"
	RuleLinear   RuleKind = "linear"
)

// ClassifierRule is a tag's rule for one embedding model.
type ClassifierRule struct {
	Tag       TagID
	Model     string // the embedding model
	Kind      RuleKind
	Weights   []float32
	Bias      float64
	CalibA    float64
	CalibB    float64
	Positives int
	Negatives int
	Version   int // the fitting code's version
	FittedAt  time.Time
}

// ClassifierTicket is a tag due for the classifier with the mark it was
// taken with.
type ClassifierTicket struct {
	Tag  TagID
	Mark int64
}

// ClassifierStore keeps the classifier's rules and the tags due for a fit.
// A confirm or a reject of a tag on a file, or a change of its
// description, marks the tag due, whatever method made it.
type ClassifierStore interface {
	// MarkClassifierDue marks tags due: a new fitting version, an embedding
	// model changed. An unknown tag is left out.
	MarkClassifierDue(ctx context.Context, tags []TagID) error
	// ClassifierDue lists up to limit tags due, in the order they were
	// marked.
	ClassifierDue(ctx context.Context, limit int) ([]ClassifierTicket, error)
	// ClearClassifierDue clears the tag's mark when it is still the one
	// taken; a tag marked again meanwhile stays due.
	ClearClassifierDue(ctx context.Context, t ClassifierTicket) error
	// PutClassifierRule writes a tag's rule for its model, replacing the
	// one stored. An unknown tag is ErrNoRow.
	PutClassifierRule(ctx context.Context, r ClassifierRule) error
	// DeleteClassifierRule removes a tag's rule for a model.
	DeleteClassifierRule(ctx context.Context, tag TagID, model string) error
	// ClassifierRules lists the rules of one embedding model, by tag.
	ClassifierRules(ctx context.Context, model string) ([]ClassifierRule, error)
}

// CensusMin is how many library files a tagger's unknown general name must
// be on, at a confidence of 0.5 or more, before review lists it (ADR 0047
// §3).
const CensusMin = 20

// CensusGated says whether a review item waits for the census: a new name
// of the general kind that only taggers support. Characters and series,
// and names another producer gives, are not held back.
func CensusGated(item ReviewItem) bool {
	if item.Kind != ReviewUnresolved || item.Type != TagGeneral {
		return false
	}
	tagged := false
	for _, cand := range item.Candidates {
		for _, p := range cand.Producers {
			if p != ProducerTagger {
				return false
			}
			tagged = true
		}
	}
	return tagged
}

// CensusStore keeps the census of the taggers' names: how many files each
// key is on. The merge's results are written through it: SaveMerges leaves
// out a CensusGated item whose key is on fewer
// than CensusMin files.
type CensusStore interface {
	// ReplaceCensus stores a new count, replacing the whole census, and
	// marks the files of due for the merge in the same transaction: the
	// marks are never without the counts they came of, nor the counts
	// without them.
	ReplaceCensus(ctx context.Context, files map[string]int, due []FileID) error
	// CensusCounts reads the counts of the keys; a key not counted is left
	// out.
	CensusCounts(ctx context.Context, keys []string) (map[string]int, error)
	// EvidenceAfter streams one producer's evidence a few files at a time:
	// the rows of up to limit files with an ID above after, that have
	// any, by file and then ID.
	EvidenceAfter(ctx context.Context, producer string, after FileID, limit int) ([]Evidence, error)
}

// LookalikePair is a file the owner took out of a look-alike group, with
// the group's medoid as its anchor (ADR 0047 §7).
type LookalikePair struct {
	File   FileID
	Anchor FileID
}

// LookalikeStore keeps the owner's look-alike answers.
type LookalikeStore interface {
	// DismissLookalikes stores each file with the anchor: "Not alike" on a
	// group (each member) or "Take out" (one file). The anchor itself is
	// passed over. An unknown file is ErrNoRow.
	DismissLookalikes(ctx context.Context, step StepID, anchor FileID, files []FileID) error
	// LookalikeDismissed lists the pairs that name one of the files, as the
	// file or the anchor, by file then anchor; with no files, every pair.
	LookalikeDismissed(ctx context.Context, files []FileID) ([]LookalikePair, error)
}
