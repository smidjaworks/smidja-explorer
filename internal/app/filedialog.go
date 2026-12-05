package app

import (
	"context"
	"log"
	"os"
	"path/filepath"
)

// FileDialog is one question to the system's file dialog: an export to
// open, its filter named Name, or, with Save, where to write a file named
// Name. Dir is the folder the dialog starts in. Pattern is the filter's
// patterns, such as "*.png;*.jpg"; empty is an export's, "*.jsonl".
type FileDialog struct {
	Title   string
	Save    bool
	Name    string
	Dir     string
	Pattern string
}

// The kinds of file dialog, each starting where the last one of its kind
// ended.
const (
	dialogList   = "list"   // a list saved as text: the files left unmatched or skipped
	dialogExport = "export" // an export to open
	dialogImage  = "image"  // an image to search with (board 72)
)

// imagePattern is the filter of an image to search with: the images the
// worker reads.
const imagePattern = "*.jpg;*.jpeg;*.jpe;*.jfif;*.png;*.gif;*.webp;*.bmp;*.avif;*.heic;*.heif;*.tif;*.tiff;*.jxl"

// keyDialogFolders is the setting with the last folder of each kind of
// file dialog, by kind.
const keyDialogFolders = "dialogFolders"

// pickFile asks with the system's dialog, starting in the last folder of
// its kind, and remembers the folder of the answer; a failure is logged
// and taken as cancelled.
func (k *Core) pickFile(d FileDialog, kind string) (string, error) {
	if k.PickFile == nil {
		return "", errNotBuilt()
	}
	ctx := context.Background()
	d.Dir = k.dialogFolder(ctx, kind)
	path, err := k.PickFile(d)
	if err != nil {
		log.Printf("file dialog: %v", err)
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
func (k *Core) dialogFolder(ctx context.Context, kind string) string {
	if k.Lib != nil {
		folders, err := readSetting[map[string]string](ctx, k.Lib, keyDialogFolders)
		if dir := folders[kind]; err == nil && dir != "" && k.isFolder(ctx, dir) {
			return dir
		}
	}
	if kind == dialogExport {
		return k.exportFolder()
	}
	return k.documentsFolder()
}

// isFolder says whether path is a folder there now, read as browsing.
func (k *Core) isFolder(ctx context.Context, path string) bool {
	e, err := k.Files.Stat(k.browsing(ctx), path)
	return err == nil && (e.Dir || e.Link)
}

// documentsFolder is the user's Documents, or the home folder where the
// system names none.
func (k *Core) documentsFolder() string {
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
func (k *Core) rememberDialogFolder(ctx context.Context, kind, dir string) {
	if k.Lib == nil {
		return
	}
	folders, err := readSetting[map[string]string](ctx, k.Lib, keyDialogFolders)
	if err != nil {
		log.Printf("file dialog: read the last folders: %v", err)
		return
	}
	if folders == nil {
		folders = map[string]string{}
	}
	folders[kind] = dir
	if err := writeSetting(ctx, k.Lib, keyDialogFolders, folders); err != nil {
		log.Printf("file dialog: remember the folder: %v", err)
	}
}
