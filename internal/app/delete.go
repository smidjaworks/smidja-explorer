package app

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"path/filepath"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Deleting (ADR 0033). A file of the owner's leaves only by a trip to the
// recycle bin, and only when the owner has switched deleting on. The UI
// sends file IDs; every path is built here, from the library's own rows.

// doomed is a file about to be moved to the recycle bin.
type doomed struct {
	ID   c.FileID
	Path string
}

// Delete moves files to the recycle bin and hides their rows. A file that is
// no longer what the library listed (gone, changed, not a plain file) is
// skipped, not deleted.
func (s *LibraryService) Delete(fileIDs []int64) (api.DeleteResult, error) {
	ctx := s.core.Owner(c.ByDelete)
	none := api.DeleteResult{Recycled: []int64{}}
	if !s.core.DeleteAllowed(ctx) {
		return none, errDeleteOff()
	}
	files, err := s.core.Lib.Files(ctx, conv.Typed[c.FileID](fileIDs))
	if err != nil {
		return none, storeError(err, errFileUnknown())
	}
	ready := s.core.Unchanged(ctx, files)
	at := time.Now()
	moved, companions, err := s.core.RecycleAll(ctx, ready)
	s.core.deleteStep(ctx, files, ready, moved, companionChanges(companions, at), at)
	res := api.DeleteResult{Recycled: conv.Plain(moved), Skipped: len(fileIDs) - len(ready)}
	if err != nil {
		return res, trashError(err)
	}
	return res, nil
}

// Unchanged returns the files that may be deleted: each is still on disk as
// a plain file with the size and the changed time the library holds.
func (k *Core) Unchanged(ctx context.Context, files []c.File) []doomed {
	out := make([]doomed, 0, len(files))
	for _, f := range files {
		path, err := k.Lib.Path(ctx, f.ID)
		if err != nil {
			continue
		}
		if why := k.differs(ctx, f, path); why != "" {
			log.Printf("delete: skipped %s: %s", path, why)
			continue
		}
		out = append(out, doomed{ID: f.ID, Path: path})
	}
	return out
}

// differs says why a file must not be deleted; empty means it may.
func (k *Core) differs(ctx context.Context, f c.File, path string) string {
	if !f.DeletedAt.IsZero() || f.Missing {
		return "already gone from the library"
	}
	e, err := k.Files.Stat(ctx, path)
	switch {
	case err != nil:
		return "not on disk: " + err.Error()
	case e.Dir || e.Link:
		return "not a plain file"
	case e.Size != f.Size, !e.Changed.Equal(f.ModifiedAt):
		return "changed on disk since it was listed"
	case filepath.Base(path) != f.Name:
		return "the path does not end in the file's name"
	}
	return ""
}

// Recycle hands the files to the system and marks the rows of the ones that
// went. When the system fails part of the way, what did go is still marked,
// so the library keeps matching the disk. Each file's companions go with it
// (recycleAll).
func (k *Core) Recycle(ctx context.Context, files []doomed) ([]c.FileID, error) {
	moved, _, err := k.RecycleAll(ctx, files)
	return moved, err
}

// RecycleAll is recycle, the files' companions (their sidecars and XMP
// files, c.Companions) in the same call to the bin (ADR 0061 §5.4), and
// says which companions went.
func (k *Core) RecycleAll(ctx context.Context, files []doomed) ([]c.FileID, []string, error) {
	if len(files) == 0 {
		return []c.FileID{}, nil, nil
	}
	paths := conv.Map(files, func(d doomed) string { return d.Path })
	companions := k.CompanionsOf(ctx, paths)
	trashErr := k.Files.Trash(ctx, append(slices.Clone(paths), companions...))
	moved := make([]c.FileID, 0, len(files))
	for _, d := range files {
		if trashErr == nil || k.Gone(ctx, d.Path) {
			moved = append(moved, d.ID)
			log.Printf("delete: moved to the recycle bin: %s", d.Path)
		}
	}
	went := slices.DeleteFunc(companions, func(p string) bool { return trashErr != nil && !k.Gone(ctx, p) })
	if err := k.Lib.MarkDeleted(ctx, moved, time.Now()); err != nil {
		return moved, went, err
	}
	return moved, went, trashErr
}

// CompanionsOf are the companions on disk beside the files, as plain
// files, each once and none of the files themselves.
func (k *Core) CompanionsOf(ctx context.Context, paths []string) []string {
	given := conv.Set(conv.Map(paths, c.PathKey))
	var out []string
	for _, p := range paths {
		for _, comp := range c.Companions(p) {
			key := c.PathKey(comp)
			if given[key] {
				continue
			}
			if e, err := k.Files.Stat(ctx, comp); err == nil && !e.Dir && !e.Link {
				given[key] = true
				out = append(out, comp)
			}
		}
	}
	return out
}

// companionChanges are the steps' changes of companions sent to the bin:
// no row of their own, taken back out with their pictures.
func companionChanges(paths []string, at time.Time) []c.PathChange {
	return conv.Map(paths, func(p string) c.PathChange {
		return c.PathChange{Kind: c.PathFile, Before: p, At: at}
	})
}

// deleteStep records the files that went to the recycle bin as one step:
// an undo takes them back out.
func (k *Core) deleteStep(ctx context.Context, files []c.File, ready []doomed, moved []c.FileID, companions []c.PathChange, at time.Time) {
	rows := keyed(files, func(f c.File) c.FileID { return f.ID })
	var changes []c.PathChange
	for _, d := range ready {
		if f := rows[d.ID]; slices.Contains(moved, d.ID) {
			changes = append(changes, c.PathChange{Kind: c.PathFile, ID: int64(d.ID), Before: d.Path, Size: f.Size, Modified: f.ModifiedAt, At: at})
		}
	}
	info := stepOf("file.delete", len(changes))
	if len(changes) > 0 {
		info.Args["name"] = filepath.Base(changes[0].Before)
	}
	k.FileStep(ctx, info, append(changes, companions...))
}

func (k *Core) Gone(ctx context.Context, path string) bool {
	_, err := k.Files.Stat(ctx, path)
	return errors.Is(err, fs.ErrNotExist)
}

// trashError turns a refusal of the recycle bin into what the UI shows.
func trashError(err error) error {
	switch {
	case errors.Is(err, c.ErrAuditUnwritten):
		return errAuditUnwritten()
	case errors.Is(err, c.ErrNoRecycleBin):
		return fail(api.APIFileSystem, api.ReasonNoRecycleBin, "This drive has no recycle bin, so nothing was deleted", nil)
	case errors.Is(err, c.ErrTooLargeForBin):
		return fail(api.APIFileSystem, api.ReasonTooLargeForBin, "A file is too large for the recycle bin, so nothing was deleted", nil)
	case errors.Is(err, c.ErrTooLongForBin):
		return fail(api.APIFileSystem, api.ReasonTooLongForBin, "A file's path is too long for the recycle bin, so nothing was deleted", nil)
	}
	log.Printf("delete: %v", err)
	return withDetail(api.APIFileSystem, api.ReasonDeleteFailed, "Could not move to the recycle bin", err)
}

func errDeleteOff() error {
	return fail(api.APIDenied, api.ReasonDeleteOff, "Deleting files is switched off in Settings", nil)
}
