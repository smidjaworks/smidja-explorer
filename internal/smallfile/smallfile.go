// Package smallfile is the one writer and reader of the data folder's small files
// (ADR 0050 §6): the app's JSON records, written whole through a temporary
// file beside them, never outside the data folder. Standard library and
// contracts only, so smidja and dbcopy can use it too.
package smallfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	c "reflib/internal/contracts"
)

// ErrOutside refuses a write to a path that is not inside the data folder.
var ErrOutside = errors.New("the path is not inside the data folder")

// Inside says whether path lies below dataDir; both are full paths.
func Inside(dataDir, path string) bool {
	if dataDir == "" || !filepath.IsAbs(dataDir) || !filepath.IsAbs(path) {
		return false
	}
	path = filepath.Clean(path)
	return c.Within(path, dataDir) && c.PathKey(path) != c.PathKey(c.CleanDirPath(dataDir))
}

// Write writes a file of the app's own in its data folder dataDir through
// a temporary one beside it, so a crash leaves the old file or the new
// one, never half of one. It refuses any path that is not inside dataDir:
// it never writes a file of the owner's.
func Write(dataDir, path string, data []byte) error {
	return write(dataDir, path, data, true)
}

// WriteUnsynced is Write without the flush to the disk: for a file written
// often whose loss to a power cut costs nothing (a marker that is read as
// none when it is not whole). A crash of the app alone still leaves the
// old file or the new one.
func WriteUnsynced(dataDir, path string, data []byte) error {
	return write(dataDir, path, data, false)
}

// write writes path through a temporary file beside it, flushed to the
// disk first when synced.
func write(dataDir, path string, data []byte, synced bool) error {
	if !Inside(dataDir, path) {
		return fmt.Errorf("write %s: %w", path, ErrOutside)
	}
	tmp := path + ".new"
	if err := writeFile(tmp, data, synced); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// writeFile writes data to path, and when synced flushes it to the disk
// before it returns: the rename after it is journalled, the bytes are not,
// and a power cut must not leave the new name over a file of zeros.
func writeFile(path string, data []byte, synced bool) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil && synced {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}

// Read reads a file of the app's own in its data folder dataDir; it
// refuses any path that is not inside dataDir, as Write does.
func Read(dataDir, path string) ([]byte, error) {
	if !Inside(dataDir, path) {
		return nil, fmt.Errorf("read %s: %w", path, ErrOutside)
	}
	return os.ReadFile(path)
}
