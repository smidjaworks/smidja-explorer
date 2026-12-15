// Package previews keeps the pictures extensions made of the owner's files
// (file.preview; ADR 0056, 0072): for a file whose format the app does not
// read, the picture its thumbnail, its preview and the models are made
// from, or the tool's word that there is none. They are kept in the data
// folder's previews\<extension>\, one file a picture whose name says the
// whole of it, so the folder is the only record and an extension's go with
// its folder. Each library file has one picture at most of an extension;
// a new one takes the place of the last.
//
// Files:
//   - previews.go: Store, Open, Of, Put, Forget, Drop and Owners.
//   - name.go: a picture's file name, made and read.
package previews

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"reflib/internal/applog"
	"reflib/internal/datafiles"
	"reflib/internal/smallfile"

	c "reflib/internal/contracts"
)

var logger = applog.For("previews")

// None is why an extension has no picture of a file; "" when it has one.
type None string

const (
	// NoPreview: the file is of the format and holds no picture.
	NoPreview None = "none"
	// Unreadable: the file is not of the format, or is broken.
	Unreadable None = "unreadable"
)

// Picture is what an extension made of one state of a file.
type Picture struct {
	// Size and ModTime are the file's when it was asked: its state.
	Size, ModTime int64
	// Version is the version of the extension's previews that made it.
	Version int
	// Width and Height are the original's own size, 0 when not known.
	Width, Height int
	None          None
	// Path is the picture's file, a PNG or a JPEG; "" with None.
	Path string
}

// For says whether p was made of f as the library knows it now.
func (p Picture) For(f c.File) bool {
	return p.Size == f.Size && p.ModTime == f.ModifiedAt.UnixNano()
}

// Store is the pictures kept, read from the folder once. Safe for use by
// several goroutines. A nil Store keeps none.
type Store struct {
	dataDir string
	mu      sync.Mutex
	made    map[string]map[c.FileID]entry // by extension
}

// entry is a picture and the name of its file.
type entry struct {
	Picture
	name string
}

// Open reads the pictures kept in dataDir's previews folder. A write that
// did not finish is removed, and the older of two pictures of one file; a
// file the app does not name is left.
func Open(dataDir string) (*Store, error) {
	s := &Store{dataDir: dataDir, made: map[string]map[c.FileID]entry{}}
	dirs, err := os.ReadDir(s.dir(""))
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the previews: %w", err)
	}
	for _, d := range dirs {
		if d.IsDir() && datafiles.ExtensionID(d.Name()) {
			if err := s.read(d.Name()); err != nil {
				return nil, fmt.Errorf("read the previews of %s: %w", d.Name(), err)
			}
		}
	}
	return s, nil
}

// dir is an extension's folder, or the folder of them all for "".
func (s *Store) dir(extension string) string {
	return filepath.Join(s.dataDir, datafiles.PreviewsFolder, extension)
}

// read takes in the pictures of one extension's folder.
func (s *Store) read(extension string) error {
	files, err := os.ReadDir(s.dir(extension))
	if err != nil {
		return err
	}
	s.made[extension] = map[c.FileID]entry{}
	for _, f := range files {
		id, e, ok := parse(f.Name())
		if !ok {
			if datafiles.In(datafiles.PreviewsFolder, extension+"/"+f.Name()) == datafiles.Preview {
				s.remove(extension, f.Name()) // a write that did not finish
			}
			continue
		}
		if e.None == "" {
			e.Path = filepath.Join(s.dir(extension), e.name)
		}
		last, twice := s.made[extension][id]
		switch {
		case twice && newer(last, e):
			s.remove(extension, e.name)
			continue
		case twice:
			s.remove(extension, last.name)
		}
		s.made[extension][id] = e
	}
	return nil
}

// newer says whether a was made after b: of a later version, or of a later
// state of the file.
func newer(a, b entry) bool {
	if a.Version != b.Version {
		return a.Version > b.Version
	}
	return a.ModTime > b.ModTime
}

// Of is what extension made of the file, of whatever state of it; false
// when it was not asked yet.
func (s *Store) Of(extension string, file c.FileID) (Picture, bool) {
	if s == nil {
		return Picture{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.made[extension][file]
	return e.Picture, ok
}

// Put keeps what extension made of the file, data its picture's bytes (a
// PNG or a JPEG; none with p.None), in the place of what it had.
func (s *Store) Put(extension string, file c.FileID, p Picture, data []byte) error {
	if !datafiles.ExtensionID(extension) || file <= 0 || (len(data) == 0) == (p.None == "") {
		return fmt.Errorf("a preview of file %d by %q that cannot be kept", file, extension)
	}
	e := entry{Picture: p, name: nameOf(file, p, data)}
	e.Path = ""
	path := filepath.Join(s.dir(extension), e.name)
	if p.None == "" {
		e.Path = path
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(s.dir(extension), 0o755); err != nil {
		return fmt.Errorf("keep a preview: %w", err)
	}
	if err := smallfile.WriteUnsynced(s.dataDir, path, data); err != nil {
		return fmt.Errorf("keep a preview: %w", err)
	}
	if s.made[extension] == nil {
		s.made[extension] = map[c.FileID]entry{}
	}
	if last, ok := s.made[extension][file]; ok && last.name != e.name {
		s.remove(extension, last.name)
	}
	s.made[extension][file] = e
	return nil
}

// Files are the files extension was asked about, sorted.
func (s *Store) Files(extension string) []c.FileID {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Sorted(maps.Keys(s.made[extension]))
}

// Forget drops what extension made of the files: they left the library.
func (s *Store) Forget(extension string, files []c.FileID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range files {
		if e, ok := s.made[extension][id]; ok {
			s.remove(extension, e.name)
			delete(s.made[extension], id)
		}
	}
}

// Owners are the extensions with pictures kept, sorted.
func (s *Store) Owners() []string {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Sorted(maps.Keys(s.made))
}

// Drop removes every picture of extension, and its folder when nothing
// else is in it.
func (s *Store) Drop(extension string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range s.made[extension] {
		s.remove(extension, e.name)
	}
	delete(s.made, extension)
	_ = os.Remove(s.dir(extension)) // stays while it holds a file that is not the app's
}

// remove removes one file of an extension's folder. One that cannot be
// removed now (the worker reads it) is the older of two at the next start.
func (s *Store) remove(extension, name string) {
	path := filepath.Join(s.dir(extension), name)
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		logger.Warn("remove a preview", "path", strings.TrimPrefix(path, s.dataDir), "err", err)
	}
}
