package sources

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	c "reflib/internal/contracts"
)

// maxSidecar bounds what is read of a sidecar file.
const maxSidecar = 1 << 20

// sidecarNames are the names a sidecar of an image may have, by format,
// in the order looked for: the image's name without its ending, then with
// it (gallery-dl writes "picture.png.json").
var sidecarNames = []struct {
	format string
	names  func(stem, base string) []string
}{
	{FormatText, func(stem, base string) []string { return []string{stem + ".txt", base + ".txt"} }},
	{FormatJSON, func(stem, base string) []string { return []string{stem + ".json", base + ".json"} }},
	{FormatYAML, func(stem, base string) []string {
		return []string{stem + ".yaml", stem + ".yml", base + ".yaml", base + ".yml"}
	}},
}

// Reader reads the sources of library files and saves what it found.
type Reader struct {
	Lib     c.Library
	Origins c.OriginReader
}

// Pass is one run of the reader over files; it lists each folder once.
type Pass struct {
	r     Reader
	names map[string]map[string]string // folder -> lower-case name -> name
}

// NewPass starts a pass.
func (r Reader) NewPass() *Pass { return &Pass{r: r, names: map[string]map[string]string{}} }

// Read reads the files and saves each read. A file whose origin cannot be
// read now (its drive went, say) is skipped and left unread; skipped says
// how many were. A file no longer stored is passed over.
func (p *Pass) Read(ctx context.Context, ids []c.FileID) (skipped int, err error) {
	files, err := p.r.Lib.Files(ctx, ids)
	if err != nil {
		return 0, err
	}
	for _, f := range files {
		if ctx.Err() != nil {
			return skipped, ctx.Err()
		}
		if f.Missing || !f.DeletedAt.IsZero() {
			continue
		}
		ok, err := p.one(ctx, f)
		if err != nil {
			return skipped, err
		}
		if !ok {
			skipped++
		}
	}
	return skipped, nil
}

// one reads one file and saves the read; ok is false when it was skipped.
func (p *Pass) one(ctx context.Context, f c.File) (bool, error) {
	path, err := p.r.Lib.Path(ctx, f.ID)
	if err != nil {
		return false, ignoreGone(err)
	}
	o, has, readable := p.origin(path)
	if !readable {
		return false, nil
	}
	in := Input{File: f.ID, Name: f.Name, MD5: strings.ToLower(f.MD5), Origin: o, HasOrigin: has, Sidecars: p.sidecars(path)}
	return true, ignoreGone(p.r.Lib.SaveSourceRead(ctx, Derive(in)))
}

// origin reads what Windows recorded at download; readable is false when
// the stream cannot be read now, as on a drive that went away.
func (p *Pass) origin(path string) (o c.Origin, has, readable bool) {
	o, has, err := p.r.Origins.ReadOrigin(path)
	return o, has, err == nil
}

// ignoreGone passes over a file deleted from the library meanwhile.
func ignoreGone(err error) error {
	if errors.Is(err, c.ErrNoRow) {
		return nil
	}
	return err
}

// sidecars reads the sidecar files beside the file at path, one of each
// format at most, leaving out those that say nothing.
func (p *Pass) sidecars(path string) []Sidecar {
	dir, base := filepath.Split(path)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	names := p.list(dir)
	out := []Sidecar{}
	for _, f := range sidecarNames {
		for _, name := range f.names(stem, base) {
			real, ok := names[strings.ToLower(name)]
			if !ok || strings.EqualFold(name, base) {
				continue
			}
			text, err := readLimited(filepath.Join(dir, real))
			if err != nil {
				continue
			}
			if s := Parse(f.format, text); !s.Empty() {
				out = append(out, s)
			}
			break
		}
	}
	return out
}

// list is the names in a folder by their lower-case form, read once a pass.
func (p *Pass) list(dir string) map[string]string {
	if names, ok := p.names[dir]; ok {
		return names
	}
	names := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				names[strings.ToLower(e.Name())] = e.Name()
			}
		}
	}
	p.names[dir] = names
	return names
}

// readLimited reads at most maxSidecar bytes of a file as text.
func readLimited(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxSidecar))
	return string(b), err
}

// Group groups into batches the files read that were created from from to
// to, with the batches around them; a zero from and to group the whole
// library. It reaches Gap beyond each end, where a file may join.
func Group(ctx context.Context, lib c.SourceReadStore, from, to time.Time) error {
	if !from.IsZero() {
		from = from.Add(-Gap)
	}
	if !to.IsZero() {
		to = to.Add(Gap)
	}
	items, err := lib.BatchItems(ctx, from, to)
	if err != nil {
		return err
	}
	groups := Split(items, Gap)
	scope := Assign(groups, items)
	return lib.SaveBatches(ctx, scope, groups)
}
