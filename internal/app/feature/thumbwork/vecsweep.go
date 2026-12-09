package thumbwork

import (
	"context"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// The clean-up of vectors.db (ADR 0027, 0031, 0047 §6), in the same run as
// that of thumbs.db: the rows of files library.db no longer has go, so do
// the rows of a model that has left its role, once a re-embed has
// finished, and the room comes back to the disk in short steps.

// KeepModels lists the models whose data vectors.db keeps: those that hold
// an embedding role, active or pending during a switch. The data of any
// other goes at the next clean-up.
type KeepModels func(ctx context.Context) ([]string, error)

// vectorSweep is the clean-up of one vectors.db.
type vectorSweep struct {
	store c.VectorStore
	keep  KeepModels // nil keeps every model
	sweep sweeper
}

// UseVectors makes each clean-up sweep vectors.db too, after thumbs.db.
// keep says which models' data stays; nil keeps them all.
func (u *Cleanup) UseVectors(store c.VectorStore, keep KeepModels) {
	u.UseVectorFile("vectors.db", store, keep)
}

// UseVectorFile makes each clean-up sweep a file of vectors named name,
// after thumbs.db and those added before: vectors.db, textvectors.db.
func (u *Cleanup) UseVectorFile(name string, store c.VectorStore, keep KeepModels) {
	u.vectors = append(u.vectors, &vectorSweep{
		store: store, keep: keep,
		sweep: sweeper{lib: u.lib, store: store, drop: store.DeleteFileVectors, name: name, turn: u.turn, now: time.Now},
	})
}

// sweepVectors sweeps each file of vectors once.
func (u *Cleanup) sweepVectors(ctx context.Context) {
	for _, v := range u.vectors {
		if err := v.run(ctx); err != nil && ctx.Err() == nil {
			logger.Error("clean-up of vectors", "store", v.sweep.name, "err", err)
		}
	}
}

// run deletes the data of models no role holds, then sweeps and compacts.
func (v *vectorSweep) run(ctx context.Context) error {
	if err := v.retire(ctx); err != nil {
		return err
	}
	run, err := v.sweep.run(ctx)
	if err != nil {
		return err
	}
	logger.Info("clean-up deleted vectors", "store", v.sweep.name, "files", run.Files, "freedKB", run.Bytes>>10)
	return nil
}

// retire deletes the data of every stored model keep does not name.
func (v *vectorSweep) retire(ctx context.Context) error {
	if v.keep == nil {
		return nil
	}
	kept, err := v.keep(ctx)
	if err != nil {
		return err
	}
	stored, err := v.store.Models(ctx)
	if err != nil {
		return err
	}
	for _, model := range stored {
		if slices.Contains(kept, model) {
			continue
		}
		if err := v.sweep.turn(ctx); err != nil {
			return err
		}
		logger.Info("clean-up deleting the vectors of a model no role holds", "model", model)
		if err := v.store.DeleteModelData(ctx, model); err != nil {
			return err
		}
	}
	return nil
}

// dropVectors deletes what vectors.db has of files whose rows were just
// dropped from library.db. A failure is only logged: the sweep finds what
// is left.
func (k *Thumbwork) dropVectors(ctx context.Context, files []c.FileID) {
	if k.Vectors == nil || len(files) == 0 {
		return
	}
	if err := k.Vectors.DeleteFileVectors(ctx, files); err != nil {
		logger.Warn("vectors of dropped files not deleted; the clean-up takes them", "n", len(files), "err", err)
	}
}

// HeldModels are the models whose vectors the sweep of vectors.db keeps;
// none without that sweep.
func (u *Cleanup) HeldModels(ctx context.Context) ([]string, error) {
	if len(u.vectors) == 0 || u.vectors[0].keep == nil {
		return nil, nil
	}
	held, err := u.vectors[0].keep(ctx)
	if err != nil {
		return nil, err
	}
	return append([]string{}, held...), nil
}
