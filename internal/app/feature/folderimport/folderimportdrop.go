package folderimport

import (
	"context"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// ImportsDrop hands a folder from outside the library, dropped alone on a
// library folder without Shift, to the import with tags (board 90, D2):
// the UI opens its dialog with From and Into filled, and nothing is copied
// until the owner says so. It reports whether it took the drop; files, a
// folder of the library, several things or a folder outside the library
// as the place are copied as before (board 23).
func (k *Importing) ImportsDrop(ctx context.Context, sources []string, dest string) bool {
	if len(sources) != 1 || k.Emit == nil {
		return false
	}
	from := sources[0]
	if e, err := k.Files.Stat(ctx, from); err != nil || !e.Dir {
		return false
	}
	if k.LibraryRootOf(ctx, dest) == "" || k.LibraryRootOf(ctx, from) != "" || c.Within(dest, from) {
		return false
	}
	k.Emit(api.EvFolderImportDropped, api.FolderImportDrop{From: from, Into: dest})
	return true
}
