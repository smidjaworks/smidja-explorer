// Package index keeps the library in step with the disk: it lists one
// folder on demand, walks a library folder with everything below it, and
// gathers what a watch reports (watch.go).
package index

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"reflib/internal/platform"

	c "reflib/internal/contracts"
)

// listChunk is how many files of one folder ScanDir writes at a time, so a
// long listing can say how far it is and be stopped between two parts.
const listChunk = 2000

// Scanner lists folders into a FileStore.
type Scanner struct {
	Store c.FileStore
	// Listed is told, after each part of a ScanDir listing longer than
	// listChunk files, how many of its files are written so far. nil tells
	// no one. Set it before the first listing.
	Listed func(path string, files int)

	box        ruleBox     // what is left out of the library; see SetRules
	showHidden atomic.Bool // walks go into hidden folders; see SetShowHidden
}

// SetShowHidden says whether walks go into hidden and system folders. The
// next listing follows it. Hidden files and folders get their rows, with
// the mark, either way: a query leaves them out unless it shows them.
func (s *Scanner) SetShowHidden(on bool) { s.showHidden.Store(on) }

// ShowsHidden reports whether walks go into hidden and system folders.
func (s *Scanner) ShowsHidden() bool { return s.showHidden.Load() }

// ScanDir reads one folder from disk and brings the store in step with it:
// new and changed files are written, files that are gone are marked missing,
// and every subfolder gets a row so the tree can show it. It does not go
// into the subfolders.
func (s *Scanner) ScanDir(ctx context.Context, path string) (c.Dir, error) {
	path = c.CleanDirPath(path)
	listing, err := os.ReadDir(path)
	if err != nil {
		return c.Dir{}, err
	}
	l, err := s.store(ctx, path, listing, s.Listed)
	if err != nil {
		return c.Dir{}, err
	}
	return s.Store.Dir(ctx, l.dir)
}

// listed is what storing one folder's listing found.
type listed struct {
	dir     c.DirID
	files   int
	subdirs []string // names of the subfolders a walk goes into
}

// store brings the store in step with one folder's listing. tell, when not
// nil, is told how far the writing of the files is (see Scanner.Listed).
func (s *Scanner) store(ctx context.Context, path string, listing []os.DirEntry, tell func(string, int)) (listed, error) {
	dir, err := s.Store.EnsureDir(ctx, path)
	if err != nil {
		return listed{}, err
	}
	files, subdirs, onDisk := sortListing(listing)
	walk, err := s.subfolders(ctx, dir, path, subdirs)
	if err != nil {
		return listed{}, err
	}
	if err := s.markGoneDirs(ctx, dir.ID, onDisk); err != nil {
		return listed{}, err
	}
	if err := ctx.Err(); err != nil {
		return listed{}, err
	}
	if err := s.upsert(ctx, path, files, tell); err != nil {
		return listed{}, err
	}
	if err := s.markGone(ctx, dir.ID, files); err != nil {
		return listed{}, err
	}
	return listed{dir: dir.ID, files: len(files), subdirs: walk}, nil
}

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
	name   string
	hidden bool // hidden or a system folder on disk
}

// subfolders gives every subfolder a row with its hidden mark. In a library
// folder it also marks why each one is left out, by the rules. It returns
// the subfolders a walk goes into: not a hidden one unless the scanner shows
// hidden folders, and in a library folder not an excluded one.
func (s *Scanner) subfolders(ctx context.Context, dir c.Dir, path string, subs []subfolder) ([]string, error) {
	rules, shown := s.Rules(), s.ShowsHidden()
	walk := make([]string, 0, len(subs))
	for _, sub := range subs {
		full := filepath.Join(path, sub.name)
		d, err := s.Store.EnsureDir(ctx, full)
		if err != nil {
			return nil, err
		}
		if d.Hidden != sub.hidden {
			if err := s.Store.SetDirHidden(ctx, d.ID, sub.hidden); err != nil {
				return nil, err
			}
		}
		why := ""
		if dir.Library {
			if why, err = s.exclude(ctx, d, rules.Folder(full)); err != nil {
				return nil, err
			}
		}
		if why == "" && (shown || !sub.hidden) {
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
	var p Progress
	root = c.CleanDirPath(root)
	todo := []string{root}
	for len(todo) > 0 {
		path := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if err := ctx.Err(); err != nil {
			return p, err
		}
		listing, err := os.ReadDir(path)
		if err != nil && path == root {
			return p, errors.Join(ErrRootUnreadable, err)
		}
		if err != nil {
			p.Skipped++
			continue
		}
		l, err := s.store(ctx, path, listing, nil)
		if err != nil {
			return p, err
		}
		p.Folders++
		p.Files += l.files
		for _, name := range l.subdirs {
			todo = append(todo, filepath.Join(path, name))
		}
		if report != nil {
			report(p)
		}
	}
	return p, nil
}

// sortListing splits a listing into the files to store and the subfolders,
// leaving out anything that is neither. Hidden and system entries are kept,
// with their mark. onDisk holds every subfolder in lower case.
func sortListing(listing []os.DirEntry) (files []c.ScanEntry, subdirs []subfolder, onDisk map[string]bool) {
	files = make([]c.ScanEntry, 0, len(listing))
	onDisk = map[string]bool{}
	for _, e := range listing {
		info, err := e.Info()
		if err != nil {
			continue // gone between the listing and the look
		}
		switch {
		case info.IsDir():
			onDisk[strings.ToLower(e.Name())] = true
			subdirs = append(subdirs, subfolder{name: e.Name(), hidden: platform.Hidden(info)})
		case info.Mode().IsRegular():
			files = append(files, c.ScanEntry{
				Name:       e.Name(),
				Kind:       KindOf(e.Name()),
				Size:       info.Size(),
				CreatedAt:  platform.Created(info),
				ModifiedAt: info.ModTime(),
				Hidden:     platform.Hidden(info),
			})
		}
	}
	return files, subdirs, onDisk
}

// markGoneDirs marks as missing the subfolders the store knows that the disk
// no longer has.
func (s *Scanner) markGoneDirs(ctx context.Context, dir c.DirID, onDisk map[string]bool) error {
	known, err := s.Store.ChildDirs(ctx, dir)
	if err != nil {
		return err
	}
	var gone []c.DirID
	for _, d := range known {
		if !d.Missing && !onDisk[strings.ToLower(d.Name)] {
			gone = append(gone, d.ID)
		}
	}
	if len(gone) == 0 {
		return nil
	}
	return s.Store.MarkDirsMissing(ctx, gone)
}

// markGone marks as missing whatever the store lists in the folder that the
// disk no longer has.
func (s *Scanner) markGone(ctx context.Context, dir c.DirID, onDisk []c.ScanEntry) error {
	seen := make(map[string]bool, len(onDisk))
	for _, e := range onDisk {
		seen[strings.ToLower(e.Name)] = true
	}
	ids, err := s.Store.QueryIDs(ctx, c.Query{Dirs: []c.DirID{dir}, ShowHidden: true})
	if err != nil {
		return err
	}
	known, err := s.Store.Files(ctx, ids)
	if err != nil {
		return err
	}
	var gone []c.FileID
	for _, f := range known {
		if !seen[strings.ToLower(f.Name)] {
			gone = append(gone, f.ID)
		}
	}
	if len(gone) == 0 {
		return nil
	}
	return s.Store.MarkMissing(ctx, gone)
}

var kinds = map[string]c.MediaKind{}

func init() {
	for kind, exts := range map[c.MediaKind]string{
		c.KindImage:    "jpg jpeg jpe jfif png gif webp bmp avif heic heif tif tiff jxl svg ico psd tga dds exr hdr raw cr2 cr3 nef arw dng orf rw2",
		c.KindVideo:    "mp4 m4v mkv webm mov avi wmv flv mpg mpeg ts",
		c.KindDocument: "pdf epub djvu doc docx odt rtf xls xlsx ppt pptx",
		c.KindText:     "txt md json yaml yml xml csv log ini toml html htm",
	} {
		for _, ext := range strings.Fields(exts) {
			kinds["."+ext] = kind
		}
	}
}

// KindOf sorts a file by its extension. The worker corrects this later from
// the content of the files it reads.
func KindOf(name string) c.MediaKind {
	if k, ok := kinds[strings.ToLower(filepath.Ext(name))]; ok {
		return k
	}
	return c.KindOther
}
