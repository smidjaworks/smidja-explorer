package api

// Settings

type Settings struct {
	ShowHidden bool `json:"showHidden"` // list hidden and system files
	// ShowAppFiles lists the app's own metadata files (*.reflib.json), off
	// until the owner turns it on (ADR 0061 §5.2).
	ShowAppFiles bool `json:"showAppFiles"`
	// ShowNsfw lists the files and folders marked NSFW, on until the owner
	// turns it off (ADR 0079).
	ShowNsfw     bool     `json:"showNsfw"`
	LibraryDirs  []string `json:"libraryDirs"`
	DataDir      string   `json:"dataDir"`
	ThumbSize    int      `json:"thumbSize"` // the normal size; the large size is twice this (ADR 0026)
	ThumbQuality int      `json:"thumbQuality"`
	// ThumbCleanup is how often thumbs.db is swept of the thumbnails of
	// files the library no longer has: a Cleanup constant.
	ThumbCleanup string `json:"thumbCleanup"`
	Theme        string `json:"theme"` // "system" (default), "paper", "graphite"
	// Exclusions (ADR 0025).
	ExcludedDirs    []string `json:"excludedDirs"`    // subfolders of library folders left out
	ExcludePatterns []string `json:"excludePatterns"` // name wildcards, * and ?
	// Tabs is the UI's own record of the open tabs (ADR 0022). The Go side
	// stores and returns it without reading it.
	Tabs string `json:"tabs"`
	// AllowDelete lets the owner move files to the recycle bin from the app.
	// Off until the owner turns it on (ADR 0033).
	AllowDelete bool `json:"allowDelete"`
	// FileLog is how the file log records reads (ADR 0050 §4, board 56):
	// "off" (the default), "counted" or "every". Changes are always
	// recorded; it is not a setting.
	FileLog string `json:"fileLog"`
	// DefaultOrder is the order of every folder without one of its own;
	// never empty: added, newest first until the owner changes it (ADR 0035).
	DefaultOrder []SortBy `json:"defaultOrder"`
	// PauseFullScreen and PauseOnBattery hold the background work while a
	// full-screen program is in front and while the machine runs on battery
	// (ADR 0021). Both on until the owner turns one off.
	PauseFullScreen bool `json:"pauseFullScreen"`
	PauseOnBattery  bool `json:"pauseOnBattery"`
	// The heavy work's rules (ADR 0047 §12, board 7). PauseGPU holds the
	// models while other programs use the graphics card; on until the
	// owner turns it off. BackgroundMode is a Background constant; From and
	// To are the set hours, local, 0 to 23 (01:00 to 07:00 until changed;
	// the same hour twice is the whole day). BackgroundPrograms hold the
	// models while one of them runs: file names, none until the owner adds
	// one.
	PauseGPU           bool     `json:"pauseGpu"`
	BackgroundMode     string   `json:"backgroundMode"`
	BackgroundFrom     int      `json:"backgroundFrom"`
	BackgroundTo       int      `json:"backgroundTo"`
	BackgroundPrograms []string `json:"backgroundPrograms"`
	// DateGroups shows the files in groups by date (Today, Yesterday, ...)
	// while the first sort key is a date (board 30). One switch for every
	// folder and tab; on until the owner turns it off.
	DateGroups bool `json:"dateGroups"`
	// PlayAnimations plays an animated GIF or WebP on its tile under the
	// pointer and at the cursor (ADR 0068, board 150). On until the owner
	// turns it off; off, the tile keeps its still and its badge.
	PlayAnimations bool `json:"playAnimations"`
	// PlayVideos plays a short silent preview of a video on its tile in the
	// same way (ADR 0082 §3, board 253). On until the owner turns it off.
	PlayVideos bool `json:"playVideos"`
	// VideoVolume is how loud the viewer plays videos, 0 to 100 (board 256):
	// the slider of the last one, 100 until it is moved.
	VideoVolume int `json:"videoVolume"`
	// SubtitleLanguage is the language of the subtitles chosen last, as their
	// file's name says it ("en"), which the next film starts with (board
	// 258); "" until one is chosen, when the app's own counts.
	SubtitleLanguage string `json:"subtitleLanguage"`
	// SubtitlesOff says Off was chosen last: films start without subtitles.
	SubtitlesOff bool `json:"subtitlesOff"`
	// SuggestedSequences shows a suggested sequence's step on the tiles
	// too, not only a confirmed one's (ADR 0061, board 117 D5). Off until
	// the owner turns it on.
	SuggestedSequences bool `json:"suggestedSequences"`
	// FetchDropped lets the app fetch a picture a web browser drags in as
	// its address only, recorded in the sent list (board 136). On until
	// the owner turns it off: it is the owner's own drop.
	FetchDropped bool `json:"fetchDropped"`
	// FoldSequences shows a confirmed sequence as one tile, its first
	// step with how many (ADR 0061 §4, board 128). Off until the owner
	// turns it on.
	FoldSequences bool `json:"foldSequences"`
	// FoldGroups shows a group of files as one tile, the file shown for it
	// with how many (ADR 0083, board 257). On until the owner turns it off.
	FoldGroups bool `json:"foldGroups"`
	// What is grouped by its name: a video's subtitles and a picture's
	// metadata files, on at first, and a camera raw with its JPEG, off at
	// first. A change looks at the library folders again.
	GroupSubtitles bool `json:"groupSubtitles"`
	GroupSidecars  bool `json:"groupSidecars"`
	GroupRaws      bool `json:"groupRaws"`
	RemoteOn       bool `json:"remoteOn"`
	// Panel is which parts of the viewer's panel are open (board 31).
	Panel Panel `json:"panel"`
	// CloseAction is what closing the window does: CloseToTray (the
	// default) or CloseQuits (ADR 0040).
	CloseAction string `json:"closeAction"`
	// StartWithWindows says the app starts with Windows, in the tray, from
	// where it is now. Read from Windows, not stored: Change leaves it, and
	// SetStartWithWindows changes it. Off until the owner turns it on.
	StartWithWindows bool `json:"startWithWindows"`
	// Folded are the sidebar's headings the owner folded (board 34): the
	// UI's own names for them, such as "pins" or "library". None until the
	// owner folds one.
	Folded []string `json:"folded"`
	// SidebarOrder is the sidebar's sections in the owner's order (board
	// 103), by the names Folded uses; empty for the default. The UI puts a
	// name missing from it at its default place and drops one it does not
	// know. SidebarHidden are the sections not drawn; none by default.
	SidebarOrder  []string `json:"sidebarOrder"`
	SidebarHidden []string `json:"sidebarHidden"`
	// NotInLibraryHidden are the folders outside the library whose Not in
	// the library banner the owner closed (board 168), by path; none until
	// the owner closes one. Settings › Folders lists them with Show again.
	NotInLibraryHidden []string `json:"notInLibraryHidden"`
	// Lists are the sort and the filters each list remembers (board 50), by
	// the UI's own name for the list; the find text is not kept. None until
	// the owner sorts or filters one.
	Lists map[string]ListView `json:"lists"`
	// Which tags show where (ADR 0054). TagDisplay has every kind, by
	// kind: as before until the owner changes it, meta not among the most
	// used. SidebarTags are the tags the owner chose to come first in "Tags
	// in this view", in order; none until the owner chooses one.
	// SidebarTagsFill is what follows them: FillTop (the default) or
	// FillNone. SidebarTagsOut are the tags left out of the most used;
	// none until the owner leaves one out (board 89).
	TagDisplay      map[string]TagShow `json:"tagDisplay"`
	SidebarTags     []int64            `json:"sidebarTags"`
	SidebarTagsFill string             `json:"sidebarTagsFill"`
	SidebarTagsOut  []int64            `json:"sidebarTagsOut"`
	// TileSize is the one size of the tiles of every grid of pictures, the
	// height of a tile's picture in CSS pixels (board 66): 120, 168, 240,
	// 320, 480 or 640; 168 until the owner changes it.
	TileSize int `json:"tileSize"`
	// GridSpacing is the spacing of the grids of pictures, and of nothing
	// else (board 154): SpacingComfortable until the owner changes it, or
	// SpacingCompact.
	GridSpacing string `json:"gridSpacing"`
	// DescriptionsView is how the Descriptions tab lists: DescriptionsCards
	// until the owner changes it, or DescriptionsLines (board 239).
	DescriptionsView string `json:"descriptionsView"`
	// RecentColours are the colours last searched by (board 78), "#rrggbb",
	// newest first, at most RecentColoursKept; none until the owner searches
	// by a colour.
	RecentColours []string `json:"recentColours"`
	// ItemOrders are how the rows of the sidebar's sections and the kinds
	// of tags are ordered (board 123), by list: ItemOrderLists names them.
	// None until the owner orders one; a list missing is in its default
	// order.
	ItemOrders map[string]ItemOrder `json:"itemOrders"`
}

// ItemOrder is how the rows of one list are ordered (board 123). Sort is
// one of the sorts the list offers (ItemOrderLists), empty for its
// default; Keys are the rows in the owner's order by the UI's own keys,
// kept while another sort is chosen, so Your order can come back.
type ItemOrder struct {
	Sort string   `json:"sort"`
	Keys []string `json:"keys"`
}

// The sorts of a list's rows (board 123).
const (
	SortByName  = "name"  // by name, as the UI compares names
	SortByCount = "count" // the most files first
	SortOwn     = "own"   // in the owner's order, Keys
)

// ItemOrderLists are the lists whose order the settings keep, each with the
// sorts it offers (board 123): the rows of To sort out, In the pictures
// (board 153), Library folders, Medium, Sites and This PC, the most used of Tags in this view (the
// owner's tags first are SidebarTags), and the kinds of tags.
var ItemOrderLists = map[string][]string{
	"work":     {SortOwn},
	"pictures": {SortOwn},
	"library":  {SortByName, SortOwn},
	"medium":   {SortOwn},
	"sites":    {SortByCount, SortByName, SortOwn},
	"pc":       {SortOwn},
	"tags":     {SortByCount, SortByName},
	"kinds":    {SortOwn},
}

// The spacings of the grids of pictures (Settings.GridSpacing, board 154):
// Compact puts the tiles closer and writes one line under each.
const (
	SpacingComfortable = "comfortable"
	SpacingCompact     = "compact"
)

// RecentColoursKept is how many colours searched by the settings keep.
const RecentColoursKept = 8

// TagShow is where the tags of one kind show (ADR 0054): among the
// most used of the sidebar's "Tags in this view" or not, on the tiles none,
// the confirmed ones or the suggested ones too, in the viewer the confirmed
// ones or the suggested ones too.
type TagShow struct {
	Sidebar string `json:"sidebar"` // SidebarAll or SidebarOff
	Tiles   string `json:"tiles"`   // TagsNone, TagsConfirmed or TagsSuggested
	Viewer  string `json:"viewer"`  // TagsConfirmed or TagsSuggested
}

// Whether a kind's tags are among the most used of "Tags in this view"
// (TagShow.Sidebar). A tag the owner chose comes first whatever its
// kind's choice. SidebarPinned, the old "pinned only", is only read: as off.
const (
	SidebarAll    = "all"
	SidebarOff    = "off"
	SidebarPinned = "pinned"
)

// What follows the chosen tags in "Tags in this view"
// (Settings.SidebarTagsFill): the most used here, or nothing.
const (
	FillTop  = "top"
	FillNone = "none"
)

// Which tags of a kind show in a place (TagShow).
const (
	TagsNone      = "none"
	TagsConfirmed = "confirmed"
	TagsSuggested = "suggested"
)

// ListView is how one list is shown: its sort key and direction, and
// its filters by the UI's names for them and their values.
type ListView struct {
	Sort    string            `json:"sort"`
	Desc    bool              `json:"desc"`
	Filters map[string]string `json:"filters"`
}

// Panel is which parts of the viewer's panel are open (board 88), each
// true when open. Until the owner changes them, File, Description (board
// 83) and Tags are open and View, Metadata, Source, Collections, Colours
// and the note folded (board 102); after that each part keeps the owner's
// fold, the one value the viewer and Settings › Viewer share.
// Navigator is false when the owner hid the navigator with N; otherwise
// it shows while the picture is larger than the stage (ADR 0042). Why is
// the fold under the suggestions, closed at first (board 39). MergeHelp is
// "Merge or other name?" in the tag manager and Review, closed at first
// (board 49). Taggers is "Taggers on this file", a group of Tags closed at
// first (boards 39, 48 and 88). Note is the note's fold for a file without
// a note, closed at first; a file with a note shows it open (board 20).
// TagScoring, TagSuggested, TagSeries and TagFaces are the tag manager's
// rarely used sections, How it is scored, How it is suggested, Series and
// Recognise by face, closed at first (board 243).
// Sequence is the part of a picture in a sequence, open at first (board
// 117). Location is the part of a photo whose metadata gives a place, open
// at first (board 149). Faces is the part of a picture the face models
// looked at, open at first, and FaceBoxes its switch Show on the picture,
// off at first: the boxes are drawn on request (board 147). Order is the
// parts' keys in the owner's order (board 102): file, view, metadata,
// location, description, source, sequence, tags, faces, collections,
// colours and note;
// empty for the default, board 88's. The UI puts a key missing from it at
// its default place and drops one it does not know. Hidden are the parts
// not drawn; none by default. Extensions are the extensions' parts open
// (board 196), each "<extension>/<place>"; folded at first. A key of an
// extension no longer there is harmless and dropped on the next save.
type Panel struct {
	File         bool     `json:"file"`
	View         bool     `json:"view"`
	Metadata     bool     `json:"metadata"`
	Source       bool     `json:"source"`
	Tags         bool     `json:"tags"`
	Collections  bool     `json:"collections"`
	Colours      bool     `json:"colours"`
	Description  bool     `json:"description"`
	Navigator    bool     `json:"navigator"`
	Why          bool     `json:"why"`
	MergeHelp    bool     `json:"mergeHelp"`
	Taggers      bool     `json:"taggers"`
	Note         bool     `json:"note"`
	TagScoring   bool     `json:"tagScoring"`
	TagSuggested bool     `json:"tagSuggested"`
	TagSeries    bool     `json:"tagSeries"`
	TagFaces     bool     `json:"tagFaces"`
	Sequence     bool     `json:"sequence"`
	Location     bool     `json:"location"`
	Faces        bool     `json:"faces"`
	FaceBoxes    bool     `json:"faceBoxes"`
	Group        bool     `json:"group"`
	Order        []string `json:"order"`
	Hidden       []string `json:"hidden"`
	Extensions   []string `json:"extensions"`
}

// When the models work on the graphics card (Settings.BackgroundMode).
const (
	BackgroundAuto      = "auto"      // whenever the card and the programs allow
	BackgroundScheduled = "scheduled" // only at the set hours
	BackgroundManual    = "manual"    // "Only when I say": only after "Run now"
)

// How often the clean-up of thumbs.db runs (the setting "Clean up
// thumbnails"); every week until the owner changes it.
const (
	CleanupDay   = "day"
	CleanupWeek  = "week"
	CleanupMonth = "month"
)

// ThumbCleanup is the clean-up of thumbs.db as the settings show it, and the
// payload of thumbs.cleanup, sent when a run starts and when it ends.
type ThumbCleanup struct {
	Rev
	Running bool  `json:"running"`
	LastMs  int64 `json:"lastMs"` // when the last run ended; 0 when none has
	Files   int   `json:"files"`  // files whose thumbnails the last run deleted
	Bytes   int64 `json:"bytes"`  // the room they took in thumbs.db
}

// Where the ffmpeg that reads the videos comes from (VideoSupport.Source).
const (
	VideoLooking = "looking" // not looked for yet in this run
	VideoNone    = "none"    // none is on this computer
	VideoPack    = "pack"    // the one the app downloaded
	VideoPath    = "path"    // the one installed on this computer
)

// VideoSupport is the ffmpeg that gives the videos their pictures (ADR
// 0082, board 255), and the payload of video.support, sent when it changes.
type VideoSupport struct {
	Rev
	Source  string `json:"source"`
	Version string `json:"version"` // its release, "8.0.1"; "" for none
}

// How far the walk of a library folder is.
const (
	ScanWaiting  = "waiting"  // queued behind another folder
	ScanScanning = "scanning" // being walked
	ScanReady    = "ready"    // walked, or not walked yet in this run; not watched
	ScanWatching = "watching" // walked, and changes on disk are followed (ADR 0037)
	ScanMissing  = "missing"  // the folder could not be read; its rows are kept
	ScanFailed   = "failed"   // the walk stopped on an error; details are in the log
)

// ScanStatus is the payload of library.scan: the walk of one library folder
// moved on.
type ScanStatus struct {
	Rev
	Path    string `json:"path"`
	State   string `json:"state"`
	Folders int    `json:"folders"` // listed so far
	Files   int    `json:"files"`   // found in them
}

// LibraryDir is one library folder, as the settings list it.
type LibraryDir struct {
	ID      int64  `json:"id"`
	Path    string `json:"path"`
	Files   int    `json:"files"`   // stored for it and everything below; missing files left out
	State   string `json:"state"`   // a Scan constant
	Scanned int    `json:"scanned"` // files found so far by the walk in progress
}

// FolderOverlap is a library folder that overlaps the data or the models
// folder, made before such overlaps were refused (board 160): said on
// Settings › Folders until it is gone; nothing is refused for it.
type FolderOverlap struct {
	Library string `json:"library"` // the library folder
	Folder  string `json:"folder"`  // the data or the models folder
	Which   string `json:"which"`   // an Overlap constant: which of the app's folders
	// Inside says the app's folder is the library folder or lies below it;
	// otherwise it holds the library folder.
	Inside bool `json:"inside"`
}

// Which of the app's folders a FolderOverlap is.
const (
	OverlapData   = "data"
	OverlapModels = "models"
)

type SettingsAPI interface {
	// LibraryDirs lists the library folders.
	LibraryDirs() ([]LibraryDir, error)
	// FolderOverlaps lists the library folders that overlap the data or
	// the models folder (board 160).
	FolderOverlaps() ([]FolderOverlap, error)
	// Change stores the settings a change carries, by their names in
	// Settings' JSON, and leaves every other as it is stored, so an older
	// copy of the rest never undoes what changed since. Those with a call
	// of their own below (Tabs, Panel, Folded, SidebarOrder, SidebarHidden,
	// NotInLibraryHidden, Lists, SidebarTags, SidebarTagsOut, TileSize,
	// GridSpacing, DescriptionsView, RecentColours, ItemOrders), the
	// folder lists and StartWithWindows are left alone.
	Change(change map[string]any) error
	// SaveTabs stores the UI's record of its open tabs, which comes back in
	// Settings.Tabs.
	SaveTabs(tabs string) error
	// SavePanel stores which parts of the viewer's panel are open, which
	// comes back in Settings.Panel.
	SavePanel(p Panel) error
	// SaveFolded stores which headings of the sidebar are folded, which
	// comes back in Settings.Folded.
	SaveFolded(folded []string) error
	// SaveSidebarOrder stores the sidebar's sections in the owner's order,
	// which comes back in Settings.SidebarOrder.
	SaveSidebarOrder(order []string) error
	// SaveSidebarHidden stores the sidebar's sections not drawn, which come
	// back in Settings.SidebarHidden.
	SaveSidebarHidden(hidden []string) error
	// SaveNotInLibraryHidden stores the folders whose Not in the library
	// banner is closed, which come back in Settings.NotInLibraryHidden.
	SaveNotInLibraryHidden(paths []string) error
	// SaveList stores how one list is shown, which comes back in
	// Settings.Lists under its name.
	SaveList(name string, view ListView) error
	// SaveSidebarTags stores the tags chosen to come first in "Tags in this
	// view", in order, which come back in Settings.SidebarTags.
	SaveSidebarTags(tags []int64) error
	// SaveSidebarTagsOut stores the tags left out of the most used of
	// "Tags in this view", which come back in Settings.SidebarTagsOut.
	SaveSidebarTagsOut(tags []int64) error
	// SaveItemOrder stores how the rows of one list are ordered, which
	// comes back in Settings.ItemOrders under its name; a list or a sort
	// ItemOrderLists does not name is refused, and an order with no sort
	// and no keys takes the list back to its default.
	SaveItemOrder(list string, order ItemOrder) error
	// SaveTileSize stores the one size of the tiles, which comes back in
	// Settings.TileSize; a size the grids do not offer is refused.
	SaveTileSize(px int) error
	// SaveGridSpacing stores the one spacing of the grids, which comes back
	// in Settings.GridSpacing; a spacing not offered is refused.
	SaveGridSpacing(spacing string) error
	// SaveDescriptionsView stores how the Descriptions tab lists, which
	// comes back in Settings.DescriptionsView; a view not offered is refused.
	SaveDescriptionsView(view string) error
	// SaveRecentColour puts a colour searched by first among the recent
	// colours, which come back in Settings.RecentColours, and returns
	// them; a value that is not a hex code is refused (ReasonInvalid).
	SaveRecentColour(hex string) ([]string, error)
	// PickFolder opens the native folder dialog. Empty means cancelled.
	PickFolder(title string) (string, error)
	// AddLibraryDir refuses a folder on a network or removable drive, the
	// data folder, a parent of it, and a folder inside a library folder
	// (ADR 0025). The folder is then walked in the background.
	AddLibraryDir(path string) error
	RemoveLibraryDir(path string) error
	// Exclusions lists what is left out of the library (ADR 0025): the
	// folders chosen here and those holding a .ignore file, and the names.
	Exclusions() (Exclusions, error)
	// ExcludeDir leaves a folder inside a library folder out of it; the
	// library folders are walked again. It refuses any other folder.
	ExcludeDir(path string) error
	// IncludeDir takes a folder chosen here off the list.
	IncludeDir(path string) error
	// SetExcludePatterns replaces the excluded names: * and ?, any case.
	SetExcludePatterns(patterns []string) error
	// ShowIgnoreFile shows the .ignore file of a folder in the file manager.
	ShowIgnoreFile(path string) error
	// ThumbCleanup says whether the clean-up of thumbs.db runs and what its
	// last run did.
	ThumbCleanup() (ThumbCleanup, error)
	// CleanUpThumbs runs the clean-up now, in the background.
	CleanUpThumbs() error
	// VideoSupport is the ffmpeg the videos are read with now.
	VideoSupport() (VideoSupport, error)
	// SetStartWithWindows has the app start with Windows, in the tray, or
	// not (ADR 0040).
	SetStartWithWindows(on bool) error
	// BackgroundLimits are the governor's limits, their defaults and
	// bounds; SetBackgroundLimits stores them, refusing a value out of its
	// bounds, and ResetBackgroundLimits goes back to the defaults. The
	// governor follows them at once (ADR 0021).
	BackgroundLimits() (BackgroundLimitsState, error)
	SetBackgroundLimits(l BackgroundLimits) error
	ResetBackgroundLimits() (BackgroundLimits, error)
}

// Exclusions is what is left out of the library.
type Exclusions struct {
	Dirs     []ExcludedDir `json:"dirs"`
	Patterns []string      `json:"patterns"`
}

// ExcludedDir is one excluded folder and why: "setting" when chosen in the
// settings, "ignore" when it holds a .ignore file.
type ExcludedDir struct {
	Path string `json:"path"`
	Why  string `json:"why"`
}
