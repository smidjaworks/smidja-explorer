package exchanges

import (
	"cmp"
	"context"
	"path/filepath"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/exchange"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The marks NSFW in an export and an import (ADR 0079). The export is the
// owner's: it holds everything, whatever the window shows, the folders
// marked by their path and a file's own mark as its tag. An import marks
// the folders again before it writes a file, also one that cannot be
// reached now, so nothing of it shows when it is back. The list of the
// files an import did not match is the window's: it leaves out those the
// export says are marked.

// readNsfw reads the marked folders.
func (k *Exchanges) readNsfw(ctx context.Context, v *exportVocab, _ c.CollectionID) error {
	dirs, err := k.Lib.NsfwDirs(ctx)
	v.nsfw = conv.Map(dirs, func(d c.Dir) string { return d.Path })
	return err
}

// nsfwLines are the marked folders, each below its library folder or at its
// path as it is; below, when not nil, keeps those one of the files written
// is in, so an export of one collection names no other.
func (v *exportVocab) nsfwLines(below map[string]bool) []any {
	var out []any
	for _, path := range v.nsfw {
		if below != nil && !below[path] {
			continue
		}
		line := exchange.NsfwFolder{Type: exchange.TypeNsfwFolder}
		line.Root, line.Path = v.roots.placeDir(path)
		out = append(out, line)
	}
	return out
}

// noteNsfw notes the marked folders a file written lies in.
func (w *exportWriter) noteNsfw(path string) {
	for _, dir := range w.vocab.nsfw {
		if c.Within(path, dir) {
			w.nsfw[dir] = true
		}
	}
}

// nsfwHere is where a marked folder of the export is here: below the folder
// chosen for its root, the drive of a folder outside the library among the
// roots; "" below a root left out.
func (job importJob) nsfwHere(line exchange.NsfwFolder) string {
	if line.Root != 0 || job.header.Rest {
		return job.folderHere(line.Root, line.Path)
	}
	for _, r := range job.header.Roots {
		if r.Library || !c.Within(line.Path, r.Path) {
			continue
		}
		rel, err := filepath.Rel(r.Path, line.Path)
		if here, ok := job.here[r.ID]; ok && err == nil {
			return filepath.Join(here, rel)
		}
	}
	return line.Path
}

// settleNsfw marks the export's marked folders here, in the step. The rest
// of an import marks none: the owner may have taken a mark off since.
func (k *Exchanges) settleNsfw(ctx context.Context, step c.StepID, run *importRun) error {
	if run.job.header.Rest {
		return nil
	}
	var ids []c.DirID
	for _, line := range run.vocab.nsfw {
		path := run.job.nsfwHere(line)
		if !filepath.IsAbs(path) || filepath.Dir(path) == path {
			continue // left out, or a drive, which takes no mark
		}
		d, err := k.Lib.EnsureDir(ctx, path)
		if err != nil {
			return err
		}
		if !d.Nsfw {
			ids = append(ids, d.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	defer k.NsfwChanged.Send()
	return k.Lib.SetDirsNsfw(ctx, step, ids, true)
}

// restNsfw are the marked folders where they are here, for the file of the
// lines not matched.
func (w *importWriter) restNsfw() []any {
	var out []any
	for _, line := range w.run.vocab.nsfw {
		if path := w.run.job.nsfwHere(line); path != "" {
			out = append(out, exchange.NsfwFolder{Type: exchange.TypeNsfwFolder, Path: path})
		}
	}
	return out
}

// restMarks is what the file of the lines not matched says of the marks,
// read before its file lines.
type restMarks struct {
	roots map[int]string // where each root is here
	tags  map[int]bool   // the tag NSFW
	dirs  []c.Dir
}

func marksOf(h exchange.Header) *restMarks {
	m := &restMarks{roots: map[int]string{}, tags: map[int]bool{}}
	for _, r := range h.Roots {
		m.roots[r.ID] = r.Path
	}
	return m
}

func (m *restMarks) keep(line exchange.Line) {
	if t := line.Tag; t != nil && tagkey.Fold(t.Name) == tagkey.Fold(c.NsfwName) {
		m.tags[t.ID] = true
	}
	if d := line.NsfwFolder; d != nil {
		m.dirs = append(m.dirs, c.Dir{Path: d.Path})
	}
}

// path is where a file of the list would be here.
func (m *restMarks) path(f *exchange.File) string {
	return filepath.Join(cmp.Or(m.roots[f.Root], string(filepath.Separator)), filepath.FromSlash(f.Path))
}

// hides says whether the list says a file is marked itself or by a folder.
func (m *restMarks) hides(f *exchange.File) bool {
	for _, t := range f.Tags {
		if m.tags[t.Tag] && t.State == string(c.TagConfirmed) {
			return true
		}
	}
	return c.BelowAny(m.path(f), m.dirs)
}

// shownUnmatched leaves out of the list the files marked NSFW while such
// files are hidden: by what the export says of them, or by a folder marked
// here since. at are the files' places here, in the list's order.
func (k *Exchanges) shownUnmatched(ctx context.Context, files []api.UnmatchedFile, at []string) []api.UnmatchedFile {
	hidden := k.HiddenPaths(ctx, at...)
	if len(hidden) == 0 {
		return files
	}
	out := make([]api.UnmatchedFile, 0, len(files))
	for i, f := range files {
		if !hidden[at[i]] {
			out = append(out, f)
		}
	}
	return out
}
