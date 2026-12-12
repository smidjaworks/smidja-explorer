package outside

import (
	"context"
	"path/filepath"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The search with an outside image as the UI calls it (board 72). The
// work is Outside's, in outside.go, outsideread.go and outsidesave.go.

// OutsideService is the search with an image from outside the library.
type OutsideService struct{ o *Outside }

var _ api.OutsideAPI = (*OutsideService)(nil)

// NewOutsideService is the service over o; nil, without the holder, is
// a service that refuses.
func NewOutsideService(o *Outside) *OutsideService { return &OutsideService{o: o} }

// held is the holder, or the error that there is none.
func (s *OutsideService) held() (*Outside, error) {
	if s.o == nil {
		return nil, apierr.NotBuilt()
	}
	return s.o, nil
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
	return s.withFiles(o.pasted())
}

// ChooseImage asks for an image with the system's dialog and holds it.
func (s *OutsideService) ChooseImage(title, filter string) (api.OutsideImage, error) {
	o, err := s.held()
	if err != nil {
		return api.OutsideImage{}, err
	}
	if reason := o.ready(); reason != "" {
		return api.OutsideImage{}, apierr.EmbedderNotInUse()
	}
	path, err := o.ChooseFile(base.FileDialog{Title: title, Name: filter, Pattern: base.ImagePattern}, base.DialogImage)
	if err != nil || path == "" {
		return s.withFiles(api.OutsideImage{}, err)
	}
	return s.withFiles(o.fromPaths(o.Browse(), []string{filepath.Clean(path)}, api.OutsideChosen))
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
	return s.withFiles(e.snapshot(), nil)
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

// withFiles is an image for the UI: the library's files with it that are
// not hidden now, never nil.
func (s *OutsideService) withFiles(img api.OutsideImage, err error) (api.OutsideImage, error) {
	shown, failed := s.o.ShownFiles(context.Background(), conv.Typed[c.FileID](img.Files))
	if failed != nil {
		logger.Error("the files with an image from outside", "err", failed)
		shown = nil
	}
	img.Files = append([]int64{}, conv.Plain(shown)...)
	return img, err
}

// snapshot is what the entry is now.
func (e *outsideEntry) snapshot() api.OutsideImage {
	e.read.Lock()
	defer e.read.Unlock()
	return e.img
}
