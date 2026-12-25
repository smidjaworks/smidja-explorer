package contracts

import (
	"cmp"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Files (ADR 0003, 0015, 0017)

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

// OwnMediumKinds are the kinds of file that are a medium of their own
// (ADR 0082 §4): the file itself says which, so no tag makes it another.
var OwnMediumKinds = []MediaKind{KindVideo}

// OwnMedium says whether a file of the kind is in the medium of its kind alone.
func (k MediaKind) OwnMedium() bool { return slices.Contains(OwnMediumKinds, k) }

// FileName is a file's ID and its name in its folder.
type FileName struct {
	ID   FileID
	Name string
}

// ScanKnown is a file of one folder as the scanner compares a listing
// with it (ScanState): its name, the size and modified time it was last
// listed with, and whether it is missing or deleted.
type ScanKnown struct {
	ID         FileID
	Name       string
	Size       int64
	ModifiedAt time.Time
	Missing    bool
	Deleted    bool
}

// ScanEntry is what a directory listing gives without opening the file. The
// scanner writes only these columns, so a rescan never wipes probe results.
type ScanEntry struct {
	Name       string // file name only
	Kind       MediaKind
	Size       int64
	CreatedAt  time.Time // when the file landed on this disk; the default sort
	ModifiedAt time.Time
	Hidden     bool // hidden or a system file on disk (ADR 0020); shown only when the setting says so
}

// ProbeInfo is what the worker learns by reading the file.
type ProbeInfo struct {
	Width  int
	Height int
	// DurationMs is how long the file plays, 0 for one that does not: an
	// animated GIF or WebP as the webview plays it, a frame of 10 ms or
	// less counted as 100 ms (ADR 0068); video and audio when they are
	// read. An image is animated when it is above 0.
	DurationMs int64
	MD5        string // hex; finds exact duplicates and matches a file name that is a hash
	PHash      uint64 // perceptual hash
	Format     string // from the content: "jpeg", "png", ...; decides /file or /preview
	// StandIn is the picture the worker read in place of the file, for a
	// format it does not decode (ADR 0056); zero for a file it read itself.
	StandIn StandIn
}

// VideoProbe is what is read of a video (ADR 0082): its picture as it is
// shown, how long it plays, 0 when it does not say, and its codec ("h264").
type VideoProbe struct {
	Width, Height int
	DurationMs    int64
	Format        string
}

// Animated says the file is an image whose frames play (ADR 0068).
func (f File) Animated() bool { return f.Kind == KindImage && f.DurationMs > 0 }

// StandIn is what a stand-in image was (ADR 0056): where in the file it
// came from ("embedded-jpeg") and its own size, as shown, to compare with
// the original's.
type StandIn struct {
	Source        string
	Width, Height int
}

// File is one row of the narrow, hot table that the grid sorts and filters.
// Nothing large belongs here: embeddings and evidence live in their own tables.
type File struct {
	ID  FileID
	Dir DirID // folder path is stored once in a dirs table
	ScanEntry
	ProbeInfo      // zero until probed
	Probed    bool // false until the worker has read the file
	Missing   bool // seen before, not found by the last scan
	// DeletedAt is when the owner moved the file to the recycle bin in the
	// app; zero otherwise. A deleted file is hidden from every query, and its
	// row stays so that a restore finds its tags and note again (ADR 0024).
	DeletedAt time.Time
	// SeenAt is when a listing last found the file on disk: for a missing
	// file, when it was last seen (ADR 0024).
	SeenAt time.Time
	// MissingAt is when the file was marked missing, the same for every
	// row one marking found gone; zero while it is on disk, and for a file
	// missing since before the time was kept (ADR 0043).
	MissingAt time.Time
	Note      string // the owner's free-text note; searchable
	// Turn is how many quarter turns clockwise the owner gave the file in
	// the viewer, 0 to 3, on top of its own orientation (ADR 0042). Only a
	// view: the file on disk is never written.
	Turn int
}

// TurnOf is a count of quarter turns as a Turn, 0 to 3: four turns are none,
// and a turn to the left is three to the right.
func TurnOf(quarters int) int {
	return (quarters%4 + 4) % 4
}

// Dir is a folder the app has listed (ADR 0020). Any folder the owner opens
// becomes one. Library marks a folder whose files get the background
// pipeline and a permanent watch; it covers every folder below it.
type Dir struct {
	ID       DirID
	Parent   DirID  // 0 for a drive root
	Name     string // last path element
	Path     string // absolute
	Library  bool   // set on this folder or inherited from a parent, unless a folder on the way is excluded
	Excluded string // why the folder is left out of the library: an Excluded constant; empty when it is not
	Hidden   bool   // hidden or a system folder on disk; it and what is below it are shown only when the setting says so
	Denied   bool   // could not be read
	Missing  bool   // listed before, not found by the last listing of its parent
	Nsfw     bool   // marked NSFW itself (ADR 0079)
	NsfwBy   DirID  // the nearest folder marked NSFW at or above it, itself when it is marked; 0 for none
	// ModifiedAt is the folder's own modified time on disk as a listing last
	// saw it; zero until one did.
	ModifiedAt time.Time
	ListedAt   time.Time
	VisitedAt  time.Time // drives pruning of folders that hold no user data
	Order      []SortBy  // the folder's own order; empty = it follows the default (ADR 0035)
	Shows      string    // the kind filter picked in the folder, a Shows constant; empty = every kind (ADR 0020)
}

// What the kind filter of a folder may show (ADR 0020). Media is images and
// video together; other is everything that is neither.
const (
	ShowsMedia = "media"
	ShowsImage = "image"
	ShowsVideo = "video"
	ShowsOther = "other"
)

// CleanShows keeps a kind filter the app knows; anything else is every kind.
func CleanShows(shows string) string {
	switch shows {
	case ShowsMedia, ShowsImage, ShowsVideo, ShowsOther:
		return shows
	}
	return ""
}

// Why a folder inside a library folder is left out of it (ADR 0025).
const (
	ExcludedBySetting = "setting" // chosen in the settings
	ExcludedByPattern = "pattern" // its name matches an excluded name
	ExcludedByIgnore  = "ignore"  // it holds a .ignore file
)

// CleanDirPath is the one spelling of a folder path that is stored and
// compared. It is filepath.Clean, except that a bare volume such as a
// network share root (\\host\share) gets its trailing separator, which is
// what filepath.Dir returns for anything below it. Without that, a share
// root would be stored twice.
func CleanDirPath(path string) string {
	path = filepath.Clean(path)
	if vol := filepath.VolumeName(path); vol != "" && path == vol {
		path += string(filepath.Separator)
	}
	return path
}

// The name rule: how two file or folder names compare on the system the app
// runs on. Windows folds case ("a.jpg" and "A.jpg" are one name); Linux
// compares with case (they are two). The rule is the platform's:
// internal/platform sets it once from its package init, before main runs
// and so before anything keys a name, and nothing else may (the linter
// keeps SetNamesFoldCase to internal/platform and the tests). A program
// that never imports internal/platform, as the tests of most packages, has
// Windows's rule, the one every library was made with until the Linux port.
// The library records the rule its keys were made by and makes them again
// when it is opened under the other (ADR 0011).
var namesWithCase atomic.Bool // false: names fold case, Windows's rule

// SetNamesFoldCase sets the name rule: fold true for Windows's, false for
// names that compare with case. internal/platform calls it once, from its
// package init; a test calls it to check both rules and defers the restore
// it returns. Nothing calls it while the app runs.
func SetNamesFoldCase(fold bool) (restore func()) {
	was := namesWithCase.Swap(!fold)
	return func() { namesWithCase.Store(was) }
}

// NamesFoldCase says whether NameKey folds case: two names that differ only
// in case are one name. The UI takes it at boot (api.BootInfo) and compares
// names and paths by it.
func NamesFoldCase() bool { return !namesWithCase.Load() }

// NameKey is what two spellings of one file or folder name share, by the
// name rule: the name without regard to case where names fold case, the
// name as it is where they do not. Every *_key column of the library made of
// a name or a path is made by it, and the SQL function fold is it.
func NameKey(name string) string { return NameKeyBy(NamesFoldCase(), name) }

// PathKey is what two spellings of one folder path share: CleanDirPath, by
// the name rule.
func PathKey(path string) string { return PathKeyBy(NamesFoldCase(), path) }

// NameKeyBy is NameKey under the rule given, not the system's: the library
// makes its keys again by it when it is opened under the other rule.
func NameKeyBy(fold bool, name string) string {
	if !fold {
		return name
	}
	return strings.ToLower(name)
}

// PathKeyBy is PathKey under the rule given, as NameKeyBy.
func PathKeyBy(fold bool, path string) string { return NameKeyBy(fold, CleanDirPath(path)) }

// SameName says whether a and b spell one file or folder name, by the name
// rule. Where names fold case it compares by strings.EqualFold, whose simple
// folding also matches the few letters lower-casing leaves apart (long s and
// s, final and plain sigma); every other name it decides as NameKey
// equality does. The name rule lives here, in NameKey, PathKey, Within and
// these two, and nowhere else.
func SameName(a, b string) bool {
	if namesWithCase.Load() {
		return a == b
	}
	return strings.EqualFold(a, b)
}

// SamePath says whether a and b spell one path as written, by the rule of
// SameName. Neither is cleaned: clean them first where they may not be,
// or compare PathKeys.
func SamePath(a, b string) bool { return SameName(a, b) }

// Within reports whether path is root or lies below it, compared by PathKey.
func Within(path, root string) bool {
	p, r := PathKey(path), PathKey(root)
	if p == r {
		return true
	}
	if !strings.HasSuffix(r, string(filepath.Separator)) {
		r += string(filepath.Separator)
	}
	return strings.HasPrefix(p, r)
}

// LibraryRoot is the library folder among roots a full path is in: the
// deepest one, for a library folder inside another.
func LibraryRoot(roots []Dir, path string) (Dir, bool) {
	best, found := Dir{}, false
	for _, r := range roots {
		if Within(path, r.Path) && (!found || len(r.Path) > len(best.Path)) {
			best, found = r, true
		}
	}
	return best, found
}

// LibraryPath is a full path as everything outside the window names it
// (smidja --json, the MCP tools, the extensions): from its library folder
// down, under the folder's name, with forward slashes ("Refs/cats/a.png").
// A path in no library folder is its last name alone. The roots come from
// NamedApart, so a path names one file.
func LibraryPath(roots []Dir, path string) string {
	root, ok := LibraryRoot(roots, path)
	if !ok {
		return filepath.Base(path)
	}
	rel := elementsBelow(root.Path, path)
	if len(rel) == 0 {
		return root.Name
	}
	return root.Name + "/" + strings.Join(rel, "/")
}

// NamedApart are the library folders with names that tell them apart, as
// LibraryPath and what reads such a path back name them: of two folders
// D:\Refs and E:\Refs the one the library knew first (by ID) is "Refs", the
// next "Refs (2)", whatever order they come in; a name another library
// folder has of its own is passed over. It is asked with every library
// folder, before any is left out, so a folder is named alike everywhere.
func NamedApart(roots []Dir) []Dir {
	out := slices.Clone(roots)
	taken, given := map[string]bool{}, map[string]bool{}
	order := make([]int, len(roots))
	for i, r := range roots {
		order[i], taken[NameKey(r.Name)] = i, true
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(roots[a].ID, roots[b].ID) })
	for _, i := range order {
		name := roots[i].Name
		if !given[NameKey(name)] {
			given[NameKey(name)] = true
			continue
		}
		for n := 2; taken[NameKey(out[i].Name)]; n++ {
			out[i].Name = name + " (" + strconv.Itoa(n) + ")"
		}
		taken[NameKey(out[i].Name)] = true
	}
	return out
}

// elementsBelow is the names of path below root, which path is Within:
// counted by elements, not compared again, so a root spelt in another case
// than the path, where names fold case, is cut off as well.
func elementsBelow(root, path string) []string {
	p, r := elements(path), elements(root)
	if len(r) >= len(p) {
		return nil
	}
	return p[len(r):]
}

// elements is the names of a path after its volume, the empty ones left out.
func elements(path string) []string {
	path = filepath.Clean(path)
	rest := path[len(filepath.VolumeName(path)):]
	return strings.FieldsFunc(rest, func(r rune) bool { return r == filepath.Separator })
}

// Overlap is how one folder meets another (board 160).
type Overlap int

const (
	Apart  Overlap = iota // neither lies in the other
	Inside                // the folder is the other, or lies below it
	Holds                 // the other lies below the folder
)

// OverlapOf is how path meets other, compared by PathKey.
func OverlapOf(path, other string) Overlap {
	switch {
	case Within(path, other):
		return Inside
	case Within(other, path):
		return Holds
	}
	return Apart
}

// FirstOverlap is the first of others that path is in or holds, and how;
// "" and Apart when it overlaps none. The library folders, the data folder
// and the models folder never overlap: this is the one check of it.
func FirstOverlap(path string, others []string) (string, Overlap) {
	for _, o := range others {
		if how := OverlapOf(path, o); how != Apart {
			return o, how
		}
	}
	return "", Apart
}
