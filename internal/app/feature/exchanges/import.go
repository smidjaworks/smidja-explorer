package exchanges

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strconv"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/job"
	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// The import (ADR 0046 §5): the roots first, each in the folder chosen
// here, made a library folder when it is not one; then a wait until the
// MD5s of their files are read; then the files of the export matched by
// size and MD5, and what they carried written to them as one step of undo,
// adding to the library and never overriding it.

// importChunk is how many files are matched or written at a time.
const importChunk = 1000

// importStall is how long the wait for the MD5s goes on with no file read,
// once the folders are listed, before the matching starts all the same: a
// file the worker cannot read gets no MD5.
const importStall = time.Minute

// importJob is one import: the export file and where each root is here.
type importJob struct {
	path   string
	header exchange.Header
	here   map[int]string // root ID -> folder here; a root left out has none
}

// openExport reads an export's header: an error the UI words when it is
// not one, or of a newer version.
func (k *Exchanges) openExport(ctx context.Context, path string) (io.ReadCloser, exchange.Header, *exchange.Reader, error) {
	f, err := k.openToRead(ctx, path)
	if err != nil {
		return nil, exchange.Header{}, nil, apierr.New(api.APIFileSystem, api.ReasonExportUnread, "Could not read the export",
			map[string]string{api.ValuePath: path, api.ValueDetail: err.Error()})
	}
	h, r, err := exchange.NewReader(f)
	var newer *exchange.NewerError
	switch {
	case errors.As(err, &newer):
		_ = f.Close()
		return nil, h, nil, apierr.New(api.APIInvalid, api.ReasonExportNewer, err.Error(), map[string]string{
			api.ValuePath: path, "version": strconv.Itoa(newer.Version), "supported": strconv.Itoa(exchange.Version),
		})
	case err != nil:
		_ = f.Close()
		return nil, h, nil, apierr.New(api.APIInvalid, api.ReasonNotExport, "The file is not an export of the library", map[string]string{api.ValuePath: path})
	}
	return f, h, r, nil
}

// startImport checks the export and the roots, and starts the import.
func (k *Exchanges) startImport(path string, roots []api.RootChoice) error {
	asked := k.Run.Acting(context.Background(), c.ByImport, api.JobImport)
	f, h, _, err := k.openExport(asked, path)
	if err != nil {
		return err
	}
	_ = f.Close()
	job := importJob{path: path, header: h, here: map[int]string{}}
	for _, r := range roots {
		if r.Path == "" {
			continue
		}
		if !filepath.IsAbs(r.Path) {
			return apierr.PathNotFull()
		}
		job.here[r.ID] = c.CleanDirPath(r.Path)
	}
	return k.Start(asked, api.ExchangeImport, path, func(ctx context.Context) error { return k.runImport(ctx, job) })
}

// runImport runs the phases of an import.
func (k *Exchanges) runImport(ctx context.Context, job importJob) error {
	dirs, err := k.prepareRoots(ctx, job)
	if err != nil {
		return err
	}
	show := func(n c.HashCount) {
		k.Set(false, func(x *api.Exchange) { x.Hashed, x.ToHash = n.Hashed, n.Files })
	}
	if err := k.WaitHashed(ctx, dirs, func() bool { return k.rootsListed(job) }, k.Turn, show); err != nil {
		return err
	}
	run, err := k.matchExport(ctx, job)
	if err != nil {
		return err
	}
	return k.writeImport(ctx, run)
}

// prepareRoots makes each chosen folder of a library root a library
// folder, unless it is in one, and returns the folders' rows.
func (k *Exchanges) prepareRoots(ctx context.Context, job importJob) ([]c.DirID, error) {
	k.Set(true, func(x *api.Exchange) { x.State = api.ExchangeReading })
	var dirs []c.DirID
	for _, root := range job.header.Roots {
		here, ok := job.here[root.ID]
		if !ok {
			continue
		}
		if root.Library && !job.header.Rest {
			if err := k.AddLibrary(ctx, here); err != nil && !alreadyInLibrary(err) {
				return nil, err
			}
		}
		if d, err := k.Lib.DirByPath(ctx, here); err == nil {
			dirs = append(dirs, d.ID)
		}
	}
	return dirs, nil
}

// alreadyInLibrary says the folder is in a library folder already.
func alreadyInLibrary(err error) bool {
	var e *api.APIError
	return errors.As(err, &e) && e.Reason == api.ReasonAlreadyLibrary
}

// WaitHashed waits until the folders are listed (listed) and the MD5s of
// the files below them read, telling show how far, as an import does
// before it matches files (board 43). turn waits while the work is held
// and is false once ctx ends. It stops waiting after importStall with no
// file read once the folders are listed; the time the work was held does
// not count, as nothing could be read in it.
func (k *Exchanges) WaitHashed(ctx context.Context, dirs []c.DirID, listed func() bool,
	turn func(context.Context) bool, show func(c.HashCount),
) error {
	last, since := -1, time.Now()
	for {
		asked := time.Now()
		if !turn(ctx) {
			return ctx.Err()
		}
		since = since.Add(time.Since(asked))
		n, err := k.Lib.HashCounts(ctx, dirs, k.HashLimit)
		if err != nil {
			return err
		}
		show(n)
		walked := listed()
		if walked && n.Hashed >= n.Files {
			return nil
		}
		if n.Hashed != last || !walked {
			last, since = n.Hashed, time.Now()
		}
		if time.Since(since) > importStall || !job.Sleep(ctx, job.Idle) {
			return ctx.Err()
		}
	}
}

// rootsListed says whether the library folders of the chosen roots were
// walked in this run of the app.
func (k *Exchanges) rootsListed(job importJob) bool {
	if k.Scans == nil {
		return true
	}
	marked, err := k.Lib.LibraryDirs(context.Background())
	if err != nil {
		return false
	}
	for _, here := range job.here {
		for _, m := range marked {
			if c.Within(here, m.Path) && !ScanEnded(k.Scans.Status(m.Path).State) {
				return false
			}
		}
	}
	return true
}

// ScanEnded says a walk is not queued or running: it ended, is watched, or
// the folder is gone or could not be read.
func ScanEnded(state string) bool {
	return state != api.ScanWaiting && state != api.ScanScanning
}

// eachLine reads the lines of an export after its header.
func (k *Exchanges) eachLine(ctx context.Context, path string, fn func(line exchange.Line) error) error {
	f, _, r, err := k.openExport(ctx, path)
	if err != nil {
		return err
	}
	defer f.Close()
	for {
		line, err := r.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return apierr.New(api.APIInvalid, api.ReasonExportUnread, "Could not read the export",
				map[string]string{api.ValuePath: path, api.ValueDetail: err.Error()})
		}
		if err := fn(line); err != nil {
			return err
		}
	}
}

// openToRead opens an export: one the owner picked through Files (ADR
// 0050), the rest of an import, which is the app's own in the data folder
// (§6), straight from the disk.
func (k *Exchanges) openToRead(ctx context.Context, path string) (io.ReadCloser, error) {
	if k.DataDir != "" && c.Within(path, k.DataDir) {
		return openDataFile(path)
	}
	return k.Files.Open(ctx, path)
}
