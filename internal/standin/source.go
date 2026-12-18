package standin

import (
	"errors"
	"io"
)

// source is a file being read: every read is checked against its size
// first, so an offset or length from the file cannot reach past it or ask
// for more memory than limit allows.
type source struct {
	r    io.ReaderAt
	size int64
	// err is the first error of the file itself (not a bound a read was
	// refused by): an adapter that finds nothing returns it, so a file
	// that could not be read is not taken for one without a preview.
	err error
}

// readLimit is the most a structure read (an IFD, a box header, a value
// array) may take; previews are read through readPreview.
const readLimit = 1 << 20

// read returns n bytes at off, or nil when they are not all inside the
// file or n is above limit.
func (s *source) read(off, n, limit int64) []byte { return s.readRoom(off, n, limit, 0) }

// fill reads buf whole from off; a read error is kept as the source's.
func (s *source) fill(buf []byte, off int64) bool {
	got, err := s.r.ReadAt(buf, off)
	if got == len(buf) {
		return true
	}
	if err != nil && !errors.Is(err, io.EOF) && s.err == nil {
		s.err = err
	}
	return false
}

// readError is broken after err, a read inside the file that failed: an
// end of file is the file's being cut short, any other the file's own
// error, kept.
func (s *source) readError(err error) error {
	if !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) && s.err == nil {
		s.err = err
	}
	return s.broken()
}

// readRoom is read with room free bytes before what is read, for a header
// to grow into: the buffer is returned whole, what was read starts at
// room.
func (s *source) readRoom(off, n, limit int64, room int) []byte {
	if off < 0 || n < 0 || n > limit || off > s.size || n > s.size-off {
		return nil
	}
	buf := make([]byte, int64(room)+n)
	if s.fill(buf[room:], off) {
		return buf
	}
	return nil
}

// small reads a structure of n bytes at off.
func (s *source) small(off, n int64) []byte { return s.read(off, n, readLimit) }

// section is the part of the file from off of n bytes, when it is inside
// it.
func (s *source) section(off, n int64) (*io.SectionReader, bool) {
	if off < 0 || n <= 0 || off > s.size || n > s.size-off {
		return nil, false
	}
	return io.NewSectionReader(s.r, off, n), true
}

// failed is what an adapter that read the file's structure but found no
// picture in it returns: the file's read error when there was one,
// ErrNoPreview otherwise.
func (s *source) failed() error {
	if s.err != nil {
		return s.err
	}
	return ErrNoPreview
}

// broken is what an adapter returns for a file that is not of its format
// or is cut short before its structure ends: the file's read error when
// there was one, ErrMalformed otherwise.
func (s *source) broken() error {
	if s.err != nil {
		return s.err
	}
	return ErrMalformed
}
