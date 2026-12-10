package extensions

import (
	"context"
	"path/filepath"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/extensions"
)

// Add without typing a path (boards 189 and 205): Choose… beside Add's
// field opens the system's dialog, and one extension dragged in from
// Explorer, let go on the window anywhere but on a folder, opens Add's
// review of it.

// packageEnding ends the name of an extension's package.
const packageEnding = ".smidja-extension"

// Dragged is the way Add takes paths dragged over the window or dropped on
// it: one .smidja-extension file, or one folder holding a manifest; no Way
// for anything else.
func (x *Extensions) Dragged(ctx context.Context, paths []string) api.ExtensionDrop {
	if len(paths) != 1 || !filepath.IsAbs(paths[0]) {
		return api.ExtensionDrop{}
	}
	path := filepath.Clean(paths[0])
	ctx = x.b.Browsing(ctx)
	e, err := x.b.Files.Stat(ctx, path)
	switch {
	case err != nil:
		return api.ExtensionDrop{}
	case !e.Dir && strings.EqualFold(filepath.Ext(path), packageEnding):
		return api.ExtensionDrop{Path: path, Way: api.ExtensionDropFile}
	case e.Dir && x.holdsManifest(ctx, path):
		return api.ExtensionDrop{Path: path, Way: api.ExtensionDropFolder}
	}
	return api.ExtensionDrop{}
}

// holdsManifest says whether the folder has a manifest by one of its names.
func (x *Extensions) holdsManifest(ctx context.Context, dir string) bool {
	for _, name := range extensions.ManifestNames() {
		if e, err := x.b.Files.Stat(ctx, filepath.Join(dir, name)); err == nil && !e.Dir {
			return true
		}
	}
	return false
}

// ChooseAddFile asks for a .smidja-extension with the system's dialog,
// starting where the last one was chosen; empty when cancelled.
func (s *ExtensionService) ChooseAddFile(title, filter string) (string, error) {
	return s.x.b.ChooseFile(base.FileDialog{Title: title, Name: filter, Pattern: base.ExtensionPattern}, base.DialogExtension)
}

// ChooseAddFolder asks for an extension's folder with the system's folder
// dialog; empty when cancelled, a failure logged and taken as cancelled.
func (s *ExtensionService) ChooseAddFolder(title string) (string, error) {
	if s.x.b.Pick == nil {
		return "", apierr.NotBuilt()
	}
	path, err := s.x.b.Pick(title)
	if err != nil {
		logger.Error("folder dialog", "err", err)
		return "", nil
	}
	return path, nil
}
