package datafiles

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Rotated is a log kept in several files of one folder: Name is written
// to, and <stem>.1.jsonl up to Keep-1 are the ones before, the newest first.
type Rotated struct {
	Dir  string
	Name string // such as files.jsonl
	Keep int    // how many files there are at most, Name's included
}

// Path is the i-th file: Name for 0.
func (r Rotated) Path(i int) string {
	if i == 0 {
		return filepath.Join(r.Dir, r.Name)
	}
	ext := filepath.Ext(r.Name)
	return filepath.Join(r.Dir, fmt.Sprintf("%s.%d%s", strings.TrimSuffix(r.Name, ext), i, ext))
}

// Turn moves Name's file, closed by the caller, out of the way and each
// older one a number on, the oldest dropping off the end. Name's goes first,
// to the number past the last, so one that cannot be moved, as while another
// program holds it, is an error that has cost no older file.
func (r Rotated) Turn() error {
	if err := r.Settle(); err != nil {
		return err
	}
	if err := renamed(r.Path(0), r.Path(r.Keep)); err != nil {
		return err
	}
	_ = r.Settle() // a file held keeps its number; the next turn tries again
	return nil
}

// Settle ends a turn that was cut short: the file left at the number past
// the last becomes the newest of the older ones. They move on only up to the
// first free number, so a turn tried again drops none but the first did.
func (r Rotated) Settle() error {
	aside := r.Path(r.Keep)
	if _, err := os.Lstat(aside); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	free := 1
	for free < r.Keep-1 {
		if _, err := os.Lstat(r.Path(free)); errors.Is(err, fs.ErrNotExist) {
			break
		}
		free++
	}
	for i := free - 1; i >= 1; i-- {
		if err := renamed(r.Path(i), r.Path(i+1)); err != nil {
			return err
		}
	}
	return renamed(aside, r.Path(1))
}

// renamed renames a file over the one at to; one that is not there is fine.
func renamed(from, to string) error {
	if err := os.Rename(from, to); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
