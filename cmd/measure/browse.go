package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/thumbs/sqlitethumbs"

	c "reflib/internal/contracts"
)

// repeats is how often each browsing step is timed.
const repeats = 10

// sortKeys are the keys of an order (ADR 0035).
var sortKeys = []string{"created", "modified", "name", "size", "kind", "ext"}

// browse times what the owner does once the thumbnails are stored.
func (m *measurer) browse(ctx context.Context) error {
	for _, dir := range []c.DirID{m.largest, m.typical} {
		if err := m.openFolder(ctx, dir); err != nil {
			return err
		}
	}
	if err := m.sorts(ctx, m.largest, false); err != nil {
		return err
	}
	if err := m.sorts(ctx, c.DirID(m.root), true); err != nil {
		return err
	}
	return m.newest(ctx)
}

// openFolder times opening a folder whose rows are stored, to its first
// screen of rows: the folder listed again, its IDs and the rows.
func (m *measurer) openFolder(ctx context.Context, dir c.DirID) error {
	took := make([]time.Duration, 0, repeats)
	for range repeats {
		start := time.Now()
		if _, err := m.screenOf(ctx, dir, 100, false); err != nil {
			return err
		}
		took = append(took, time.Since(start))
	}
	t := summarise(took)
	m.rep.within(fmt.Sprintf("Opening a stored folder of %d images", m.byDir[dir]), "100 ms to first rows",
		t.P95.Seconds(), 0.1, t.String(), "NavService.OpenDir, LibraryService.Query and the rows of the first 100")
	return nil
}

// sorts times the ordered ID list of a folder, or of the library with
// everything below it, by each key.
func (m *measurer) sorts(ctx context.Context, dir c.DirID, recursive bool) error {
	parts := make([]string, 0, len(sortKeys)+1)
	worst := time.Duration(0)
	n := 0
	for _, key := range append([]string{""}, sortKeys...) {
		f := api.Filter{Dirs: []int64{int64(dir)}, Recursive: recursive}
		if key != "" {
			f.Order = []api.SortBy{{Key: key}}
		}
		took := make([]time.Duration, 0, 3)
		for range 3 {
			start := time.Now()
			res, err := m.h.files.Query(ctx, f)
			if err != nil {
				return err
			}
			took = append(took, time.Since(start))
			n = len(res.IDs)
		}
		t := summarise(took)
		worst = max(worst, t.P50)
		parts = append(parts, fmt.Sprintf("%s %s", keyName(key), ms(t.P50)))
	}
	what := fmt.Sprintf("ID list of a folder of %d files, by each sort", n)
	if recursive {
		what = fmt.Sprintf("ID list of the whole library (%d files), by each sort", n)
	}
	m.rep.keep(what, worst.Seconds())
	m.rep.add(Row{Measure: what, Target: "(no target)", Measured: "slowest " + ms(worst), Verdict: Info, Note: strings.Join(parts, ", ")})
	return nil
}

// keyName names a sort key; the empty one is the default order, by when
// the file was added.
func keyName(key string) string {
	if key == "" {
		return "added"
	}
	return key
}

// newest times the library's newest images on screen with their stored
// thumbnails: the whole library's ID list, the first screen's rows, and
// every thumbnail of it.
func (m *measurer) newest(ctx context.Context) error {
	took := make([]time.Duration, 0, repeats)
	for range repeats {
		start := time.Now()
		rows, err := m.screenOf(ctx, c.DirID(m.root), m.o.screen, true)
		if err != nil {
			return err
		}
		if _, err := m.fetch(ctx, rows); err != nil {
			return err
		}
		took = append(took, time.Since(start))
	}
	t := summarise(took)
	m.rep.within("Newest images of the library on screen, thumbnails stored", "2 s", t.P95.Seconds(), 2,
		t.String(), fmt.Sprintf("%d tiles; the window's start and the webview's drawing are not in it", m.o.screen))
	return nil
}

// memoryNow reads the memory of the app and the worker after browsing. A
// system that cannot say makes a row, not a failed run.
func (m *measurer) memoryNow(context.Context) error {
	m.memoryRow()
	return nil
}

func (m *measurer) memoryRow() {
	use, err := m.h.memory()
	if err != nil {
		m.rep.add(Row{Measure: "Memory, browsing with no models loaded", Target: "under 500 MB", Verdict: NotMeasured, Note: err.Error()})
		return
	}
	m.rep.keep("browsingMemory", use)
	m.rep.within("Memory, browsing with no models loaded", "under 500 MB for the app and worker", float64(use.Now), 500<<20,
		mb(use.Now)+" (working sets)", "the core and the worker; the webview's own processes are not in a headless run")
}

// sizes reports the database files and what they come to at 150,000.
func (m *measurer) sizes() {
	lib, thumbs := fileSize(filepath.Join(m.dir, sqlitelib.FileName)), fileSize(filepath.Join(m.dir, sqlitethumbs.FileName))
	m.rep.keep("libraryBytes", lib)
	m.rep.keep("thumbsBytes", thumbs)
	scale := float64(fullSize) / float64(max(m.rep.Images, 1))
	m.rep.add(Row{
		Measure: "Database sizes", Target: "thumbnails 1.5 to 2 GB at 150,000 (estimate)", Verdict: Info,
		Measured: fmt.Sprintf("library.db %s, thumbs.db %s; at 150,000: %s and %s",
			mb(lib), mb(thumbs), mb(int64(float64(lib)*scale)), mb(int64(float64(thumbs)*scale))),
		Note: "thumbs.db holds the normal size only; the synthetic images are simpler than photographs, so their thumbnails are smaller",
	})
}

// fileSize is a file's size with its write-ahead log, 0 when there is none.
func fileSize(path string) int64 {
	var n int64
	for _, p := range []string{path, path + "-wal"} {
		if info, err := os.Stat(p); err == nil {
			n += info.Size()
		}
	}
	return n
}

// notMeasured adds the targets that need the window.
func (m *measurer) notMeasured() {
	for _, row := range []Row{
		{Measure: "Window visible after launch", Target: "1 s"},
		{Measure: "Scrolling the grid", Target: "no frame over 33 ms; 60 frames a second typical"},
	} {
		row.Verdict, row.Note = NotMeasured, "needs the window and the webview; this run is headless"
		m.rep.add(row)
	}
}
