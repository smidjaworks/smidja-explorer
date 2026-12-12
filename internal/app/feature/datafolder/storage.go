package datafolder

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// Settings › Storage (board 70): what the library takes on disk. The quick
// part, a stat of the app's own files, a walk of the models folder, the
// room on each drive and the pictures' sums in library.db, is measured when
// the page asks and kept with its time. The slow part reads every page of a
// database: library.db by table, thumbs.db by size, vectors.db by model,
// and the exact duplicates. It runs in the background and storage.measured
// says when it is there; the page shows the rest at once. Nothing here walks
// a library folder; the one file it removes is the library as it was before
// a restore, the app's own, at the owner's press (board 122).

// StorageService is api.StorageAPI.
type StorageService struct {
	d *Data
}

var _ api.StorageAPI = (*StorageService)(nil)

func NewStorageService(d *Data) *StorageService { return &StorageService{d: d} }

// Storage is the measurement kept, made now when there is none.
func (s *StorageService) Storage() (api.Storage, error) {
	if kept, ok := s.d.storage.get(s.d.shows()); ok {
		return kept, nil
	}
	return s.MeasureStorage()
}

// MeasureStorage measures the quick part now and starts the slow one.
func (s *StorageService) MeasureStorage() (api.Storage, error) {
	ctx := context.Background()
	shows := s.d.shows() // before the sums, so a change while they run measures again
	quick, err := s.d.measureQuick(ctx)
	if err != nil {
		return api.Storage{}, apierr.Store(err, apierr.NotBuilt())
	}
	quick.Measuring = true
	gen := s.d.storage.start(quick, shows)
	if !s.d.Life.Go(func(ctx context.Context) { s.d.measureSlow(ctx, gen) }) {
		s.d.storage.finish(gen, nil)
	}
	kept, _ := s.d.storage.get(shows)
	return kept, nil
}

// storageShows is what a measurement counted: whether the files marked
// NSFW, and which those were, by the last change of the marks (ADR 0079).
type storageShows struct {
	nsfw  c.NsfwChoice
	marks api.Rev
}

func (d *Data) shows() storageShows {
	return storageShows{nsfw: d.Nsfw(), marks: d.NsfwChanged.Last()}
}

// storageMeter keeps the last measurement. gen counts the measurements, so
// a slow part that ends after a newer one started is dropped.
type storageMeter struct {
	mu   sync.Mutex
	kept api.Storage
	of   storageShows // what kept counts
	has  bool
	gen  int
	done event.Change // storage.measured; UseEvents gives it the emitter
}

// get is the measurement kept, and whether it is one of what shows now.
func (m *storageMeter) get(of storageShows) (api.Storage, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.kept, m.has && m.of == of
}

// start keeps a new quick part and returns its generation.
func (m *storageMeter) start(quick api.Storage, of storageShows) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gen++
	m.kept, m.of, m.has = quick, of, true
	return m.gen
}

// finish puts the slow part into the measurement of generation gen, if it
// is still the last, and says so; a nil part only ends the measuring.
func (m *storageMeter) finish(gen int, slow *slowPart) {
	m.mu.Lock()
	if gen != m.gen {
		m.mu.Unlock()
		return
	}
	if slow != nil {
		m.kept = slow.into(m.kept)
	}
	m.kept.Measuring = false
	m.mu.Unlock()
	m.done.Send()
}

// measureQuick is the quick part: the data folder's files by a stat each,
// the models folder by a walk of its few folders, the pictures by sums in
// library.db and the room on each drive.
func (d *Data) measureQuick(ctx context.Context) (api.Storage, error) {
	out := api.Storage{MeasuredMs: base.Ms(time.Now()), DataPath: d.DataDir}
	out.Data = dataItems(d.DataDir)
	if d.ModelsDir != nil {
		out.ModelsPath = d.ModelsDir()
		out.Models = modelItems(out.ModelsPath)
	}
	folders, err := d.pictureSums(ctx)
	if err != nil {
		return api.Storage{}, err
	}
	out.Folders = folders
	out.Drives = d.drives(out.DataPath, out.ModelsPath, folders)
	out.Tables = []api.StorageTable{}
	if f := d.folder(); f.KeptCopy != "" {
		if kept := databaseBytes(f.KeptCopy); kept > 0 {
			out.KeptCopy, out.KeptBytes = f.KeptCopy, kept
		}
	}
	return out, nil
}

// measureSlow is the slow part, kept into the measurement of generation
// gen. A part that fails is logged and left pending.
func (d *Data) measureSlow(ctx context.Context, gen int) {
	slow := &slowPart{}
	for _, step := range []func(context.Context, *slowPart) error{d.slowTables, d.slowThumbs, d.slowVectors, d.slowDuplicates} {
		if ctx.Err() != nil {
			break
		}
		if err := step(ctx, slow); err != nil && ctx.Err() == nil {
			logger.Error("storage step failed", "err", err)
		}
	}
	d.storage.finish(gen, slow)
}

// RemoveBeforeRestore removes the library as it was before a restore, with
// its journal (board 122), and measures again. Only the owner's press in
// Settings › Storage removes it; the app's own file, never the owner's.
func (s *StorageService) RemoveBeforeRestore() (api.Storage, error) {
	lib := filepath.Join(s.d.DataDir, libraryFile)
	n, err := sqlitedb.RemoveBeforeRestore(lib)
	if err != nil {
		return api.Storage{}, apierr.WithDetail(api.APIFileSystem, api.ReasonRestoreNotRemoved, "Could not remove the library before the restore", err)
	}
	logger.Info("copies of the library before a restore removed", "n", n)
	if s.d.Copies != nil {
		s.d.Copies.changed()
	}
	return s.MeasureStorage()
}
