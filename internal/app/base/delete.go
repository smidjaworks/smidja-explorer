package base

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Deleting (ADR 0033). A file of the owner's leaves only by a trip to the
// recycle bin, and only when the owner has switched deleting on. The UI
// sends file IDs; every path is built here, from the library's own rows.

// Doomed is a file about to be moved to the recycle bin.
type Doomed struct {
	ID   c.FileID
	Path string
}

// Unchanged returns the files that may be deleted: each is still on disk as
// a plain file with the size and the changed time the library holds.
func (k *Base) Unchanged(ctx context.Context, files []c.File) []Doomed {
	out := make([]Doomed, 0, len(files))
	for _, f := range files {
		path, err := k.Lib.Path(ctx, f.ID)
		if err != nil {
			continue
		}
		if why := k.differs(ctx, f, path); why != "" {
			logger.Warn("delete: skipped", "path", path, "why", why)
			continue
		}
		out = append(out, Doomed{ID: f.ID, Path: path})
	}
	return out
}

// differs says why a file must not be deleted; empty means it may.
func (k *Base) differs(ctx context.Context, f c.File, path string) string {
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
// so the library keeps matching the disk. Each file's travellers go with it
// (RecycleAll).
func (k *Base) Recycle(ctx context.Context, files []Doomed) ([]c.FileID, error) {
	gone, err := k.RecycleAll(ctx, files)
	return gone.Moved, err
}

// Recycled is what became of the files and their travellers: the rows of
// the files that went, the paths of the travellers that went, and of those
// held back, changed on disk since they were listed.
type Recycled struct {
	Moved      []c.FileID
	Travellers []string
	Held       []string
}

// RecycleAll is recycle, the files' travellers (their sidecars, XMP files
// and source files, c.Travellers) in the same call to the bin (ADR 0061
// §5.4, ADR 0083 §3). A traveller the library lists goes only as listed: one
// changed on disk since is held back, as the file itself would be (ADR 0033).
func (k *Base) RecycleAll(ctx context.Context, files []Doomed) (Recycled, error) {
	rows, err := k.TravellerFiles(ctx, conv.Map(files, func(d Doomed) c.FileID { return d.ID }))
	if err != nil {
		return Recycled{}, err
	}
	held, err := k.HeldBack(ctx, rows, k.Unchanged(ctx, rows))
	if err != nil {
		return Recycled{}, err
	}
	return k.RecycleAllBut(ctx, files, held)
}

// HeldBack are the paths of the files going along that are not ready to:
// changed on disk since they were listed (Unchanged), so skipped, and left
// beside their picture. One whose path cannot be read is an error, as it
// would go unchecked; one without a row any more is not the library's to
// hold back.
func (k *Base) HeldBack(ctx context.Context, along []c.File, ready []Doomed) ([]string, error) {
	going := conv.Set(conv.Map(ready, func(d Doomed) c.FileID { return d.ID }))
	var held []string
	for _, f := range along {
		if going[f.ID] {
			continue
		}
		path, err := k.Lib.Path(ctx, f.ID)
		if errors.Is(err, c.ErrNoRow) {
			continue
		}
		if err != nil {
			return nil, err
		}
		held = append(held, path)
	}
	return held, nil
}

// RecycleAllBut is RecycleAll with what is held back worked out by the
// caller (HeldBack), who asked what goes along already: the travellers at
// held stay where they are, so a delete that says it skipped one never bins
// it beside its picture.
func (k *Base) RecycleAllBut(ctx context.Context, files []Doomed, held []string) (Recycled, error) {
	paths := conv.Map(files, func(d Doomed) string { return d.Path })
	keep := conv.Set(conv.Map(held, c.PathKey))
	others := slices.DeleteFunc(k.TravellersOf(ctx, paths), func(p string) bool { return keep[c.PathKey(p)] })
	moved, went, err := k.recycle(ctx, files, others)
	return Recycled{Moved: moved, Travellers: went, Held: held}, err
}

// RecycleJust is recycle of the files alone, none beside them: the files
// a step recorded, each of them named (an undone copy's, which wrote its
// travellers itself).
func (k *Base) RecycleJust(ctx context.Context, files []Doomed) ([]c.FileID, error) {
	moved, _, err := k.recycle(ctx, files, nil)
	return moved, err
}

// recycle sends the files and the others with them to the bin in one call,
// marks the rows of the files that went and says which others went.
func (k *Base) recycle(ctx context.Context, files []Doomed, others []string) ([]c.FileID, []string, error) {
	if len(files) == 0 {
		return []c.FileID{}, nil, nil
	}
	paths := conv.Map(files, func(d Doomed) string { return d.Path })
	trashErr := k.Files.Trash(ctx, append(slices.Clone(paths), others...))
	moved := make([]c.FileID, 0, len(files))
	for _, d := range files {
		if trashErr == nil || k.Gone(ctx, d.Path) {
			moved = append(moved, d.ID)
			logger.Info("delete: moved to the recycle bin", "path", d.Path)
		}
	}
	went := slices.DeleteFunc(others, func(p string) bool { return trashErr != nil && !k.Gone(ctx, p) })
	if err := k.Lib.MarkDeleted(ctx, moved, time.Now()); err != nil {
		return moved, went, err
	}
	return moved, went, trashErr
}

// CompanionChanges are the steps' changes of travellers sent to the bin:
// uncounted, taken back out with their pictures.
func CompanionChanges(paths []string, at time.Time) []c.PathChange {
	return conv.Map(paths, func(p string) c.PathChange {
		return c.PathChange{Kind: c.PathFile, Before: p, At: at}
	})
}

// DeleteStep records the files that went to the recycle bin as one step:
// an undo takes them back out.
func (k *Base) DeleteStep(ctx context.Context, files []c.File, ready []Doomed, moved []c.FileID, companions []c.PathChange, at time.Time) {
	rows := conv.Keyed(files, func(f c.File) c.FileID { return f.ID })
	var changes []c.PathChange
	for _, d := range ready {
		if f := rows[d.ID]; slices.Contains(moved, d.ID) {
			changes = append(changes, c.PathChange{Kind: c.PathFile, ID: int64(d.ID), Before: d.Path, Size: f.Size, Modified: f.ModifiedAt, At: at})
		}
	}
	info := StepOf("file.delete", len(changes))
	if len(changes) > 0 {
		info.Args["name"] = filepath.Base(changes[0].Before)
	}
	k.FileStep(ctx, info, append(changes, companions...))
}

// Exists says something is at path.
func (k *Base) Exists(ctx context.Context, path string) bool {
	_, err := k.Files.Stat(ctx, path)
	return err == nil
}

// Gone says nothing is at path.
func (k *Base) Gone(ctx context.Context, path string) bool {
	_, err := k.Files.Stat(ctx, path)
	return errors.Is(err, fs.ErrNotExist)
}

// TrashError turns a refusal of the recycle bin into what the UI shows.
func TrashError(err error) error {
	switch {
	case errors.Is(err, c.ErrAuditUnwritten):
		return apierr.AuditUnwritten()
	case errors.Is(err, c.ErrNoRecycleBin):
		return apierr.New(api.APIFileSystem, api.ReasonNoRecycleBin, "This drive has no recycle bin, so nothing was deleted", nil)
	case errors.Is(err, c.ErrTooLargeForBin):
		return apierr.New(api.APIFileSystem, api.ReasonTooLargeForBin, "A file is too large for the recycle bin, so nothing was deleted", nil)
	case errors.Is(err, c.ErrTooLongForBin):
		return apierr.New(api.APIFileSystem, api.ReasonTooLongForBin, "A file's path is too long for the recycle bin, so nothing was deleted", nil)
	}
	logger.Error("delete failed", "err", err)
	return apierr.WithDetail(api.APIFileSystem, api.ReasonDeleteFailed, "Could not move to the recycle bin", err)
}

func ErrDeleteOff() error {
	return apierr.New(api.APIDenied, api.ReasonDeleteOff, "Deleting files is switched off in Settings", nil)
}

// KeyAllowDelete is the setting of the switch that lets the app delete
// files at all (ADR 0033).
const KeyAllowDelete = "allowDelete"

// DeleteAllowed says whether the owner has switched deleting on; a setting
// that cannot be read is off.
func (k *Base) DeleteAllowed(ctx context.Context) bool {
	on, err := setting.Read[bool](ctx, k.Lib, KeyAllowDelete)
	return err == nil && on
}

// DoomedAll are the files at the paths, each with its row when it has one.
func (k *Base) DoomedAll(ctx context.Context, paths []string) []Doomed {
	rows, err := k.Lib.FilesAt(ctx, paths)
	if err != nil {
		logger.Error("undo: the rows of files", "n", len(paths), "err", err)
	}
	ids := make(map[string]c.FileID, len(rows))
	for _, r := range rows {
		ids[c.PathKey(r.Path)] = r.ID
	}
	return conv.Map(paths, func(p string) Doomed { return Doomed{ID: ids[c.PathKey(p)], Path: p} })
}
