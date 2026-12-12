package origins

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The list of missing files (ADR 0024, design board 18): files of the
// library folders a listing no longer found, kept with their tags and notes
// until the owner removes them. A folder outside the library that was
// browsed has rows too, but the listing forgets its gone files
// (index.Scanner.forget); a row still missing from before that is not
// listed or counted here. LibraryService calls it (internal/app's
// originsuse.go).

// missingQuery is the query of the missing files of the library folders
// the settings show.
func (k *Origins) missingQuery() c.Query {
	return c.Query{Missing: true, WholeLibrary: true, ShowHidden: k.ShowsHidden(), Nsfw: k.Nsfw()}
}

// Missing lists the missing files, last seen first, then by name.
func (k *Origins) Missing(ctx context.Context) ([]api.MissingFile, error) {
	files, err := k.missingFiles(ctx)
	if err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	far, err := k.newAway(ctx)
	if err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	folders := map[c.DirID]string{}
	out := make([]api.MissingFile, 0, len(files))
	for _, f := range files {
		m := k.missingFile(ctx, f, folders)
		m.Away = far.of(ctx, m.DirPath)
		out = append(out, m)
	}
	slices.SortStableFunc(out, func(a, b api.MissingFile) int {
		return cmp.Or(cmp.Compare(b.SeenMs, a.SeenMs), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

// missingFile is a file as the lists of missing files show it; folders
// keeps the folders' paths of one answer.
func (k *Origins) missingFile(ctx context.Context, f c.File, folders map[c.DirID]string) api.MissingFile {
	dir, ok := folders[f.Dir]
	if !ok {
		if d, err := k.Lib.Dir(ctx, f.Dir); err == nil {
			dir = d.Path
		}
		folders[f.Dir] = dir
	}
	seen := base.Ms(f.SeenAt)
	return api.MissingFile{ID: int64(f.ID), Name: f.Name, DirPath: dir, Size: f.Size, SeenMs: seen, MissingMs: cmp.Or(base.Ms(f.MissingAt), seen)}
}

// MissingCount is how many files of the library folders are missing.
func (k *Origins) MissingCount(ctx context.Context) (int, error) {
	found, err := k.Lib.QueryIDs(ctx, k.missingQuery())
	return len(found), err
}

// RemoveMissing deletes the rows of missing files and their thumbnails. A
// file that is at its path again is kept, and so is one whose drive or
// library folder cannot be reached: only a row whose file is gone goes.
func (k *Origins) RemoveMissing(ctx context.Context, fileIDs []int64) (api.RemoveResult, error) {
	gone, kept, err := k.stillGone(ctx, conv.Typed[c.FileID](fileIDs))
	if err != nil {
		return api.RemoveResult{}, apierr.Store(err, apierr.FileUnknown())
	}
	removed, err := k.Lib.RemoveMissing(ctx, gone)
	if err != nil {
		return api.RemoveResult{}, apierr.Store(err, apierr.FileUnknown())
	}
	if k.DropStored != nil {
		k.DropStored(ctx, removed)
	}
	k.notUndoable(ctx, base.StepOf("missing.remove", len(removed)), c.UndoRemoved)
	logger.Info("missing files removed from the library", "removed", len(removed), "back", kept.back, "away", kept.away)
	return api.RemoveResult{Removed: conv.Plain(removed), Back: kept.back, Away: kept.away}, nil
}

// missingFiles are the rows of the library folders' missing files.
func (k *Origins) missingFiles(ctx context.Context) ([]c.File, error) {
	found, err := k.Lib.QueryIDs(ctx, k.missingQuery())
	if err != nil {
		return nil, err
	}
	return k.Lib.Files(ctx, found)
}

// keptCounts are the files a removal of missing files kept: on disk
// again (back), and in a folder that cannot be reached (away).
type keptCounts struct{ back, away int }

// stillGone splits the files into those whose path holds nothing and the
// counts of those kept. An unknown file is left out.
func (k *Origins) stillGone(ctx context.Context, files []c.FileID) ([]c.FileID, keptCounts, error) {
	far, err := k.newAway(ctx)
	if err != nil {
		return nil, keptCounts{}, err
	}
	gone := make([]c.FileID, 0, len(files))
	var kept keptCounts
	for _, id := range files {
		path, err := k.Lib.Path(ctx, id)
		if errors.Is(err, c.ErrNoRow) {
			continue
		}
		if err != nil {
			return nil, keptCounts{}, err
		}
		path = filepath.Clean(path)
		switch _, err := k.Files.Stat(ctx, path); {
		case !errors.Is(err, fs.ErrNotExist):
			kept.back++
		case far.of(ctx, filepath.Dir(path)) != "":
			kept.away++
		default:
			gone = append(gone, id)
		}
	}
	return gone, kept, nil
}

// notUndoable lists an action of the owner's that cannot be undone, with
// why, so the history shows it (ADR 0046 §3). It is done, so a failure
// here only loses the line, and is logged.
func (k *Origins) notUndoable(ctx context.Context, info c.StepInfo, reason string) {
	if info.Files == 0 {
		return
	}
	info.NotUndoable = reason
	if _, err := k.Lib.NewStep(context.WithoutCancel(ctx), info); err != nil {
		logger.Error("undo line not kept", "action", info.Action, "err", err)
	}
	k.Undo.Send()
}
