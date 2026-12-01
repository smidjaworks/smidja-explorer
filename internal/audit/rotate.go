package audit

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// rotate closes FileName, moves every older file up a number, removes the
// one past Keep and opens a new FileName; the lock is held. The log's files
// are the app's own, under names it chose (ADR 0050 §5): this is the one
// place that removes one, named in .golangci.yml.
func (l *Log) rotate() error {
	if l.f != nil {
		_ = l.f.Sync()
		_ = l.f.Close()
		l.f = nil
	}
	oldest := filepath.Join(l.dir, nameOf(Keep-1))
	if err := os.Remove(oldest); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for i := Keep - 2; i >= 0; i-- {
		from := filepath.Join(l.dir, nameOf(i))
		err := os.Rename(from, filepath.Join(l.dir, nameOf(i+1)))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return l.open()
}
