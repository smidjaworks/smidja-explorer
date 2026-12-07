package app

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"log"
	"path/filepath"
	"slices"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The list of missing files (ADR 0024, design board 18): files a listing no
// longer found, kept with their tags and notes until the owner removes them.

// Missing lists the missing files, last seen first, then by name.
func (s *LibraryService) Missing() ([]api.MissingFile, error) {
	ctx := context.Background()
	files, err := s.core.missingFiles(ctx)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	folders := map[c.DirID]string{}
	out := make([]api.MissingFile, 0, len(files))
	for _, f := range files {
		out = append(out, s.core.missingFile(ctx, f, folders))
	}
	slices.SortStableFunc(out, func(a, b api.MissingFile) int {
		return cmp.Or(cmp.Compare(b.SeenMs, a.SeenMs), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

// missingFile is a file as the lists of missing files show it; folders
// keeps the folders' paths of one answer.
func (k *Core) missingFile(ctx context.Context, f c.File, folders map[c.DirID]string) api.MissingFile {
	dir, ok := folders[f.Dir]
	if !ok {
		if d, err := k.Lib.Dir(ctx, f.Dir); err == nil {
			dir = d.Path
		}
		folders[f.Dir] = dir
	}
	seen := ms(f.SeenAt)
	return api.MissingFile{ID: int64(f.ID), Name: f.Name, DirPath: dir, Size: f.Size, SeenMs: seen, MissingMs: cmp.Or(ms(f.MissingAt), seen)}
}

// MissingCount is how many files are missing.
func (s *LibraryService) MissingCount() (int, error) {
	n, err := s.core.missingCount(context.Background())
	if err != nil {
		return 0, storeError(err, errFileUnknown())
	}
	return n, nil
}

// missingCount is how many files are missing.
func (k *Core) missingCount(ctx context.Context) (int, error) {
	found, err := k.Lib.QueryIDs(ctx, c.Query{Missing: true, ShowHidden: k.showsHidden()})
	return len(found), err
}

// RemoveMissing deletes the rows of missing files and their thumbnails. A
// file that is at its path again is kept: only a row whose file is gone goes.
func (s *LibraryService) RemoveMissing(fileIDs []int64) (api.RemoveResult, error) {
	ctx := s.core.Browse()
	gone, back, err := s.core.stillGone(ctx, conv.Typed[c.FileID](fileIDs))
	if err != nil {
		return api.RemoveResult{}, storeError(err, errFileUnknown())
	}
	removed, err := s.core.Lib.RemoveMissing(ctx, gone)
	if err != nil {
		return api.RemoveResult{}, storeError(err, errFileUnknown())
	}
	s.core.dropStored(ctx, removed)
	s.core.notUndoable(ctx, stepOf("missing.remove", len(removed)), c.UndoRemoved)
	log.Printf("missing: %d removed from the library, %d on disk again and kept", len(removed), back)
	return api.RemoveResult{Removed: conv.Plain(removed), Back: back}, nil
}

// missingFiles are the rows of every missing file.
func (k *Core) missingFiles(ctx context.Context) ([]c.File, error) {
	found, err := k.Lib.QueryIDs(ctx, c.Query{Missing: true, ShowHidden: k.showsHidden()})
	if err != nil {
		return nil, err
	}
	return k.Lib.Files(ctx, found)
}

// stillGone splits the files into those whose path holds nothing and the
// count of those found there again. An unknown file is left out.
func (k *Core) stillGone(ctx context.Context, files []c.FileID) ([]c.FileID, int, error) {
	gone := make([]c.FileID, 0, len(files))
	back := 0
	for _, id := range files {
		path, err := k.Lib.Path(ctx, id)
		if errors.Is(err, c.ErrNoRow) {
			continue
		}
		if err != nil {
			return nil, 0, err
		}
		if _, err := k.Files.Stat(ctx, filepath.Clean(path)); errors.Is(err, fs.ErrNotExist) {
			gone = append(gone, id)
		} else {
			back++
		}
	}
	return gone, back, nil
}

// notUndoable lists an action of the owner's that cannot be undone, with
// why, so the history shows it (ADR 0046 §3). It is done, so a failure
// here only loses the line, and is logged.
func (k *Core) notUndoable(ctx context.Context, info c.StepInfo, reason string) {
	if info.Files == 0 {
		return
	}
	info.NotUndoable = reason
	if _, err := k.Lib.NewStep(context.WithoutCancel(ctx), info); err != nil {
		log.Printf("undo: the line of %s was not kept: %v", info.Action, err)
	}
	k.Undo.Send()
}
