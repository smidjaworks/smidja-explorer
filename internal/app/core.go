package app

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/index"
)

// Core is what the services work on. main.go builds one and hands it to
// each service; tests build one from the in-memory library and the fake
// platform.
type Core struct {
	Lib  c.Library
	Plat c.Platform
	Scan *index.Scanner
}

func NewCore(lib c.Library, plat c.Platform) *Core {
	return &Core{Lib: lib, Plat: plat, Scan: &index.Scanner{Store: lib}}
}

func fail(code, message string) error { return &api.APIError{Code: code, Message: message} }

// diskError turns an error from reading the disk into what the UI shows.
func diskError(path string, err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fail(api.APINotFound, "This folder does not exist: "+path)
	case errors.Is(err, fs.ErrPermission):
		return fail(api.APIDenied, "This folder cannot be read: "+path)
	case errors.Is(err, context.Canceled):
		return err
	}
	return fail(api.APIFileSystem, "Could not read "+path+": "+err.Error())
}

func ms(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// shownByWebview lists the image formats the webview draws by itself. Every
// other image needs a preview made by the worker.
var shownByWebview = map[string]bool{
	".jpg": true, ".jpeg": true, ".jpe": true, ".jfif": true, ".png": true, ".gif": true,
	".webp": true, ".bmp": true, ".avif": true, ".svg": true, ".ico": true,
}

func fileRow(f c.File) api.FileRow {
	return api.FileRow{
		ID:         int64(f.ID),
		Name:       f.Name,
		Kind:       string(f.Kind),
		Width:      f.Width,
		Height:     f.Height,
		Size:       f.Size,
		CreatedMs:  ms(f.CreatedAt),
		ModifiedMs: ms(f.ModifiedAt),
		Missing:    f.Missing,
		Previewed:  f.Kind == c.KindImage && !shownByWebview[strings.ToLower(filepath.Ext(f.Name))],
	}
}

func (k *Core) dirNode(ctx context.Context, d c.Dir) api.DirNode {
	n := api.DirNode{
		ID:          int64(d.ID),
		Parent:      int64(d.Parent),
		Name:        d.Name,
		Path:        d.Path,
		Library:     d.Library,
		Denied:      d.Denied,
		HasChildren: true, // a guess until the folder has been listed
	}
	if kind, err := k.Plat.DriveKind(d.Path); err == nil {
		n.CanBeLibrary = kind == "fixed"
	}
	if !d.ListedAt.IsZero() {
		kids, _ := k.Lib.ChildDirs(ctx, d.ID)
		n.HasChildren = len(kids) > 0
	}
	return n
}

func (k *Core) dirNodes(ctx context.Context, dirs []c.Dir) []api.DirNode {
	out := make([]api.DirNode, 0, len(dirs))
	for _, d := range dirs {
		out = append(out, k.dirNode(ctx, d))
	}
	return out
}

func fileIDs(ids []int64) []c.FileID {
	out := make([]c.FileID, len(ids))
	for i, id := range ids {
		out[i] = c.FileID(id)
	}
	return out
}
