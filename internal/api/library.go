package api

import "context"

// Library: browsing and file operations

// Filter is Query with plain types.
type Filter struct {
	// Missing lists only files no longer found on disk (ADR 0024).
	Missing bool `json:"missing"`
	// Text is the search field, in its syntax (ADR 0045): words, `arm*`,
	// "phrases", -word, tag:, -tag:, artist:, character:, series:, site:,
	// batch:, kind:, like:"…". With Semantic it is a description instead.
	Text      string   `json:"text"`
	Semantic  bool     `json:"semantic"`
	Dirs      []int64  `json:"dirs"`
	Recursive bool     `json:"recursive"` // the expanded view
	AllTags   []int64  `json:"allTags"`
	AnyTags   []int64  `json:"anyTags"`
	NoTags    []int64  `json:"noTags"`
	TagStates []string `json:"tagStates"`
	// SuggestedTags are tags every file must carry confirmed, suggested or
	// Not sure, never rejected: a tag clicked in the sidebar (board 53).
	SuggestedTags []int64  `json:"suggestedTags"`
	NeedsReview   bool     `json:"needsReview"`
	Kinds         []string `json:"kinds"`
	Site          string   `json:"site"`
	Batch         int64    `json:"batch"`
	// Collection lists a collection's files from every folder, its missing
	// ones in their place, in place of Dirs (ADR 0046 §2); 0 for none.
	Collection int64 `json:"collection"`
	SimilarTo  int64 `json:"similarTo"`
	// Order is the keys in turn; empty is the default, added, newest first (ADR 0035).
	// "match" (best match) counts only first, and only while words are searched.
	Order []SortBy `json:"order"`
	// Scope is where a search looks (ADR 0045, board 37): a Scope
	// constant; empty is ScopeBelow. It counts while Text holds a search, or
	// whenever it is given; a site or a batch searches the whole library.
	Scope string `json:"scope,omitempty"`
}

// SortBy is one key of an order: created, modified, name, size, kind,
// ext, match or position, with its direction.
type SortBy struct {
	Key       string `json:"key"`
	Ascending bool   `json:"ascending"`
}

// QueryResult is the whole ordered result as IDs. The UI cancels a query that
// a newer one replaces; Token lets it also discard a late answer.
type QueryResult struct {
	Token int64   `json:"token"`
	IDs   []int64 `json:"ids"`
	// Times holds, when the order's first key is a date (added or
	// changed), that date of each file in Unix milliseconds, in the order
	// of IDs: the browser groups the files by it (board 30). Empty for any
	// other first key.
	Times []int64 `json:"times"`
	// Search is what the text of the filter searched for.
	Search SearchState `json:"search"`
	// Fit is, with a sentence, how likely the model reckons it that the
	// sentence describes each file, 0 to 1, in the order of IDs: the
	// tile's badge. Empty without a sentence.
	Fit []float64 `json:"fit"`
	// FitBy is, with a sentence, each source that found the file among
	// its best with its own estimate, in the order of IDs (board 86's
	// chips): FitImage first, then FitCaption. A source that did not find
	// a file is left out. Empty without a sentence.
	FitBy [][]SourceFit `json:"fitBy"`
}

// The sources of a sentence's estimates (SourceFit.Source, and
// SentenceState.Sources): the pictures by the image similarity model, the
// descriptions by the text model (ADR 0059 §4).
const (
	FitImage   = "image"
	FitCaption = "caption"
)

// SourceFit is one source's estimate that a sentence describes a file.
type SourceFit struct {
	Source   string  `json:"source"` // FitImage or FitCaption
	Estimate float64 `json:"estimate"`
}

// FileRow is what one grid cell and one list row need. Kept small: a screen
// of rows is fetched on every scroll stop.
type FileRow struct {
	// LastSeen is when a missing file was last found on disk; unix seconds, 0 otherwise.
	LastSeen   int64  `json:"lastSeen"`
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Dir        int64  `json:"dir"` // the folder it is in
	Kind       string `json:"kind"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	Size       int64  `json:"size"`
	CreatedMs  int64  `json:"createdMs"`
	ModifiedMs int64  `json:"modifiedMs"`
	ThumbV     string `json:"thumbV"` // goes into the thumbnail URL; empty until known
	Missing    bool   `json:"missing"`
	HasSource  bool   `json:"hasSource"`
	Review     int    `json:"review"`    // open suggestions on this file
	Previewed  bool   `json:"previewed"` // the viewer must use RoutePreview, not RouteFile
	// ThumbFailed is why the thumbnail failed for good, a code as in
	// JobFailure.Code; empty otherwise. The tile shows a mark.
	ThumbFailed string `json:"thumbFailed"`
	// Tags are the IDs of the tags the owner put on the file, for the details view.
	Tags []int64 `json:"tags"`
	// Suggested are the IDs of the tags suggested on the file, for the
	// tiles set to show the suggested ones too (ADR 0054).
	Suggested []int64 `json:"suggested"`
	// Turn is the quarter turns clockwise the owner gave the file in the
	// viewer, 0 to 3; the viewer and the grid draw it turned (ADR 0042).
	Turn int `json:"turn"`
	// StandIn is where the picture of a file the worker does not decode
	// came from, a StandIn.Source code ("embedded-jpeg"); empty for a
	// file the worker read itself. The tile shows the format on its badge
	// (board 81, ADR 0056).
	StandIn string `json:"standIn"`
	// DrawnBy is the ID of the extension that makes the pictures of the
	// file's format (file.preview), "" for none; Undrawn is why the file
	// has no picture of it (UndrawnWaiting, ...), "" when it has one. A
	// video, drawn by the app, says UndrawnNoTool, None or Unreadable.
	DrawnBy string `json:"drawnBy"`
	Undrawn string `json:"undrawn"`
	// Sequence is the file's step of a sequence (ADR 0061); nil for none.
	Sequence *SequenceMark `json:"sequence"`
	// Group is the group of files the file is in (ADR 0083); nil for none.
	Group *GroupMark `json:"group"`
	// AnimMs is how long an animated image plays, in milliseconds, as the
	// webview plays it; 0 for a file that is not animated. A tile of an
	// animated file has the format's badge and plays RouteAnim under the
	// pointer (ADR 0068).
	AnimMs int64 `json:"animMs"`
	// VideoMs is how long a video plays, in milliseconds; 0 for any other
	// file and for a video not read, or that does not say (ADR 0082).
	VideoMs int64 `json:"videoMs"`
	// Nsfw is why the file is NSFW: an Nsfw constant, empty for one that is
	// not (ADR 0079).
	Nsfw string `json:"nsfw"`
}

type Source struct {
	Site     string `json:"site"`
	Artist   string `json:"artist"`
	PostURL  string `json:"postUrl"`
	Caption  string `json:"caption"`
	PostedMs int64  `json:"postedMs"`
}

// TagOnFile is one tag on one file, with why it is there.
type TagOnFile struct {
	Tag       int64    `json:"tag"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	State     string   `json:"state"` // "suggested", "confirmed", "rejected"
	Score     float64  `json:"score"`
	Producers []string `json:"producers"` // who supports it
}

// FileDetail is the viewer's info panel.
type FileDetail struct {
	Row       FileRow     `json:"row"`
	Path      string      `json:"path"`
	Note      string      `json:"note"`
	MD5       string      `json:"md5"`
	OriginURL string      `json:"originUrl"`
	Sources   []Source    `json:"sources"`
	Tags      []TagOnFile `json:"tags"`
	Batch     int64       `json:"batch"`
	// Description is the description model's description of the file and
	// how far it is (board 83).
	Description Description `json:"description"`
	// NsfwBy is the marked folder the file lies in or below; nil for none.
	NsfwBy *NsfwFolder `json:"nsfwBy"`
	// StandIn says the viewer shows a stand-in for a format the worker does
	// not decode, and what it is (ADR 0056); its Source is empty otherwise.
	StandIn StandIn `json:"standIn"`
	// Sent is what assistants were sent of the file, newest first, kept
	// SentDays days (board 106); empty when nothing was.
	Sent []SentLine `json:"sent"`
}

// StandIn is the picture shown in place of a file the worker does not
// decode (ADR 0056): where in the file it came from, a code
// ("embedded-jpeg"), and its own size as shown, to compare with the
// original's in Row.Width and Row.Height.
type StandIn struct {
	Source string `json:"source"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	// Adapter is the stand-in adapter that reads the file's format ("raw",
	// "psd", "clip"), empty when none does; set also for a file that has
	// no preview, so the viewer can say why in its format's words (board 81).
	Adapter string `json:"adapter"`
}

// What FileMetadata found (design board 31).
const (
	MetadataNotImage = "not_image" // the file is no image; the panel has no metadata part
	MetadataNotRead  = "not_read"  // the worker has not read the file yet: it does when it makes the thumbnail
	MetadataNone     = "none"      // the file carries none
	MetadataFound    = "found"
)

// Why the viewer could not draw an image at full size (board 181), as
// PictureFailure says it.
const (
	PictureGone       = "gone"       // nothing is at the file's path: moved, renamed or deleted outside the app
	PictureUnreadable = "unreadable" // the file is there but cannot be read: held by another program or denied
	PictureDamaged    = "damaged"    // the worker could not decode it for its thumbnail
	PictureFormat     = "format"     // the window cannot draw its format at full size
	PictureUnknown    = "unknown"
)

// Metadata is the embedded metadata of a file, read-only, in the parts
// of the viewer's panel. Parts are in the order shown and only those with a
// field: "camera" (EXIF), "text" (PNG text chunks), "rights" (description
// and rights: XMP, then IPTC and EXIF where XMP has none).
//
// Place is where the picture was taken, as the file says; Photo says the
// picture is a photo, the one case the panel shows the place in a part of
// its own (ADR 0067, board 149). Both stay in the window: no answer to a
// program outside it carries them.
type Metadata struct {
	State    string          `json:"state"` // a Metadata constant
	Parts    []MetadataPart  `json:"parts"`
	Keywords []string        `json:"keywords"` // IPTC keywords and XMP subjects, each once; not tags
	Other    []MetadataField `json:"other"`    // every other field, under its own name
	Place    MetadataPlace   `json:"place"`
	Photo    bool            `json:"photo"` // only asked for a file with a place
}

// MetadataPlace is the place a file's metadata gives: a position from its
// GPS fields (EXIF, else XMP) and the names written into it (XMP, else
// IPTC), each as written. Nothing is looked up. All zero when the file
// gives none.
type MetadataPlace struct {
	HasPosition bool    `json:"hasPosition"`
	Lat         float64 `json:"lat"` // degrees; south is negative
	Lon         float64 `json:"lon"` // west is negative
	HasAltitude bool    `json:"hasAltitude"`
	AltitudeM   float64 `json:"altitudeM"` // metres; below sea level is negative
	Sublocation string  `json:"sublocation"`
	City        string  `json:"city"`
	State       string  `json:"state"`
	Country     string  `json:"country"`
}

// MetadataPart is a group of fields under one code.
type MetadataPart struct {
	Code   string          `json:"code"`
	Fields []MetadataField `json:"fields"`
}

// MetadataField is one value. Code names a well-known field: "camera",
// "lens", "taken", "edited", "exposure", "software", "location", "title",
// "creator", "rights", "description", "comment"; empty for any other, which
// the UI shows under Name, its name as the file has it ("parameters",
// "Orientation", "xmp:CreatorTool").
type MetadataField struct {
	Code   string `json:"code"`
	Origin string `json:"origin"` // "exif", "xmp", "iptc" or "png"
	Name   string `json:"name"`
	// Text is the value as written; empty for "exposure" and "location".
	Text string `json:"text"`
	// AtMs is the date of "taken" and "edited", Unix milliseconds; 0 when the
	// text is no date. A date without an offset in the file is read as this
	// machine's local time.
	AtMs     int64            `json:"atMs"`
	Exposure MetadataExposure `json:"exposure"` // "exposure" only
	Lat      float64          `json:"lat"`      // "location" only, degrees; south is negative
	Lon      float64          `json:"lon"`      // west is negative
}

// MetadataExposure is the parts of an exposure; each 0 when the file does
// not give it.
type MetadataExposure struct {
	Seconds float64 `json:"seconds"` // 0.004 for 1/250 s
	FNumber float64 `json:"fNumber"`
	ISO     int     `json:"iso"`
	FocalMm float64 `json:"focalMm"`
}

// MissingFile is one row of the list of missing files.
type MissingFile struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	DirPath string `json:"dirPath"` // the folder it was in
	Size    int64  `json:"size"`
	SeenMs  int64  `json:"seenMs"` // when a listing last found it; 0 when not known
	// MissingMs is when it was marked missing; SeenMs when that is not known
	// (missing since before it was kept), 0 when neither is.
	MissingMs int64 `json:"missingMs"`
	// Away says why its folder cannot be reached now: MissingDrive, the
	// drive is not connected; MissingFolder, its library folder is not
	// there. Empty when it can be: the file was moved or deleted. A file
	// that is away is never removed (board 170).
	Away string `json:"away"`
}

// Why the folder of a missing file cannot be reached (MissingFile.Away).
const (
	MissingDrive  = "drive"
	MissingFolder = "folder"
)

// IdentityChoice is a file that came back matching several missing files
// the tie rules could not tell apart (ADR 0043, board 36): the owner
// chooses which row it takes, or none.
type IdentityChoice struct {
	File       MissingFile   `json:"file"`       // the file found, where it is now; SeenMs and MissingMs are 0
	Candidates []MissingFile `json:"candidates"` // still missing, by ID
}

// RemoveResult says what a removal of missing files did.
type RemoveResult struct {
	Removed []int64 `json:"removed"`
	Back    int     `json:"back"` // files on disk again, kept
	Away    int     `json:"away"` // files whose drive or folder cannot be reached, kept
}

// DeleteResult says what a delete did. With an error it still lists what
// went to the recycle bin before the error.
type DeleteResult struct {
	Recycled []int64 `json:"recycled"` // the files now in the recycle bin
	Skipped  int     `json:"skipped"`  // files left alone: unknown, gone or changed on disk
}

type LibraryAPI interface {
	Query(ctx context.Context, f Filter) (QueryResult, error)
	// Rows returns rows in the order of ids. An unknown ID is skipped.
	Rows(ids []int64) ([]FileRow, error)
	Detail(id int64) (FileDetail, error)
	// FileMetadata is the metadata embedded in the file, as the worker read
	// it when it made the thumbnail (design board 31). Read-only.
	FileMetadata(id int64) (Metadata, error)
	// SetVisible tells the job queue which files the grid draws, in order:
	// their jobs are handed out first (ADR 0026). The UI debounces it.
	SetVisible(ids []int64) error
	SetNote(id int64, note string) error
	// SetTurn keeps how the viewer turns a file: quarter turns clockwise,
	// taken modulo 4. Only a view; the file is never written (ADR 0042).
	SetTurn(id int64, turn int) error

	// Delete moves files to the recycle bin and hides them in the library.
	// It is refused unless the owner switched deleting on in the settings,
	// and it never deletes for good (ADR 0033). A file that changed on disk
	// since it was listed is skipped. Folders cannot be deleted.
	Delete(ids []int64) (DeleteResult, error)
	// Missing lists the files a listing no longer found on disk, last seen
	// first (ADR 0024, design board 18).
	Missing() ([]MissingFile, error)
	// MissingCount is how many files are missing, for the sidebar.
	MissingCount() (int, error)
	// RemoveMissing deletes the rows of missing files, with everything stored
	// for them (ADR 0024). It never touches a file on disk: a file found at
	// its path again is kept and counted, for "Look again" to find.
	RemoveMissing(ids []int64) (RemoveResult, error)
	// IdentityChoices lists the files that came back matching several
	// missing files, each with the candidates still missing (ADR 0043).
	IdentityChoices() ([]IdentityChoice, error)
	// ResolveIdentityChoice gives the file the row of chosen, one of its
	// candidates, with its tags, note, sources and batch; chosen 0 keeps it
	// as a new file. The other candidates stay missing.
	ResolveIdentityChoice(file, chosen int64) error
	// Rescan looks again for missing files in the library folders.
	Rescan() error
	Reveal(id int64) error       // show in the file manager
	OpenExternal(id int64) error // open with the default program
	// CopyPaths puts the paths of files and folders on the clipboard, one per
	// line, folders first. An unknown ID is skipped.
	CopyPaths(files, dirs []int64) error

	// Matches says where each of the rows on screen matched the words of a
	// search's text (ADR 0045): the field, a short excerpt and the words
	// in it. A row whose text the words do not match is left out. A
	// sentence (like:"…") without words gives the sentence of each row's
	// description that fits it best, field "described" (board 86); a row
	// without a description is left out.
	Matches(ids []int64, text string) ([]RowMatch, error)
	// SearchIndex is how many library files the search index covers; the
	// event search.index says it again while the indexer works.
	SearchIndex() (SearchIndex, error)
}
