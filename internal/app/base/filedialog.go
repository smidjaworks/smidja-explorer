package base

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"reflib/internal/app/apierr"
	"reflib/internal/app/setting"
)

// The kinds of file dialog, each starting where the last one of its kind
// ended.
const (
	DialogList      = "list"      // a list saved as text: the files left unmatched or skipped
	DialogExport    = "export"    // an export to open
	DialogImage     = "image"     // an image to search with (board 72)
	DialogExtension = "extension" // a .smidja-extension to add (board 205)
)

// ExtensionPattern is the filter of an extension's package to add.
const ExtensionPattern = "*.smidja-extension"

// Searched are the formats approved for a picture from outside the library
// to be searched with, by the owner's choice (ADR 0056): each one the
// worker reads as it is. A file of another format is read only through
// the stand-in the app makes of a library file, so from outside it is
// refused, whatever the app can draw (BMP, PSD, camera raw, Krita).
var Searched = []string{"jpg", "jpeg", "jpe", "jfif", "png", "gif", "webp", "avif", "tif", "tiff"}

// ImagePattern is the filter of an image to search with: the formats of
// Searched.
var ImagePattern = "*." + strings.Join(Searched, ";*.")

// keyDialogFolders is the setting with the last folder of each kind of
// file dialog, by kind.
const keyDialogFolders = "dialogFolders"

// ChooseFile asks with the system's dialog, starting in the last folder of
// its kind, and remembers the folder of the answer; a failure is logged
// and taken as cancelled.
func (k *Base) ChooseFile(d FileDialog, kind string) (string, error) {
	if k.PickFile == nil {
		return "", apierr.NotBuilt()
	}
	ctx := context.Background()
	d.Dir = k.dialogFolder(ctx, kind)
	path, err := k.PickFile(d)
	if err != nil {
		logger.Error("file dialog", "err", err)
		return "", nil
	}
	if path != "" {
		k.rememberDialogFolder(ctx, kind, filepath.Dir(path))
	}
	return path, nil
}

// dialogFolder is where a file dialog of the kind starts: the folder the
// last one ended in while it is there, else, for an export, the folder of
// the last export made, else Documents, else the home folder.
func (k *Base) dialogFolder(ctx context.Context, kind string) string {
	if k.Lib != nil {
		folders, err := setting.Read[map[string]string](ctx, k.Lib, keyDialogFolders)
		if dir := folders[kind]; err == nil && dir != "" && k.isFolder(ctx, dir) {
			return dir
		}
	}
	if kind == DialogExport && k.ExportFolder != nil {
		return k.ExportFolder()
	}
	return k.DocumentsFolder()
}

// isFolder says whether path is a folder there now, read as browsing.
func (k *Base) isFolder(ctx context.Context, path string) bool {
	e, err := k.Files.Stat(k.Browsing(ctx), path)
	return err == nil && (e.Dir || e.Link)
}

// DocumentsFolder is the user's Documents, or the home folder where the
// system names none.
func (k *Base) DocumentsFolder() string {
	if places, err := k.Plat.Places(); err == nil {
		for _, p := range places {
			if p.Kind == "known" && p.Name == "Documents" {
				return p.Path
			}
		}
	}
	home, _ := os.UserHomeDir()
	return home
}

// rememberDialogFolder records the folder a dialog of the kind ended in; a
// failed write is logged, as the next dialog then starts in Documents.
func (k *Base) rememberDialogFolder(ctx context.Context, kind, dir string) {
	if k.Lib == nil {
		return
	}
	folders, err := setting.Read[map[string]string](ctx, k.Lib, keyDialogFolders)
	if err != nil {
		logger.Warn("file dialog: read the last folders", "err", err)
		return
	}
	if folders == nil {
		folders = map[string]string{}
	}
	folders[kind] = dir
	if err := setting.Write(ctx, k.Lib, keyDialogFolders, folders); err != nil {
		logger.Warn("file dialog: remember the folder", "err", err)
	}
}
