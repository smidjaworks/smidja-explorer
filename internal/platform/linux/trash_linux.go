package linux

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"

	"reflib/internal/contracts"
)

// numberedTries is how many names "a.jpg", "a.2.jpg" … are tried in a
// trash before a random tag; randomTries how many random ones then.
const (
	numberedTries = 20
	randomTries   = 20
)

// planned is a file checked and given its trash.
type planned struct {
	path string // where it is, every link on the way followed
	dev  uint64
	dir  trashDir
}

// trash checks every path and finds each its trash before it moves any:
// if one cannot go, none does. A file goes only to a trash on its own
// device; with none to be used there it stays, ErrNoRecycleBin, never
// copied elsewhere and never deleted (ADR 0033).
func (b bin) trash(ctx context.Context, paths []string) error {
	real, err := checkFiles(paths)
	if err != nil {
		return err
	}
	plan := make([]planned, len(real))
	for i, p := range real {
		if plan[i], err = b.planFor(p); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, p := range plan {
		if err := b.send(p); err != nil {
			return fmt.Errorf("%s: %w", p.path, errors.Join(contracts.ErrNotRecycled, err))
		}
	}
	return nil
}

// checkFiles is every path made absolute with its links followed, each
// checked to be a file; nothing is made or moved yet.
func checkFiles(paths []string) ([]string, error) {
	out := make([]string, len(paths))
	for i, p := range paths {
		abs, err := filepath.Abs(p)
		if err != nil {
			return nil, err
		}
		info, err := os.Lstat(abs)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%s: %w", abs, contracts.ErrNotAFile)
		}
		if out[i], err = realPath(abs); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// planFor finds the trash of a file: the home trash when the file is on
// its device, else the trash of the file's mount.
func (b bin) planFor(path string) (planned, error) {
	dev, err := b.vols.device(path)
	if err != nil {
		return planned{}, err
	}
	if dir, ok := b.homeFor(dev); ok {
		return planned{path: path, dev: dev, dir: dir}, nil
	}
	if dir, ok := b.topFor(path, dev); ok {
		return planned{path: path, dev: dev, dir: dir}, nil
	}
	return planned{}, contracts.ErrNoRecycleBin
}

// send moves one file into its trash. The home trash can be on the file's
// device yet not on its mount (a bind mount), which the rename tells
// (EXDEV): the mount's own trash is then tried.
func (b bin) send(p planned) error {
	err := b.sendTo(p.path, p.dir)
	if !errors.Is(err, syscall.EXDEV) || p.dir.top != "" {
		return err
	}
	if dir, ok := b.topFor(p.path, p.dev); ok {
		return b.sendTo(p.path, dir)
	}
	return err
}

// sendTo writes the file's .trashinfo under a free name first, then moves
// the file to the same name in files. When the move fails the .trashinfo is
// dropped; a name taken in files (an entry left without its .trashinfo) is
// passed over for the next.
func (b bin) sendTo(path string, dir trashDir) error {
	info := trashInfo{Path: dir.pathOf(path), Deleted: b.now()}
	for try := 1; try <= numberedTries+randomTries; try++ {
		name := trashName(filepath.Base(path), tagFor(try))
		err := writeInfo(dir.infoPath(name), info)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}
		err = b.move(path, dir.filePath(name))
		if err == nil {
			return nil
		}
		dropInfo(dir.infoPath(name))
		if !errors.Is(err, fs.ErrExist) {
			return err
		}
	}
	return errNoFreeName
}

// tagFor is the try-th tag: none, then numbers, then random ones, so a
// trash holding many files of one name is not searched name by name.
func tagFor(try int) string {
	if try <= 1 {
		return ""
	}
	if try <= numberedTries {
		return strconv.Itoa(try)
	}
	var b [4]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
