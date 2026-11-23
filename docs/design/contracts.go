// Package contracts sketches the shared types and interfaces of the reference
// library app. It is a design document that compiles, not an implementation:
// move it under internal/ when the project is scaffolded and split it by area.
//
// Reading order follows the data flow:
//
//	files -> views (extractors) -> evidence (producers) -> tags (merge)
//
// with storage, jobs, the worker protocol, models, capture and policy after.
// The matching decisions are in docs/adr.
package contracts

import (
	"context"
	"encoding/json"
	"strconv"
	"time"
)

// ---------------------------------------------------------------------------
// Identity
// ---------------------------------------------------------------------------

type (
	FileID     int64
	DirID      int64
	TagID      int64
	SourceID   int64
	BatchID    int64
	EvidenceID int64
	JobID      int64
	ReviewID   int64
)

// ---------------------------------------------------------------------------
// Files (ADR 0003, 0015, 0017)
// ---------------------------------------------------------------------------

// MediaKind is what a file is. The scanner records every kind from the first
// version; only images are processed at first.
type MediaKind string

const (
	KindImage    MediaKind = "image"
	KindVideo    MediaKind = "video"
	KindDocument MediaKind = "document" // PDF and similar
	KindText     MediaKind = "text"
	KindOther    MediaKind = "other"
)

// ScanEntry is what a directory listing gives without opening the file. The
// scanner writes only these columns, so a rescan never wipes probe results.
type ScanEntry struct {
	Name       string // file name only
	Kind       MediaKind
	Size       int64
	CreatedAt  time.Time // when the file landed on this disk; the default sort
	ModifiedAt time.Time
}

// ProbeInfo is what the worker learns by reading the file.
type ProbeInfo struct {
	Width      int
	Height     int
	DurationMs int64  // video and audio only
	MD5        string // hex; used for the Danbooru lookup
	PHash      uint64 // perceptual hash
	Format     string // from the content: "jpeg", "png", ...; decides /file or /preview
}

// File is one row of the narrow, hot table that the grid sorts and filters.
// Nothing large belongs here: embeddings and evidence live in their own tables.
type File struct {
	ID  FileID
	Dir DirID // folder path is stored once in a dirs table
	ScanEntry
	ProbeInfo        // zero until probed
	Probed    bool   // false until the worker has read the file
	Missing   bool   // seen before, not found by the last scan
	Note      string // the owner's free-text note; searchable
}

// Dir is a folder the app has listed (ADR 0020). Any folder the owner opens
// becomes one. Library marks a folder whose files get the background
// pipeline and a permanent watch; it covers every folder below it.
type Dir struct {
	ID        DirID
	Parent    DirID  // 0 for a drive root
	Name      string // last path element
	Path      string // absolute
	Library   bool   // set on this folder or inherited from a parent
	Denied    bool   // could not be read
	ListedAt  time.Time
	VisitedAt time.Time // drives pruning of folders that hold no user data
}

// ---------------------------------------------------------------------------
// Sources and batches (ADR 0009)
// ---------------------------------------------------------------------------

// Origin is what the operating system recorded about a download. On Windows it
// comes from the Zone.Identifier stream. It is read by a background job after
// the scan, because it means opening a stream per file.
type Origin struct {
	HostURL     string // the URL the bytes came from
	ReferrerURL string // the page it was downloaded from, when recorded
}

// Source is the post a file came from. Captured sources are not rebuildable:
// the post may be gone by the time anyone looks again.
type Source struct {
	ID           SourceID
	Site         string // "x.com", "pixiv.net", ...
	PostURL      string
	MediaURL     string
	Author       string // display name
	AuthorHandle string // stable handle or user id
	Caption      string
	Hashtags     []string
	SiteTags     []RawTag // tags the site itself attaches, with its own type hints
	PostedAt     time.Time
	FetchedAt    time.Time
}

// Batch groups files saved close together from the same site. The owner labels
// a batch once instead of tagging each file.
type Batch struct {
	ID        BatchID
	Site      string
	Label     string
	StartedAt time.Time
	EndedAt   time.Time
	FileCount int
}

// ---------------------------------------------------------------------------
// Tags (ADR 0010, 0013)
// ---------------------------------------------------------------------------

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
}

// Alias maps a raw spelling (another language, a hashtag, a booru tag, a typo)
// to a canonical tag.
type Alias struct {
	Text string // normalised: lower case, no leading '#', spaces for underscores
	Tag  TagID
}

// TagState is where a tag on a file stands. Only the owner can confirm or
// reject; the merge step only ever writes suggestions.
type TagState string

const (
	TagSuggested TagState = "suggested"
	TagConfirmed TagState = "confirmed"
	TagRejected  TagState = "rejected"
)

// TagAssignment is a tag on a file.
type TagAssignment struct {
	File       FileID
	Tag        TagID
	State      TagState
	Confidence float32  // 0..1; 1 for manual tags
	Producers  []string // which evidence producers support it
	UpdatedAt  time.Time
}

// ---------------------------------------------------------------------------
// Views and extractors (ADR 0015)
// ---------------------------------------------------------------------------

// ViewKind is the kind of content a describer consumes.
type ViewKind string

const (
	ViewImage ViewKind = "image"
	ViewText  ViewKind = "text"
)

// ViewRef says which part of a file something is about.
//
// Index 0 means the file as a whole: the only view of an image, and the
// aggregate of a video or document. Parts are numbered from 1 (frame, page or
// chunk), so the aggregate and the first part never collide.
type ViewRef struct {
	Kind   ViewKind
	Index  int   // 0 = whole file; 1.. = frame, page or chunk
	TimeMs int64 // position of a video frame; 0 otherwise
}

// View is one thing a describer can look at.
type View struct {
	Ref       ViewRef
	ImagePath string // for ViewImage: the original, or an extracted frame in a temp folder
	Text      string // for ViewText
}

// Extracted is what an extractor gets out of a file.
type Extracted struct {
	Views    []View
	Metadata map[string]string // embedded metadata: EXIF, XMP keywords, PNG text chunks
}

// Extractor turns a file of some kind into views. Extractors are per file
// type; describers never see the original file.
type Extractor interface {
	// Kinds lists the file kinds this extractor handles.
	Kinds() []MediaKind
	Extract(ctx context.Context, path string, f File) (Extracted, error)
}

// ---------------------------------------------------------------------------
// Evidence and producers (ADR 0008, 0012, 0016)
// ---------------------------------------------------------------------------

// Producer IDs for everything that can say something about a file.
const (
	ProducerManual     = "manual"
	ProducerMetadata   = "embedded_metadata"
	ProducerSidecar    = "sidecar"     // tag .txt, .json or .yaml files next to the file
	ProducerFilename   = "filename"    // site-specific name patterns
	ProducerOrigin     = "origin"      // Zone.Identifier
	ProducerSourcePost = "source_post" // gallery-dl capture or enrichment
	ProducerBooru      = "booru"       // reverse lookup
	ProducerEmbedder   = "embedder"
	ProducerTagger     = "tagger"
	ProducerCaptioner  = "captioner"
	ProducerClassifier = "classifier" // zero-shot categories, example-based characters
	ProducerResolver   = "resolver"   // leftover resolver
)

// Locality says whether a producer keeps content on this machine.
type Locality string

const (
	Local  Locality = "local"
	Remote Locality = "remote"
)

// EvidenceKind says how to read Evidence.Payload.
type EvidenceKind string

const (
	EvidenceRawTags   EvidenceKind = "raw_tags"  // []RawTag
	EvidenceCaption   EvidenceKind = "caption"   // Caption; the only stored copy of the text
	EvidenceEmbedding EvidenceKind = "embedding" // marker row; the vector is in the vector table
	EvidenceMetadata  EvidenceKind = "metadata"  // map[string]string
)

// RawTag is a tag exactly as a producer emitted it, before normalisation.
type RawTag struct {
	Text      string  `json:"text"`
	Namespace string  `json:"ns,omitempty"` // producer's own type hint: "character", "artist", "hashtag", ...
	Score     float32 `json:"score"`        // 0..1; 1 when the producer gives no score
}

// Caption is free text about a view, optionally with structured fields the
// prompt asked for.
type Caption struct {
	Text   string            `json:"text"`
	Fields map[string]string `json:"fields,omitempty"`
}

// Evidence is one raw statement about a file, kept so that tags can be
// re-derived at any time without re-running models or re-fetching posts.
//
// A row is identified by (File, View, Producer, Model, Kind, Source). Writing
// the same identity again replaces the row. Source is 0 except for evidence
// that belongs to one particular post, so a file found in two posts keeps both.
type Evidence struct {
	ID        EvidenceID
	File      FileID
	View      ViewRef
	Producer  string // one of the Producer constants
	Model     string // model ID and version for model producers; empty otherwise
	Kind      EvidenceKind
	Source    SourceID
	Payload   json.RawMessage
	CreatedAt time.Time
}

// Description is what a describer returns for one view. Any field may be empty.
type Description struct {
	Tags      []RawTag
	Caption   *Caption
	Embedding []float32
}

// DescriberInfo identifies a describer and what it needs.
type DescriberInfo struct {
	Producer string // ProducerEmbedder, ProducerTagger or ProducerCaptioner
	Model    string
	Input    ViewKind
	Locality Locality
}

// Describer looks at one view and says something about it. Describers are per
// kind of content (image or text), not per file type.
type Describer interface {
	Info() DescriberInfo
	Describe(ctx context.Context, v View) (Description, error)
}

// ViewResult is one describer's output for one view.
type ViewResult struct {
	Ref  ViewRef
	Desc Description
}

// Aggregator combines per-view results into one whole-file description, for
// files with more than one view (video frames, document pages): tags by vote,
// embeddings by average. The per-view results are stored as well.
type Aggregator interface {
	Aggregate(file FileID, perView []ViewResult) (Description, error)
}

// ---------------------------------------------------------------------------
// Merge (ADR 0012)
// ---------------------------------------------------------------------------

// AliasResolver maps a raw tag to a canonical one.
type AliasResolver interface {
	Resolve(raw RawTag) (tag Tag, ok bool)
}

// TrustPolicy ranks producers. Higher wins a conflict; agreement between
// producers raises confidence. The default order is in ADR 0012.
type TrustPolicy interface {
	Trust(producer string) int
}

// MergeResult is what the merge step proposes for one file.
type MergeResult struct {
	Assignments []TagAssignment // state is always TagSuggested
	Review      []ReviewItem    // conflicts, low-confidence picks, unresolved raw tags
}

// Merger derives tag suggestions from all evidence for a file. It must be
// deterministic and must never touch a confirmed or rejected assignment.
type Merger interface {
	Merge(ctx context.Context, file FileID, evidence []Evidence, existing []TagAssignment) (MergeResult, error)
}

// LeftoverResolver asks a local language model to map unresolved raw tags and
// captions to tags. It may only choose from the candidates it is given; new
// names come back as proposals for the owner, never as assignments.
type LeftoverResolver interface {
	Resolve(ctx context.Context, unresolved []RawTag, captions []Caption, candidates []Tag) (matched []TagAssignment, proposed []Tag, err error)
}

// ReviewKind is why something needs the owner's attention.
type ReviewKind string

const (
	ReviewConflict   ReviewKind = "conflict"   // producers disagree on a single-valued type
	ReviewUnsure     ReviewKind = "unsure"     // best candidate is below the confidence threshold
	ReviewUnresolved ReviewKind = "unresolved" // raw tags no alias matched
	ReviewNewTag     ReviewKind = "new_tag"    // the resolver proposes a tag that does not exist
)

// ReviewItem is one entry of the review screen beyond plain suggestions.
type ReviewItem struct {
	ID         ReviewID
	File       FileID
	Kind       ReviewKind
	Type       TagType         // for conflict and unsure
	Candidates []TagAssignment // for conflict and unsure
	Raw        []RawTag        // for unresolved
	Proposed   *Tag            // for new_tag
}

// ---------------------------------------------------------------------------
// Storage (ADR 0003, 0004, 0017)
// ---------------------------------------------------------------------------

type SortKey string

const (
	SortCreated    SortKey = "created"
	SortModified   SortKey = "modified"
	SortName       SortKey = "name"
	SortSize       SortKey = "size"
	SortSimilarity SortKey = "similarity" // only with Query.SimilarTo or Query.Text in semantic mode
)

// Query describes one view of the library. The zero value is "everything,
// newest first".
type Query struct {
	Text        string // full-text over captions, source captions, notes and tag names
	Semantic    bool   // treat Text as a description and search by embedding
	Dirs        []DirID
	Recursive   bool // include every folder below Dirs: the expanded view
	AllTags     []TagID
	AnyTags     []TagID
	NoTags      []TagID
	TagStates   []TagState // which assignment states the tag filters match; empty = confirmed only
	NeedsReview bool       // only files with suggestions or review items
	Kinds       []MediaKind
	Site        string
	Batch       BatchID // 0 = any
	SimilarTo   FileID  // 0 = off
	Sort        SortKey // empty = SortCreated
	Ascending   bool
}

// FileStore is the file index.
type FileStore interface {
	// UpsertScan writes a scan batch in one transaction. It touches only the
	// ScanEntry columns; a changed size or modified time clears Probed.
	UpsertScan(ctx context.Context, dir string, entries []ScanEntry) error
	MarkMissing(ctx context.Context, ids []FileID) error
	SetProbe(ctx context.Context, id FileID, p ProbeInfo) error
	SetNote(ctx context.Context, id FileID, note string) error

	// QueryIDs returns every matching ID in order. The UI holds this list
	// (8 bytes per file) and asks for rows only for what is on screen.
	// EnsureDir returns the row for a folder, creating it and any missing
	// parents. Dir, ChildDirs and SetLibrary serve the folder tree.
	EnsureDir(ctx context.Context, path string) (Dir, error)
	Dir(ctx context.Context, id DirID) (Dir, error)
	ChildDirs(ctx context.Context, parent DirID) ([]Dir, error)
	SetLibrary(ctx context.Context, id DirID, on bool) error
	// PruneVisited removes folders not visited since the cutoff that are not
	// library folders and hold no file with tags, notes or a source.
	PruneVisited(ctx context.Context, before time.Time) (removed []FileID, err error)

	QueryIDs(ctx context.Context, q Query) ([]FileID, error)
	Files(ctx context.Context, ids []FileID) ([]File, error)
	Path(ctx context.Context, id FileID) (string, error)
}

// SourceStore holds origins, sources and batches.
type SourceStore interface {
	SetOrigin(ctx context.Context, file FileID, o Origin) error
	OriginOf(ctx context.Context, file FileID) (o Origin, ok bool, err error)

	PutSource(ctx context.Context, s Source) (SourceID, error)
	LinkSource(ctx context.Context, file FileID, source SourceID) error
	SourcesOf(ctx context.Context, file FileID) ([]Source, error)
	// FilesToEnrich lists files that have a post URL but no fetched source.
	FilesToEnrich(ctx context.Context, limit int) ([]FileID, error)

	CreateBatch(ctx context.Context, b Batch, files []FileID) (BatchID, error)
	Batches(ctx context.Context) ([]Batch, error)
	LabelBatch(ctx context.Context, id BatchID, label string) error
}

// EvidenceStore holds raw evidence.
type EvidenceStore interface {
	// PutEvidence replaces rows with the same identity (see Evidence).
	PutEvidence(ctx context.Context, e []Evidence) error
	EvidenceFor(ctx context.Context, file FileID) ([]Evidence, error)
}

// TagStore holds the tag vocabulary, assignments and review items.
type TagStore interface {
	Tags(ctx context.Context, t TagType) ([]Tag, error)
	PutTag(ctx context.Context, t Tag) (TagID, error)
	PutAlias(ctx context.Context, a Alias) error
	Assignments(ctx context.Context, file FileID) ([]TagAssignment, error)

	// ReplaceSuggestions swaps a file's suggested rows and review items for
	// the new merge output, so suggestions that lost their support disappear.
	// Confirmed and rejected rows are never changed.
	ReplaceSuggestions(ctx context.Context, file FileID, r MergeResult) error
	// SetState is the owner confirming, rejecting or adding a tag by hand.
	SetState(ctx context.Context, files []FileID, tag TagID, s TagState) error

	ReviewItems(ctx context.Context, kind ReviewKind, limit int) ([]ReviewItem, error)
	ResolveReview(ctx context.Context, id ReviewID) error
}

// VectorStore persists embeddings at reduced precision in vectors.db, a file
// of its own that can be made again (ADR 0027). It is not part of Library.
// VectorIndex is the in-memory search structure built from it.
type VectorStore interface {
	PutVector(ctx context.Context, model string, file FileID, view ViewRef, vec []float32) error
	// EachVector streams every vector of one model, for building the index.
	EachVector(ctx context.Context, model string, fn func(file FileID, view ViewRef, vec []float32) error) error
	DeleteVectors(ctx context.Context, model string) error
	// CountVectors is compared with the embedding markers in library.db at
	// start; a file with a marker and no vector is queued again.
	CountVectors(ctx context.Context, model string) (int, error)
	// HasVectors reports which of the given files have a vector.
	HasVectors(ctx context.Context, model string, files []FileID) (map[FileID]bool, error)
	// DeleteFileVectors removes the vectors of files that are gone.
	DeleteFileVectors(ctx context.Context, files []FileID) error
}

// Library is everything in library.db. It is the only component that opens
// that file.
type Library interface {
	FileStore
	SourceStore
	EvidenceStore
	TagStore
	JobQueue
	SentLog
}

// ThumbStore holds the previews of a file: a normal one, and a large one
// made on demand (ADR 0026). Put replaces whatever was stored for that file and size. The first implementation is a separate SQLite file; a packed or
// pre-allocated store for hard disks can replace it behind this interface.
type ThumbStore interface {
	Put(ctx context.Context, id FileID, size ThumbSize, version string, webp []byte) error
	// Get returns ok=false when the stored thumbnail is missing or has a
	// different version.
	Get(ctx context.Context, id FileID, size ThumbSize, version string) (webp []byte, ok bool, err error)
	Delete(ctx context.Context, ids []FileID) error
}

// ThumbSize names a stored thumbnail size.
type ThumbSize string

const (
	ThumbNormal ThumbSize = "n"
	ThumbLarge  ThumbSize = "l" // made on demand
)

// ThumbVersion builds the version of a file's thumbnail. It changes when the
// file changes or when the thumbnail settings change. The UI puts it in the
// thumbnail URL, so the asset handler needs no library lookup and the webview
// can cache by URL.
func ThumbVersion(f File, size, quality int) string {
	return strconv.FormatInt(f.ModifiedAt.UTC().UnixNano(), 36) + "-" +
		strconv.FormatInt(f.Size, 36) + "-" +
		strconv.Itoa(size) + "q" + strconv.Itoa(quality)
}

// Match is one similarity search hit.
type Match struct {
	File  FileID
	View  ViewRef
	Score float32 // cosine similarity
}

// VectorIndex searches embeddings of one model. Vectors from different models
// are never mixed. The first implementation holds all vectors in one
// contiguous array and scans it.
type VectorIndex interface {
	Model() string
	Dim() int
	Put(file FileID, view ViewRef, vec []float32) error
	Remove(file FileID)
	Vector(file FileID, view ViewRef) (vec []float32, ok bool)
	Search(query []float32, k int, within []FileID) ([]Match, error)
}

// ---------------------------------------------------------------------------
// Jobs (ADR 0005)
// ---------------------------------------------------------------------------

type JobKind string

const (
	JobThumbnail JobKind = "thumbnail" // worker: thumbnail, size, hashes, embedded metadata in one read
	JobOrigin    JobKind = "origin"    // app: read the recorded download origin
	JobExtract   JobKind = "extract"   // file -> views; trivial for images
	JobDescribe  JobKind = "describe"  // one describer on one file
	JobClassify  JobKind = "classify"  // categories and known characters from the embedding
	JobEnrich    JobKind = "enrich"    // fetch post metadata for a known post URL
	JobLookup    JobKind = "lookup"    // reverse lookup
	JobCapture   JobKind = "capture"   // download a pasted URL; File is 0, Arg is the URL
	JobMerge     JobKind = "merge"
	JobResolve   JobKind = "resolve" // leftover resolver
)

// RunsInWorker reports whether a job runs in the worker process. Only those
// are affected by a worker crash. A describe job runs there unless its
// producer is the captioner, which is an HTTP call made by the app.
func RunsInWorker(kind JobKind, producer string) bool {
	switch kind {
	case JobThumbnail:
		return true
	case JobDescribe:
		return producer != ProducerCaptioner
	}
	return false
}

// WorkClass groups jobs by how much they may disturb the user (ADR 0021).
type WorkClass int

const (
	WorkInteractive WorkClass = iota // on screen or asked for by hand: always runs
	WorkLight                        // listing, origin, thumbnail backlog
	WorkHeavy                        // tagger, embeddings, captions
)

type Allowance int

const (
	AllowRun     Allowance = iota
	AllowReduced           // fewer requests in flight
	AllowPaused
)

// Governor decides whether background work may run now. The scheduler asks it
// before every Take. It is Go code in the app; the worker is not involved.
type Governor interface {
	Allow(c WorkClass) (a Allowance, reason string)
	// RunNow and PauseFor are the owner's overrides from the status pill (phase 4).
	RunNow(d time.Duration)
	PauseFor(d time.Duration)
	// OnChange is called when an allowance changes, so the scheduler can stop
	// handing out work and unload models after a long pause.
	OnChange(fn func(c WorkClass, a Allowance, reason string))
}

type JobState string

const (
	JobPending JobState = "pending"
	JobRunning JobState = "running"
	JobFailed  JobState = "failed" // permanent; needs the owner or a changed file to retry
)

// Priority orders the queue. Higher runs first. What is on screen is not a
// stored priority: see JobQueue.SetVisible.
type Priority int

const (
	PriorityBacklog   Priority = 0
	PriorityNew       Priority = 10 // files that just appeared in the folder
	PrioritySelection Priority = 20 // the owner asked for these
)

// Job is one unit of work. (File, Kind, Producer, Model) identifies it; there
// is at most one job per identity. Done jobs are deleted.
type Job struct {
	ID        JobID
	File      FileID // 0 for JobCapture
	Kind      JobKind
	Producer  string // for JobDescribe: which describer
	Model     string
	Arg       string // for JobCapture: the URL
	Priority  Priority
	State     JobState
	Attempts  int
	NotBefore time.Time // retry no earlier than this
	Suspect   bool      // was in flight when the worker crashed; must run alone
	LastError string
}

// JobQueue lives in the app, not in the worker. The app hands the worker a
// few jobs at a time, so reprioritising needs no cancel message.
type JobQueue interface {
	// Ensure creates each job if it does not exist and raises its priority
	// if it does. A failed job is left alone unless retryFailed is set.
	Ensure(ctx context.Context, jobs []Job, retryFailed bool) error

	// SetVisible replaces the set of files that are on screen. Their jobs run
	// before everything else, most recently requested first; files that leave
	// the set fall back to their stored priority. Held in memory only.
	SetVisible(files []FileID)

	// Take marks up to n runnable jobs of the given kinds as running and
	// returns them: visible files first, then priority, then newest file. A
	// suspect job is only ever returned alone.
	Take(ctx context.Context, kinds []JobKind, n int) ([]Job, error)

	// Complete deletes the job.
	Complete(ctx context.Context, id JobID) error
	// Retry puts a job back to pending for a temporary failure (out of GPU
	// memory, model not ready, network) and counts an attempt.
	Retry(ctx context.Context, id JobID, notBefore time.Time, reason string) error
	// Fail marks a job permanently failed (the file cannot be decoded).
	Fail(ctx context.Context, id JobID, reason string) error

	// RequeueAfterCrash handles a worker crash for running jobs of the given
	// kinds. A job that was alone in flight is the culprit: it gets an
	// attempt counted and fails for good after the limit. Jobs that shared
	// the flight are marked suspect and re-run one at a time, with no attempt
	// counted, so one bad file cannot fail its neighbours.
	RequeueAfterCrash(ctx context.Context, kinds []JobKind) error

	// ResetRunning returns every running job to pending without counting an
	// attempt. Called once at app start-up, after an unclean exit.
	ResetRunning(ctx context.Context) error
}

// ---------------------------------------------------------------------------
// Worker protocol (ADR 0006)
// ---------------------------------------------------------------------------
//
// One JSON object per line on the worker's stdin (requests) and stdout
// (responses). Stderr is for logs only. The field-by-field specification is
// protocol.md; protocol/schema.json and protocol/golden are what the tests use.

// ProtocolVersion is sent in hello and must equal the worker's.
const ProtocolVersion = 1

const (
	MethodHello       = "hello"
	MethodThumbnail   = "thumbnail"
	MethodLoadRuntime = "load_runtime"
	MethodLoadModel   = "load_model"
	MethodUnloadModel = "unload_model"
	MethodEmbedImage  = "embed_image"
	MethodEmbedText   = "embed_text"
	MethodTag         = "tag"
)

type Request struct {
	ID     int64           `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	ID     int64           `json:"id"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *WorkerError    `json:"error,omitempty"`
}

// Error codes the app acts on.
const (
	ErrBadRequest    = "bad_request"     // malformed request: a bug; log and Fail
	ErrDecodeFailed  = "decode_failed"   // bad file: JobQueue.Fail
	ErrNotFound      = "not_found"       // file gone: mark missing
	ErrUnsupported   = "unsupported"     // format the worker cannot read: Fail
	ErrNoRuntime     = "runtime_missing" // load_runtime has not succeeded
	ErrModelNotReady = "model_not_ready" // Retry after load_model
	ErrOutOfMemory   = "out_of_memory"   // GPU memory: Retry later
	ErrInternal      = "internal"
)

type WorkerError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *WorkerError) Error() string { return e.Code + ": " + e.Message }

// HelloParams opens the conversation. hello must be the first request.
type HelloParams struct {
	Protocol  int `json:"protocol"`
	MaxFileMB int `json:"max_file_mb,omitempty"` // refuse larger files; bounds worker memory
}

// HelloResult reports what the worker is, before any runtime is loaded.
type HelloResult struct {
	Protocol   int      `json:"protocol"`
	Version    string   `json:"version"`
	Formats    []string `json:"formats"`     // decodable formats
	OrtVersion string   `json:"ort_version"` // the ONNX Runtime version the worker was built against
}

// ThumbnailParams asks for a preview. The app also uses this with a larger
// size and Format "jpeg" to downscale an image before sending it to the
// caption server.
type ThumbnailParams struct {
	Path    string `json:"path"`
	Size    int    `json:"size"`             // longest side in pixels
	Quality int    `json:"quality"`          // 1..100
	Format  string `json:"format,omitempty"` // "webp" (default) or "jpeg"
	Probe   bool   `json:"probe,omitempty"`  // also return hashes and metadata
}

// ThumbnailResult carries the preview back to the app, which stores it. The
// worker reads the file once: the same bytes feed the MD5, the decoder, the
// perceptual hash and the metadata. encoding/json writes Data as base64; at
// around 10 KB per thumbnail that is acceptable on a pipe.
type ThumbnailResult struct {
	Width  int    `json:"width"` // of the original
	Height int    `json:"height"`
	Data   []byte `json:"data"`
	// The rest is present only when Probe was set.
	MD5          string            `json:"md5,omitempty"`           // 32 hex characters
	Grey         []byte            `json:"grey,omitempty"`          // 32x32 grey pixels; PerceptualHash turns it into ProbeInfo.PHash
	SourceFormat string            `json:"source_format,omitempty"` // from the content, not the extension
	Metadata     map[string]string `json:"metadata"`                // empty, not absent, when there is none
}

// LoadRuntimeParams points the worker at the GPU pack. The app sends it after
// hello when a pack is installed, and again after every worker restart.
type LoadRuntimeParams struct {
	Dir string `json:"dir"`
}

type LoadRuntimeResult struct {
	OrtVersion string   `json:"ort_version"` // of the DLL that was loaded
	Providers  []string `json:"providers"`   // "cuda", "cpu"
}

// LoadModelParams is the part of a ModelManifest the worker needs. The app
// builds it from the manifest; catalogue fields such as download URLs and
// phrase vectors stay in the app.
type LoadModelParams struct {
	Model         string     `json:"model"`  // ModelManifest.ID
	Family        string     `json:"family"` // selects worker code
	Dir           string     `json:"dir"`    // where the model's files are
	ImageFile     string     `json:"image_file,omitempty"`
	TextFile      string     `json:"text_file,omitempty"`
	LabelsFile    string     `json:"labels_file,omitempty"` // taggers
	Dim           int        `json:"dim,omitempty"`
	Preprocess    Preprocess `json:"preprocess"`
	Device        string     `json:"device,omitempty"` // "cuda" (default) or "cpu"
	GPUMemLimitMB int        `json:"gpu_mem_limit_mb,omitempty"`
}

type EmbedImageParams struct {
	Path  string `json:"path"`
	Model string `json:"model"`
}

// EmbedTextParams carries token numbers, not text. Tokenizing is Go code
// (Tokenizer); the worker only runs the model.
type EmbedTextParams struct {
	IDs   []int32 `json:"ids"`
	Model string  `json:"model"`
}

// Tokenizer turns text into the token numbers one model family expects,
// already cut or padded to the model's length.
type Tokenizer interface {
	Family() string
	Encode(text string) ([]int32, error)
}

// PerceptualHash computes the 64-bit hash from the worker's 32x32 grey image.
// The definition is fixed in worker.md; stored hashes depend on it.
type PerceptualHash func(grey [32 * 32]byte) uint64

type EmbedResult struct {
	Model  string    `json:"model"`
	Vector []float32 `json:"vector"`
}

type TagParams struct {
	Path      string  `json:"path"`
	Model     string  `json:"model"`
	Threshold float32 `json:"threshold"`
}

type TagResult struct {
	Model string   `json:"model"`
	Tags  []RawTag `json:"tags"`
}

// Worker is the app's side of the protocol: one supervised worker process.
//
// The implementation puts a deadline on every request. A request that passes
// it means a hung decoder or GPU call: the worker is killed and restarted, and
// the queue is told through RequeueAfterCrash. After any restart the client
// replays load_runtime and load_model for whatever was loaded.
type Worker interface {
	Hello(ctx context.Context, p HelloParams) (HelloResult, error)
	Thumbnail(ctx context.Context, p ThumbnailParams) (ThumbnailResult, error)
	LoadRuntime(ctx context.Context, p LoadRuntimeParams) (LoadRuntimeResult, error)
	LoadModel(ctx context.Context, p LoadModelParams) error
	UnloadModel(ctx context.Context, model string) error
	EmbedImage(ctx context.Context, p EmbedImageParams) (EmbedResult, error)
	EmbedText(ctx context.Context, p EmbedTextParams) (EmbedResult, error)
	Tag(ctx context.Context, p TagParams) (TagResult, error)
	// Close shuts the worker down by closing its stdin.
	Close() error
}

// ---------------------------------------------------------------------------
// Models (ADR 0007, 0014)
// ---------------------------------------------------------------------------

type ModelRole string

const (
	RoleImageEmbedding ModelRole = "image_embedding"
	RoleTextEmbedding  ModelRole = "text_embedding" // for documents; later
	RoleTagger         ModelRole = "tagger"
	RoleCaptioner      ModelRole = "captioner"
	RoleResolver       ModelRole = "resolver" // text model for the leftover resolver
)

// RemoteFile is one downloadable file.
type RemoteFile struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// Preprocess is the input a model expects. Keeping it in the manifest means a
// new model of a supported family needs no code change.
type Preprocess struct {
	Size   int        `json:"size"`   // square input edge in pixels
	Resize string     `json:"resize"` // "squash", "crop" or "pad"
	Mean   [3]float32 `json:"mean"`
	Std    [3]float32 `json:"std"`
	BGR    bool       `json:"bgr,omitempty"`
	NHWC   bool       `json:"nhwc,omitempty"` // channel-last input
}

// ModelManifest describes one entry of the model catalogue (models.json).
type ModelManifest struct {
	ID         string       `json:"id"` // stable, includes the version
	Role       ModelRole    `json:"role"`
	Family     string       `json:"family"` // "siglip", "clip", "wd-tagger": selects worker code
	Name       string       `json:"name"`
	License    string       `json:"license"`
	Files      []RemoteFile `json:"files"`
	Dim        int          `json:"dim,omitempty"` // embedding size
	VRAMMB     int          `json:"vram_mb"`       // rough requirement
	Preprocess Preprocess   `json:"preprocess"`
	// PhraseVectors are precomputed text embeddings for the default category
	// phrases, so zero-shot categories work before the text tokenizer exists.
	PhraseVectors map[string][]float32 `json:"phrase_vectors,omitempty"`
}

// RuntimeManifest describes one downloadable runtime component
// (runtime.json): the GPU pack, or a tool such as gallery-dl.
type RuntimeManifest struct {
	ID         string       `json:"id"`                    // "gpu-pack", "gallery-dl"
	Version    string       `json:"version"`               //
	OrtVersion string       `json:"ort_version,omitempty"` // GPU pack only; must equal HelloResult.OrtVersion
	Files      []RemoteFile `json:"files"`
}

// ModelEndpoint configures a chat-style model on an OpenAI-compatible local
// server: the captioner, and the leftover resolver. Locality is derived from
// BaseURL, never set by hand.
type ModelEndpoint struct {
	BaseURL   string // "http://localhost:8080/v1"
	Model     string
	Prompt    string
	MaxTokens int
	MaxEdge   int // captioner: downscale the image to this first, via the worker
	Parallel  int // concurrent requests
}

// ModelServer lists the models a caption server offers, where its API can
// say. The owner runs the server; the app never starts it or pulls into it.
type ModelServer interface {
	List(ctx context.Context) ([]string, error)
}

// ModelManager owns the catalogues, downloads and the per-role selection.
// Nothing is bundled; the app works with no models installed.
type ModelManager interface {
	Catalogue() []ModelManifest
	Installed() []ModelManifest
	// Download fetches a model's files with resume and checksum verification.
	Download(ctx context.Context, id string, progress func(done, total int64)) error
	Remove(id string) error

	// Select chooses the model for a role. For the image embedding role the
	// new model becomes pending: a re-embed runs in the background and the
	// active model keeps answering searches until Activate.
	Select(role ModelRole, id string) error
	Active(role ModelRole) (ModelManifest, bool)
	Pending(role ModelRole) (ModelManifest, bool)
	Activate(role ModelRole) error

	// EnsureRuntime downloads a runtime component if it is missing or out of
	// date and returns its folder. For "gpu-pack" it refuses a pack whose
	// OrtVersion differs from the worker's.
	EnsureRuntime(ctx context.Context, id string, progress func(done, total int64)) (dir string, err error)
}

// ---------------------------------------------------------------------------
// Capture (ADR 0009)
// ---------------------------------------------------------------------------

// OriginReader reads what the OS recorded about a download. One
// implementation per operating system.
type OriginReader interface {
	ReadOrigin(path string) (o Origin, ok bool, err error)
}

// FilenameHint is what a filename pattern recovered.
type FilenameHint struct {
	Site    string
	PostURL string // rebuilt from an ID in the name, when possible
	MD5     string // when the name is a hash
}

// FilenameParser recognises site-specific filename patterns.
type FilenameParser interface {
	Parse(name string) (h FilenameHint, ok bool)
}

// FetchedFile is one downloaded file with the post it belongs to.
type FetchedFile struct {
	Path   string
	Source Source
}

// Fetcher wraps gallery-dl. It contacts the post's site, so it is a remote
// producer; what it sends is a URL and the owner's cookies for that site.
type Fetcher interface {
	Locality() Locality
	// Download saves every image of a post or artist URL into dir.
	Download(ctx context.Context, url, dir string) ([]FetchedFile, error)
	// Metadata fetches post metadata only, for enriching existing files.
	Metadata(ctx context.Context, postURL string) ([]Source, error)
}

// ReverseLookup finds the post an image came from (SauceNAO, Danbooru). It is
// a remote producer and subject to the privacy policy.
type ReverseLookup interface {
	Locality() Locality
	ByMD5(ctx context.Context, md5 string) (src Source, ok bool, err error)
	ByImage(ctx context.Context, path string) (src Source, ok bool, err error)
}

// ---------------------------------------------------------------------------
// Policy and platform (ADR 0011, 0016)
// ---------------------------------------------------------------------------

// RemoteRule allows one remote producer for part of the library.
type RemoteRule struct {
	Producer  string      // a Producer constant
	DirPrefix string      // empty = every folder
	Kinds     []MediaKind // empty = images only; documents and text must be listed
}

// PrivacyPolicy decides whether a producer may see a file. Local producers
// are always allowed. Remote producers need Settings.AllowRemote and a
// matching RemoteRule. Model and runtime downloads are not producers: they
// send nothing about the library and are not subject to this check.
type PrivacyPolicy interface {
	Allows(producer string, loc Locality, f File) bool
}

// SentRecord notes that something left the machine.
type SentRecord struct {
	File     FileID
	Producer string
	Host     string
	What     string // "image", "text", "md5", "post url"
	At       time.Time
}

// SentLog is the per-file record of what was sent where.
type SentLog interface {
	RecordSent(ctx context.Context, r SentRecord) error
	SentFor(ctx context.Context, file FileID) ([]SentRecord, error)
}

// Platform is the small set of OS-specific operations.
// Activity is what the governor reads to decide whether background work may
// run (ADR 0021). Every value leaves out this app's own processes.
type Activity struct {
	FullScreenBusy bool          // a full-screen game or presentation is in front
	ListedProgram  string        // a program from Settings.PauseFor that is running; empty if none
	GPUUtil        int           // percent, from other processes; -1 if unknown
	GPUMemFreeMB   int           // -1 if unknown
	CPUUtil        int           // percent, from other processes
	IdleFor        time.Duration // since the last keyboard or mouse input
	OnBattery      bool
}

type Platform interface {
	OriginReader
	// Activity samples the machine. Called every few seconds by the governor.
	Activity(ownPIDs []int) (Activity, error)
	// LowerPriority puts a child process below normal priority.
	LowerPriority(pid int) error
	// FileIcon returns the system icon for a file type as PNG.
	FileIcon(ext string, size int) ([]byte, error)
	// Trash moves files and folders to the recycle bin.
	Trash(paths []string) error
	// CreatedTime returns when the file landed on disk, falling back to the
	// modified time where the filesystem does not record it.
	CreatedTime(path string) (time.Time, error)
	RevealInFileManager(path string) error
	// DriveKind returns "fixed", "removable" or "network" for the drive a
	// path is on. Only fixed drives may hold library folders (ADR 0025).
	DriveKind(path string) (string, error)
	// BindLifetime makes a child process die with this one.
	BindLifetime(pid int) error
}

// ---------------------------------------------------------------------------
// Settings (ADR 0017)
// ---------------------------------------------------------------------------

type Settings struct {
	LibraryDirs []string // folders that get the background pipeline; any folder can be browsed
	DataDir     string   // library.db and thumbs.db; put this on an SSD
	ModelsDir   string   // downloaded models, the GPU pack and tools

	ThumbSize    int // longest side, pixels
	ThumbQuality int

	// Background work (ADR 0021).
	BackgroundMode string   // "auto", "scheduled" or "manual"
	QuietHours     [2]int   // scheduled mode: start and end hour, local time
	PauseFor       []string // program names that pause heavy work while running

	BatchGap time.Duration // downloads closer than this from one site form a batch

	Caption         ModelEndpoint
	Resolver        ModelEndpoint // may be the same server as Caption
	CaptionNewFiles bool          // caption new downloads automatically

	AllowRemote bool // master switch for remote producers
	RemoteRules []RemoteRule
}
