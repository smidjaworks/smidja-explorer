package datafolder

import (
	"context"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/app/event"
	"reflib/internal/dupes"

	c "reflib/internal/contracts"
)

// Data is the data folder (ADR 0069 step 17): how it was found and its
// move (ADR 0017), the start-up window, the copies of library.db and their
// restore (board 122), the health of library.db (board 44), the logs, the
// language and Settings › Storage (board 70).
type Data struct {
	*base.Base
	// Folder is how the data folder was found: its bootstrap file, the old
	// copy a move kept, and how the last move went. Set it before the
	// services run; after that it is read with folder and changed with
	// changeFolder, since calls of the UI change it.
	Folder DataFolder
	// Restart ends the app and starts it again once its databases are
	// closed. The shell sets it; nil means the app cannot restart itself.
	Restart func()
	// ModelsDir is the models folder as set, whatever its state, for
	// Settings › Storage. The shell sets it; nil means there is none.
	ModelsDir func() string
	// Integrity is the health of library.db (board 44). nil in tests that
	// do not follow it.
	Integrity *Integrity
	// Copies makes the scheduled copies of library.db. nil means there are
	// none. Set it with UseCopies.
	Copies *Copies

	// What Settings › Storage reads of the rest of the app, handed by the
	// assembly; a nil func reads nothing.

	// ThumbBytes is thumbs.db by size; nil bytes when there is none.
	ThumbBytes func(ctx context.Context) (*c.ThumbBytes, error)
	// HeldModels is the models whose vectors a role keeps; nil keeps every one.
	HeldModels func(ctx context.Context) ([]string, error)
	// TextBytes is textvectors.db by model; nil when there is none.
	TextBytes func(ctx context.Context) (map[string]int64, error)
	// DuplicateGroups is the duplicate groups as Duplicates shows them.
	DuplicateGroups func(ctx context.Context) ([]dupes.Group, error)

	storage  storageMeter // Settings › Storage: the last measurement
	folderMu sync.Mutex   // guards Folder once the services run
}

// NewData is the data folder over the base; the assembly hands it the rest.
func NewData(b *base.Base) *Data { return &Data{Base: b} }

// UseEmit gives storage.measured the emitter.
func (d *Data) UseEmit(emit event.Emit) {
	d.storage.done = event.Change{Name: api.EvStorageMeasured, Emit: emit}
}

// folder is Folder as it is now.
func (d *Data) folder() DataFolder {
	d.folderMu.Lock()
	defer d.folderMu.Unlock()
	return d.Folder
}

// changeFolder hands change a copy of Folder, under the lock, and keeps the
// copy when change returns no error: one change at a time, none lost.
func (d *Data) changeFolder(change func(f *DataFolder) error) error {
	d.folderMu.Lock()
	defer d.folderMu.Unlock()
	f := d.Folder
	if err := change(&f); err != nil {
		return err
	}
	d.Folder = f
	return nil
}
