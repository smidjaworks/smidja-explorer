package app

import (
	"context"
	"path/filepath"

	"reflib/internal/api"
)

// The search with an outside image as the UI calls it (board 72). The
// work is Outside's, in outside.go, outsideread.go and outsidesave.go.

// OutsideService is the search with an image from outside the library.
type OutsideService struct{ core *Core }

var _ api.OutsideAPI = (*OutsideService)(nil)

func NewOutsideService(core *Core) *OutsideService { return &OutsideService{core: core} }

// held is the holder, or the error that there is none.
func (s *OutsideService) held() (*Outside, error) {
	if s.core.Outside == nil {
		return nil, errNotBuilt()
	}
	return s.core.Outside, nil
}

// OutsideReady says whether an image can be searched with, or why not.
func (s *OutsideService) OutsideReady() string {
	o, err := s.held()
	if err != nil {
		return api.ReasonNoEmbedder
	}
	return o.ready()
}

// PasteImage holds the picture on the clipboard.
func (s *OutsideService) PasteImage() (api.OutsideImage, error) {
	o, err := s.held()
	if err != nil {
		return api.OutsideImage{}, err
	}
	return withFiles(o.pasted())
}

// ChooseImage asks for an image with the system's dialog and holds it.
func (s *OutsideService) ChooseImage(title, filter string) (api.OutsideImage, error) {
	o, err := s.held()
	if err != nil {
		return api.OutsideImage{}, err
	}
	if reason := o.ready(); reason != "" {
		return api.OutsideImage{}, errEmbedderNotInUse()
	}
	path, err := s.core.ChooseFile(FileDialog{Title: title, Name: filter, Pattern: imagePattern}, dialogImage)
	if err != nil || path == "" {
		return withFiles(api.OutsideImage{}, err)
	}
	return withFiles(o.fromPaths(s.core.Browse(), []string{filepath.Clean(path)}, api.OutsideChosen))
}

// ReadOutside has the worker read the image held.
func (s *OutsideService) ReadOutside(id int64) (api.OutsideImage, error) {
	o, err := s.held()
	if err != nil {
		return api.OutsideImage{}, err
	}
	e, err := o.entry(id)
	if err != nil {
		return api.OutsideImage{}, err
	}
	if err := o.ensureRead(context.Background(), e); err != nil {
		return api.OutsideImage{}, err
	}
	return withFiles(e.snapshot(), nil)
}

// FindSimilarOutside is the files most like the image held.
func (s *OutsideService) FindSimilarOutside(ctx context.Context, q api.OutsideQuery) (api.SimilarResult, error) {
	o, err := s.held()
	if err != nil {
		return api.SimilarResult{}, err
	}
	return o.find(ctx, q)
}

// SaveOutside writes the image held into a folder the owner picks.
func (s *OutsideService) SaveOutside(id int64, title, name string) (api.OutsideSaved, error) {
	o, err := s.held()
	if err != nil {
		return api.OutsideSaved{}, err
	}
	return o.save(id, title, name)
}

// ForgetOutside lets the image go.
func (s *OutsideService) ForgetOutside(id int64) {
	if o, err := s.held(); err == nil {
		o.forget(id)
	}
}

// withFiles is an image whose list of files is never nil, for the UI.
func withFiles(img api.OutsideImage, err error) (api.OutsideImage, error) {
	if img.Files == nil {
		img.Files = []int64{}
	}
	return img, err
}

// snapshot is what the entry is now.
func (e *outsideEntry) snapshot() api.OutsideImage {
	e.read.Lock()
	defer e.read.Unlock()
	return e.img
}
