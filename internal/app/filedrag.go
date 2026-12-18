package app

import (
	"context"
	"mime"
	"path/filepath"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/feature/outside"
	"reflib/internal/formats"

	c "reflib/internal/contracts"
)

// Files dragged in from Explorer over the window (api.FileDrag): the shell
// takes the drag, since the web view does not, and the page answers whether
// the place under the pointer takes the files.

var _ api.FileDragAPI = (*AppService)(nil)

// FileDragTaken keeps the page's answer for the pointer's next move.
func (s *AppService) FileDragTaken(taken bool) error {
	s.core.DragTaken.Store(taken)
	return nil
}

// DraggedTypes are the media types of the paths, as a browser would give
// them for files dragged from Explorer: an image the app reads is image/…,
// whatever the system's table says; a path with no extension, as a folder
// mostly has, or one the table lacks, is empty. The page reads them before
// the drop, to say what it would do; on the drop Go decides from the paths.
func DraggedTypes(paths []string) []string {
	types := make([]string, len(paths))
	for i, p := range paths {
		types[i] = draggedType(p)
	}
	return types
}

func draggedType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == "" {
		return ""
	}
	known, _, _ := strings.Cut(strings.ToLower(mime.TypeByExtension(ext)), ";")
	if formats.App().KindOf(path) == c.KindImage && !strings.HasPrefix(known, "image/") {
		return "image/" + ext[1:]
	}
	if formats.App().KindOf(path) != c.KindImage && strings.HasPrefix(known, "image/") {
		return "application/octet-stream" // an image the app does not read is not one to search with
	}
	return known
}

// DragUnsearched says whether an image dragged cannot be searched with: one
// outside the library of a format not approved (base.Searched, ADR 0056).
// The search field's hint says so before the drop (board 72); a file that
// is no image has its type say so.
func (k *Core) DragUnsearched(ctx context.Context, paths []string) bool {
	listed := map[string]map[string]c.FileID{}
	for _, p := range paths {
		if !strings.HasPrefix(draggedType(p), "image/") || outside.Approved(p) {
			continue
		}
		if _, ok := k.libraryFile(ctx, listed, p); !ok {
			return true
		}
	}
	return false
}

// DraggedExtension is the way Add takes what is dragged over the window or
// dropped on it, when it is one .smidja-extension or one extension's
// folder (board 189, 3); no Way otherwise, or before the extensions are
// ready.
func (k *Core) DraggedExtension(ctx context.Context, paths []string) api.ExtensionDrop {
	if k.Extensions == nil {
		return api.ExtensionDrop{}
	}
	return k.Extensions.Dragged(ctx, paths)
}

// RefusedOutside is the drop on the search field that could not be taken,
// with the reason: no Outside to hold it, as without the models.
func RefusedOutside(reason string) api.OutsideDrop {
	return api.OutsideDrop{Image: api.OutsideImage{Files: []int64{}}, Reason: reason, Values: map[string]string{}}
}
