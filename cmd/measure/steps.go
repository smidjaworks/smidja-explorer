package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app"

	c "reflib/internal/contracts"
)

// fullSize is the size of the owner's library, which the plan's targets
// are written for.
const fullSize = 150_000

// measurer runs the steps in turn and fills the report.
type measurer struct {
	h   *harness
	rep *Report
	o   options
	dir string // the run's data folder

	root             int64           // the library folder's ID
	images           []c.FileID      // every image of the library
	files            []c.File        // their rows, as listed
	byDir            map[c.DirID]int // images per folder
	largest, typical c.DirID         // the folder with the most images, and one of the median count
	jobs             int             // thumbnail jobs queued by the walk
}

// all runs every step; the first that fails ends the run.
func (m *measurer) all(ctx context.Context) error {
	steps := []func(context.Context) error{
		m.h.start, m.list, m.survey, m.idleThumbs, m.runBacklog, m.verify, m.browse, m.memoryNow,
	}
	for _, step := range steps {
		if err := step(ctx); err != nil {
			return err
		}
	}
	m.notMeasured()
	return nil
}

// list marks the library folder, as the owner does in the settings, and
// times its walk until its images are queued.
func (m *measurer) list(ctx context.Context) error {
	loc, err := m.h.nav.Open(ctx, m.o.lib)
	if err != nil {
		return fmt.Errorf("open %s: %w", m.o.lib, err)
	}
	m.root = loc.Dir.ID
	start := time.Now()
	if err := app.NewSettingsService(m.h.core).AddLibraryDir(m.o.lib); err != nil {
		return fmt.Errorf("mark %s as a library folder: %w", m.o.lib, err)
	}
	m.h.core.Scans.Wait()
	st := m.h.core.Scans.Status(m.o.lib)
	if st.State != api.ScanReady && st.State != api.ScanWatching {
		return fmt.Errorf("the walk of %s ended %q", m.o.lib, st.State)
	}
	m.h.mu.Lock()
	listed, queued := m.h.listed.Sub(start), m.h.queued.Sub(m.h.listed)
	m.h.mu.Unlock()
	m.rep.Files, m.rep.Folders = st.Files, st.Folders
	m.rep.keep("listSeconds", listed.Seconds())
	m.rep.keep("queueSeconds", queued.Seconds())
	projected := time.Duration(float64(listed) * fullSize / float64(max(st.Files, 1)))
	m.rep.within("Listing the library", "150,000 entries in 10 s", projected.Seconds(), 10,
		fmt.Sprintf("%d entries in %s (%s at 150,000)", st.Files, ms(listed), ms(projected)),
		fmt.Sprintf("the walk with its database writes; queueing the images for the backlog took %s more", ms(queued)))
	return nil
}

// survey reads the library's images: their rows, the folders they are in,
// and the thumbnail jobs the walk queued.
func (m *measurer) survey(ctx context.Context) error {
	ids, err := m.h.lib.QueryIDs(ctx, c.Query{
		Dirs: []c.DirID{c.DirID(m.root)}, Recursive: true, InLibrary: true, Kinds: []c.MediaKind{c.KindImage},
	})
	if err != nil {
		return err
	}
	m.images, m.byDir = ids, map[c.DirID]int{}
	for start := 0; start < len(ids); start += 1000 {
		rows, err := m.h.lib.Files(ctx, ids[start:min(start+1000, len(ids))])
		if err != nil {
			return err
		}
		m.files = append(m.files, rows...)
	}
	for _, f := range m.files {
		m.byDir[f.Dir]++
	}
	if len(m.byDir) == 0 {
		return errors.New("the library holds no images")
	}
	m.pickFolders()
	counts, err := m.h.lib.CountJobs(ctx, c.JobThumbnail)
	m.jobs = counts.Pending
	m.rep.Images = len(ids)
	m.rep.keep("jobsQueued", m.jobs)
	return err
}

// pickFolders finds the folder with the most images and one of the median
// count.
func (m *measurer) pickFolders() {
	dirs := make([]c.DirID, 0, len(m.byDir))
	for d := range m.byDir {
		dirs = append(dirs, d)
	}
	slices.SortFunc(dirs, func(a, b c.DirID) int {
		return cmp.Or(cmp.Compare(m.byDir[b], m.byDir[a]), cmp.Compare(a, b))
	})
	m.largest, m.typical = dirs[0], dirs[len(dirs)/2]
	m.rep.keep("largestFolderImages", m.byDir[m.largest])
	m.rep.keep("typicalFolderImages", m.byDir[m.typical])
}

// screenOf opens a folder as the UI does and returns the rows of its first
// screen: the folder, the ordered IDs, the rows.
func (m *measurer) screenOf(ctx context.Context, dir c.DirID, n int, recursive bool) ([]api.FileRow, error) {
	if !recursive {
		if _, err := m.h.nav.OpenDir(ctx, int64(dir)); err != nil {
			return nil, err
		}
	}
	res, err := m.h.files.Query(ctx, api.Filter{Dirs: []int64{int64(dir)}, Recursive: recursive})
	if err != nil {
		return nil, err
	}
	return m.h.files.Rows(res.IDs[:min(n, len(res.IDs))])
}

// fetch asks the route for each row's thumbnail at once, as a grid that
// comes on screen does, and returns each answer's time.
func (m *measurer) fetch(ctx context.Context, rows []api.FileRow) ([]time.Duration, error) {
	took := make([]time.Duration, len(rows))
	errs := make([]error, len(rows))
	var wg sync.WaitGroup
	for i, r := range rows {
		wg.Add(1)
		go func() {
			defer wg.Done()
			took[i], errs[i] = m.h.thumb(ctx, r.ID, r.ThumbV)
		}()
	}
	wg.Wait()
	return took, errors.Join(errs...)
}

// singles asks for the thumbnails of rows one after another and returns
// each answer's time. A row with no thumbnail to make is skipped.
func (m *measurer) singles(ctx context.Context, rows []api.FileRow) []time.Duration {
	var took []time.Duration
	for _, r := range rows {
		if r.ThumbV == "" || r.ThumbFailed != "" {
			continue
		}
		d, err := m.h.thumb(ctx, r.ID, r.ThumbV)
		if err == nil {
			took = append(took, d)
		}
	}
	return took
}

// idleThumbs times thumbnails that are not stored while the backlog waits:
// single ones from a typical folder, then a whole first screen of the
// largest folder at once.
func (m *measurer) idleThumbs(ctx context.Context) error {
	rows, err := m.screenOf(ctx, m.typical, m.o.samples, false)
	if err != nil {
		return err
	}
	single := summarise(m.singles(ctx, rows))
	m.rep.keep("singleIdle", single)
	m.rep.within("Thumbnail for an on-screen file that has none", "300 ms", single.P95.Seconds(), 0.3,
		single.String(), "one at a time through the thumbnail route, with the worker idle")
	start := time.Now()
	rows, err = m.screenOf(ctx, m.largest, m.o.screen, false)
	if err != nil {
		return err
	}
	took, err := m.fetch(ctx, rows)
	all := time.Since(start)
	m.rep.keep("firstScreenSeconds", all.Seconds())
	m.rep.add(Row{
		Measure: fmt.Sprintf("First screen of %d new thumbnails", len(rows)), Target: "(no target)",
		Measured: fmt.Sprintf("all in %s; each %s", ms(all), summarise(took)), Verdict: Info,
		Note: "the folder opened, its IDs and rows read, and every thumbnail asked for at once",
	})
	return err
}
