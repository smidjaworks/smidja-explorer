// Package index keeps the library in step with the disk: it lists one
// folder on demand, walks a library folder with everything below it,
// forgets the files gone from a folder outside every library (forget.go),
// carries the mark NSFW to a folder renamed outside the app (nsfw.go),
// tells the changes a listing saw (seen.go), and gathers what a watch
// reports (watch.go).
package index

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"

	"reflib/internal/conv"
	"reflib/internal/filegroups"
	"reflib/internal/formats"

	c "reflib/internal/contracts"
)

// listChunk is how many files of one folder ScanDir writes at a time, so a
// long listing can say how far it is and be stopped between two parts. A
// variable only so a test can make a long folder of a few dozen files.
var listChunk = 2000

// Store is what the listings are written to.
type Store interface {
	c.FileStore
	c.NsfwStore
}

// Scanner lists folders into a Store.
type Scanner struct {
	Store Store
	// Files is the owner's files the folders are read from (ADR 0050).
	Files c.Files
	// Listed is told, after each part of a ScanDir listing longer than
	// listChunk files, how many of its files are written so far. nil tells
	// no one. Set it before the first listing.
	Listed func(path string, files int)
	// Seen is told the changes a listing of a library folder found that
	// the app did not make (ADR 0050 §12): files that appeared, changed,
	// went or came back. nil tells no one. Set it before the first listing.
	Seen func(ctx context.Context, seen []c.Seen)

	// Marked is told when a listing gave a folder the mark NSFW another had
	// (nsfw.go). nil tells no one.
	Marked func()

	box        ruleBox                         // what is left out of the library; see SetRules
	groupers   atomic.Pointer[[]c.FileGrouper] // what finds the file groups; see SetGroupers
	showHidden atomic.Bool                     // walks go into hidden folders; see SetShowHidden
}

// SetGroupers sets what finds the file groups of the folders listed from
// now on (ADR 0083); none end the groups found before in a folder as it is
// listed.
func (s *Scanner) SetGroupers(groupers []c.FileGrouper) { s.groupers.Store(&groupers) }

// group finds the groups among a folder's files by their names.
func (s *Scanner) group(ctx context.Context, dir c.DirID, files []c.ScanEntry) error {
	groupers := s.groupers.Load()
	if groupers == nil {
		return nil
	}
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = f.Name
	}
	return s.Store.SetFoundGroups(ctx, dir, filegroups.Find(names, *groupers))
}

// SetShowHidden says whether walks go into hidden and system folders. The
// next listing follows it. Hidden files and folders get their rows, with
// the mark, either way: a query leaves them out unless it shows them.
func (s *Scanner) SetShowHidden(on bool) { s.showHidden.Store(on) }

// ShowsHidden reports whether walks go into hidden and system folders.
func (s *Scanner) ShowsHidden() bool { return s.showHidden.Load() }

// ScanDir reads one folder from disk and brings the store in step with it:
// new and changed files are written, files that are gone are marked missing
// (forgotten in a folder outside every library), and every subfolder gets
// a row so the tree can show it. It does not go
// into the subfolders.
func (s *Scanner) ScanDir(ctx context.Context, path string) (c.Dir, error) {
	l, err := s.scanDir(ctx, path)
	if err != nil {
		return c.Dir{}, err
	}
	return s.Store.Dir(ctx, l.dir)
}

// scanDir is ScanDir, saying what the listing found.
func (s *Scanner) scanDir(ctx context.Context, path string) (listed, error) {
	path = c.CleanDirPath(path)
	listing, err := s.Files.List(ctx, path)
	if err != nil {
		return listed{}, err
	}
	l, err := s.store(ctx, path, listing, s.Listed, nil)
	if err != nil {
		return listed{}, err
	}
	return l, s.dateOwn(ctx, path, l)
}

// dateOwn stores the modified time of a folder listed on its own, which no
// listing of the folder above it brings: a walk has seen it there.
func (s *Scanner) dateOwn(ctx context.Context, path string, l listed) error {
	e, err := s.Files.Stat(ctx, path)
	if err == nil && e.Dir && !e.Link { // else gone since, or a link, whose time is not the folder's
		return s.date(ctx, []c.Dir{{ID: l.dir, ModifiedAt: l.modified}}, []subfolder{{modified: e.Changed}})
	}
	return nil
}

// date stores the modified times of folders as they are on disk, of those
// the store has another for: a listing that finds none changed writes none.
// A time before 1970 is what a drive says that keeps none: it stays unknown.
func (s *Scanner) date(ctx context.Context, rows []c.Dir, disk []subfolder) error {
	times := map[c.DirID]time.Time{}
	for i, d := range rows {
		at := disk[i].modified
		if at.Unix() <= 0 {
			at = time.Time{}
		}
		if !d.ModifiedAt.Equal(at) {
			times[d.ID] = at
		}
	}
	if len(times) == 0 {
		return nil
	}
	return s.Store.SetDirsModified(ctx, times)
}

// listed is what storing one folder's listing found.
type listed struct {
	dir     c.DirID
	files   int
	added   int      // of those, the files the store did not list on disk before
	due     bool     // something changed that makes the folder due (dueAfter)
	subdirs []string // names of the subfolders a walk goes into

	modified time.Time // the folder's modified time the store had
}

// store brings the store in step with one folder's listing. tell, when not
// nil, is told how far the writing of the files is (see Scanner.Listed).
// skip, when not nil, names subfolders a walk does not go into.
func (s *Scanner) store(ctx context.Context, path string, listing []c.Entry, tell func(string, int), skip func(c.Dir) bool) (listed, error) {
	dir, err := s.Store.EnsureDir(ctx, path)
	if err != nil {
		return listed{}, err
	}
	files, subdirs, onDisk := sortListing(listing)
	if err := s.carryMark(ctx, dir, files); err != nil {
		return listed{}, err
	}
	walk, err := s.subfolders(ctx, dir, path, subdirs, skip, onDisk)
	if err != nil {
		return listed{}, err
	}
	if err := ctx.Err(); err != nil {
		return listed{}, err
	}
	state, err := s.Store.ScanState(ctx, dir.ID)
	if err != nil {
		return listed{}, err
	}
	known := onDiskOf(state)
	if err := s.upsert(ctx, path, files, tell); err != nil {
		return listed{}, err
	}
	goneDirs, forgotten, err := s.settleGone(ctx, dir, state, files, onDisk)
	if err != nil {
		return listed{}, err
	}
	if err := s.group(ctx, dir.ID, files); err != nil {
		return listed{}, err
	}
	seen := seenIn(dir.Path, state, files, goneDirs)
	s.tellSeen(ctx, dir, seen, forgotten)
	return listed{dir: dir.ID, files: len(files), added: countAdded(known, files), due: dueAfter(seen, goneDirs), subdirs: walk, modified: dir.ModifiedAt}, nil
}

// dueAfter says whether what a listing found changed makes its folder
// due for the work that follows a listing: anything changed but the
// metadata files beside the pictures (contracts.IsCompanionName), which
// the app writes itself and nothing reads again (review 2026-12-04, D29).
// A listing that found nothing changed keeps the folder due, as a watch
// that saw something the listing cannot tell apart.
func dueAfter(seen []c.Seen, goneDirs []c.Dir) bool {
	if len(seen) == 0 || len(goneDirs) > 0 {
		return true
	}
	return slices.ContainsFunc(seen, func(s c.Seen) bool { return !c.IsCompanionName(s.Path) })
}

// countAdded counts the files on disk that the store did not list on disk
// before the listing: new ones, and ones back from missing or deleted. A
// metadata file beside the pictures is not counted: it is no picture the
// library gained.
func countAdded(known []c.FileName, onDisk []c.ScanEntry) int {
	had := make(map[string]bool, len(known))
	for _, f := range known {
		had[c.NameKey(f.Name)] = true
	}
	n := 0
	for _, e := range onDisk {
		if !had[c.NameKey(e.Name)] && !c.IsCompanionName(e.Name) {
			n++
		}
	}
	return n
}

// settleGone deals with what the store knows in the folder that the disk
// no longer has: in a library folder, or an excluded folder inside one,
// it is marked missing (markGone); in a folder outside every library its
// files are forgotten (forget), but for those at or below a library
// folder, and returned as changes seen for the file log. state is the folder's rows
// before the listing was written. It returns the subfolders gone.
func (s *Scanner) settleGone(ctx context.Context, dir c.Dir, state []c.ScanKnown, files []c.ScanEntry, onDisk map[string]bool) ([]c.Dir, []c.Seen, error) {
	dirs, err := s.goneDirs(ctx, dir.ID, onDisk)
	if err != nil {
		return nil, nil, err
	}
	if dir.Library {
		return dirs, nil, s.markGone(ctx, dirs, goneFiles(onDiskOf(state), files))
	}
	roots, err := s.Store.LibraryDirs(ctx)
	if err != nil {
		return nil, nil, err
	}
	if underLibrary(dir.Path, roots) {
		return dirs, nil, s.markGone(ctx, dirs, goneFiles(onDiskOf(state), files))
	}
	forgotten, err := s.forget(ctx, dir.Path, roots, dirs, state, files)
	return dirs, forgotten, err
}

// markGone marks as missing, in one step, the subfolders and the files of
// a library folder that the disk no longer has: the rows one listing
// found gone went missing at the same time (ADR 0043).
func (s *Scanner) markGone(ctx context.Context, dirs []c.Dir, gone []c.FileID) error {
	if len(dirs) == 0 && len(gone) == 0 {
		return nil
	}
	return s.Store.MarkGone(ctx, dirIDs(dirs), gone)
}

// dirIDs are the folders' IDs.
func dirIDs(dirs []c.Dir) []c.DirID { return conv.Map(dirs, func(d c.Dir) c.DirID { return d.ID }) }

// upsert writes a folder's files: at once, or for a long listing that
// someone follows, in parts, telling them after each and stopping between
// two when ctx is done.
func (s *Scanner) upsert(ctx context.Context, path string, files []c.ScanEntry, tell func(string, int)) error {
	if tell == nil || len(files) <= listChunk {
		return s.Store.UpsertScan(ctx, path, files)
	}
	for from := 0; from < len(files); from += listChunk {
		if err := ctx.Err(); err != nil {
			return err
		}
		to := min(from+listChunk, len(files))
		if err := s.Store.UpsertScan(ctx, path, files[from:to]); err != nil {
			return err
		}
		tell(path, to)
	}
	return nil
}

// subfolder is one subfolder of a listing.
type subfolder struct {
	name     string
	hidden   bool // hidden or a system folder on disk
	modified time.Time
}

// subfolders gives every subfolder a row with its hidden mark and its
// modified time, all rows in one write. In a library folder it also marks
// why each one is left out, by
// the rules. It returns the subfolders a walk goes into: not a hidden one
// unless the scanner shows hidden folders, in a library folder not an
// excluded one, and not one that skip, when not nil, names.
func (s *Scanner) subfolders(ctx context.Context, dir c.Dir, path string, subs []subfolder, skip func(c.Dir) bool, onDisk map[string]bool) ([]string, error) {
	rules, shown := s.Rules(), s.ShowsHidden()
	paths := make([]string, len(subs))
	for i, sub := range subs {
		paths[i] = filepath.Join(path, sub.name)
	}
	rows, err := s.Store.EnsureDirs(ctx, paths)
	if err != nil {
		return nil, err
	}
	if err := s.date(ctx, rows, subs); err != nil {
		return nil, err
	}
	if err := s.carryToNew(ctx, dir, rows, onDisk); err != nil {
		return nil, err
	}
	walk := make([]string, 0, len(subs))
	for i, sub := range subs {
		full, d := paths[i], rows[i]
		if d.Hidden != sub.hidden {
			if err := s.Store.SetDirHidden(ctx, d.ID, sub.hidden); err != nil {
				return nil, err
			}
		}
		why := ""
		if dir.Library {
			if why, err = s.exclude(ctx, d, rules.Folder(ctx, s.Files, full)); err != nil {
				return nil, err
			}
		}
		if why == "" && (shown || !sub.hidden) && (skip == nil || !skip(d)) {
			walk = append(walk, sub.name)
		}
	}
	return walk, nil
}

// exclude gives a folder in a library folder the exclusion mark why, when it
// has another, and returns why.
func (s *Scanner) exclude(ctx context.Context, d c.Dir, why string) (string, error) {
	if why == d.Excluded {
		return why, nil
	}
	return why, s.Store.SetExcluded(ctx, d.ID, why)
}

// Progress is how far a walk has come.
type Progress struct {
	Folders int // listed
	Files   int // found in them
	Added   int // of those, the files the library did not list on disk before, not counting metadata files beside the pictures
	Skipped int // folders below the root that could not be read
}

// ErrRootUnreadable is returned by ScanTree when the folder it was asked to
// walk could not be listed. Nothing in the store was touched.
var ErrRootUnreadable = errors.New("the folder could not be read")

// ScanTree lists a folder and every folder below it, as ScanDir does for
// one. report, when not nil, is called after each folder. A folder below the
// root that cannot be read is counted and left as the store has it. A root
// that cannot be read ends the walk before anything is written, so a drive
// that is away does not mark its files as missing.
func (s *Scanner) ScanTree(ctx context.Context, root string, report func(Progress)) (Progress, error) {
	return s.walk(ctx, root, Walk{Report: report, whole: true})
}

// Walk is how WalkOut walks.
type Walk struct {
	// Skip names folders below the root the walk does not go into; they
	// keep their rows. nil skips none.
	Skip func(c.Dir) bool
	// Report is called after each folder, and while a long folder is
	// written, after each part of it. nil tells no one.
	Report func(Progress)

	whole bool // write each folder at once and report whole folders only (ScanTree)
}

// WalkOut walks a folder on demand, as ScanTree does, for the expanded view
// of a folder outside the library (ADR 0020). It leaves out the folders
// w.Skip names, and it reports while a long folder is written, so a folder
// of many files counts up and can be stopped between two parts. When ctx is
// done the walk ends; what it wrote so far stays.
func (s *Scanner) WalkOut(ctx context.Context, root string, w Walk) (Progress, error) {
	return s.walk(ctx, root, w)
}

// walk lists root and every folder below it that w does not skip.
func (s *Scanner) walk(ctx context.Context, root string, w Walk) (Progress, error) {
	var p Progress
	root = c.CleanDirPath(root)
	todo := []string{root}
	for len(todo) > 0 {
		path := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if err := ctx.Err(); err != nil {
			return p, err
		}
		listing, err := s.Files.List(ctx, path)
		if err != nil && path == root {
			return p, errors.Join(ErrRootUnreadable, err)
		}
		if err != nil {
			p.Skipped++
			continue
		}
		l, err := s.store(ctx, path, listing, w.partly(p), w.Skip)
		if err != nil {
			return p, err
		}
		p.Folders++
		p.Files += l.files
		p.Added += l.added
		for _, name := range l.subdirs {
			todo = append(todo, filepath.Join(path, name))
		}
		if w.Report != nil {
			w.Report(p)
		}
	}
	return p, nil
}

// partly is what store tells while a long folder is written: the progress
// so far with the files of that folder written until now. nil when no one
// is told, or when the walk follows whole folders only.
func (w Walk) partly(p Progress) func(string, int) {
	if w.Report == nil || w.whole {
		return nil
	}
	return func(_ string, files int) {
		w.Report(Progress{Folders: p.Folders, Files: p.Files + files, Skipped: p.Skipped})
	}
}

// sortListing splits a listing into the files to store and the subfolders,
// leaving out anything that is neither. Hidden and system entries are kept,
// with their mark. onDisk holds every subfolder in lower case.
func sortListing(listing []c.Entry) (files []c.ScanEntry, subdirs []subfolder, onDisk map[string]bool) {
	files = make([]c.ScanEntry, 0, len(listing))
	onDisk = map[string]bool{}
	for _, e := range listing {
		switch {
		case e.Dir:
			onDisk[c.NameKey(e.Name)] = true
			subdirs = append(subdirs, subfolder{name: e.Name, hidden: e.Hidden, modified: e.Changed})
		case !e.Link:
			files = append(files, c.ScanEntry{
				Name:       e.Name,
				Kind:       formats.App().KindOf(e.Name),
				Size:       e.Size,
				CreatedAt:  e.Created,
				ModifiedAt: e.Changed,
				Hidden:     e.Hidden,
			})
		}
	}
	return files, subdirs, onDisk
}

// goneDirs are the subfolders the store knows that the disk no longer has.
func (s *Scanner) goneDirs(ctx context.Context, dir c.DirID, onDisk map[string]bool) ([]c.Dir, error) {
	known, err := s.Store.ChildDirs(ctx, dir)
	if err != nil {
		return nil, err
	}
	var gone []c.Dir
	for _, d := range known {
		if !d.Missing && !onDisk[c.NameKey(d.Name)] {
			gone = append(gone, d)
		}
	}
	return gone, nil
}

// goneFiles are the files the store listed in the folder that the disk no
// longer has.
func goneFiles(known []c.FileName, onDisk []c.ScanEntry) []c.FileID {
	seen := make(map[string]bool, len(onDisk))
	for _, e := range onDisk {
		seen[c.NameKey(e.Name)] = true
	}
	var gone []c.FileID
	for _, f := range known {
		if !seen[c.NameKey(f.Name)] {
			gone = append(gone, f.ID)
		}
	}
	return gone
}
