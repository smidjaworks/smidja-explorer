// Package shape is the public JSON of the library (ADR 0062): what the
// command line's --json prints and what the MCP tools answer, where the two
// say the same thing (a file, a tag, a search's hits, the library, the
// background work). It is a promise to scripts and assistants, so it is
// versioned: Version changes whenever a field is renamed, removed or
// changes meaning, and the golden files under testdata/v<Version> hold
// it byte for byte. A new optional field keeps the version.
//
// Times are RFC 3339 in UTC; shares are 0 to 1; a file's path is from
// its library folder down, under the folder's name ("Refs/cats/a.png"),
// the second library folder of a name as "Refs (2)".
// Standard library only: what reads the JSON takes no other code of the
// app with it.
//
// The shapes: file, listing, hits, file detail, tags, similar, writes,
// library, status, copies, extensions, extension checks, errors.
package shape

// Version is the version of the shape below.
const Version = 1

// File is a file as a list names it.
type File struct {
	Ref    int64  `json:"ref"`
	Path   string `json:"path"`   // from the library folder down, under its name
	Name   string `json:"name"`   // the file's name
	Folder string `json:"folder"` // Path's folder
	// FullPath is the path on disk: only on the command line, never to
	// an assistant.
	FullPath string `json:"fullPath,omitempty"`
	Kind     string `json:"kind"` // image, video, document, text, other
	Size     int64  `json:"size"` // bytes
	Added    string `json:"added"`
	Modified string `json:"modified"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
	// DurationMs is how long a video or a moving picture plays.
	DurationMs int64    `json:"durationMs,omitempty"`
	Tags       []string `json:"tags"` // the confirmed tags' names, sorted
}

// Folder is a folder a listing names.
type Folder struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	FullPath string `json:"fullPath,omitempty"` // as File's
}

// Listing is a library folder's files, as the browser shows them: its
// subfolders when not listed below, and its files in the folder's order.
type Listing struct {
	Folder  Folder   `json:"folder"`
	Below   bool     `json:"below"` // the files of every folder below as well
	Folders []Folder `json:"folders"`
	Files   []File   `json:"files"`
}

// Hits are the files a search line found, a page of them.
type Hits struct {
	Total  int    `json:"total"`
	Offset int    `json:"offset"`
	Files  []File `json:"files"`
	Unknown
}

// Unknown are the terms of a search line the library lacks or that cannot
// be read, as typed: any of them makes the search find nothing. A page of
// tags or suggestions kept to a search line has them too.
type Unknown struct {
	UnknownTags    []string `json:"unknownTags,omitempty"`
	UnknownBatches []string `json:"unknownBatches,omitempty"`
	UnknownKinds   []string `json:"unknownKinds,omitempty"`   // kind: values that are no kind of file
	UnknownColours []string `json:"unknownColours,omitempty"` // color: values that are no hex code
	UnknownSizes   []string `json:"unknownSizes,omitempty"`   // width:, ratio:, orientation: ... values that cannot be read
	// UnknownSites and UnknownSequences are the site: and sequence: names
	// no file has.
	UnknownSites     []string `json:"unknownSites,omitempty"`
	UnknownSequences []string `json:"unknownSequences,omitempty"`
	// NoMinus are the terms with a minus whose key takes none
	// ("-site:pixiv"); added in version 1.
	NoMinus []string `json:"noMinus,omitempty"`
}

// Empty says the line names nothing unknown.
func (u Unknown) Empty() bool {
	return len(u.UnknownTags)+len(u.UnknownBatches)+len(u.UnknownKinds)+len(u.UnknownColours)+
		len(u.UnknownSizes)+len(u.UnknownSites)+len(u.UnknownSequences)+len(u.NoMinus) == 0
}

// FileTag is a confirmed tag on a file. The metadata files beside the
// pictures carry tags in this shape too (ADR 0061 §5.3).
type FileTag struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	By   string `json:"by"` // "hand" or "accepted"
	// Series are a character's series by name.
	Series []string `json:"series,omitempty"`
}

// Suggested is a tag a model suggests on a file, not yet answered.
type Suggested struct {
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Confidence float64  `json:"confidence"`
	Producers  []string `json:"producers"`
}

// Description is what the description model, or the owner, wrote of a
// picture.
type Description struct {
	Text   string             `json:"text"`
	Fields []DescriptionField `json:"fields,omitempty"`
	Model  string             `json:"model,omitempty"`
	State  string             `json:"state"` // "done", "pending", "working", "held", "failed", ...
}

// DescriptionField is one named part of a description.
type DescriptionField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Swatch is one colour of a palette.
type Swatch struct {
	Hex   string  `json:"hex"`
	Share float64 `json:"share"`
}

// Sources are where a file came from.
type Sources struct {
	Origin  string   `json:"origin,omitempty"` // the address it was saved from
	Posts   []Post   `json:"posts"`
	Batch   string   `json:"batch,omitempty"`
	Sidecar []string `json:"sidecar,omitempty"`
}

// Post is a page on a site a file is linked to.
type Post struct {
	Site    string `json:"site"`
	Artist  string `json:"artist,omitempty"`
	URL     string `json:"url,omitempty"`
	Caption string `json:"caption,omitempty"`
	Posted  string `json:"posted,omitempty"`
}

// MetadataPart is one part of the viewer's metadata panel.
type MetadataPart struct {
	Code   string          `json:"code"`
	Fields []MetadataField `json:"fields"`
}

// MetadataField is one value of the embedded metadata. Code names a
// well-known field ("camera", "taken", "exposure", "location", ...);
// empty for any other, then Name is its name as the file has it.
type MetadataField struct {
	Code     string    `json:"code,omitempty"`
	Origin   string    `json:"origin"` // "exif", "xmp", "iptc" or "png"
	Name     string    `json:"name"`
	Text     string    `json:"text,omitempty"`
	At       string    `json:"at,omitempty"`       // "taken" and "edited"
	Exposure *Exposure `json:"exposure,omitempty"` // "exposure" only
	Lat      float64   `json:"lat,omitempty"`      // "location" only, degrees
	Lon      float64   `json:"lon,omitempty"`
}

// Exposure is a photo's exposure.
type Exposure struct {
	Seconds float64 `json:"seconds"`
	FNumber float64 `json:"fNumber"`
	ISO     int     `json:"iso"`
	FocalMm float64 `json:"focalMm"`
}

// FileDetail is one file with the parts asked for: smidja info, get_file.
type FileDetail struct {
	File        File           `json:"file"`
	Tags        []FileTag      `json:"tags,omitempty"`
	Suggestions []Suggested    `json:"suggestions,omitempty"`
	Description *Description   `json:"description,omitempty"`
	Palette     []Swatch       `json:"palette,omitempty"`
	Metadata    []MetadataPart `json:"metadata,omitempty"`
	Sources     *Sources       `json:"sources,omitempty"`
	Note        string         `json:"note,omitempty"`
	// Sequence is the picture's place in a confirmed sequence; added in
	// version 1, so a reader that does not know it passes over it.
	Sequence *Sequence `json:"sequence,omitempty"`
	// Group is the file group the file is in (ADR 0083); added in
	// version 1.
	Group *Group `json:"group,omitempty"`
	// Named are the refs of the other files the answer names, those of the
	// group and of the sequence, for the app's sent list; not in the JSON.
	Named []int64 `json:"-"`
}

// Group is a file group: the file shown for it, and each of its files with
// what it is to that one ("lead", "subtitle", "sidecar", "raw", "part")
// and the label that tells parts of one role apart ("en" of film.en.srt).
type Group struct {
	Lead  string      `json:"lead"`
	Files []GroupFile `json:"files"`
}

// GroupFile is one file of a group.
type GroupFile struct {
	Path  string `json:"path"`
	Role  string `json:"role"`
	Label string `json:"label,omitempty"`
}

// Collection is one of the owner's collections, Favourites among them,
// with how many of its files are there to see.
type Collection struct {
	Name       string `json:"name"`
	Favourites bool   `json:"favourites,omitempty"`
	Files      int    `json:"files"`
}

// Collections are the collections in the owner's order.
type Collections struct {
	Collections []Collection `json:"collections"`
}

// CollectionWrite is what putting files in a collection did: how many
// files it named, the collection, and how many of them were not in it.
type CollectionWrite struct {
	Files      int    `json:"files"`
	Collection string `json:"collection"`
	Changed    int    `json:"changed"`
}

// Sequence is a picture's place in a confirmed sequence, the steps of one
// drawing (ADR 0061): the sequence's name, its step (1-based) of how
// many, its role ("sketch", "lines", "flats", "shading", "final"; empty
// for none), and the other steps' file names in order.
type Sequence struct {
	Name   string   `json:"name"`
	Step   int      `json:"step"`
	Of     int      `json:"of"`
	Role   string   `json:"role,omitempty"`
	Others []string `json:"others,omitempty"`
}

// Tag is a tag of the vocabulary.
type Tag struct {
	Name        string   `json:"name"`
	Kind        string   `json:"kind"`
	Aliases     []string `json:"aliases,omitempty"`
	Description string   `json:"description,omitempty"`
	Uses        int      `json:"uses"` // files carrying it, confirmed
}

// Tags are a page of the vocabulary.
type Tags struct {
	Total  int   `json:"total"`
	Offset int   `json:"offset"`
	Tags   []Tag `json:"tags"`
	Unknown
}

// TagDetail is one tag with its series, the tags most often on the same
// files, its pending suggestions and the owner's links.
type TagDetail struct {
	Tag
	Series    []string  `json:"series,omitempty"`
	Related   []Related `json:"related,omitempty"`
	Suggested int       `json:"suggested"`
	Links     []TagLink `json:"links,omitempty"`
}

// Related is a tag often on the same files as another.
type Related struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Both int    `json:"both"` // files carrying both
}

// TagLink is a web page the owner keeps about a tag.
type TagLink struct {
	URL   string `json:"url"`
	Title string `json:"title,omitempty"`
}

// TagFiles is a tag and the files carrying it: smidja tags <name>.
type TagFiles struct {
	Tag   TagDetail `json:"tag"`
	Files []File    `json:"files"`
}

// SimilarFile is a file found like another, with how alike.
type SimilarFile struct {
	File
	Likeness float64 `json:"likeness"` // 0 to 1, 1 the same
}

// Similar are the files most like a file.
type Similar struct {
	By    string        `json:"by"` // "look" or "palette"
	Files []SimilarFile `json:"files"`
}

// Write is what a write did: how many files it named, the tags, and how
// many of the files it changed: a file that had the tag already, or did
// not have the one taken off, is not changed.
type Write struct {
	Files   int      `json:"files"`
	Tags    []string `json:"tags"`
	Changed int      `json:"changed"`
}

// Copy is one copy of library.db beside it (board 122): when it was made,
// its kind ("scheduled", "update" for one made before a database update,
// "before_restore" for the library as it was before a restore), its size
// and its file. smidja restore.
type Copy struct {
	Made     string `json:"made"`
	Kind     string `json:"kind"`
	Bytes    int64  `json:"bytes"`
	FullPath string `json:"fullPath"`
}

// Copies is the copies of library.db, newest first, and the restore that
// waits for the next start, left out when none does. smidja restore.
type Copies struct {
	Copies  []Copy `json:"copies"`
	Pending *Copy  `json:"pending,omitempty"`
}

// Library is the library folders with their counts and how much of the
// library the models have read.
type Library struct {
	App      string        `json:"app"`
	Version  string        `json:"version"`
	Shape    int           `json:"shape"`
	Folders  []FolderCount `json:"folders"`
	Files    int           `json:"files"`
	Ready    Ready         `json:"ready"`
	TagKinds []string      `json:"tagKinds"`
}

// FolderCount is a library folder by name, with its files.
type FolderCount struct {
	Name  string `json:"name"`
	Files int    `json:"files"`
}

// Ready is how much of the images each model has read, as shares.
type Ready struct {
	Vectors      float64 `json:"vectors"`
	Descriptions float64 `json:"descriptions"`
	Palettes     float64 `json:"palettes"`
}

// Status is the background work: smidja status.
type Status struct {
	Library Library `json:"library"`
	// Light and Heavy are "run", "reduced" or "paused": the light work
	// (scans, thumbnails) and the models.
	Light       string   `json:"light"`
	Heavy       string   `json:"heavy"`
	Reason      string   `json:"reason,omitempty"`      // why light work is held, a code
	HeavyReason string   `json:"heavyReason,omitempty"` // why the models are held
	Until       string   `json:"until,omitempty"`       // when the owner's override ends
	PausedKinds []string `json:"pausedKinds"`
	Jobs        []Job    `json:"jobs"`
}

// Job is one line of the Queue: one kind of work, for the models one model.
type Job struct {
	Kind  string `json:"kind"`
	Model string `json:"model,omitempty"`
	// Role is the role of a describe line, as "tagger"; a line of a role
	// no model holds has a role and no model (added in version 1).
	Role    string `json:"role,omitempty"`
	State   string `json:"state"`            // "idle", "working", "waiting", "held" or "paused"
	Reason  string `json:"reason,omitempty"` // why it waits or is held, a code
	Done    int    `json:"done"`
	Total   int    `json:"total"`
	Pending int    `json:"pending"`
	Failed  int    `json:"failed"`
	Paused  bool   `json:"paused"`
}

// Extensions are the extensions the owner added (ADR 0072): the switch
// for all and each extension. smidja extensions list, on and off.
type Extensions struct {
	On         bool        `json:"on"`
	Extensions []Extension `json:"extensions"`
}

// Extension is one extension: its ID and English name, its form
// ("folder", "archive", "address"), where it is, whether it is on, why
// not ("owner", "failures", "changed"), whether its tool answers
// ("reachable", "not_reachable", "not_started", …), and its last failure's
// kind and the tool's code.
type Extension struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Form        string `json:"form"`
	FullPath    string `json:"fullPath,omitempty"`
	Address     string `json:"address,omitempty"`
	On          bool   `json:"on"`
	Off         string `json:"off,omitempty"`
	Reach       string `json:"reach"`
	Failure     string `json:"failure,omitempty"`
	FailureCode string `json:"failureCode,omitempty"`
}

// Checks are what smidja extension check found: what it checked (a folder, an
// address), whether every check passed, and each check.
type Checks struct {
	Target string  `json:"target"`
	Passed bool    `json:"passed"`
	Checks []Check `json:"checks"`
}

// Check is one check: its name ("manifest" for a folder's manifest,
// "served" for the served manifest against the file, else the
// conformance check's: "handshake", "hook", "events", …), the hook point,
// the manifest's JSON path, "pass", "fail", "warn" or "skip", the
// failure's kind, its code (the tool's error code, or a manifest
// finding's) and a detail for the author.
type Check struct {
	Check  string `json:"check"`
	Hook   string `json:"hook,omitempty"`
	Path   string `json:"path,omitempty"`
	Status string `json:"status"`
	Kind   string `json:"kind,omitempty"`
	Code   string `json:"code,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// The codes of a refused or failed request.
const (
	CodeNotFound    = "not_found"
	CodeUnknownTag  = "unknown_tag"
	CodeInvalid     = "invalid"
	CodeUnavailable = "unavailable"
	CodeInternal    = "internal"
)

// Error is a refusal or a failure.
type Error struct {
	Code    string   `json:"error"`
	Message string   `json:"message"`
	Name    string   `json:"name,omitempty"`    // the file, folder or tag it is about
	Closest []string `json:"closest,omitempty"` // unknown_tag: the nearest names the library has
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// Reply is one answer of the command line: the shape's version and the
// data, or the error. smidja --json prints it as it is.
type Reply struct {
	Shape int    `json:"shape"`
	Data  any    `json:"data,omitempty"`
	Error *Error `json:"error,omitempty"`
}
