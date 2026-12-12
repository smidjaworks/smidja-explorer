package app

import (
	"context"

	"reflib/internal/app/feature/datafolder"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The data folder's ties to the rest of the app (ADR 0069 step 17): what
// Settings › Storage reads of the thumbnails, the vectors and the
// duplicates, and the calls of the App and Settings services that are the
// data folder's.

// useData makes the data folder over the base and hands it what Settings
// › Storage reads of the rest of the app, read at each call.
func (k *Core) useData() {
	k.Data = datafolder.NewData(k.Base)
	k.ThumbBytes = func(ctx context.Context) (*c.ThumbBytes, error) {
		if k.Thumbs == nil || k.Thumbs.Store == nil {
			return nil, nil
		}
		b, err := k.Thumbs.Store.Bytes(ctx)
		if err != nil {
			return nil, err
		}
		return &b, nil
	}
	k.HeldModels = func(ctx context.Context) ([]string, error) {
		if k.Cleanup == nil {
			return nil, nil
		}
		return k.Cleanup.HeldModels(ctx)
	}
	k.TextBytes = func(ctx context.Context) (map[string]int64, error) {
		if k.Texts == nil {
			return nil, nil
		}
		return k.Texts.ModelBytes(ctx)
	}
	k.DuplicateGroups = k.Duplicates.ShownGroups
}

// DataFolder says where the data folder is and how much its databases hold,
// and names the old one a move kept while it still holds databases.
func (s *AppService) DataFolder() (api.DataFolderInfo, error) { return s.core.Info() }

// OpenDataFolder opens the data folder in the file manager.
func (s *AppService) OpenDataFolder() error { return s.core.OpenFolder() }

// ChooseDataFolder asks for a folder to move the data folder to and checks
// it. Nothing is recorded yet.
func (s *AppService) ChooseDataFolder(title string) (api.MoveTarget, error) {
	return s.core.ChooseTarget(title)
}

// MoveDataFolder records the move in the bootstrap file and starts the app
// again; the copy is made at that start, before any database is opened.
func (s *AppService) MoveDataFolder(path string) error { return s.core.MoveTo(path) }

// OpenKeptCopy opens the old data folder a move kept.
func (s *AppService) OpenKeptCopy() error { return s.core.OpenKeptCopy() }

// HideKeptCopy stops naming the old data folder. The folder is not touched.
func (s *AppService) HideKeptCopy() error { return s.core.HideKeptCopy() }

// LibraryHealth is the last check of library.db, a full check running, and
// what the start did to a damaged file.
func (s *AppService) LibraryHealth() (api.LibraryHealth, error) { return s.core.LibraryHealth() }

// CheckLibrary starts the full check of library.db.
func (s *AppService) CheckLibrary() error { return s.core.CheckLibrary() }

// The Settings service answers the copies' calls too.
var _ api.CopiesAPI = (*SettingsService)(nil)

// LibraryCopies is the copies of library.db as the settings show them.
func (s *SettingsService) LibraryCopies() (api.LibraryCopies, error) {
	return s.core.LibraryCopies()
}

// SetLibraryCopies stores how often library.db is copied and how many
// copies are kept.
func (s *SettingsService) SetLibraryCopies(next api.CopySettings) error {
	return s.core.SetLibraryCopies(next)
}

// SetCopiesFolder has the scheduled copies go to the folder at path; ""
// beside library.db.
func (s *SettingsService) SetCopiesFolder(path string) error { return s.core.SetCopiesFolder(path) }

// CopyLibraryNow makes a copy of library.db now, in the background.
func (s *SettingsService) CopyLibraryNow() error { return s.core.CopyLibraryNow() }

// CopyList is every copy of library.db, newest first.
func (s *SettingsService) CopyList() ([]api.LibraryCopy, error) { return s.core.CopyList() }

// RestoreAtNextStart writes the restore of the copy at path for the next
// start; with restart the app quits and starts again now.
func (s *SettingsService) RestoreAtNextStart(path string, restart bool) error {
	return s.core.RestoreAtNextStart(path, restart)
}

// CancelRestore clears a restore that waits for the next start.
func (s *SettingsService) CancelRestore() error { return s.core.CancelRestore() }
