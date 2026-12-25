package base

import (
	"context"
	"path/filepath"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The folders that cannot be reached (board 8): a drive that is not
// connected, or a folder gone from a drive that is.

// Reach says why a folder cannot be reached, an api.Unreachable constant;
// empty when it can.
func Reach(ctx context.Context, files c.Files, path string) string {
	if _, err := files.Stat(ctx, path); err == nil {
		return ""
	}
	if _, err := files.Stat(ctx, filepath.VolumeName(path)+string(filepath.Separator)); err != nil {
		return api.UnreachableDrive
	}
	return api.UnreachableFolder
}

// AwayIn says why the library folder that holds path cannot be reached;
// empty when path is in none, or its library folder can be reached.
func AwayIn(ctx context.Context, lib c.FileLookup, files c.Files, path string) string {
	_, why := AwayRoot(ctx, lib, files, path)
	return why
}

// AwayRoot is AwayIn with the path of the library folder that cannot be
// reached.
func AwayRoot(ctx context.Context, lib c.FileLookup, files c.Files, path string) (root, why string) {
	marked, err := lib.LibraryDirs(ctx)
	if err != nil {
		return "", ""
	}
	for _, m := range marked {
		if c.Within(path, m.Path) {
			return m.Path, Reach(ctx, files, m.Path)
		}
	}
	return "", ""
}
