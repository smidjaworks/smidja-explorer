package linux

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/platform/anyos"
)

// System is Linux: base, the answers of a system without its own, with what
// Linux has of its own put over them. So far that is the recycle bin of the
// owner's files; nothing is read or made until a call needs it.
func System(base anyos.System) anyos.System {
	base.Files = files{Files: base.Files, bin: hostBin()}
	base.NamesFoldCase = false // a.jpg and A.jpg are two files (ADR 0011)
	return base
}

// files is the base's Files with the freedesktop.org trash.
type files struct {
	contracts.Files
	bin bin
}

// Trash moves files to their trash, and only there (ADR 0033).
func (f files) Trash(ctx context.Context, paths []string) error { return f.bin.trash(ctx, paths) }

// Restore puts back the newest entry for path deleted at after or later.
func (f files) Restore(ctx context.Context, path string, after time.Time) error {
	return f.bin.restore(ctx, path, after)
}

// RestoreAll puts back many files, each trash read once.
func (f files) RestoreAll(ctx context.Context, items []contracts.Binned) []error {
	return f.bin.restoreAll(ctx, items)
}

// bin is the trashes of this user: the home trash and those of the mounts.
type bin struct {
	// home is the home trash's folder.
	home func() (string, error)
	uid  int
	vols volumes
	// move renames, never over a name that is taken (fs.ErrExist).
	move func(from, to string) error
	now  func() time.Time
}

// volumes is where a path lies: its device and the mount it is under.
type volumes interface {
	// device is the device of path, or of its nearest folder that exists.
	device(path string) (uint64, error)
	// top is the folder the mount holding path is mounted at.
	top(path string) (string, error)
}

// hostBin is the trashes of the user running the app.
func hostBin() bin {
	return bin{home: homeTrash, uid: os.Getuid(), vols: mounts{}, move: renameNoReplace, now: time.Now}
}

// homeTrash is $XDG_DATA_HOME/Trash, or ~/.local/share/Trash.
func homeTrash() (string, error) {
	if base := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(base) {
		return filepath.Join(base, "Trash"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "Trash"), nil
}
