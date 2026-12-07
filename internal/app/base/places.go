package base

import (
	"context"
	"path/filepath"

	"reflib/internal/sites"

	c "reflib/internal/contracts"
)

// The names of the places of the library's files (ADR 0043): the sites,
// the batches', the duplicates' and the sequences' folders.

// Places names the folders of the batches of one answer: their paths, read
// once each, and the library folders they are in.
type Places struct {
	paths map[c.DirID]string
	Roots []c.Dir
}

// NewPlaces starts the names of one answer. Without the library folders a
// folder is named by its whole path.
func (k *Base) NewPlaces(ctx context.Context) *Places {
	roots, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		roots = nil
	}
	return &Places{paths: map[c.DirID]string{}, Roots: roots}
}

// PathOf is a folder's path; empty when the library no longer has it.
func (k *Base) PathOf(ctx context.Context, p *Places, dir c.DirID) string {
	path, ok := p.paths[dir]
	if !ok {
		if d, err := k.Lib.Dir(ctx, dir); err == nil {
			path = d.Path
		}
		p.paths[dir] = path
	}
	return path
}

// PlaceOf is a path inside the innermost library folder that holds it:
// that folder's name and the rest (Refs\Armor); the path itself when none
// holds it.
func PlaceOf(path string, roots []c.Dir) string {
	var in *c.Dir
	for i := range roots {
		if path != "" && c.Within(path, roots[i].Path) && (in == nil || len(roots[i].Path) > len(in.Path)) {
			in = &roots[i]
		}
	}
	if in == nil {
		return path
	}
	rest, err := filepath.Rel(in.Path, path)
	name := in.Name
	if name == "" {
		name = in.Path
	}
	if err != nil || rest == "." {
		return name
	}
	return filepath.Join(name, rest)
}

// SiteName is a site's own name, or "" for none or one the list lacks.
func SiteName(id string) string {
	s, _ := sites.Find(id)
	return s.Name
}
