package app

import (
	"context"
	"log"
	"time"

	c "reflib/internal/contracts"
)

// The clean-up of thumbs.db (ADR 0031, amended 2026-11-25). library.db and
// thumbs.db are two files, so no foreign key takes a file's thumbnails with
// its row. Whatever drops file rows deletes their thumbnails at once
// (dropStored); the sweep is the safety net for what slipped past that: it
// finds rows of thumbs.db whose file has no row in library.db, deletes
// them, and gives the room back to the disk when it is worth it. A missing
// file still has its row, so it keeps its thumbnails (ADR 0024).

// sweepChunk is how many files of thumbs.db one step of the sweep reads.
const sweepChunk = 5_000

// sweepRest is the pause between two steps, which leaves the disk to what
// is on screen: the sweep runs at low priority.
const sweepRest = 20 * time.Millisecond

// compactStep is how much free room one step of the compaction gives back.
// The file's auto_vacuum is INCREMENTAL, so a step is a short write.
const compactStep = 16 << 20

// Compaction runs when the free room is above compactAbove bytes or above
// one compactShare-th of the file. Below that, the room is left for the
// next thumbnails to reuse.
const (
	compactAbove = 64 << 20
	compactShare = 5
)

// worthCompacting says whether the free room of a store is worth giving back.
func worthCompacting(s c.StoreSpace) bool {
	return s.Free > compactAbove || (s.Free > 0 && s.Free*compactShare > s.Bytes)
}

// CleanupRun is what one run of the sweep did.
type CleanupRun struct {
	At    time.Time `json:"at"`
	Files int       `json:"files"` // whose thumbnails and preview were deleted
	Bytes int64     `json:"bytes"` // the room they took in thumbs.db
}

// dropStored deletes the thumbnails, previews and vectors of files whose
// rows were just dropped from library.db.
func (k *Core) dropStored(ctx context.Context, files []c.FileID) {
	k.dropThumbs(ctx, files)
	k.dropVectors(ctx, files)
}

// dropThumbs deletes the thumbnails and previews of files whose rows were
// just dropped from library.db. A failure is only logged: the sweep finds
// what is left.
func (k *Core) dropThumbs(ctx context.Context, files []c.FileID) {
	if k.Thumbs == nil || len(files) == 0 {
		return
	}
	if err := k.Thumbs.Store.Delete(ctx, files); err != nil {
		log.Printf("thumbnails of %d dropped files: %v; the clean-up takes them", len(files), err)
	}
}

// swept is a store the sweep goes through: thumbs.db or vectors.db.
type swept interface {
	FileIDs(ctx context.Context, after c.FileID, limit int) ([]c.FileID, error)
	Space(ctx context.Context) (c.StoreSpace, error)
	Compact(ctx context.Context, step int64) (free int64, err error)
}

// sweeper is the sweep over one library and one store of thumbnails or
// vectors.
type sweeper struct {
	lib   c.FileStore
	store swept
	drop  func(ctx context.Context, files []c.FileID) error // deletes what the store has of the files
	name  string                                            // the file, for the log
	turn  func(ctx context.Context) error                   // waits while background work is held
	now   func() time.Time
}

// thumbSweeper sweeps thumbs.db.
func thumbSweeper(lib c.FileStore, store c.ThumbStore, turn func(context.Context) error) sweeper {
	return sweeper{lib: lib, store: store, drop: store.Delete, name: "thumbs.db", turn: turn, now: time.Now}
}

// run sweeps the store, then compacts it when that is worth it.
func (s sweeper) run(ctx context.Context) (CleanupRun, error) {
	before, err := s.store.Space(ctx)
	if err != nil {
		return CleanupRun{}, err
	}
	files, err := s.sweep(ctx)
	if err != nil {
		return CleanupRun{}, err
	}
	if err := s.compact(ctx); err != nil {
		return CleanupRun{}, err
	}
	after, err := s.store.Space(ctx)
	if err != nil {
		return CleanupRun{}, err
	}
	return CleanupRun{At: s.now(), Files: files, Bytes: max(before.Used()-after.Used(), 0)}, nil
}

// sweep pages through the files of the store and deletes the rows of those
// library.db no longer has. It returns how many files it deleted.
func (s sweeper) sweep(ctx context.Context) (int, error) {
	deleted := 0
	for after := c.FileID(0); ; {
		if err := s.turn(ctx); err != nil {
			return deleted, err
		}
		page, err := s.store.FileIDs(ctx, after, sweepChunk)
		if err != nil || len(page) == 0 {
			return deleted, err
		}
		after = page[len(page)-1]
		gone, err := s.orphans(ctx, page)
		if err != nil {
			return deleted, err
		}
		if err := s.drop(ctx, gone); err != nil {
			return deleted, err
		}
		deleted += len(gone)
	}
}

// orphans are the files of a page that have no row in library.db.
func (s sweeper) orphans(ctx context.Context, page []c.FileID) ([]c.FileID, error) {
	existing, err := s.lib.ExistingFiles(ctx, page)
	if err != nil {
		return nil, err
	}
	known := make(map[c.FileID]bool, len(existing))
	for _, id := range existing {
		known[id] = true
	}
	gone := []c.FileID{}
	for _, id := range page {
		if !known[id] {
			gone = append(gone, id)
		}
	}
	return gone, nil
}

// compact gives the free room back to the disk in steps, when it is worth it.
func (s sweeper) compact(ctx context.Context) error {
	space, err := s.store.Space(ctx)
	if err != nil || !worthCompacting(space) {
		return err
	}
	log.Printf("clean-up: giving %d MB of %s back to the disk", space.Free>>20, s.name)
	free := space.Free
	for range compactSteps(free) {
		if err := s.turn(ctx); err != nil {
			return err
		}
		left, err := s.store.Compact(ctx, compactStep)
		if err != nil || left == 0 {
			return err
		}
		if left >= free {
			log.Printf("clean-up: a step gave nothing back; %d MB stay free in %s", left>>20, s.name)
			return nil
		}
		free = left
	}
	return nil
}

// compactSteps is the most steps a compaction takes: enough for the free
// room at compactStep each, and a few more, since the room may grow while
// it runs.
func compactSteps(free int64) int64 {
	return free/compactStep + 8
}

// waitWhile returns once held says no, or with the context's error. It
// rests sweepRest first in any case.
func waitWhile(ctx context.Context, held func() bool) error {
	wait := sweepRest
	for {
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		if held == nil || !held() {
			return nil
		}
		wait = backlogIdle
	}
}
