package app

import (
	"context"
	"slices"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// What the Queue asks of the files it names (ADR 0079): the work goes on
// with every file, and names none that is hidden now.

// shownPaths are the paths of nothing hidden now, in their order.
func (k *Core) shownPaths(ctx context.Context, paths []string) []string {
	hidden := k.HiddenPaths(ctx, paths...)
	return slices.DeleteFunc(slices.Clone(paths), func(p string) bool { return hidden[p] })
}

// hidesPath says a path is of something hidden now.
func (k *Core) hidesPath(path string) bool { return k.HidesPath(context.Background(), path) }

// hiddenIDs says which files are hidden now; all of them when that cannot
// be read.
func (k *Core) hiddenIDs(files []int64) map[int64]bool {
	ids := conv.Typed[c.FileID](files)
	hidden, err := k.HiddenFiles(context.Background(), ids)
	if err != nil {
		logger.Error("the Queue: files marked NSFW", "err", err)
		return conv.Set(files)
	}
	if len(hidden) == 0 {
		return nil
	}
	out := make(map[int64]bool, len(hidden))
	for f := range hidden {
		out[int64(f)] = true
	}
	return out
}
