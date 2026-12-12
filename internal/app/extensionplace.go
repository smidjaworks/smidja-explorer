package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// What an extension's view and its form's values are checked against
// (step 4.6): the files the owner sees and those of the extension's
// scope, and a folder field's folder inside the scope.

// extensionRefs answers which of refs the owner sees in the library
// (shown) and which of those lie in the extension's scope.
func (k *Core) extensionRefs(ctx context.Context, scope []c.DirID, refs []c.FileID) (shown, inScope map[c.FileID]bool, err error) {
	s, err := k.scope(ctx, true)
	if err == nil && k.HidesNsfw() {
		err = s.withoutNsfw(ctx) // its view is drawn in the window
	}
	if err != nil || len(refs) == 0 {
		return map[c.FileID]bool{}, map[c.FileID]bool{}, err
	}
	seen, err := k.Lib.QueryIDs(ctx, withOnly(s.limited(c.Query{}), refs))
	if err != nil {
		return nil, nil, err
	}
	dirs, some := extensionDirs(s, scope)
	if !some || len(seen) == 0 {
		return conv.Set(seen), map[c.FileID]bool{}, nil
	}
	in, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: dirs, Recursive: true, InLibrary: true, Only: seen})
	if err != nil {
		return nil, nil, err
	}
	return conv.Set(seen), conv.Set(in), nil
}

// extensionFolderIn says whether path (its library folder's name, then
// the folders below it, as a given file's folder) is a folder of the
// library inside the extension's scope.
func (k *Core) extensionFolderIn(ctx context.Context, scope []c.DirID, path string) (bool, error) {
	s, err := k.scope(ctx, true)
	if err != nil {
		return false, err
	}
	parts := strings.Split(strings.Trim(strings.ReplaceAll(path, `\`, "/"), "/"), "/")
	root, ok := s.byName[strings.ToLower(parts[0])]
	if !ok || slices.Contains(parts[1:], "..") {
		return false, nil
	}
	dirs, some := extensionDirs(s, scope)
	if !some || !slices.Contains(dirs, root.ID) {
		return false, nil
	}
	if len(parts) == 1 {
		return true, nil
	}
	_, err = k.Lib.DirByPath(ctx, filepath.Join(append([]string{root.Path}, parts[1:]...)...))
	if errors.Is(err, c.ErrNoRow) {
		return false, nil
	}
	return err == nil, err
}
