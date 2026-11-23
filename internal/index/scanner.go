// Package index keeps the library in step with the disk. This is the base:
// listing one folder on demand. The watcher, the walk behind an expanded
// view and batching come with phase 1a.
package index

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"reflib/internal/platform"

	c "reflib/internal/contracts"
)

// Scanner lists folders into a FileStore.
type Scanner struct {
	Store c.FileStore
	// ShowHidden lists hidden and system files too.
	ShowHidden bool
}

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
	dir, err := s.Store.EnsureDir(ctx, path)
	if err != nil {
		return c.Dir{}, err
	}
	files, subdirs, onDisk := s.sort(listing)
	for _, name := range subdirs {
		if _, err := s.Store.EnsureDir(ctx, filepath.Join(path, name)); err != nil {
			return c.Dir{}, err
		}
	}
	if err := s.markGoneDirs(ctx, dir.ID, onDisk); err != nil {
		return c.Dir{}, err
	}
	if err := ctx.Err(); err != nil {
		return c.Dir{}, err
	}
	if err := s.Store.UpsertScan(ctx, path, files); err != nil {
		return c.Dir{}, err
	}
	if err := s.markGone(ctx, dir.ID, files); err != nil {
		return c.Dir{}, err
	}
	return s.Store.Dir(ctx, dir.ID)
}

// sort splits a listing into the files to store and the names of the
// subfolders, leaving out hidden entries and anything that is neither.
// onDisk holds every subfolder that exists, hidden ones too, in lower case.
func (s *Scanner) sort(listing []os.DirEntry) (files []c.ScanEntry, subdirs []string, onDisk map[string]bool) {
	files = make([]c.ScanEntry, 0, len(listing))
	onDisk = map[string]bool{}
	for _, e := range listing {
		info, err := e.Info()
		if err != nil {
			continue // gone between the listing and the look
		}
		if info.IsDir() {
			onDisk[strings.ToLower(e.Name())] = true
		}
		switch {
		case !s.ShowHidden && platform.Hidden(info):
		case info.IsDir():
			subdirs = append(subdirs, e.Name())
		case info.Mode().IsRegular():
			files = append(files, c.ScanEntry{
				Name:       e.Name(),
				Kind:       KindOf(e.Name()),
				Size:       info.Size(),
				CreatedAt:  platform.Created(info),
				ModifiedAt: info.ModTime(),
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
	ids, err := s.Store.QueryIDs(ctx, c.Query{Dirs: []c.DirID{dir}})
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
