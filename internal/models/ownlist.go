package models

import (
	"path/filepath"
	"slices"
)

// KnownFiles is every file the app may have written in the models folder
// root for an entry of the built-in catalogue, whether it is there or not:
// each entry's files, a runtime's downloads in their folder, a part of
// each download, the manifest and the pack's record; and the write
// probe's part. The uninstaller takes these and nothing else (ADR 0058):
// the models folder may be one of the owner's, and a folder of the app's
// there that holds anything else is left.
func KnownFiles(root string) ([]string, error) {
	cat, err := BuiltIn()
	if err != nil {
		return nil, err
	}
	out := []string{filepath.Join(root, WriteProbe)}
	for _, e := range cat.Entries {
		out = append(out, entryKnownFiles(root, e)...)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// entryKnownFiles is what KnownFiles lists of one entry.
func entryKnownFiles(root string, e CatalogueEntry) []string {
	var out []string
	for _, f := range ownFiles(e, entryDir(root, e)) {
		out = append(out, f.path, f.path+partSuffix)
	}
	for _, f := range e.Files {
		place := filepath.Join(root, filepath.FromSlash(e.Place(f)))
		out = append(out, place, place+partSuffix)
	}
	return out
}
