package contracts

import (
	"context"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Storage (ADR 0003, 0004, 0017)

type SortKey string

const (
	SortCreated    SortKey = "created"
	SortModified   SortKey = "modified"
	SortName       SortKey = "name"
	SortSize       SortKey = "size"
	SortKind       SortKey = "kind"       // the kind's name: document, image, other, text, video
	SortExt        SortKey = "ext"        // the file type: the lower-case extension of the name
	SortSimilarity SortKey = "similarity" // only with Query.SimilarTo or Query.Text in semantic mode
)

// SortBy is one key of an order, with its direction (ADR 0035).
type SortBy struct {
	Key       SortKey
	Ascending bool
}

// MaxOrderKeys is how many keys an order may have.
const MaxOrderKeys = 3

// DefaultOrder is the order of a query that names none: added, newest first.
var DefaultOrder = []SortBy{{Key: SortCreated}}

// orderKeys are the keys an order may use; similarity stays a single key.
var orderKeys = map[SortKey]bool{
	SortCreated: true, SortModified: true, SortName: true, SortSize: true, SortKind: true, SortExt: true,
	SortPixels: true,
}

// CleanOrder keeps the keys an order may use, each once, at most
// MaxOrderKeys of them. What is left may be empty.
func CleanOrder(order []SortBy) []SortBy {
	out := []SortBy{}
	seen := map[SortKey]bool{}
	for _, by := range order {
		if !orderKeys[by.Key] || seen[by.Key] || len(out) == MaxOrderKeys {
			continue
		}
		seen[by.Key] = true
		out = append(out, by)
	}
	return out
}

// FileExt is the file type a name sorts by: its extension in lower case,
// without the dot; empty for a name without one.
func FileExt(name string) string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(name), "."))
}

// Query describes one view of the library. The zero value is "everything,
// newest first".
type Query struct {
	Missing  bool   // only files the last scan did not find; they are left out otherwise (ADR 0024)
	Unprobed bool   // only files the worker has not read yet
	Text     string // a description, searched by embedding with Semantic (phase 4); words go in Words
	Semantic bool   // treat Text as a description and search by embedding
	// Words are the words of a search (ADR 0045): a file matches each one
	// not negated in its name, as any part of it, or in its row of the
	// index, as whole words; and none of the negated ones in either.
	Words     []SearchWord
	Dirs      []DirID
	Recursive bool // include every folder below Dirs: the expanded view
	InLibrary bool // with Recursive: leave out excluded folders and everything below them
	// WholeLibrary lists the files of every library folder, in place of
	// Dirs: a search of the whole library.
	WholeLibrary bool
	ShowHidden   bool // include files marked hidden and, with Recursive, what is below a hidden folder
	// AppFiles includes the app's own metadata files (IsAppMetaFile),
	// which are left out otherwise (ADR 0061 §5.2).
	AppFiles  bool
	AllTags   []TagID
	AnyTags   []TagID
	NoTags    []TagID
	TagSets   [][]TagID  // for each set, the file carries one of its tags: a tag: of a search that names several
	TagStates []TagState // which assignment states the tag filters match; empty = confirmed only
	// OwnersOnly has the tag filters pass over a tag a rule put on that the
	// owner has not answered for (RuleMade): what may be learned from.
	OwnersOnly bool
	// SuggestedTags are tags every file must carry confirmed, suggested or
	// as a Not sure item, never rejected: the sidebar's "Tags in this view"
	// (board 53). TagStates does not apply to them.
	SuggestedTags []TagID
	// Media are medium tags the file must have one of (board 58): by its
	// medium confirmed, or suggested while it has none confirmed. NoMedia
	// are those it must have none of, read the same way. TagStates does
	// not apply to them.
	Media   []TagID
	NoMedia []TagID
	// MediaKinds are media decided by the kind of file, not by a tag
	// (ADR 0082 §4): the file is of one of the Media or of one of these.
	// NoMediaKinds are kinds it must not be of. A file of such a kind
	// (MediaKind.OwnMedium) is in no medium by its tags, whatever tags it has.
	MediaKinds   []MediaKind
	NoMediaKinds []MediaKind
	// People are the person: terms of a search (board 159, ADR 0065 §7):
	// for each set, the file carries one of its tags confirmed, or
	// suggested with the match by face (ProducerFaceMatch) among the
	// producers. NoPeople are tags it carries neither way. TagStates does
	// not apply to them.
	People   [][]TagID
	NoPeople []TagID
	// FaceUnsure keeps only the files with a Not sure item of one of these
	// tags that the match by face supports: the strip's "N more are not
	// sure" (board 159).
	FaceUnsure  []TagID
	NeedsReview bool // only files with suggestions or review items
	Kinds       []MediaKind
	Exts        []string // only files of these extensions, as FileExt gives them
	Site        string
	Batch       BatchID // 0 = any
	// Sequences are the sequence: terms of a search (ADR 0061 §4): a file
	// is a step of a sequence each term not negated names, and of none a
	// negated one names.
	Sequences []SequenceTerm
	// FoldSequences shows a confirmed sequence as its first step alone
	// (ADR 0061 §4, board 128): a step, not offered, is left out while an
	// earlier step of its confirmed sequence, not offered, is on disk.
	FoldSequences bool
	// FoldGroups shows a file group as its lead alone (ADR 0083): a part is
	// left out while its lead is on disk beside it and not hidden from the
	// query where the part would show. A word then matches a lead by the
	// name of a part too. A lead left out by Nsfw leaves its parts out with
	// it, as their names tell its own. It is not read with Missing, Kinds or Exts,
	// which may ask for the parts themselves.
	FoldGroups bool
	// Colours are the colours a search names (ADR 0057): a file has each
	// one not negated and none of the negated ones.
	Colours []ColourTerm
	// Sizes are the size terms of a search (board 114): a file's size as
	// shown is known and fits each one, or lies outside it when negated.
	Sizes []SizeTerm
	// Unsized keeps only the files whose size is not known (ShownSize):
	// those a size term leaves out, which the strip counts.
	Unsized bool
	// Collection lists the files of a collection (ADR 0046 §2), from every
	// folder, in place of Dirs; its missing files are in it too, in their
	// place. 0 = off.
	Collection CollectionID
	SimilarTo  FileID // 0 = off
	// Only keeps, when not empty, only these of the files the rest
	// matches: the files a search by a sentence shows, which the counts
	// beside them are counted over (ADR 0059 §5).
	Only []FileID
	// NotUnder leaves out the files of these folders and of every folder
	// below them, hidden and excluded ones too: the folders an assistant
	// is never sent (ADR 0028).
	NotUnder []DirID
	// Nsfw leaves out the files that count as NSFW, or keeps them alone
	// (ADR 0079).
	Nsfw  NsfwChoice
	Order []SortBy // the keys in turn, then the ID; empty = DefaultOrder
}

// Folds says the query leaves the parts of the file groups out
// (FoldGroups).
func (q Query) Folds() bool {
	return q.FoldGroups && !q.Missing && len(q.Kinds) == 0 && len(q.Exts) == 0
}

// Sorts reports whether a key of the order is this one.
func (q Query) Sorts(key SortKey) bool {
	for _, by := range q.Order {
		if by.Key == key {
			return true
		}
	}
	return false
}

// Ordered is the order the query is sorted in: its own keys, or the
// default. A leading SortMatch stays only while the query is Ranked or
// Coloured, a leading SortPosition only while it lists a collection.
func (q Query) Ordered() []SortBy {
	order := CleanSearchOrder(q.Order)
	if len(order) > 0 && order[0].Key == SortMatch && !q.Ranked() && !q.Coloured() && !q.Faced() {
		order = order[1:]
	}
	if len(order) > 0 && order[0].Key == SortPosition && q.Collection == 0 {
		order = order[1:]
	}
	if len(order) > 0 {
		return order
	}
	return DefaultOrder
}

// DateKey is the order's first key when it is a date (created or
// modified), and "" for any other first key.
func (q Query) DateKey() SortKey {
	if first := q.Ordered()[0].Key; first == SortCreated || first == SortModified {
		return first
	}
	return ""
}

// DatedFile is one file of a listing with the date its order's first key
// holds: when it was added or when it changed.
type DatedFile struct {
	ID FileID
	At time.Time
}

// Every store returns these, whatever it is made of.
var (
	ErrNoRow = errors.New("no such row")
	// ErrExists is an insert whose key a row has already.
	ErrExists       = errors.New("a row with this key exists")
	ErrNotSupported = errors.New("not supported by this store")
	ErrIntoItself   = errors.New("a folder cannot go into itself or a folder below it")
	ErrTagTaken     = errors.New("another tag of this kind has this name")
	ErrAliasTaken   = errors.New("another tag has this alias") // as an *AliasTakenError
	ErrBuiltin      = errors.New("a collection the app makes is not renamed or deleted")
	ErrBadTagMedia  = errors.New("a tag is for any file, images or videos")
	// ErrBadTagLink is a link that is not an http or https address, or
	// one more than MaxTagLinks.
	ErrBadTagLink = errors.New("a tag's link is an http or https address, at most 10 of them")
	// ErrTagNotPerson is the switch Recognise by face on a tag that is not
	// a person (ADR 0065 §6).
	ErrTagNotPerson = errors.New("only a person tag is recognised by face")
	// ErrBadTagFace is an answer for a face whose box is not in the
	// picture, or that is neither yes nor no.
	ErrBadTagFace = errors.New("a face's box lies in the picture and its answer is yes or no")
)

// FileLookup is the part of FileStore that finds files and folders the
// index knows and changes none: what a job reads of it. The scanner and
// the screens take the whole FileStore.
type FileLookup interface {
	// QueryIDs returns every matching ID in order. The UI holds this list
	// (8 bytes per file) and asks for rows only for what is on screen.
	QueryIDs(ctx context.Context, q Query) ([]FileID, error)
	// CountQuery counts the files QueryIDs lists, without listing them;
	// the query's order is not read.
	CountQuery(ctx context.Context, q Query) (int, error)
	Files(ctx context.Context, ids []FileID) ([]File, error)
	Path(ctx context.Context, id FileID) (string, error)
	// ExistingFiles returns those of the files that have a row, whatever
	// its state (missing and deleted rows included), in order of ID. The
	// sweep of thumbs.db asks it which rows there still belong to a file.
	ExistingFiles(ctx context.Context, ids []FileID) ([]FileID, error)
	Dir(ctx context.Context, id DirID) (Dir, error)
	// LibraryDirs lists the folders marked with SetLibrary themselves, not
	// the folders below them, sorted by path.
	LibraryDirs(ctx context.Context) ([]Dir, error)
}

// FileStore is the file index.
type FileStore interface {
	FileLookup
	NsfwStore
	FileGroupStore

	// UpsertScan writes a scan batch in one transaction. It touches only the
	// ScanEntry columns, except for a file whose size or modified time
	// changed: its content changed, so its probe is cleared (Probed false,
	// ProbeInfo zero) and the evidence of ContentProducers is dropped, in
	// the same transaction. The backlog then reads the file again.
	UpsertScan(ctx context.Context, dir string, entries []ScanEntry) error
	// MarkMissing marks files missing, as MarkGone does.
	MarkMissing(ctx context.Context, ids []FileID) error
	// RemoveMissing deletes the rows of missing files with everything stored
	// for them: evidence, tags, sources, the note, jobs (ADR 0024). A file
	// that is not marked missing is left alone. It returns the files removed.
	RemoveMissing(ctx context.Context, ids []FileID) ([]FileID, error)
	SetProbe(ctx context.Context, id FileID, p ProbeInfo) error
	// SetVideoProbe marks a video read and keeps what was read of it. Its
	// MD5 and the rest of its probe stay as they are, as SetProbe's would
	// not: the hasher may have been there first (ADR 0082). An unknown file
	// is ErrNoRow.
	SetVideoProbe(ctx context.Context, id FileID, p VideoProbe) error
	// SetDuration sets how long a file the worker has read plays, and
	// nothing else of its probe: the sweep that reads the headers of the
	// animations again (ADR 0068). A file not known, or not read yet, is
	// ErrNoRow: its probe will say.
	SetDuration(ctx context.Context, id FileID, ms int64) error
	// SetKindByExtension makes the files of these extensions (as FileExt
	// gives them) of kind, whatever they were, and says how many changed:
	// a format an extension of the app makes the pictures of came or went
	// (ADR 0072). No extensions change nothing.
	SetKindByExtension(ctx context.Context, exts []string, kind MediaKind) (int, error)
	// ProbedByExtension lists the files of these extensions (as FileExt
	// gives them) the worker has read, in order of ID after the given
	// one, at most limit of them; deleted ones are left out.
	ProbedByExtension(ctx context.Context, exts []string, after FileID, limit int) ([]FileID, error)
	SetNote(ctx context.Context, step StepID, id FileID, note string) error
	// SetTurn stores the quarter turns the owner gave a file in the viewer,
	// taken through TurnOf (ADR 0042). An unknown file is ErrNoRow.
	SetTurn(ctx context.Context, id FileID, turn int) error
	// MarkDeleted records that the owner moved these files to the recycle
	// bin. The rows stay, hidden from every query (ADR 0024, 0033).
	// UpsertScan clears the mark of a file it finds at its path again.
	MarkDeleted(ctx context.Context, ids []FileID, when time.Time) error
	// MoveFile gives a file's row the folder and the name it now has on
	// disk, and the kind that goes with it; a new ending clears the probe.
	// A rename passes the folder it is in. A hidden row (missing or
	// deleted) that held the name is set aside: it keeps its tags and
	// notes, and no listing finds it at that path again. A row on screen
	// that holds it is ErrNameTaken.
	MoveFile(ctx context.Context, id FileID, dir DirID, name string, kind MediaKind) error
	// SetFileAside takes a hidden row (missing or deleted) off its name, as
	// MoveFile does with a row that held the name it takes: the row keeps
	// its tags and notes, and a listing that finds a file at that path makes
	// a new row for it. A file replaced by another goes this way. A row on
	// screen is ErrNameTaken; a row set aside already is left as it is.
	SetFileAside(ctx context.Context, id FileID) error
	// MoveDir gives a folder's row its new parent and name, and the folders
	// below it their new paths; their files follow. Missing folder rows at
	// those paths are set aside as MoveFile does, and one set aside before
	// stays where it was. A drive is not moved or
	// renamed, and a folder is not moved into itself.
	MoveDir(ctx context.Context, id, parent DirID, name string) error

	// EnsureDir returns the row for a folder, creating it and any missing
	// parents. Dir, ChildDirs and SetLibrary serve the folder tree. A row it
	// creates counts as visited now; a row that was there keeps its visit,
	// since listings and walks call it for every folder they pass.
	EnsureDir(ctx context.Context, path string) (Dir, error)
	// EnsureDirs is EnsureDir for many folders, in one transaction, in the
	// order of paths: a listing gives every subfolder its row at once.
	EnsureDirs(ctx context.Context, paths []string) ([]Dir, error)
	// VisitDir records a visit of the folder now, which keeps it from
	// PruneVisited (ADR 0020): the owner opened it, or, with below, took
	// the library mark off it, which visits every folder below it too.
	// ErrNoRow for a folder it does not know.
	VisitDir(ctx context.Context, id DirID, below bool) error
	// DirByPath returns the row for a folder as it is stored, changing
	// nothing: no row is made and a missing mark stays. ErrNoRow when the
	// folder has no row.
	DirByPath(ctx context.Context, path string) (Dir, error)
	ChildDirs(ctx context.Context, parent DirID) ([]Dir, error)
	// FileNames lists the files of one folder, not of the folders below,
	// that are on disk and not deleted, hidden ones too: their ID and
	// name only, what the scanner reads to find the ones gone. By ID.
	FileNames(ctx context.Context, dir DirID) ([]FileName, error)
	// ScanState lists the files of one folder, not of the folders below,
	// as a listing is compared with them: on disk, missing or deleted,
	// never a row set aside, each with the size and modified time it was
	// last listed with. By ID.
	ScanState(ctx context.Context, dir DirID) ([]ScanKnown, error)
	// HasChildren says which of the folders have a subfolder the UI shows:
	// one not missing, and not hidden unless showHidden. A folder with none
	// is left out of the map. It is one read for all of them. A folder that
	// counts as NSFW is taken as nsfw says.
	HasChildren(ctx context.Context, ids []DirID, showHidden bool, nsfw NsfwChoice) (map[DirID]bool, error)
	// FileCounts says how many files each folder holds directly, in one
	// read for all of them: files on disk and not deleted, hidden ones only
	// with showHidden, and those that count as NSFW as nsfw says. A folder
	// with none is left out of the map. With fold a file group counts as
	// one file, as Query.FoldGroups shows it.
	FileCounts(ctx context.Context, dirs []DirID, showHidden, fold bool, nsfw NsfwChoice) (map[DirID]int, error)
	SetLibrary(ctx context.Context, id DirID, on bool) error
	// SetExcluded sets why a folder is left out of the library, an Excluded
	// constant, or clears it with "". The folder and everything below it are
	// then outside the library; nothing stored for them is removed.
	SetExcluded(ctx context.Context, id DirID, why string) error
	// SetDirHidden marks a folder as hidden or a system one on disk, or
	// takes the mark off. A query without ShowHidden then leaves out what
	// is below it when Recursive; nothing stored for it is removed.
	SetDirHidden(ctx context.Context, id DirID, hidden bool) error
	// SetDirsModified stores the modified times a listing saw of folders, in
	// one transaction. A folder it does not know is passed over.
	SetDirsModified(ctx context.Context, times map[DirID]time.Time) error
	// ExcludedDirs lists the folders with an exclusion mark that are not
	// missing, by path.
	ExcludedDirs(ctx context.Context) ([]Dir, error)
	// SetDirOrder stores the order the owner picked for a folder (ADR 0035);
	// an empty one gives the folder back to the default order.
	SetDirOrder(ctx context.Context, id DirID, order []SortBy) error
	// SetDirShows stores the kind filter picked in a folder (ADR 0020), a
	// Shows constant; empty, or one the app does not know, is every kind.
	SetDirShows(ctx context.Context, id DirID, shows string) error
	// MarkDirsMissing marks folders that are gone from disk, with every
	// folder and file below them. Nothing is deleted: the files may carry
	// tags and notes (ADR 0024). EnsureDir clears the mark on the folder it
	// is asked for, and UpsertScan on the folder it lists.
	MarkDirsMissing(ctx context.Context, ids []DirID) error
	// MarkGone marks the folders, with everything below them, and the files
	// missing in one step: every row it marks gets the same MissingAt, so
	// the rows one listing found gone tie (ADR 0043). A row already missing
	// keeps its time. MarkMissing and MarkDirsMissing are MarkGone with
	// only files or only folders; UpsertScan clears the time with the mark.
	MarkGone(ctx context.Context, dirs []DirID, files []FileID) error
	// PruneVisited removes folders not visited since the cutoff, with their
	// files and everything stored for them, and returns the files removed.
	// It keeps a library folder and every folder below it, excluded or not;
	// the folders open in the app (open, by path) with every folder below
	// them; a folder that holds a file with tags, notes, a source or the
	// owner's own description, the file a tag's picture was cut from (ADR
	// 0078) or one with an answer of the owner's about a face (ADR 0065: who
	// it is, not a face, a face drawn, two kept apart, one hidden); one that
	// holds a file with another answer of the owner's: a step of a confirmed
	// sequence, a labelled pair or a "not a sequence" (ADR 0061), a group
	// made or taken apart by hand (ADR 0083), an answer about duplicates, a
	// look-alike dismissed or a labelled batch (what was only suggested
	// keeps nothing); a folder with a model rule of its own; a folder with a
	// pin or holding a pinned file (ADR 0041) or a file in a collection (ADR
	// 0046); a folder marked NSFW (ADR 0079); and every folder above a kept
	// one. Nothing on disk is touched. It deletes in short parts, deepest
	// folders first, and stops between two parts when ctx ends: removed then
	// holds what went before, with ctx's error.
	PruneVisited(ctx context.Context, before time.Time, open []string) (removed []FileID, err error)

	// QueryDated is QueryIDs with the date of the order's first key beside
	// each file, for an order whose first key is a date (Query.DateKey).
	// The browser groups the files by it (board 30). For any other first
	// key the dates are zero.
	QueryDated(ctx context.Context, q Query) ([]DatedFile, error)
}

// SourceStore holds origins, sources and batches.
type SourceStore interface {
	OriginOf(ctx context.Context, file FileID) (o Origin, ok bool, err error)

	PutSource(ctx context.Context, s Source) (SourceID, error)
	LinkSource(ctx context.Context, file FileID, source SourceID) error
	SourcesOf(ctx context.Context, file FileID) ([]Source, error)
	// SourceAuthors lists the authors and author handles the sources
	// recorded, each once, sorted, empty ones left out: the site accounts
	// Other names to check looks for (ADR 0049 §7).
	SourceAuthors(ctx context.Context) ([]string, error)

	CreateBatch(ctx context.Context, b Batch, files []FileID) (BatchID, error)
	Batches(ctx context.Context) ([]Batch, error)
	LabelBatch(ctx context.Context, step StepID, id BatchID, label string) error
}

// EvidenceDrop names one model's evidence of a file, every view and kind,
// for RewriteEvidence to remove.
type EvidenceDrop struct {
	File     FileID
	Producer string
	Model    string
}

// FileVersion is a file's content as a job read it: the size and the
// modified time of its row before its bytes were read.
type FileVersion struct {
	File       FileID
	Size       int64
	ModifiedAt time.Time
}

// VersionOf is the version of a file's row.
func VersionOf(f File) FileVersion {
	return FileVersion{File: f.ID, Size: f.Size, ModifiedAt: f.ModifiedAt}
}

// EvidenceStore holds raw evidence.
type EvidenceStore interface {
	// PutEvidence replaces rows with the same identity (see Evidence), and
	// marks their files for the merge, except for a marker row
	// (EvidenceKind.Marker), which changes no tag (ADR 0047 §10).
	PutEvidence(ctx context.Context, e []Evidence) error
	// PutEvidenceIfSame is PutEvidence of rows made from the files' bytes:
	// read says what each file was when they were read. A file that is no
	// longer that (a scan saw its content change since, and dropped its
	// evidence), or is not stored any more, gets none of its rows, and is
	// returned, by ID; the rows of the others are written, all in one
	// transaction. A row of a file read does not name is not checked.
	PutEvidenceIfSame(ctx context.Context, e []Evidence, read []FileVersion) (changed []FileID, err error)
	EvidenceFor(ctx context.Context, file FileID) ([]Evidence, error)
	// DeleteEvidence removes one model's evidence of a file, every view and
	// kind, and marks the file for the merge: a file that no longer matches
	// a role's condition loses that tagger's evidence (ADR 0047 §3).
	DeleteEvidence(ctx context.Context, file FileID, producer, model string) error
	// DeleteEvidenceOf is DeleteEvidence for many files in one
	// transaction; a file not known is passed over.
	DeleteEvidenceOf(ctx context.Context, files []FileID, producer, model string) error
	// DropDescribedByExtension deletes what the models said of the files
	// of these extensions (the evidence of the embedder, the taggers, the
	// captioner and the classifier), so the describe jobs read them
	// again, and marks their merge due. Done once per extension, when its
	// first stand-in adapter comes (ADR 0056): the worker read some of
	// them as their tiny thumbnail. It says how many files lost evidence.
	DropDescribedByExtension(ctx context.Context, exts []string) (int, error)
	// EvidenceOf is the producer's evidence of each of the files, by file,
	// in the order EvidenceFor gives; a file with none, or unknown, is left
	// out.
	EvidenceOf(ctx context.Context, producer string, files []FileID) (map[FileID][]Evidence, error)
	// RewriteEvidence removes the drops' evidence and puts the rows in one
	// transaction, and marks their files for the merge as PutEvidence and
	// DeleteEvidence do: the classifier's evidence of many files at once
	// (ADR 0047 §8). A drop or row of a file not known is passed over.
	RewriteEvidence(ctx context.Context, put []Evidence, drop []EvidenceDrop) error
	// FilesWithEvidence says which of the files have evidence of the
	// producer and model, by ID, each once: the files whose photo condition
	// turned to no and that still hold the photo tagger's evidence (ADR
	// 0047 §3). An unknown file is left out.
	FilesWithEvidence(ctx context.Context, producer, model string, files []FileID) ([]FileID, error)
	// CountFilesWithEvidenceIn counts the files the query matches that
	// have evidence of the producer and model, each once.
	CountFilesWithEvidenceIn(ctx context.Context, producer, model string, q Query) (int, error)
	// EvidenceFiles lists the first files, by ID, with evidence of the
	// producer and model, at most limit of them: a page of what a model
	// that left its role still has stored (ADR 0065 §5).
	EvidenceFiles(ctx context.Context, producer, model string, limit int) ([]FileID, error)

	// StaleVectors lists the files whose content changed, or whose
	// evidence DropDescribedByExtension dropped, and whose vectors and
	// faces in vectors.db and textvectors.db are still of what they were,
	// by ID, at most limit of them: listed by the transaction that dropped
	// their evidence, since no transaction spans the files (ADR 0047 §17).
	// VectorsDropped takes files off the list, their vectors deleted.
	StaleVectors(ctx context.Context, limit int) ([]FileID, error)
	VectorsDropped(ctx context.Context, files []FileID) error

	// The embeddings' markers (evidence of producer embedder and kind
	// embedding), which the repair of vectors.db compares with the vectors
	// (ADR 0027, 0047 §17). MarkerModels lists the models with a marker,
	// sorted; CountMarkers counts one model's marker rows; MarkedFiles
	// lists the files with a marker of the model, by ID after the given
	// one, each once, at most limit of them.
	MarkerModels(ctx context.Context) ([]string, error)
	CountMarkers(ctx context.Context, model string) (int, error)
	MarkedFiles(ctx context.Context, model string, after FileID, limit int) ([]FileID, error)
}

// TagNames is the part of TagStore that reads what the tags are called:
// the tags, their aliases and the kinds other sites state for a name.
// The merge's vocabulary, the classifier and the reading of sources are
// built from it.
type TagNames interface {
	Tags(ctx context.Context, t TagType) ([]Tag, error)
	// TagsByID reads the tags of the IDs, without their series, by ID; an
	// unknown ID is left out.
	TagsByID(ctx context.Context, ids []TagID) (map[TagID]Tag, error)
	// TagNamed is the tag of the type with the name, in any case, as
	// PutTag finds one; ErrNoRow when there is none.
	TagNamed(ctx context.Context, t TagType, name string) (TagID, error)
	// Aliases lists every alias, by text.
	Aliases(ctx context.Context) ([]Alias, error)
	// NameKinds reads the stated kinds of the keys, each key's the most
	// files first and then by kind; a key with none is left out.
	NameKinds(ctx context.Context, keys []string) (map[string][]NameKind, error)
}

// TagAnswers is the part of TagStore that reads what the owner answered:
// the tags confirmed or rejected and the files they are on, which the
// comparison of taggers and the tags from descriptions are checked
// against.
type TagAnswers interface {
	Assignments(ctx context.Context, file FileID) ([]TagAssignment, error)
	// CountAnswered says, for each tag type, how many files not deleted
	// carry a tag of it the owner confirmed or rejected: the answers the
	// comparison of taggers checks against (ADR 0047 §3).
	CountAnswered(ctx context.Context) (map[TagType]int, error)
	// FilesAnswered lists, by ID, the files not deleted that carry a tag of
	// type t the owner confirmed or rejected, each once: the files the
	// comparison of taggers samples (ADR 0047 §3).
	FilesAnswered(ctx context.Context, t TagType) ([]FileID, error)
	// AnsweredBy lists the tags the owner confirmed or rejected on files
	// not deleted whose producers include the producer, by file and then
	// tag: the owner's answers on its suggestions, which the tags from
	// descriptions are calibrated on (board 134).
	AnsweredBy(ctx context.Context, producer string) ([]TagAssignment, error)
}

// TagStore holds the tag vocabulary, assignments and review items.
type TagStore interface {
	TagNames
	TagAnswers

	// PutTag creates a tag, or changes the type and name of the one with
	// the given ID; it never writes Series. Creating one whose type and name
	// exist returns that tag's ID; changing one onto them returns
	// ErrTagTaken. A tag that stops being a character loses its series, and
	// one that stops being a series its characters.
	PutTag(ctx context.Context, step StepID, t Tag) (TagID, error)
	// PutAlias stores an alias, normalised by the caller (tagkey.Alias),
	// with its origin and site; CheckedAt is not written. An alias the tag
	// has already is left as it is, and a built-in's own name is not stored; one another tag has is refused with an
	// *AliasTakenError (ErrAliasTaken), never moved (ADR 0049 §3).
	PutAlias(ctx context.Context, step StepID, a Alias) error
	// CheckAlias keeps the owner's "It is the same" on an alias: its
	// CheckedAt becomes now. An unknown text is ErrNoRow.
	CheckAlias(ctx context.Context, step StepID, text string) error
	// SetSeries replaces a character's series (ADR 0049 §4); none clears
	// them. A tag that is not a character, or a series that is not one, is
	// ErrNoRow.
	SetSeries(ctx context.Context, step StepID, character TagID, series []TagID) error
	// Series lists the series of each character, by ID; a tag without one
	// is left out.
	Series(ctx context.Context, characters []TagID) (map[TagID][]TagID, error)
	// Characters lists the characters of a series, by ID.
	Characters(ctx context.Context, series TagID) ([]TagID, error)
	// Related lists the other tags confirmed on the files that have tag
	// confirmed, with the count of those files, the most first and then by
	// ID (ADR 0049 §4). Only files on disk in a library folder count, of
	// those the ones nsfw takes.
	Related(ctx context.Context, tag TagID, nsfw NsfwChoice) ([]TagCooccurrence, error)
	// PutNameKinds stores a new name census of stated kinds, replacing the
	// whole of it (ADR 0049 §11), and marks the files the tags and keys of
	// due touch for the merge, as MarkMergeDueFor does, in the same
	// transaction. A row with no files is left out.
	PutNameKinds(ctx context.Context, kinds []NameKind, due NamesDue) error
	// DeleteAlias removes the alias with this text.
	DeleteAlias(ctx context.Context, step StepID, text string) error
	// MergeTags folds one tag into another in one transaction (ADR 0034).
	// The pairs answered "Not the same" of either tag go.
	// The files of from get into; a file that has both keeps the stronger
	// state (confirmed, then rejected, then suggested), and into's row when
	// they are equal. from's aliases and its name become aliases of into,
	// its description goes to into if into has none, and the characters of
	// a series follow it when into is a series. The alias made of from's
	// name has the origin AliasMerge. from is deleted.
	MergeTags(ctx context.Context, step StepID, from, into TagID) error
	// DeleteTag removes a tag with its aliases and its assignments; the
	// files are not touched, and characters of a series lose that series.
	DeleteTag(ctx context.Context, step StepID, tag TagID) error
	// DeleteEmptyTags deletes every tag that no file carries, confirmed or
	// suggested, and returns their IDs, in order: a tag with suggestions
	// alone is spared (ADR 0045 §9). only names the tags it may delete; nil
	// for every one.
	DeleteEmptyTags(ctx context.Context, step StepID, only []TagID) ([]TagID, error)
	// SuggestedCounts says, for each tag, how many files have it suggested;
	// only the library folders' files on disk count, as in ReviewCounts. A
	// tag suggested on none is left out.
	SuggestedCounts(ctx context.Context, nsfw NsfwChoice) (map[TagID]int, error)
	// NotDuplicates lists the pairs the owner answered "Not the same", by A
	// then B. A pair goes when either tag is deleted, or merged (MergeTags
	// drops the pairs of both tags).
	NotDuplicates(ctx context.Context) ([]TagPair, error)
	// SetNotDuplicate keeps a pair answered "Not the same"; a pair kept
	// already is left. An unknown tag, or a tag paired with itself, is ErrNoRow.
	SetNotDuplicate(ctx context.Context, step StepID, p TagPair) error

	// SetState is the owner confirming, rejecting or adding a tag by hand.
	SetState(ctx context.Context, step StepID, files []FileID, tag TagID, s TagState) error
	// TakeOff is the owner taking a tag off files by hand (ADR 0034). The tag
	// is rejected, so nothing suggests it for those files again; a row that
	// only the owner ever supported is removed instead.
	TakeOff(ctx context.Context, step StepID, files []FileID, tag TagID) error
	// CountTags says, for each tag, how many of the files carry it confirmed.
	CountTags(ctx context.Context, files []FileID) (map[TagID]int, error)
	// CountTagsIn does the same over the files a query matches; its order
	// does not matter.
	CountTagsIn(ctx context.Context, q Query) (map[TagID]int, error)
	// CountFoundByFace says, for each of the tags, how many of the files a
	// query matches have it only suggested, with the match by face among
	// the producers; a tag on none is left out.
	CountFoundByFace(ctx context.Context, q Query, tags []TagID) (map[TagID]int, error)
	// CountTagUsesIn says, for each tag on the files a query matches, on
	// how many it is confirmed and on how many only suggested or a Not
	// sure item (board 53); a rejected tag counts on no file. A tag on none
	// is left out.
	CountTagUsesIn(ctx context.Context, q Query) (map[TagID]TagUse, error)
	// CountMediaIn says, for each set of medium tags, how many files the
	// query matches have one of them as Query.Media reads it: confirmed,
	// or suggested while the file has no medium confirmed (board 58). A
	// tag of another kind is no file's medium: a set of them counts 0.
	CountMediaIn(ctx context.Context, q Query, sets [][]TagID) ([]int, error)
	// SetTagDescription stores what an image with the tag shows (ADR 0036).
	SetTagDescription(ctx context.Context, step StepID, tag TagID, text string) error
	// SetTagMedia stores which files the tag is for (ADR 0053); a media
	// not of TagMedias returns ErrBadTagMedia.
	SetTagMedia(ctx context.Context, step StepID, tag TagID, media TagMedia) error
	// SetTagByFace switches Recognise by face on or off for a tag (ADR
	// 0065 §6); on, for a tag that is not a person, returns
	// ErrTagNotPerson. The tag is due for the classifier when it changes.
	SetTagByFace(ctx context.Context, step StepID, tag TagID, on bool) error
	// TagsByFace lists the tags with Recognise by face on, by ID.
	TagsByFace(ctx context.Context) ([]TagID, error)
	// TagsSaidByFace lists the tags the owner said Yes for on a face, each
	// once, by ID, whatever their switch: the people of the People page
	// with Recognise by face off (board 214).
	TagsSaidByFace(ctx context.Context) ([]TagID, error)
	// SetTagFace stores the owner's answer for a face of a file and a tag
	// (board 147), the box rounded as FaceBox.Rounded; an answer of that
	// file and tag for the same face (FaceBox.SameFace) is replaced. A box
	// or an answer that is not valid is ErrBadTagFace, an unknown file or
	// tag ErrNoRow. The tag is due for the classifier. It does not touch
	// the tag on the file.
	SetTagFace(ctx context.Context, step StepID, f TagFace) error
	// ClearTagFace takes away the answers of the file and tag for the
	// face of the box; none is no error.
	ClearTagFace(ctx context.Context, step StepID, file FileID, tag TagID, box FaceBox) error
	// TagFaces lists the answers of a tag, by file and then by box (y, x).
	// They go with the tag and with the file; a merge of tags moves them,
	// the kept tag's answer staying where both have one for a face.
	TagFaces(ctx context.Context, tag TagID) ([]TagFace, error)
	// FileTagFaces lists the answers of a file, by tag and then by box.
	FileTagFaces(ctx context.Context, file FileID) ([]TagFace, error)
	// SetFacesApart stores the owner's answers that two faces are not the
	// same person (ADR 0070 §4), the boxes rounded as FaceBox.Rounded and
	// each pair kept one way round (FaceApart.Ordered); a pair stored
	// already for the same two faces (FaceApart.Same) is kept once. A pair
	// that is not valid is ErrBadTagFace, an unknown file ErrNoRow, and
	// nothing is written. The answers go with either picture; a fold of
	// files moves them, as it moves the answers for faces.
	SetFacesApart(ctx context.Context, step StepID, pairs []FaceApart) error
	// FacesApart lists every such answer, in the order of A, then of B.
	FacesApart(ctx context.Context) ([]FaceApart, error)
	// SetFacesHidden stores the owner's answer that faces of a group of
	// strangers are hidden (ADR 0070 §4), each box rounded as
	// FaceBox.Rounded; a face hidden already (FaceBox.SameFace on its
	// picture) is kept once. A box that is not valid is ErrBadTagFace, an
	// unknown file ErrNoRow, and nothing is written. The answers go with
	// their picture; a fold of files moves them.
	SetFacesHidden(ctx context.Context, step StepID, faces []FaceSpot) error
	// ClearFacesHidden takes back the answer for each face given: every
	// hidden face of its picture that is the same face goes. None is no
	// error.
	ClearFacesHidden(ctx context.Context, step StepID, faces []FaceSpot) error
	// FacesHidden lists every hidden face, by picture, then by box.
	FacesHidden(ctx context.Context) ([]FaceSpot, error)
	// SetFaceMark stores the owner's mark on a face of a picture (ADR 0065
	// §8): not a face, or a face drawn, the box rounded as FaceBox.Rounded.
	// A mark of the same kind on the same face of the picture
	// (FaceMark.Marks) is replaced. A mark that is not valid is
	// ErrBadTagFace, an unknown file ErrNoRow, and nothing is written. The
	// marks go with their picture; a fold of files moves them.
	SetFaceMark(ctx context.Context, step StepID, m FaceMark) error
	// ClearFaceMark takes away the marks of the kind on the face of the box
	// of a picture; none is no error.
	ClearFaceMark(ctx context.Context, step StepID, file FileID, kind FaceMarkKind, box FaceBox) error
	// FaceMarks lists the marks of the files given, by file, each file's in
	// the order of FaceMark.Compare; a file without one is left out.
	FaceMarks(ctx context.Context, files []FileID) (map[FileID][]FaceMark, error)
	// FaceMarkFiles lists the files with a mark of the kind, each once, by
	// ID: where the faces marked not a face are found again (board 212).
	FaceMarkFiles(ctx context.Context, kind FaceMarkKind) ([]FileID, error)
	// TagLinks lists the links of the tags, each tag's in the owner's
	// order; nil lists every tag's. A tag without one is left out.
	TagLinks(ctx context.Context, tags []TagID) (map[TagID][]TagLink, error)
	// SetTagLinks replaces a tag's links (board 111): each address trimmed,
	// http or https, at most MaxTagLinks, an address given twice kept once;
	// anything else is ErrBadTagLink and nothing is written. An unknown tag
	// is ErrNoRow.
	SetTagLinks(ctx context.Context, step StepID, tag TagID, links []TagLink) error
	// TagPictures lists the pictures the owner gave tags, by tag, each
	// without its Cut (ADR 0078).
	TagPictures(ctx context.Context) ([]TagPicture, error)
	// TagPicture is a tag's picture with its Cut; ErrNoRow for a tag that
	// has none.
	TagPicture(ctx context.Context, tag TagID) (TagPicture, error)
	// SetTagPicture stores the picture the owner gave a tag, in place of
	// the one before it; SetAt is the store's clock. One that is not Valid
	// is ErrBadTagPicture, an unknown tag or file ErrNoRow. A merge gives
	// the kept tag the other's picture when it has none.
	SetTagPicture(ctx context.Context, step StepID, p TagPicture) error
	// ClearTagPicture takes a tag's picture away; a tag without one is no
	// error.
	ClearTagPicture(ctx context.Context, step StepID, tag TagID) error
	// TagsOf lists the confirmed tags of each file, by tag ID; a file without
	// one is left out.
	TagsOf(ctx context.Context, files []FileID) (map[FileID][]TagID, error)
	// SuggestedTagsOf lists the suggested tags of each file, by tag ID, for
	// the tiles (ADR 0054); a file without one is left out.
	SuggestedTagsOf(ctx context.Context, files []FileID) (map[FileID][]TagID, error)

	ReviewItems(ctx context.Context, kind ReviewKind, limit int) ([]ReviewItem, error)
	ResolveReview(ctx context.Context, id ReviewID) error
	// PutRecheck writes Check again items (ReviewRecheck, ADR 0049 §7), one
	// per file and tag: Key is ReviewKey of the tag, Candidates the tag's
	// row on the file, Raw the other name split off. An item of the same
	// file and key is replaced. Unknown files are left out.
	PutRecheck(ctx context.Context, items []ReviewItem) error
	// ResolveRecheck removes the Check again items of the tag on the files.
	ResolveRecheck(ctx context.Context, files []FileID, tag TagID) error
}

// VectorStore persists embeddings at reduced precision in vectors.db, a file
// of its own that can be made again (ADR 0027). It is not part of Library.
// vectors.Loaded is the form in memory find similar scans (ADR 0047 §5).
type VectorStore interface {
	// PutVector replaces a view's vector, and deletes the file's own
	// neighbour list of the model: the list is of the vector before, and a
	// file without one is placed again at the next Refresh of the
	// look-alike groups (ADR 0047 §7).
	PutVector(ctx context.Context, model string, file FileID, view ViewRef, vec []float32) error
	// EachVector streams every vector of one model, for loading them into
	// memory or for a background job that scores them all. Each vec is a
	// new slice, the caller's to keep.
	EachVector(ctx context.Context, model string, fn func(file FileID, view ViewRef, vec []float32) error) error
	// GetVectors returns the vectors of the given files, every view, by
	// file: a selection's mean, a rule's examples. A file without one is
	// left out.
	GetVectors(ctx context.Context, model string, files []FileID) (map[FileID][]ViewVector, error)
	// CountVectors is compared with the embedding markers in library.db at
	// start; a file with a marker and no vector is queued again.
	CountVectors(ctx context.Context, model string) (int, error)
	// HasVectors reports which of the given files have a vector.
	HasVectors(ctx context.Context, model string, files []FileID) (map[FileID]bool, error)
	// CountFilesWithVectors counts the files of the given ones that have
	// a vector of the model, each once: len of HasVectors, without its map.
	CountFilesWithVectors(ctx context.Context, model string, files []FileID) (int, error)
	// Models lists the models that have anything stored, by ID.
	Models(ctx context.Context) ([]string, error)
	// FilesOf lists the files with a vector of model, or looked at by it
	// when it is a detector (PutFaces), in order of ID after the given
	// one, at most limit of them: the start-up repair's pages.
	FilesOf(ctx context.Context, model string, after FileID, limit int) ([]FileID, error)

	// DeleteModelData removes everything of one model: its vectors, cells,
	// neighbours and groups, in steps, so no write waits long behind it.
	// After a re-embed the old model's data goes this way (ADR 0047 §6).
	// A detector's faces and looks go too, and with them the face vectors
	// (ViewFace, every model) of the pictures no other detector has
	// looked at: their numbers name faces that are gone.
	DeleteModelData(ctx context.Context, model string) error
	// DeleteFileVectors removes what is stored for files that are gone,
	// every model: vectors, faces and looks, neighbour lists and group
	// places, and their layouts. The lists of other files that name them are the look-alike
	// work's to mend.
	DeleteFileVectors(ctx context.Context, files []FileID) error

	// The look-alike groups' storage (ADR 0047 §7), each tied to a model.
	// PutCells replaces a model's cells: centres[i] is cell i.
	PutCells(ctx context.Context, model string, centres [][]float32) error
	// Cells returns a model's centres, by cell number.
	Cells(ctx context.Context, model string) ([][]float32, error)
	// PutNeighbours replaces the neighbour lists of the files given.
	PutNeighbours(ctx context.Context, model string, lists []Neighbours) error
	// EachNeighbours streams every neighbour list of a model, by file ID.
	EachNeighbours(ctx context.Context, model string, fn func(Neighbours) error) error
	// NeighboursOf returns the neighbour lists of the files given that
	// have one, by file ID: the lists of one group, read when it is opened.
	NeighboursOf(ctx context.Context, model string, files []FileID) ([]Neighbours, error)
	// ReplaceGroups replaces every group of a model. A group is named by
	// its medoid, which is one of its members.
	ReplaceGroups(ctx context.Context, model string, groups []LookalikeGroup) error
	// Groups pages through a model's groups, largest first, then by
	// medoid, each with its Alike and Tau; Members is left empty.
	Groups(ctx context.Context, model string, offset, limit int) ([]LookalikeGroup, error)
	// GroupOf returns the group a file is in with its members by ID; ok is
	// false when it is in none.
	GroupOf(ctx context.Context, model string, file FileID) (g LookalikeGroup, ok bool, err error)
	// GroupFiles returns the files of every group of a model, by ID, under
	// the group's medoid: what counts the groups without some files.
	GroupFiles(ctx context.Context, model string) (map[FileID][]FileID, error)

	// The tags' vectors (board 111): a text model's vector of each tag's
	// passage, with the passage's hash, to know when it is read again.
	// PutTagVectors puts them, replacing a tag's; TagVectors lists a
	// model's, by tag ID; DeleteTagVectors removes the tags' of a model.
	// DeleteModelData takes them with the model's other data.
	PutTagVectors(ctx context.Context, model string, vecs []TagVector) error
	TagVectors(ctx context.Context, model string) ([]TagVector, error)
	DeleteTagVectors(ctx context.Context, model string, tags []TagID) error

	// The faces of the pictures (ADR 0065 §5), each list tied to the
	// detector that found it, model its ID.
	// PutFaces replaces what the detector has for a picture and records
	// that it looked, and the size of the picture it read, with no face
	// too. found.Faces[i] is face i+1: the Index of its ViewFace vector.
	// The picture's face vectors of every model go in the same write,
	// since their numbers named the faces before. What FileFaces.Check
	// refuses is ErrBadFaces, and nothing is written.
	PutFaces(ctx context.Context, model string, file FileID, found FileFaces) error
	// AddFace adds a face to those the detector has of a picture it
	// looked at, after them, and returns its number: a face the owner drew
	// (ADR 0065 §8). The picture's other faces and their vectors stay. A
	// picture not looked at is ErrNoRow; a face FileFaces.Check refuses, or
	// one past MaxFacesPerFile, is ErrBadFaces, and nothing is written.
	AddFace(ctx context.Context, model string, file FileID, face Face) (int, error)
	// Faces returns what the detector found in the files it has looked at,
	// by file, the faces in order of number: a picture looked at without a
	// face has its size and no faces, one not looked at is left out.
	Faces(ctx context.Context, model string, files []FileID) (map[FileID]FileFaces, error)
	// FacesSeen returns how many faces the detector found in each of the
	// files it has looked at, without reading a face; a file not looked at
	// is left out.
	FacesSeen(ctx context.Context, model string, files []FileID) (map[FileID]int, error)
	// CountFaces counts what the detector has looked at and found.
	CountFaces(ctx context.Context, model string) (FaceCounts, error)

	// The groups of the faces no one is named for (ADR 0070 §5), each
	// tied to the recogniser whose vectors they were made of, model its
	// ID. They are made again from the vectors and the owner's answers.
	// A picture's rows go with PutFaces, whose numbers named its faces,
	// and with DeleteFileVectors; the recogniser's with DeleteModelData.
	// PutFaceNeighbours replaces the lists of the faces given and deletes
	// those of the faces gone, in one write; the similarities are kept at
	// half precision.
	PutFaceNeighbours(ctx context.Context, model string, lists []FaceNeighbours, gone []FaceRef) error
	// EachFaceNeighbours streams every list of the recogniser, by picture
	// and number.
	EachFaceNeighbours(ctx context.Context, model string, fn func(FaceNeighbours) error) error
	// ReplaceFaceGroups replaces every group of the recogniser.
	ReplaceFaceGroups(ctx context.Context, model string, groups []FaceGroup) error
	// FaceGroups lists the recogniser's groups, largest first, then by
	// representative, each with its members by picture and number and its
	// Alike at half precision.
	FaceGroups(ctx context.Context, model string) ([]FaceGroup, error)

	// The pictures' layouts (ADR 0077), of no model.
	LayoutStore

	// The sweep (ADR 0031): FileIDs lists the files that have anything
	// stored, any model, a layout too.
	Swept
	// ModelBytes sums the bytes of each model's vectors as stored, and of
	// a detector's faces (vectors.FaceBytes each), by model ID, for
	// Settings › Storage (board 70). A model without either is left out.
	ModelBytes(ctx context.Context) (map[string]int64, error)
}

// TagVector is a text model's vector of a tag's passage (board 111): its
// name, other names and description, as the passage's Hash says.
type TagVector struct {
	Tag  TagID
	Hash uint32
	Vec  []float32
}

// ViewVector is one stored vector of a file, with its view.
type ViewVector struct {
	View ViewRef
	Vec  []float32
}

// Neighbour is a file near another, and their cosine similarity, stored at
// half precision.
type Neighbour struct {
	File       FileID
	Similarity float32
}

// Hit is a file found alike, and its similarity: the cosine similarity of
// its best view for find similar, the layout's likeness for find similar
// by layout (ADR 0047 §5, 0077).
type Hit struct {
	File       FileID
	Similarity float32
}

// Neighbours is a file's cell and its nearest files, nearest first
// (ADR 0047 §7).
type Neighbours struct {
	File FileID
	Cell int
	List []Neighbour
}

// LookalikeGroup is a set of files alike in content, named by its medoid.
type LookalikeGroup struct {
	Medoid  FileID
	Size    int
	Members []FileID
	// Alike is the members' mean cosine similarity to the medoid, the
	// medoid left out: how alike the group is.
	Alike float32
	// Tau is the similarity its files were joined at: the owner's τ, or
	// higher when it was split from a larger set; 0 for a group stored
	// before it was kept.
	Tau float32
}

// SettingsStore holds one value per setting, as JSON. What the keys are and
// what their values mean is the app layer's business.
type SettingsStore interface {
	// Setting returns the stored JSON; ok is false for a key never written.
	Setting(ctx context.Context, key string) (value string, ok bool, err error)
	PutSetting(ctx context.Context, key, value string) error
}

// Library is everything in library.db. It is the only component that opens
// that file. Each write tells the areas it changed (ChangeStore, ADR 0051).
//
// A limit, of this store's methods and of every other store's (thumbs.db,
// vectors.db), is one rule: at most that many, none for 0, all of them for
// a negative limit (-1, conv.First). A Limit field of a query struct is
// not such an argument; its own doc says what 0 means there.
type Library interface {
	ChangeStore
	FileStore
	IdentityStore
	SourceStore
	SourceReadStore
	EvidenceStore
	TagStore
	JobQueue
	SentLog
	SettingsStore
	PinStore
	DuplicateStore
	MergeStore
	SearchStore
	UndoStore
	CollectionStore
	ViewStore
	ExchangeStore
	ModelStore
	BacklogStore
	RoutingStore
	ClassifierStore
	AutoTagStore
	CensusStore
	LookalikeStore
	SpaceStore
	PaletteStore
	DescriptionStore
	SequenceStore
	WrittenStore
	ExtensionStore
	ExtensionResultStore
}

// SpaceStore tells what the library's pictures and its own tables take on
// disk, for Settings › Storage (board 70).
type SpaceStore interface {
	// ExtSpace sums the files below a library folder, by the extension of
	// their names (FileExt), largest first and then by extension: the files
	// in the library, on disk and not deleted, hidden ones too. One read;
	// no file on disk is looked at.
	ExtSpace(ctx context.Context, dir DirID, nsfw NsfwChoice) ([]ExtSpace, error)
	// TableSpace is what each table of the store takes, its indexes in,
	// largest first. It reads every page of the file, so it is called in
	// the background; a store without a file lists none.
	TableSpace(ctx context.Context) ([]TableSpace, error)
}

// ExtSpace is how many files of one extension there are, and their bytes.
type ExtSpace struct {
	Ext   string
	Files int
	Bytes int64
}

// TableSpace is one table of a store and the bytes it takes.
type TableSpace struct {
	Name  string
	Bytes int64
}

// ThumbStore holds the previews of a file: a normal one, and a large one
// made on demand (ADR 0026). Put replaces whatever was stored for that file
// and size. The first implementation is a separate SQLite file; a packed or
// pre-allocated store for hard disks can replace it behind this interface.
type ThumbStore interface {
	Put(ctx context.Context, id FileID, size ThumbSize, version string, webp []byte) error
	// Get returns ok=false when the stored thumbnail is missing or has a
	// different version.
	Get(ctx context.Context, id FileID, size ThumbSize, version string) (webp []byte, ok bool, err error)
	// StoredVersion returns the version of what is stored for that file and
	// size, whatever it is; ok is false when nothing is. The refill uses it
	// to remake a large thumbnail only for a file that had one (ADR 0026).
	StoredVersion(ctx context.Context, id FileID, size ThumbSize) (version string, ok bool, err error)
	// Delete removes every size, the preview and the animation of the
	// files.
	Delete(ctx context.Context, ids []FileID) error

	// The preview cache: one picture per file for the viewer, of an image
	// the webview cannot draw (ADR 0026, amended 2026-11-25). PutPreview
	// replaces what was stored for the file. GetPreview is a miss for
	// another version, and marks a hit as the most recently used.
	PutPreview(ctx context.Context, id FileID, version string, jpeg []byte) error
	GetPreview(ctx context.Context, id FileID, version string) (jpeg []byte, ok bool, err error)
	// TrimPreviews removes the least recently used previews until the bytes
	// of those left are at most maxBytes. The one used last is always kept.
	TrimPreviews(ctx context.Context, maxBytes int64) error

	// The animation cache: one animated WebP per animated file, the start
	// of its animation for the tile that plays (ADR 0068). It is kept as
	// the preview cache is: PutAnimation replaces what was stored for the
	// file, GetAnimation is a miss for another version and marks a hit as
	// the most recently used, and TrimAnimations removes the least
	// recently used until those left are at most maxBytes, the one used
	// last always kept.
	PutAnimation(ctx context.Context, id FileID, version string, webp []byte) error
	GetAnimation(ctx context.Context, id FileID, version string) (webp []byte, ok bool, err error)
	TrimAnimations(ctx context.Context, maxBytes int64) error

	// The sweep (ADR 0031): FileIDs lists the files that have a thumbnail,
	// a preview or an animation.
	Swept
	// Bytes sums the pictures stored, by size, the previews and the
	// animations, for Settings › Storage (board 70). It reads no picture.
	Bytes(ctx context.Context) (ThumbBytes, error)
}

// Swept is a store the sweep goes through (ADR 0031): thumbs.db or
// vectors.db. FileIDs lists the files that have anything stored, in order
// of ID, after the given one, at most limit of them; a negative limit lists
// them all. Space says how large the store is and how much of it is free:
// room deleted rows left, which later writes reuse. Compact gives up to
// step bytes of that room back to the disk and returns how much is still
// free; a store that has none returns 0.
type Swept interface {
	FileIDs(ctx context.Context, after FileID, limit int) ([]FileID, error)
	Space(ctx context.Context) (StoreSpace, error)
	Compact(ctx context.Context, step int64) (free int64, err error)
}

// ThumbBytes is what the thumbnails of each size, the previews and the
// animations take.
type ThumbBytes struct {
	Normal     int64
	Large      int64
	Previews   int64
	Animations int64
}

// StoreSpace is the size of a store, in bytes, and how much of it is free.
type StoreSpace struct {
	Bytes int64
	Free  int64
}

// Used is what the rows take: the size less the free room.
func (s StoreSpace) Used() int64 { return s.Bytes - s.Free }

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
