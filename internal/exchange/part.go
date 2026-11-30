package exchange

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Part is a file the export writes under a temporary name beside the one it
// will have, renamed when whole (ADR 0046 §4). A part that is abandoned is
// removed: the export made it, and leaves nothing behind.
type Part struct {
	path string // the name it gets when whole
	f    *os.File
}

// ErrExists says a file has the name already: an export never replaces one.
var ErrExists = errors.New("a file has this name already")

// partSuffix ends the temporary names.
const partSuffix = ".part"

// NewPart makes the temporary file for path. A file at path is ErrExists.
func NewPart(path string) (*Part, error) {
	if _, err := os.Lstat(path); err == nil {
		return nil, ErrExists
	}
	f, err := os.OpenFile(path+partSuffix, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	return &Part{path: path, f: f}, nil
}

// OpenPart opens the part of path to go on writing it, at its end: one a
// download left when it stopped, or a new one when there is none (ADR 0047
// §4). It returns how many bytes the part holds. A file at path is
// ErrExists.
func OpenPart(path string) (*Part, int64, error) {
	if _, err := os.Lstat(path); err == nil {
		return nil, 0, ErrExists
	}
	f, err := os.OpenFile(path+partSuffix, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, 0, err
	}
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		_ = f.Close()
		return nil, 0, err
	}
	return &Part{path: path, f: f}, size, nil
}

// Close closes the part and keeps it, to be opened again by OpenPart.
func (p *Part) Close() error { return p.f.Close() }

// File is the temporary file, to write to.
func (p *Part) File() *os.File { return p.f }

// TempPart is a scratch file beside the part, for what is written before
// the header is known; it goes with Abandon.
func (p *Part) TempPart(name string) (*os.File, error) {
	return os.OpenFile(filepath.Join(filepath.Dir(p.path), name+partSuffix), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
}

// Finish closes the part and gives it its name; a file that took the name
// meanwhile is ErrExists, and the part is abandoned.
func (p *Part) Finish() error {
	if err := p.f.Sync(); err != nil {
		p.Abandon()
		return err
	}
	if err := p.f.Close(); err != nil {
		p.Abandon()
		return err
	}
	if _, err := os.Lstat(p.path); err == nil {
		p.Abandon()
		return ErrExists
	}
	if err := os.Rename(p.path+partSuffix, p.path); err != nil {
		p.Abandon()
		return err
	}
	return nil
}

// Abandon closes and removes the part.
func (p *Part) Abandon() {
	_ = p.f.Close()
	_ = os.Remove(p.path + partSuffix)
}

// DropScratch closes and removes a scratch file from TempPart.
func DropScratch(f *os.File) {
	_ = f.Close()
	_ = os.Remove(f.Name())
}

// CopyInto appends what a scratch file holds, from its start, to w.
func CopyInto(w io.Writer, f *os.File) error {
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	_, err := io.Copy(w, f)
	return err
}
