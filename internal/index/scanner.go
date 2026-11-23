// Package index keeps the library in step with the disk. This is the base:
// listing one folder on demand. The watcher, the walk behind an expanded
// view and batching come with phase 1a.
package index

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	c "reflib/internal/contracts"
	"reflib/internal/platform"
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
	path = filepath.Clean(path)
	listing, err := os.ReadDir(path)
	if err != nil {
		return c.Dir{}, err
	}
	dir, err := s.Store.EnsureDir(ctx, path)
	if err != nil {
		return c.Dir{}, err
	}

	entries := make([]c.ScanEntry, 0, len(listing))
	seen := make(map[string]bool, len(listing))
	for _, e := range listing {
		if err := ctx.Err(); err != nil {
			return c.Dir{}, err
		}
		info, err := e.Info()
		if err != nil {
			continue // gone between the listing and the look
		}
		if !s.ShowHidden && platform.Hidden(info) {
			continue
		}
		if info.IsDir() {
			if _, err := s.Store.EnsureDir(ctx, filepath.Join(path, e.Name())); err != nil {
				return c.Dir{}, err
			}
			continue
		}
		if !info.Mode().IsRegular() {
			continue
		}
		entries = append(entries, c.ScanEntry{
			Name:       e.Name(),
			Kind:       KindOf(e.Name()),
			Size:       info.Size(),
			CreatedAt:  platform.Created(info),
			ModifiedAt: info.ModTime(),
		})
		seen[strings.ToLower(e.Name())] = true
	}
	if err := s.Store.UpsertScan(ctx, path, entries); err != nil {
		return c.Dir{}, err
	}

	// Whatever the store still lists here that the disk no longer has.
	ids, err := s.Store.QueryIDs(ctx, c.Query{Dirs: []c.DirID{dir.ID}})
	if err != nil {
		return c.Dir{}, err
	}
	known, err := s.Store.Files(ctx, ids)
	if err != nil {
		return c.Dir{}, err
	}
	var gone []c.FileID
	for _, f := range known {
		if !seen[strings.ToLower(f.Name)] {
			gone = append(gone, f.ID)
		}
	}
	if len(gone) > 0 {
		if err := s.Store.MarkMissing(ctx, gone); err != nil {
			return c.Dir{}, err
		}
	}
	return s.Store.Dir(ctx, dir.ID)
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
