package api

// Metadata files beside the pictures (ADR 0061 §5, board 118): the app's
// JSON sidecar of each picture (picture.png.reflib.json), its XMP sidecar
// (picture.png.xmp) and a sequence's own file
// (<name>.sequence.reflib.json), written only when the owner
// asks, through the gateway and the file log. The writing runs as an
// exchange of kind ExchangeMetadata: one at a time with the export and the
// import, in the Queue, held by the pause and the governor, stopped by
// StopExchange; exchange.progress says how far it is.

// ExchangeMetadata is the kind of an exchange that writes metadata files.
const ExchangeMetadata = "metadata"

// MetadataScope is what metadata files are written for: the pictures
// picked, a folder (with every folder below it when Below), or a sequence.
// Exactly one of Files, Dir and Sequence is given.
type MetadataScope struct {
	Files    []int64 `json:"files"`
	Dir      int64   `json:"dir"`
	Below    bool    `json:"below"`
	Sequence int64   `json:"sequence"`
}

// MetadataChoices are the dialog's ticks: which files, what goes in them,
// and whether a file of the app's own already there is written again.
type MetadataChoices struct {
	Sidecars      bool `json:"sidecars"`      // a file beside each picture
	SequenceFiles bool `json:"sequenceFiles"` // a file for each confirmed sequence with a step among them
	XMP           bool `json:"xmp"`           // an XMP sidecar beside each picture (picture.png.xmp)
	// MergeXMP adds the app's properties to an XMP sidecar another program
	// wrote, keeping all of theirs: theirs goes to the recycle bin and the
	// merged file takes its place, only while deleting is allowed.
	MergeXMP    bool `json:"mergeXmp"`
	Tags        bool `json:"tags"`        // the confirmed tags, with their kinds
	Sources     bool `json:"sources"`     // the posts and the recorded origin
	Description bool `json:"description"` // the owner's own description
	// ModelDescription writes a model's description where the owner wrote
	// none, marked as the model's.
	ModelDescription bool `json:"modelDescription"`
	Note             bool `json:"note"`
	Sequence         bool `json:"sequence"` // the picture's sequence and step
	// Again writes over a file of the app's own that is there, unchanged
	// since the app wrote it; any other file there is skipped.
	Again bool `json:"again"`
}

// MetadataCounts are the files of one kind a writing would meet.
type MetadataCounts struct {
	New    int `json:"new"`    // nothing there: written
	Ours   int `json:"ours"`   // the app's own, unchanged: written again only with Again
	Theirs int `json:"theirs"` // another program's, or the app's changed since: always skipped
	Cannot int `json:"cannot"` // the folder is read-only, or the picture is not on disk
}

// MetadataPlan is what the dialog says before anything is written: the
// pictures, where they are, the sequences, and what each kind of file
// would meet.
type MetadataPlan struct {
	Pictures int `json:"pictures"`
	// Folder is the one folder every picture is in; empty when they are
	// in several, then Folders says how many.
	Folder  string `json:"folder"`
	Folders int    `json:"folders"`
	// SequenceName names the sequence of a sequence's scope.
	SequenceName  string         `json:"sequenceName"`
	Sequences     int            `json:"sequences"` // confirmed sequences with a step among the pictures
	Sidecars      MetadataCounts `json:"sidecars"`
	SequenceFiles MetadataCounts `json:"sequenceFiles"`
	// XMP are the XMP sidecars': Theirs are another program's, merged with
	// MergeXMP while DeleteAllowed, else skipped.
	XMP           MetadataCounts `json:"xmp"`
	DeleteAllowed bool           `json:"deleteAllowed"`
}

// Why a metadata file was not written (MetadataFailure.Reason).
const (
	MetaReadOnly = "read_only" // the folder or the file is marked read-only
	MetaDiskFull = "disk_full"
	MetaTooLong  = "too_long" // the path would be too long
	MetaMissing  = "missing"  // the picture is not on disk
	MetaChanged  = "changed"  // the file changed while it was written again
	MetaNotXMP   = "not_xmp"  // an .xmp there that does not read as XMP, left as it is
	MetaFailed   = "failed"   // the system refused; the log has why
)

// MetadataFailure is a file that could not be written, and why.
type MetadataFailure struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// MetadataResult is what a writing did.
type MetadataResult struct {
	Written int `json:"written"` // new files
	Again   int `json:"again"`   // the app's own files written again
	Skipped int `json:"skipped"` // there already, and not written again
	// Failures are the files that could not be written, the first
	// MetadataFailuresKept of them; Failed counts them all.
	Failed   int               `json:"failed"`
	Failures []MetadataFailure `json:"failures"`
	Step     int64             `json:"step"` // the step of undo; 0 when nothing was written
}

// MetadataFailuresKept is how many failures a result lists.
const MetadataFailuresKept = 500

// Reasons of the metadata files.
const (
	ReasonMetadataNothing = "metadata_nothing" // the scope holds no picture, or nothing is ticked
)

type MetadataAPI interface {
	// Plan reads what writing metadata files for the scope would do.
	Plan(scope MetadataScope) (MetadataPlan, error)
	// Write starts writing them; Exchange says how far it is and, at the
	// end, its MetadataResult.
	Write(scope MetadataScope, choices MetadataChoices) error
}
