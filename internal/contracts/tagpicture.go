package contracts

import (
	"errors"
	"time"
)

// TagPictureFrom says where the owner's picture of a tag was cut from.
type TagPictureFrom string

const (
	// TagPictureLibrary is a file the app has a row of, named by its ID.
	TagPictureLibrary TagPictureFrom = "library"
	// TagPictureDisk is a file anywhere on disk, named by its path: only
	// read, never added to the library.
	TagPictureDisk TagPictureFrom = "disk"
)

// Valid says whether the app knows the source.
func (f TagPictureFrom) Valid() bool { return f == TagPictureLibrary || f == TagPictureDisk }

// TagPicture is the picture the owner gave a tag (ADR 0078, boards 230 and
// 231): the app's own small copy of a square cut from a file, and where it
// was cut, to open the dialog on it again. The copy stands by itself: the
// file may be moved, away or gone.
type TagPicture struct {
	Tag  TagID
	From TagPictureFrom
	// File is the file cut, for TagPictureLibrary. It is kept when the row
	// is gone: then no file has the ID.
	File FileID
	// Path is the file cut, for TagPictureDisk.
	Path string
	// Box is the part cut, as fractions of the picture after its
	// orientation tag and before the owner's turn, as a face's box is.
	Box FaceBox
	// Turn is the owner's turn of the file when it was cut (ADR 0042): the
	// copy is turned.
	Turn int
	// Cut is the copy, a WebP at most TagPictureSide on a side; left out of
	// a list.
	Cut []byte
	// SetAt is when it was set, the version of the copy's address.
	SetAt time.Time
}

const (
	// TagPictureSide is the side of the copy, in pixels: 72 px on a screen
	// at three times the size, and some to spare.
	TagPictureSide = 256
	// MaxTagPicture is the most bytes of a copy; one takes about 15 KB.
	MaxTagPicture = 512 << 10
)

// ErrBadTagPicture is a picture of a tag without a source, a box in the
// picture or a copy, or with a copy past MaxTagPicture.
var ErrBadTagPicture = errors.New("a tag's picture names its file, a box in it and a small copy")

// Valid says whether the picture can be stored.
func (p TagPicture) Valid() bool {
	named := p.From == TagPictureLibrary && p.File > 0 && p.Path == "" ||
		p.From == TagPictureDisk && p.File == 0 && p.Path != ""
	return named && p.Box.Valid() && len(p.Cut) > 0 && len(p.Cut) <= MaxTagPicture
}
