package anyos

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"

	"reflib/internal/contracts"
)

// The copy of the systems without their own, and of the fake. Windows
// copies with CopyFileEx (internal/platform/windows).

// copyChunk is how much is copied between two calls of progress.
const copyChunk = 1 << 20

// CopyChecked copies from to a path that must be free. A copy that fails
// or is stopped removes the part it wrote: a file this function made, never
// one that was there before. Exported for platformtest's Fake.
func CopyChecked(from, to string, progress func(done int64) bool) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	dst, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("copy %s to %s: %w", from, to, contracts.ErrNameTaken)
	}
	if err != nil {
		return err
	}
	err = copyChunks(dst, src, progress)
	if cerr := dst.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chtimes(to, info.ModTime(), info.ModTime())
	}
	if err != nil {
		_ = os.Remove(to) // the part this copy wrote
		return fmt.Errorf("copy %s to %s: %w", from, to, err)
	}
	return nil
}

// copyChunks copies in steps, asking progress after each whether to go on.
func copyChunks(dst io.Writer, src io.Reader, progress func(done int64) bool) error {
	var done int64
	for {
		n, err := io.CopyN(dst, src, copyChunk)
		done += n
		if progress != nil && !progress(done) {
			return contracts.ErrCancelled
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// RemoveEmpty removes a folder only when it holds nothing: the system's
// rmdir refuses any other. Exported for platformtest's Fake.
func RemoveEmpty(path string) error {
	err := syscall.Rmdir(path)
	if err == nil {
		return nil
	}
	if names, rerr := os.ReadDir(path); rerr == nil && len(names) > 0 {
		return fmt.Errorf("remove %s: %w", path, contracts.ErrNotEmpty)
	}
	return err
}
