package app

import (
	"context"
	"log"
	"path/filepath"
	"strings"

	c "reflib/internal/contracts"
)

// Where a metadata file goes and what is there: each folder listed once,
// and the app's record of the files it wrote, so a file of its own that
// nobody changed since is told from anyone else's (ADR 0061 §5.4).

// metaChunk is how many pictures are read and written at a time.
const metaChunk = 500

// metaPicture is one picture as its sidecar needs it.
type metaPicture struct {
	id      c.FileID
	path    string
	missing bool
	file    c.File
	export  c.ExportFile
}

// sidecar is the path of the picture's sidecar: picture.png.reflib.json.
func (p metaPicture) sidecar() string { return p.path + c.AppMetaSuffix }

// metaPictures reads the pictures, in the order of their paths; a file
// the library no longer has is left out.
func (k *Core) metaPictures(ctx context.Context, ids []c.FileID) ([]metaPicture, error) {
	exported, err := k.Lib.ExportFiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	rows, err := k.Lib.Files(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := keyed(rows, func(f c.File) c.FileID { return f.ID })
	out := make([]metaPicture, 0, len(exported))
	for _, e := range exported {
		f, ok := byID[e.ID]
		if !ok {
			continue
		}
		out = append(out, metaPicture{id: e.ID, path: e.Path, missing: f.Missing, file: f, export: e})
	}
	return out, nil
}

// What is at a metadata file's place.
type metaState int

const (
	metaNew      metaState = iota // nothing
	metaOurs                      // a file the app wrote, unchanged since
	metaTheirs                    // anyone else's, or the app's changed since
	metaReadOnly                  // the folder or the file is read-only
	metaMissing                   // the picture is not on disk
)

// metaPlace is what is at a place, with the app's record when it wrote it.
type metaPlace struct {
	state metaState
	rec   c.WrittenFile
}

// metaDir is a folder as listed once: its entries by name key, and
// whether it is read-only or could not be read.
type metaDir struct {
	entries  map[string]c.Entry
	readOnly bool // not a folder that can be read; a refused write says read-only
}

// metaLook finds what is at the places of metadata files.
type metaLook struct {
	k       *Core
	dirs    map[string]*metaDir
	written map[string]c.WrittenFile
}

func newMetaLook(k *Core) *metaLook {
	return &metaLook{k: k, dirs: map[string]*metaDir{}, written: map[string]c.WrittenFile{}}
}

// records reads the app's records of the paths.
func (l *metaLook) records(ctx context.Context, paths []string) error {
	got, err := l.k.Lib.WrittenFiles(ctx, paths)
	for key, rec := range got {
		l.written[key] = rec
	}
	return err
}

// dir is a folder, listed the first time it is asked for.
func (l *metaLook) dir(ctx context.Context, path string) *metaDir {
	key := c.PathKey(path)
	if d, ok := l.dirs[key]; ok {
		return d
	}
	d := &metaDir{entries: map[string]c.Entry{}}
	// A folder's read-only attribute does not stop a write on Windows:
	// Explorer sets it on Pictures, Downloads and any folder with a custom
	// icon. Only a write refused (c.ErrDenied) says the folder is read-only.
	if e, err := l.k.Files.Stat(ctx, path); err != nil || !e.Dir {
		d.readOnly = true
	}
	if entries, err := l.k.Files.List(ctx, path); err == nil {
		for _, e := range entries {
			d.entries[c.NameKey(e.Name)] = e
		}
	} else if ctx.Err() == nil {
		log.Printf("metadata files: listing %s: %v", path, err)
	}
	l.dirs[key] = d
	return d
}

// place says what is at the path; missing says the picture is not on disk.
func (l *metaLook) place(ctx context.Context, path string, missing bool) metaPlace {
	if missing || path == "" {
		return metaPlace{state: metaMissing}
	}
	d := l.dir(ctx, filepath.Dir(path))
	e, there := d.entries[c.NameKey(filepath.Base(path))]
	rec, ours := l.written[c.PathKey(path)]
	switch {
	case d.readOnly:
		return metaPlace{state: metaReadOnly}
	case !there:
		return metaPlace{state: metaNew}
	case e.Dir || e.Link || !ours || e.Size != rec.Size || !e.Changed.Equal(rec.Modified):
		return metaPlace{state: metaTheirs}
	case e.ReadOnly:
		return metaPlace{state: metaReadOnly}
	}
	return metaPlace{state: metaOurs, rec: rec}
}

// noted keeps what is at a path now the app has written it.
func (l *metaLook) noted(rec c.WrittenFile, e c.Entry) {
	l.written[c.PathKey(rec.Path)] = rec
	l.dir(context.Background(), filepath.Dir(rec.Path)).entries[c.NameKey(e.Name)] = e
}

// sequencePaths are the paths of the sequences' files, in the folder of
// each one's first step. A sequence whose name another one before it in
// the folder has gets its UID's start after its name (sequenceFileApart),
// so each has a file of its own.
func (k *Core) sequencePaths(ctx context.Context, seqs []c.Sequence) ([]string, error) {
	out := make([]string, 0, len(seqs))
	taken := map[string]bool{}
	for _, s := range seqs {
		path, err := k.Lib.Path(ctx, s.Steps[0].File)
		if err != nil {
			return nil, err
		}
		at := filepath.Join(filepath.Dir(path), sequenceFileName(s))
		if taken[c.PathKey(at)] {
			at = filepath.Join(filepath.Dir(path), sequenceFileApart(s))
		}
		taken[c.PathKey(at)] = true
		out = append(out, at)
	}
	return out, nil
}

// sequenceFileName is the name of a sequence's file: its name, with any
// character a file name cannot hold as "_", then ".sequence.reflib.json";
// a name left empty is the sequence's UID.
func sequenceFileName(s c.Sequence) string {
	return sequenceStem(s) + c.SequenceFileSuffix
}

// sequenceFileApart is the name of the file of a sequence whose name
// another sequence of its folder has: its name and its UID's first eight
// characters.
func sequenceFileApart(s c.Sequence) string {
	return sequenceStem(s) + " " + s.UID[:min(8, len(s.UID))] + c.SequenceFileSuffix
}

// sequenceStem is a sequence's name as a file name holds it.
func sequenceStem(s c.Sequence) string {
	name := strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, s.Name)
	name = strings.TrimRight(strings.TrimSpace(name), ". ")
	if name == "" {
		name = s.UID
	}
	return name
}
