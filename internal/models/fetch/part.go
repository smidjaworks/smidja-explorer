package fetch

import (
	"errors"
	"io"
	"os"
)

// PartFile is a file of the models folder written under a temporary name
// beside the one it will have, renamed when whole: a download, a file from
// the runtime pack, the write probe (ADR 0047 §4). It is the app's own file,
// written outside the gateway (ADR 0050 §6); the owner's files are written
// through Files.CreateNew. A part that is abandoned is removed: the models
// made it.
type PartFile struct {
	path string // the name it gets when whole
	over bool   // a file that has the name is replaced
	f    *os.File
}

// PartSuffix ends a part's name: the file's name with it added.
const PartSuffix = ".part"

// errPartExists says a file has the name already: a part never replaces one.
var errPartExists = errors.New("a file has this name already")

// NewPart makes the temporary file for path. A file at path is errPartExists.
func NewPart(path string) (*PartFile, error) {
	if _, err := os.Lstat(path); err == nil {
		return nil, errPartExists
	}
	f, err := os.OpenFile(path+PartSuffix, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	return &PartFile{path: path, f: f}, nil
}

// NewPartOver is NewPart for a file the app wrote itself and that has gone
// bad: whole, the part takes the place of the file at path. The caller
// knows the file is the app's own.
func NewPartOver(path string) (*PartFile, error) {
	f, err := os.OpenFile(path+PartSuffix, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	return &PartFile{path: path, over: true, f: f}, nil
}

// PartSize is how many bytes a download of path has in its part, 0 when
// there is none.
func PartSize(path string) int64 {
	info, err := os.Stat(PartName(path))
	if err != nil {
		return 0
	}
	return info.Size()
}

// openPart opens the part of path to go on writing it, at its end: one a
// download left when it stopped, or a new one when there is none (ADR 0047
// §4). It returns how many bytes the part holds. A file at path is
// errPartExists.
func openPart(path string) (*PartFile, int64, error) {
	if _, err := os.Lstat(path); err == nil {
		return nil, 0, errPartExists
	}
	f, err := os.OpenFile(path+PartSuffix, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, 0, err
	}
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		_ = f.Close()
		return nil, 0, err
	}
	return &PartFile{path: path, f: f}, size, nil
}

// Close closes the part and keeps it, to be opened again by openPart.
func (p *PartFile) Close() error { return p.f.Close() }

// File is the temporary file, to write to.
func (p *PartFile) File() *os.File { return p.f }

// Finish closes the part and gives it its name; a file that took the name
// meanwhile is errPartExists, and the part is abandoned. A part made by
// NewPartOver replaces it.
func (p *PartFile) Finish() error {
	if err := p.f.Sync(); err != nil {
		p.Abandon()
		return err
	}
	if err := p.f.Close(); err != nil {
		p.Abandon()
		return err
	}
	if _, err := os.Lstat(p.path); err == nil && !p.over {
		p.Abandon()
		return errPartExists
	}
	if err := os.Rename(p.path+PartSuffix, p.path); err != nil {
		p.Abandon()
		return err
	}
	return nil
}

// Abandon closes and removes the part.
func (p *PartFile) Abandon() {
	_ = p.f.Close()
	_ = os.Remove(p.path + PartSuffix)
}
