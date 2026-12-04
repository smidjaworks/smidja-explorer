package app

import (
	"context"
	"log"
	"path/filepath"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/sqlitedb"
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
	core *Core
}

var _ api.StorageAPI = (*StorageService)(nil)

func NewStorageService(core *Core) *StorageService { return &StorageService{core: core} }

// Storage is the measurement kept, made now when there is none.
func (s *StorageService) Storage() (api.Storage, error) {
	if kept, ok := s.core.storage.get(); ok {
		return kept, nil
	}
	return s.MeasureStorage()
}

// MeasureStorage measures the quick part now and starts the slow one.
func (s *StorageService) MeasureStorage() (api.Storage, error) {
	ctx := context.Background()
	quick, err := s.core.measureQuick(ctx)
	if err != nil {
		return api.Storage{}, storeError(err, errNotBuilt())
	}
	quick.Measuring = true
	gen := s.core.storage.start(quick)
	if !s.core.life.Go(func(ctx context.Context) { s.core.measureSlow(ctx, gen) }) {
		s.core.storage.finish(gen, nil)
	}
	kept, _ := s.core.storage.get()
	return kept, nil
}

// storageMeter keeps the last measurement. gen counts the measurements, so
// a slow part that ends after a newer one started is dropped.
type storageMeter struct {
	mu   sync.Mutex
	kept api.Storage
	has  bool
	gen  int
	done changeEvent // storage.measured; UseEvents gives it the emitter
}

// get is the measurement kept, and whether there is one.
func (m *storageMeter) get() (api.Storage, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.kept, m.has
}

// start keeps a new quick part and returns its generation.
func (m *storageMeter) start(quick api.Storage) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.gen++
	m.kept, m.has = quick, true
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
	m.done.send()
}

// measureQuick is the quick part: the data folder's files by a stat each,
// the models folder by a walk of its few folders, the pictures by sums in
// library.db and the room on each drive.
func (k *Core) measureQuick(ctx context.Context) (api.Storage, error) {
	out := api.Storage{MeasuredMs: ms(time.Now()), DataPath: k.DataDir}
	out.Data = dataItems(k.DataDir)
	if k.ModelsDir != nil {
		out.ModelsPath = k.ModelsDir()
		out.Models = modelItems(out.ModelsPath)
	}
	folders, err := k.pictureSums(ctx)
	if err != nil {
		return api.Storage{}, err
	}
	out.Folders = folders
	out.Drives = k.drives(out.DataPath, out.ModelsPath, folders)
	out.Tables = []api.StorageTable{}
	if f := k.folder(); f.KeptCopy != "" {
		if kept := databaseBytes(f.KeptCopy); kept > 0 {
			out.KeptCopy, out.KeptBytes = f.KeptCopy, kept
		}
	}
	return out, nil
}

// measureSlow is the slow part, kept into the measurement of generation
// gen. A part that fails is logged and left pending.
func (k *Core) measureSlow(ctx context.Context, gen int) {
	slow := &slowPart{}
	for _, step := range []func(context.Context, *slowPart) error{k.slowTables, k.slowThumbs, k.slowVectors, k.slowDuplicates} {
		if ctx.Err() != nil {
			break
		}
		if err := step(ctx, slow); err != nil && ctx.Err() == nil {
			log.Printf("storage: %v", err)
		}
	}
	k.storage.finish(gen, slow)
}

// RemoveBeforeRestore removes the library as it was before a restore, with
// its journal (board 122), and measures again. Only the owner's press in
// Settings › Storage removes it; the app's own file, never the owner's.
func (s *StorageService) RemoveBeforeRestore() (api.Storage, error) {
	lib := filepath.Join(s.core.DataDir, libraryFile)
	n, err := sqlitedb.RemoveBeforeRestore(lib)
	if err != nil {
		return api.Storage{}, withDetail(api.APIFileSystem, api.ReasonRestoreNotRemoved, "Could not remove the library before the restore", err)
	}
	log.Printf("storage: %d copies of the library before a restore removed", n)
	if s.core.Copies != nil {
		s.core.Copies.changed()
	}
	return s.MeasureStorage()
}
