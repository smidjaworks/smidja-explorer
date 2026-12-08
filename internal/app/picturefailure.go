package app

import (
	"context"
	"errors"
	"io"
	"io/fs"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// PictureFailure says why the viewer could not draw an image at full size
// (board 181), asked once when its picture fails: the file's state on disk
// first (gone, unreadable), then the worker's failure for its thumbnail
// (damaged, its format), then the format the window draws by itself, else
// unknown. It reads the file, a screen's read in the file log, and changes
// nothing.
func (s *LibraryService) PictureFailure(id int64) (string, error) {
	ctx := s.core.Browse()
	path, err := s.core.FilePath(ctx, id)
	if err != nil {
		return "", err
	}
	if why := s.onDisk(ctx, path); why != "" {
		return why, nil
	}
	rows, err := s.core.Rows(ctx, []c.FileID{c.FileID(id)})
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return api.PictureUnknown, nil
	}
	return pictureFailureOf(rows[0]), nil
}

// onDisk is gone when nothing is at path, unreadable when its first byte
// cannot be read, and empty when the file reads.
func (s *LibraryService) onDisk(ctx context.Context, path string) string {
	f, err := s.core.Files.Open(ctx, path)
	if errors.Is(err, fs.ErrNotExist) {
		return api.PictureGone
	}
	if err != nil {
		return api.PictureUnreadable
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Read(make([]byte, 1)); err != nil && !errors.Is(err, io.EOF) {
		return api.PictureUnreadable
	}
	return ""
}

// pictureFailureOf is why a file that reads still drew nothing: the
// worker's failure for its thumbnail, else the format when the window
// draws the file itself, else unknown.
func pictureFailureOf(r api.FileRow) string {
	switch r.ThumbFailed {
	case c.ErrDecodeFailed:
		return api.PictureDamaged
	case c.ErrUnsupported:
		return api.PictureFormat
	case c.ErrNotFound:
		return api.PictureGone
	case "":
		if !r.Previewed {
			return api.PictureFormat
		}
	}
	return api.PictureUnknown
}
