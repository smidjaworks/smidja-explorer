package app

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/exchange"
)

// The files an import did not match (ADR 0046 §5) are kept in the data
// folder, as an export of their own: its roots are the folders here, and
// it holds the tags, collections and batches its lines name. Look again
// imports it; the list and its text file are read from it.

// openRest starts the file of the lines not matched, when there are any.
func (k *Core) openRest(w *importWriter) error {
	if k.DataDir == "" || len(w.run.missed) == 0 {
		return nil
	}
	path := filepath.Join(k.DataDir, restName(time.Now()))
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w.restOut, w.rest = f, exchange.NewWriter(f)
	h := w.run.job.header
	h.Rest, h.ExportedAt = true, time.Now().UnixMilli()
	h.Counts = exchange.Counts{Files: len(w.run.missed)}
	h.Roots = nil
	for _, r := range w.run.job.header.Roots {
		if here, ok := w.run.job.here[r.ID]; ok {
			h.Roots = append(h.Roots, exchange.Root{ID: r.ID, Path: here, Library: r.Library})
		}
	}
	lines := []any{h}
	for _, t := range w.run.vocab.tags {
		lines = append(lines, t)
	}
	for _, col := range w.run.vocab.collections {
		lines = append(lines, col)
	}
	for _, b := range w.run.vocab.batches {
		lines = append(lines, b)
	}
	for _, line := range lines {
		if err := w.rest.Write(line); err != nil {
			return err
		}
	}
	return nil
}

// keepRest keeps a line not matched, with why.
func (w *importWriter) keepRest(line *exchange.File, why string) {
	if w.rest == nil || why == "" {
		return
	}
	line.Unmatched = why
	_ = w.rest.Write(line) // the writer keeps the first error, for closeRest
}

// closeRest finishes the file of the lines not matched, and keeps it as the
// last import's.
func (k *Core) closeRest(w *importWriter) {
	if w.rest == nil {
		return
	}
	err := w.rest.Flush()
	if cerr := w.restOut.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		log.Printf("import: the files not matched: %v", err)
		return
	}
	k.exch.mu.Lock()
	k.exch.unmatched = w.restOut.Name()
	k.exch.mu.Unlock()
}

// lastRest is the file of the lines the last import did not match: the one
// of this run, or the newest in the data folder.
func (k *Core) lastRest() string {
	k.exch.mu.Lock()
	path := k.exch.unmatched
	k.exch.mu.Unlock()
	if path != "" || k.DataDir == "" {
		return path
	}
	found, _ := filepath.Glob(filepath.Join(k.DataDir, "import-*-unmatched.jsonl"))
	if len(found) == 0 {
		return ""
	}
	return found[len(found)-1] // the names sort by their time
}

// errNoUnmatched says no import left files not matched.
func errNoUnmatched() error {
	return fail(api.APINotFound, api.ReasonNoUnmatched, "No import left files not found", nil)
}

// unmatched lists up to limit files of the last import's rest.
func (k *Core) unmatched(limit int) ([]api.UnmatchedFile, error) {
	path := k.lastRest()
	if path == "" {
		return []api.UnmatchedFile{}, nil
	}
	names := map[int]string{}
	out := []api.UnmatchedFile{}
	err := eachLine(path, func(line exchange.Line) error {
		if col := line.Collection; col != nil {
			names[col.ID] = col.Name + col.Builtin
		}
		if line.File == nil || (limit > 0 && len(out) >= limit) {
			return nil
		}
		out = append(out, unmatchedOf(line.File, names))
		return nil
	})
	return out, err
}

func unmatchedOf(f *exchange.File, names map[int]string) api.UnmatchedFile {
	u := api.UnmatchedFile{
		Path: f.Path, Size: f.Size, Reason: f.Unmatched, Tags: len(f.Tags), Note: f.Note != "", Collections: []string{},
	}
	if u.Reason == "" {
		u.Reason = api.UnmatchedNotFound
	}
	for _, p := range f.Collections {
		if name, ok := names[p[0]]; ok {
			u.Collections = append(u.Collections, name)
		}
	}
	return u
}

// lookAgain imports the last import's rest, each root in its folder here.
func (k *Core) lookAgain() error {
	path := k.lastRest()
	if path == "" {
		return errNoUnmatched()
	}
	f, h, _, err := openExport(path)
	if err != nil {
		return err
	}
	_ = f.Close()
	roots := make([]api.RootChoice, 0, len(h.Roots))
	for _, r := range h.Roots {
		roots = append(roots, api.RootChoice{ID: r.ID, Path: r.Path})
	}
	return k.startImport(path, roots)
}

// saveUnmatched writes the list of the files not matched as text, one a
// line: the path below its root, its size, why, and what it carried.
func (k *Core) saveUnmatched(path string) error {
	files, err := k.unmatched(0)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errNoUnmatched()
	}
	out, err := os.Create(path)
	if err != nil {
		return withDetail(api.APIFileSystem, api.ReasonExportUnwritten, "Could not write the list", err)
	}
	w := bufio.NewWriter(out)
	for _, f := range files {
		fmt.Fprintf(w, "%s\t%d\t%s\ttags=%d\tnote=%t\tcollections=%s\r\n",
			f.Path, f.Size, f.Reason, f.Tags, f.Note, strings.Join(f.Collections, ","))
	}
	err = errors.Join(w.Flush(), out.Close())
	if err != nil {
		return withDetail(api.APIFileSystem, api.ReasonExportUnwritten, "Could not write the list", err)
	}
	return nil
}
