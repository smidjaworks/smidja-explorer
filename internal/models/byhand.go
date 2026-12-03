package models

import (
	"context"
	"os"
	"path/filepath"

	"reflib/internal/api"
	c "reflib/internal/contracts"
)

// Files got by hand (board 87, ADR 0047 §11): where each of an entry's
// files goes, and which are there already. They are looked at by size
// only, which costs a stat each, when the screen is read (the tab opens,
// a model changes, "Check for new models" ends); they are hashed only when
// the owner accepts, by the download, which takes a whole file as it is
// and fetches nothing for it.

// DetailInPlace is a download's detail while it takes files that were all
// in place: nothing is fetched, each is hashed.
const DetailInPlace = "in_place"

// handDir is the folder an entry's files go in by hand: a model's own, or
// the pack's folder for its archives.
func handDir(root string, e CatalogueEntry) string {
	if e.Kind == KindRuntime {
		return filepath.Join(entryDir(root, e), archiveDir)
	}
	return entryDir(root, e)
}

// foundBySize is what is at a file's place: the file at its size, nothing,
// or a file of another size, which is not ours to replace.
func foundBySize(f File, dir string) string {
	info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f.Name)))
	switch {
	case err != nil:
		return api.FileMissing
	case info.IsDir() || info.Size() != f.Size:
		return api.FileInTheWay
	}
	return api.FileInPlace
}

// handFiles are an entry's downloads as the screen lists them, each with
// what is in its place when look is set.
func handFiles(e CatalogueEntry, dir string, look bool) []api.ModelFileDTO {
	out := make([]api.ModelFileDTO, 0, len(e.Files))
	for _, f := range e.Files {
		d := api.ModelFileDTO{Name: f.Name, Size: f.Size, URL: f.URL, SHA256: f.SHA256}
		if look {
			d.Found = foundBySize(f, dir)
		}
		out = append(out, d)
	}
	return out
}

// inPlace sums up the files found: none, some or all in place, and the
// first file in the way.
func inPlace(files []api.ModelFileDTO) (state, inTheWay string) {
	placed := 0
	for _, f := range files {
		switch f.Found {
		case api.FileInPlace:
			placed++
		case api.FileInTheWay:
			if inTheWay == "" {
				inTheWay = f.Name
			}
		}
	}
	switch {
	case placed == 0:
		return api.InPlaceNone, inTheWay
	case placed == len(files):
		return api.InPlaceAll, inTheWay
	}
	return api.InPlaceSome, inTheWay
}

// allInPlace says whether every file of an entry is in dir at its size.
func allInPlace(e CatalogueEntry, dir string) bool {
	state, _ := inPlace(handFiles(e, dir, true))
	return state == api.InPlaceAll
}

// withFiles adds to a DTO where its files go and, for an entry not
// installed, which are there.
func withFiles(d *api.ModelDTO, e CatalogueEntry, root string) {
	dir := handDir(root, e)
	look := d.State == ""
	d.Folder, d.Files = dir, handFiles(e, dir, look)
	if look {
		d.InPlace, d.InTheWay = inPlace(d.Files)
	}
}

// ShowFiles opens in Explorer the folder an entry's files go in by hand,
// making it first, so the owner can put them there.
func (m *Manager) ShowFiles(ctx context.Context, id string) error {
	e, ok := m.Catalogue().Entry(id)
	if !ok {
		return errUnknown(id)
	}
	root, err := m.root(ctx)
	if err != nil {
		return err
	}
	dir := handDir(root, e)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return errFolder(FolderReadOnly, root)
	}
	return m.files.OpenWithSystem(c.Acting(ctx, c.ByOpen, ""), dir)
}
