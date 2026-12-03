package app

import (
	"context"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// importsDrop hands a folder from outside the library, dropped alone on a
// library folder without Shift, to the import with tags (board 90, D2):
// the UI opens its dialog with From and Into filled, and nothing is copied
// until the owner says so. It reports whether it took the drop; files, a
// folder of the library, several things or a folder outside the library
// as the place are copied as before (board 23).
func (k *Core) importsDrop(ctx context.Context, sources []string, dest string) bool {
	if len(sources) != 1 || k.emit == nil {
		return false
	}
	from := sources[0]
	if e, err := k.Files.Stat(ctx, from); err != nil || !e.Dir {
		return false
	}
	if k.libraryRootOf(ctx, dest) == "" || k.libraryRootOf(ctx, from) != "" || c.Within(dest, from) {
		return false
	}
	k.emit(api.EvFolderImportDropped, api.FolderImportDrop{From: from, Into: dest})
	return true
}
