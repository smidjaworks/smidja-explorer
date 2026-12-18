package linux

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"golang.org/x/sys/unix"
)

// renameNoReplace renames from to to, and never over a name that is taken:
// renameat2 with RENAME_NOREPLACE, or, where the file system has no such
// rename, a look before an ordinary one.
func renameNoReplace(from, to string) error {
	err := unix.Renameat2(unix.AT_FDCWD, from, unix.AT_FDCWD, to, unix.RENAME_NOREPLACE)
	if !errors.Is(err, unix.EINVAL) && !errors.Is(err, unix.ENOSYS) {
		return wrapRename(from, to, err)
	}
	if _, err := os.Lstat(to); err == nil {
		return wrapRename(from, to, fs.ErrExist)
	}
	return os.Rename(from, to)
}

// wrapRename names both paths in a rename's error.
func wrapRename(from, to string, err error) error {
	if err == nil {
		return nil
	}
	return &os.LinkError{Op: "rename", Old: from, New: to, Err: err}
}

// errNoFreeName is a trash where every name tried was taken.
var errNoFreeName = fmt.Errorf("no free name in the trash: %w", fs.ErrExist)
