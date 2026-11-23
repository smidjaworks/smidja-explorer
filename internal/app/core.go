package app

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/index"

	c "reflib/internal/contracts"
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
		n.HasChildren = false
		for _, kid := range kids {
			n.HasChildren = n.HasChildren || !kid.Missing
		}
	}
	return n
}

func (k *Core) dirNodes(ctx context.Context, dirs []c.Dir) []api.DirNode {
	return mapSlice(dirs, func(d c.Dir) api.DirNode { return k.dirNode(ctx, d) })
}

// childDirs returns the subfolders that are on disk, as the UI shows them.
func (k *Core) childDirs(ctx context.Context, parent c.DirID) ([]api.DirNode, error) {
	kids, err := k.Lib.ChildDirs(ctx, parent)
	if err != nil {
		return nil, err
	}
	present := kids[:0:0]
	for _, d := range kids {
		if !d.Missing {
			present = append(present, d)
		}
	}
	return k.dirNodes(ctx, present), nil
}

// ancestors returns the folders from the drive root down to d, d included.
// A parent that is no longer known ends the chain early.
func (k *Core) ancestors(ctx context.Context, d c.Dir) []c.Dir {
	chain := []c.Dir{d}
	for at := d; at.Parent != 0; {
		up, err := k.Lib.Dir(ctx, at.Parent)
		if err != nil {
			break
		}
		chain = append([]c.Dir{up}, chain...)
		at = up
	}
	return chain
}
