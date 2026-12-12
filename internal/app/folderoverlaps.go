package app

import (
	"context"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The overlaps of the library folders with the data folder and the models
// folder made before they were refused (board 160): said on Settings ›
// Folders until they are gone; nothing is refused or moved for them, and
// the file log decides by the innermost folder meanwhile (board 131).

// FolderOverlaps lists the library folders that overlap the data or the
// models folder.
func (s *SettingsService) FolderOverlaps() ([]api.FolderOverlap, error) {
	return s.core.folderOverlaps(context.Background())
}

// folderOverlaps is every library folder that meets the data or the
// models folder, the data folder's first.
func (k *Core) folderOverlaps(ctx context.Context) ([]api.FolderOverlap, error) {
	libraries, err := k.ShownLibraryDirs(ctx)
	if err != nil {
		return nil, err
	}
	out := []api.FolderOverlap{}
	for _, own := range k.appFolders() {
		for _, library := range libraries {
			if how := c.OverlapOf(own.Folder, library.Path); how != c.Apart {
				own.Library, own.Inside = library.Path, how == c.Inside
				out = append(out, own)
			}
		}
	}
	return out, nil
}

// appFolders is the data folder and the models folder, those set.
func (k *Core) appFolders() []api.FolderOverlap {
	out := []api.FolderOverlap{}
	if k.DataDir != "" {
		out = append(out, api.FolderOverlap{Which: api.OverlapData, Folder: k.DataDir})
	}
	if models := k.ModelsFolder(); models != "" {
		out = append(out, api.FolderOverlap{Which: api.OverlapModels, Folder: models})
	}
	return out
}
