package platform

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/contracts"
)

// disk is the real contracts.Files (ADR 0050): the reads and the folder
// made here, the rest in the files of each system (trash_windows.go,
// copy_windows.go, rename_windows.go, watch_windows.go, shell_windows.go,
// icon_windows.go, newfile_windows.go; other.go elsewhere).
type disk struct{}

var _ contracts.Files = disk{}

// NewFiles returns the owner's files on the running system. The shell wraps
// it in the audit once (internal/audit) and hands only the wrapped one on.
func NewFiles() contracts.Files { return disk{} }

// listChunk is how many entries List reads between two looks at the
// context: a folder of many thousands stops soon after a quit.
const listChunk = 256

// List reads dir's entries with what the listing holds: no call per entry.
// An entry gone between the listing and its reading is left out. It reads
// the folder a chunk at a time and stops with ctx's error when ctx ends.
func (disk) List(ctx context.Context, dir string) ([]contracts.Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []contracts.Entry
	for {
		des, err := f.ReadDir(listChunk)
		out = appendEntries(out, dir, des)
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
}

// appendEntries adds the entries of one chunk of a listing to out, an
// entry gone since the listing left out.
func appendEntries(out []contracts.Entry, dir string, des []os.DirEntry) []contracts.Entry {
	for _, de := range des {
		info, err := de.Info()
		if err != nil {
			continue
		}
		out = append(out, entryOf(filepath.Join(dir, de.Name()), info))
	}
	return out
}

// Stat reads path itself, a link as a link.
func (disk) Stat(_ context.Context, path string) (contracts.Entry, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return contracts.Entry{}, err
	}
	return entryOf(path, info), nil
}

// Walk lists each folder below root, root's first, and goes into a folder
// right after visiting it. A link is visited, never followed.
func (d disk) Walk(ctx context.Context, root string, visit func(contracts.Entry) error) error {
	return WalkWith(ctx, root, d.List, visit)
}

// WalkWith walks root by list: the real disk's walk, exported for the fakes
// of platformtest, which walk the same way over their own listing.
func WalkWith(ctx context.Context, root string, list func(context.Context, string) ([]contracts.Entry, error),
	visit func(contracts.Entry) error,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	entries, err := list(ctx, root)
	if err != nil {
		return err
	}
	sortEntries(entries)
	for _, e := range entries {
		err := visit(e)
		if e.Dir && !e.Link && errors.Is(err, fs.SkipDir) {
			continue
		}
		if err != nil {
			return err
		}
		if e.Dir && !e.Link {
			if err := WalkWith(ctx, e.Path, list, visit); err != nil {
				return err
			}
		}
	}
	return nil
}

// Open opens path to read.
func (disk) Open(_ context.Context, path string) (contracts.ReadFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// HandOver does nothing on disk: the worker reads the file itself. The
// audit records it.
func (disk) HandOver(context.Context, string) {}

// MakeDir makes one folder; a taken name is ErrNameTaken.
func (disk) MakeDir(_ context.Context, path string) error {
	err := os.Mkdir(path, 0o755)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("make %s: %w", path, contracts.ErrNameTaken)
	}
	return err
}

// entryOf is the Entry of what a listing or Lstat read.
func entryOf(path string, info fs.FileInfo) contracts.Entry {
	link := info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0
	return contracts.Entry{
		Name:    info.Name(),
		Path:    path,
		Size:    info.Size(),
		Changed: info.ModTime(),
		Created: Created(info),
		Dir:     info.IsDir(),
		Link:    link,
		Target:  linkTarget(path, link),
		Hidden:  Hidden(info),
		// ReadOnly is the system's mark on the entry.
		ReadOnly: ReadOnly(info),
	}
}

// sortEntries puts entries in the order of their names, so a walk goes the
// same way every time.
func sortEntries(entries []contracts.Entry) {
	slices.SortFunc(entries, func(a, b contracts.Entry) int { return strings.Compare(a.Name, b.Name) })
}

// partName is a new name for a part of path, never used before:
// "<name>.<random>.part" beside it.
func partName(path string) (string, error) {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return path + "." + hex.EncodeToString(b[:]) + ".part", nil
}

// linkTarget is where the link at path points; empty for anything else.
func linkTarget(path string, link bool) string {
	if !link {
		return ""
	}
	t, err := os.Readlink(path)
	if err != nil {
		return ""
	}
	return t
}

// md5Of is the hex MD5 of what r reads.
func md5Of(r io.Reader) (string, error) {
	h := md5.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
