package exchanges

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
	"reflib/internal/datafiles"
	"reflib/internal/exchange"
)

// The files an import did not match (ADR 0046 §5) are kept in the data
// folder, as an export of their own: its roots are the folders here, and
// it holds the tags, collections and batches its lines name. Look again
// imports it; the list and its text file are read from it.

// openRest starts the file of the lines not matched, when there are any.
func (k *Exchanges) openRest(w *importWriter) error {
	if k.DataDir == "" || len(w.run.missed) == 0 {
		return nil
	}
	f, err := createRest(k.DataDir, time.Now())
	if err != nil {
		return err
	}
	w.restOut, w.rest = f, exchange.NewWriter(f)
	for _, line := range w.restHead() {
		if err := w.rest.Write(line); err != nil {
			return err
		}
	}
	return nil
}

// restTries is how many names createRest tries for the imports of one
// second.
const restTries = 100

// createRest creates a new file of the rest in the data folder, never
// opening one that is there: a name taken, by an import of the same second
// or by a file of anyone's, gets a number after its time.
func createRest(dataDir string, at time.Time) (*os.File, error) {
	name := RestName(at)
	for i := 2; ; i++ {
		f, err := os.OpenFile(filepath.Join(dataDir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if !errors.Is(err, fs.ErrExist) || i > restTries {
			return f, err
		}
		name = strings.Replace(RestName(at), "-unmatched", fmt.Sprintf("-%d-unmatched", i), 1)
	}
}

// restHeader is the header of the file of the rest: the import's, marked
// as a rest, with the roots found here at their paths here.
func (w *importWriter) restHeader() exchange.Header {
	h := w.run.job.header
	h.Rest, h.ExportedAt = true, time.Now().UnixMilli()
	h.Counts = exchange.Counts{Files: len(w.run.missed)}
	h.Roots = nil
	for _, r := range w.run.job.header.Roots {
		if here, ok := w.run.job.here[r.ID]; ok {
			h.Roots = append(h.Roots, exchange.Root{ID: r.ID, Path: here, Library: r.Library})
		}
	}
	return h
}

// restHead is the lines the file of the rest opens with: its header, then
// the import's tags, collections, batches and marked folders.
func (w *importWriter) restHead() []any {
	lines := []any{w.restHeader()}
	for _, t := range w.run.vocab.tags {
		lines = append(lines, t)
	}
	for _, col := range w.run.vocab.collections {
		lines = append(lines, col)
	}
	for _, b := range w.run.vocab.batches {
		lines = append(lines, b)
	}
	return append(lines, w.restNsfw()...)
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
func (k *Exchanges) closeRest(w *importWriter) {
	if w.rest == nil {
		return
	}
	err := w.rest.Flush()
	if cerr := w.restOut.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		logger.Error("write the files not matched", "err", err)
		return
	}
	k.restFile.Set(w.restOut.Name())
	k.noteRest(true)
}

// keyRestDone is the setting that says the last import matched every file:
// the files of a rest in the data folder are of imports before it.
const keyRestDone = "importRestDone"

// settleRest is the end of an import that was not stopped: one that
// matched every file leaves nothing to look for again.
func (k *Exchanges) settleRest(_ context.Context, w *importWriter) error {
	if len(w.run.missed) == 0 {
		k.restFile.Set("")
		k.noteRest(false)
	}
	return nil
}

// noteRest keeps, for the runs of the app after this one, whether the last
// import left files not matched.
func (k *Exchanges) noteRest(left bool) {
	if err := setting.Write(context.Background(), k.Lib, keyRestDone, !left); err != nil {
		logger.Error("not kept whether the import left files not matched", "err", err)
	}
}

// lastRest is the file of the lines the last import did not match: the one
// of this run, or the newest in the data folder; "" when it matched all.
func (k *Exchanges) lastRest() string {
	path := k.restFile.Get()
	if path != "" || k.DataDir == "" {
		return path
	}
	if done, err := setting.Read[bool](context.Background(), k.Lib, keyRestDone); err == nil && done {
		return ""
	}
	found, _ := filepath.Glob(filepath.Join(k.DataDir, datafiles.UnmatchedPattern))
	if len(found) == 0 {
		return ""
	}
	return slices.MaxFunc(found, byRestOrder)
}

// byRestOrder compares two files of a rest by when they were made: by the
// time in their names, then by the number createRest gave those of one
// second, where none is the first.
func byRestOrder(a, b string) int {
	ta, na := restOrder(filepath.Base(a))
	tb, nb := restOrder(filepath.Base(b))
	return cmp.Or(cmp.Compare(ta, tb), cmp.Compare(na, nb))
}

// restOrder is the time in the name of a file of a rest, and its number.
func restOrder(name string) (stamp string, number int) {
	name = strings.TrimSuffix(name, "-unmatched.jsonl")
	at := min(len("import-20060102-150405"), len(name))
	number, _ = strconv.Atoi(strings.TrimPrefix(name[at:], "-"))
	return name[:at], number
}

// errNoUnmatched says no import left files not matched.
func errNoUnmatched() error {
	return apierr.New(api.APINotFound, api.ReasonNoUnmatched, "No import left files not found", nil)
}

// unmatched lists up to limit files of the last import's rest, without
// those hidden now.
func (k *Exchanges) unmatched(limit int) ([]api.UnmatchedFile, error) {
	path := k.lastRest()
	if path == "" {
		return []api.UnmatchedFile{}, nil
	}
	f, h, _, err := k.openExport(k.Browse(), path)
	if err != nil {
		return nil, err
	}
	_ = f.Close()
	names, marks := map[int]string{}, marksOf(h)
	out, at := []api.UnmatchedFile{}, []string{}
	err = k.eachLine(k.Browse(), path, func(line exchange.Line) error {
		marks.keep(line)
		if col := line.Collection; col != nil {
			names[col.ID] = col.Name + col.Builtin
		}
		if line.File == nil || k.HidesNsfw() && marks.hides(line.File) {
			return nil
		}
		out, at = append(out, unmatchedOf(line.File, names)), append(at, marks.path(line.File))
		return nil
	})
	out = k.shownUnmatched(k.Browse(), out, at)
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, err
}

func unmatchedOf(f *exchange.File, names map[int]string) api.UnmatchedFile {
	u := api.UnmatchedFile{
		Path: f.Path, Size: f.Size, Reason: f.Unmatched, Tags: len(f.Tags), Note: f.Note != "",
		Description: ownWords(f.Description).Text != "", Collections: []string{},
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
func (k *Exchanges) lookAgain() error {
	path := k.lastRest()
	if path == "" {
		return errNoUnmatched()
	}
	f, h, _, err := k.openExport(k.Browse(), path)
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

// openDataFile opens a file of the app's own in the data folder to read.
func openDataFile(path string) (io.ReadCloser, error) { return os.Open(path) }
