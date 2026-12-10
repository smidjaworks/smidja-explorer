package sources

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf16"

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

// Stores are the stores the reader reads and writes: the files and where
// they are, what is read from them, and the artists' tags and aliases.
type Stores interface {
	c.FileLookup
	c.SourceReadStore
	c.TagNames
}

// Reader reads the sources of library files and saves what it found.
type Reader struct {
	Lib Stores
	// Files is the owner's files: the origins, the folders and the sidecars
	// are read through it (ADR 0050).
	Files c.Files
	// Fatal says whether an error ends the pass rather than failing one
	// file: a full disk, a write the store refuses. nil names none.
	Fatal func(error) bool
	// Extra are the extensions' claims of files kept as their results
	// (step 2.3), by file; nil reads none.
	Extra func(ctx context.Context, files []c.FileID) (map[c.FileID][]Extra, error)
	// Versions are the extensions that find sources, each
	// "<id>@<version>", folded into the reads' version (VersionWith); nil
	// folds none.
	Versions func(ctx context.Context) ([]string, error)
}

// Pass is one run of the reader over files; it lists each folder once.
type Pass struct {
	r       Reader
	names   map[string]map[string]string // folder -> lower-case name -> name
	artists map[string]bool              // the known artists' keys, read once a pass; nil until then
	version string                       // the reads' version, read once a pass; "" until then
	extra   map[c.FileID][]Extra         // the extensions' claims of the chunk being read
}

// NewPass starts a pass.
func (r Reader) NewPass() *Pass { return &Pass{r: r, names: map[string]map[string]string{}} }

// Tally counts what a pass did with the files it was given: read and
// saved, skipped for now (their origin cannot be read), or failed (the
// read could not be saved).
type Tally struct {
	Read, Skipped, Failed int
}

// Add counts o in t as well.
func (t *Tally) Add(o Tally) {
	t.Read, t.Skipped, t.Failed = t.Read+o.Read, t.Skipped+o.Skipped, t.Failed+o.Failed
}

// Read reads the files and saves each read. A file whose origin cannot be
// read now (its drive went, say) is skipped and left unread. A file whose
// read cannot be saved fails alone and stays unread; only an error Fatal
// names ends the pass. A file no longer stored is passed over.
func (p *Pass) Read(ctx context.Context, ids []c.FileID) (Tally, error) {
	var t Tally
	files, err := p.r.Lib.Files(ctx, ids)
	if err != nil {
		return t, err
	}
	if err := p.knownArtists(ctx); err != nil {
		return t, err
	}
	if err := p.readVersion(ctx); err != nil {
		return t, err
	}
	if p.extra, err = p.extras(ctx, ids); err != nil {
		return t, err
	}
	for _, f := range files {
		if ctx.Err() != nil {
			return t, ctx.Err()
		}
		if f.Missing || !f.DeletedAt.IsZero() {
			continue
		}
		if err := p.count(ctx, f, &t); err != nil {
			return t, err
		}
	}
	return t, nil
}

// count reads one file and counts how it went. An error of the file's own
// is logged and counted as failed; an error that ends the pass is returned.
func (p *Pass) count(ctx context.Context, f c.File, t *Tally) error {
	ok, err := p.one(ctx, f)
	switch {
	case err == nil && ok:
		t.Read++
	case err == nil:
		t.Skipped++
	case ctx.Err() != nil:
		return ctx.Err()
	case p.r.Fatal != nil && p.r.Fatal(err):
		return err
	default:
		logger.Warn("read a file", "id", f.ID, "file", f.Name, "err", err)
		t.Failed++
	}
	return nil
}

// one reads one file and saves the read; ok is false when it was skipped.
func (p *Pass) one(ctx context.Context, f c.File) (bool, error) {
	path, err := p.r.Lib.Path(ctx, f.ID)
	if err != nil {
		return false, ignoreGone(err)
	}
	o, has, readable := p.origin(ctx, path)
	if !readable {
		return false, nil
	}
	in := Input{
		File: f.ID, Name: f.Name, MD5: strings.ToLower(f.MD5), Origin: o, HasOrigin: has,
		Sidecars: p.sidecars(ctx, path), Artists: p.artists, Extra: p.extra[f.ID],
	}
	r := Derive(in)
	r.Version = p.version
	return true, ignoreGone(p.r.Lib.SaveSourceRead(ctx, r))
}

// knownArtists reads the keys of the artists the library knows, once a
// pass: the names of the artist tags and their other names.
func (p *Pass) knownArtists(ctx context.Context) error {
	if p.artists != nil {
		return nil
	}
	tags, err := p.r.Lib.Tags(ctx, c.TagArtist)
	if err != nil {
		return err
	}
	aliases, err := p.r.Lib.Aliases(ctx)
	if err != nil {
		return err
	}
	p.artists = KnownArtists(tags, aliases)
	return nil
}

// origin reads what Windows recorded at download; readable is false when
// the stream cannot be read now, as on a drive that went away.
func (p *Pass) origin(ctx context.Context, path string) (o c.Origin, has, readable bool) {
	o, has, err := p.r.Files.ReadOrigin(ctx, path)
	o.HostURL, o.ReferrerURL = noNul(o.HostURL), noNul(o.ReferrerURL)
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
func (p *Pass) sidecars(ctx context.Context, path string) []Sidecar {
	named := p.Sidecars(ctx, path)
	out := make([]Sidecar, 0, len(named))
	for _, n := range named {
		out = append(out, n.Sidecar)
	}
	return out
}

// NamedSidecar is a sidecar file read, with its name.
type NamedSidecar struct {
	Name string
	Sidecar
}

// Sidecars are the sidecar files beside the file at path, read as the
// pass reads them, each with its file's name: what an extension is given
// with file.sources.
func (p *Pass) Sidecars(ctx context.Context, path string) []NamedSidecar {
	dir, base := filepath.Split(path)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	names := p.list(ctx, dir)
	out := []NamedSidecar{}
	for _, f := range sidecarNames {
		for _, name := range f.names(stem, base) {
			real, ok := names[c.NameKey(name)]
			// The app's own metadata files are never read back as
			// sidecars (ADR 0061 §5.2).
			if !ok || strings.EqualFold(name, base) || c.IsAppMetaFile(name) {
				continue
			}
			text, err := p.readLimited(ctx, filepath.Join(dir, real))
			if err != nil {
				continue
			}
			if s := Parse(f.format, text); !s.Empty() {
				out = append(out, NamedSidecar{Name: real, Sidecar: s})
			}
			break
		}
	}
	return out
}

// list is the names in a folder by their lower-case form, read once a pass.
func (p *Pass) list(ctx context.Context, dir string) map[string]string {
	if names, ok := p.names[dir]; ok {
		return names
	}
	names := map[string]string{}
	entries, err := p.r.Files.List(ctx, dir)
	if err == nil {
		for _, e := range entries {
			if !e.Dir {
				names[c.NameKey(e.Name)] = e.Name
			}
		}
	}
	p.names[dir] = names
	return names
}

// readLimited reads at most maxSidecar bytes of a file as text.
func (p *Pass) readLimited(ctx context.Context, path string) (string, error) {
	f, err := p.r.Files.Open(ctx, path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxSidecar))
	return decodeText(b), err
}

// decodeText is a file's bytes as text: UTF-16 with a byte order mark, as
// some Windows tools write, or else UTF-8 as it is.
func decodeText(b []byte) string {
	var order binary.ByteOrder
	switch {
	case bytes.HasPrefix(b, []byte{0xFF, 0xFE}):
		order = binary.LittleEndian
	case bytes.HasPrefix(b, []byte{0xFE, 0xFF}):
		order = binary.BigEndian
	default:
		return string(b)
	}
	units := make([]uint16, 0, len(b)/2)
	for i := 2; i+1 < len(b); i += 2 {
		units = append(units, order.Uint16(b[i:]))
	}
	return string(utf16.Decode(units))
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
