package anyos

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
	"time"

	"reflib/internal/contracts"
)

// Disk is the part of the real contracts.Files (ADR 0050) that is the same
// on every system: the reads and the folder made. A system's own Files
// embeds it and adds the rest (in internal/platform/windows: trash, copy,
// rename, watch, shell, icon, newfile; internal/platform's fallback.go
// elsewhere, with internal/platform/linux's trash over it on Linux).
type Disk struct {
	// Marks reads what this system keeps of an entry; never nil.
	Marks Marks
}

// Marks is what a system keeps of a file beyond what every system does,
// read from what a listing already holds, so a listing costs no call per
// entry.
type Marks interface {
	// Created is when the file landed on this disk.
	Created(info fs.FileInfo) time.Time
	// Hidden reports whether a listing entry is hidden.
	Hidden(info fs.FileInfo) bool
	// ReadOnly reports whether a listing entry carries the system's
	// read-only mark.
	ReadOnly(info fs.FileInfo) bool
	// MarkHidden hides a file or folder. The tests use it to make what the
	// scans must leave out.
	MarkHidden(path string) error
}

// listChunk is how many entries List reads between two looks at the
// context: a folder of many thousands stops soon after a quit.
const listChunk = 256

// List reads dir's entries with what the listing holds: no call per entry.
// An entry gone between the listing and its reading is left out. It reads
// the folder a chunk at a time and stops with ctx's error when ctx ends.
func (d Disk) List(ctx context.Context, dir string) ([]contracts.Entry, error) {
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
		out = d.appendEntries(out, dir, des)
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
func (d Disk) appendEntries(out []contracts.Entry, dir string, des []os.DirEntry) []contracts.Entry {
	for _, de := range des {
		info, err := de.Info()
		if err != nil {
			continue
		}
		out = append(out, d.entryOf(filepath.Join(dir, de.Name()), info))
	}
	return out
}

// Stat reads path itself, a link as a link.
func (d Disk) Stat(_ context.Context, path string) (contracts.Entry, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return contracts.Entry{}, err
	}
	return d.entryOf(path, info), nil
}

// Walk lists each folder below root, root's first, and goes into a folder
// right after visiting it. A link is visited, never followed.
func (d Disk) Walk(ctx context.Context, root string, visit func(contracts.Entry) error) error {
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
func (Disk) Open(_ context.Context, path string) (contracts.ReadFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// HandOver does nothing on disk: the worker reads the file itself. The
// audit records it.
func (Disk) HandOver(context.Context, string) {}

// MakeDir makes one folder; a taken name is ErrNameTaken.
func (Disk) MakeDir(_ context.Context, path string) error {
	err := os.Mkdir(path, 0o755)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("make %s: %w", path, contracts.ErrNameTaken)
	}
	return err
}

// entryOf is the Entry of what a listing or Lstat read.
func (d Disk) entryOf(path string, info fs.FileInfo) contracts.Entry {
	link := info.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0
	return contracts.Entry{
		Name:    info.Name(),
		Path:    path,
		Size:    info.Size(),
		Changed: info.ModTime(),
		Created: d.Marks.Created(info),
		Dir:     info.IsDir(),
		Link:    link,
		Target:  linkTarget(path, link),
		Hidden:  d.Marks.Hidden(info),
		// ReadOnly is the system's mark on the entry.
		ReadOnly: d.Marks.ReadOnly(info),
	}
}

// sortEntries puts entries in the order of their names, so a walk goes the
// same way every time.
func sortEntries(entries []contracts.Entry) {
	slices.SortFunc(entries, func(a, b contracts.Entry) int { return strings.Compare(a.Name, b.Name) })
}

// PartName is a new name for a part of path, never used before:
// "<name>.<random>.part" beside it.
func PartName(path string) (string, error) {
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

// MD5Of is the hex MD5 of what r reads.
func MD5Of(r io.Reader) (string, error) {
	h := md5.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
