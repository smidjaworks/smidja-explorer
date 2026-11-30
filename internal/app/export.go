package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// The export (ADR 0046 §4): one JSON Lines file, written where the owner
// picks and never into a library folder, under a temporary name renamed
// when whole. The files are read exportChunk at a time, each chunk in its
// own read, with a turn at the pause and the governor before each.

// exportChunk is how many files are read and written at a time.
const exportChunk = 1000

// exportLineBytes is about how long a file's line is, for the size an
// export will have.
const exportLineBytes = 300

// exportJob is one export: of the library, or of one collection.
type exportJob struct {
	in   c.CollectionID
	path string
}

// exportWriter is what an export has written so far.
type exportWriter struct {
	vocab   *exportVocab
	body    *exchange.Writer
	tags    map[c.TagID]bool
	batches map[c.BatchID]bool
	files   int
}

// startExport checks where the export goes and starts it.
func (k *Core) startExport(in c.CollectionID, folder, name string) error {
	path, err := k.exportPath(folder, name)
	if err != nil {
		return err
	}
	job := exportJob{in: in, path: path}
	return k.startExchange(api.ExchangeExport, path, func(ctx context.Context) error { return k.runExport(ctx, job) })
}

// exportPath is where the export is written: a full path, not in a library
// folder or the data folder, and not over a file that is there.
func (k *Core) exportPath(folder, name string) (string, error) {
	name = filepath.Base(filepath.Clean(name))
	if !filepath.IsAbs(folder) || name == "." || name == string(filepath.Separator) {
		return "", errPathNotFull()
	}
	path := filepath.Join(folder, name)
	dirs, err := k.Lib.LibraryDirs(context.Background())
	if err != nil {
		return "", storeError(err, errFolderUnknown())
	}
	for _, d := range dirs {
		if c.Within(folder, d.Path) {
			return "", fail(api.APIInvalid, api.ReasonExportInLibrary, "The export is not written into a library folder", map[string]string{"path": folder})
		}
	}
	if _, err := os.Lstat(path); err == nil {
		return "", fail(api.APIInvalid, api.ReasonNameTaken, "A file has this name already", map[string]string{"name": name})
	}
	return path, nil
}

// runExport writes the export.
func (k *Core) runExport(ctx context.Context, job exportJob) error {
	vocab, err := k.readVocab(ctx, job.in)
	if err != nil {
		return err
	}
	ids, err := k.Lib.ExportIDs(ctx, job.in)
	if err != nil {
		return err
	}
	ids = vocab.withAnchors(ids)
	k.setExchange(true, func(x *api.Exchange) { x.State, x.Total = api.ExchangeWriting, len(ids) })
	part, err := exchange.NewPart(job.path)
	if err != nil {
		return exportUnwritten(job.path, err)
	}
	scratch, err := part.TempPart(filepath.Base(job.path) + ".files")
	if err != nil {
		part.Abandon()
		return exportUnwritten(job.path, err)
	}
	defer exchange.DropScratch(scratch)
	w := &exportWriter{vocab: vocab, body: exchange.NewWriter(scratch), tags: map[c.TagID]bool{}, batches: map[c.BatchID]bool{}}
	if err := k.writeFiles(ctx, w, ids); err != nil {
		part.Abandon()
		return err
	}
	result, err := k.finishExport(job, part, scratch, w)
	if err != nil {
		return err
	}
	k.setExchange(true, func(x *api.Exchange) { x.Export = &result })
	return nil
}

// exportUnwritten is a write of the export that failed.
func exportUnwritten(path string, err error) error {
	if errors.Is(err, exchange.ErrExists) {
		return fail(api.APIInvalid, api.ReasonNameTaken, "A file has this name already", map[string]string{"name": filepath.Base(path)})
	}
	return fail(api.APIFileSystem, api.ReasonExportUnwritten, "Could not write the export",
		map[string]string{"path": path, "detail": err.Error()})
}

// writeFiles writes the file lines, a chunk at a time.
func (k *Core) writeFiles(ctx context.Context, w *exportWriter, ids []c.FileID) error {
	for part := range slices.Chunk(ids, exportChunk) {
		if !k.exchangeTurn(ctx) {
			return ctx.Err()
		}
		files, err := k.Lib.ExportFiles(ctx, part)
		if err != nil {
			return err
		}
		for _, f := range files {
			if err := w.body.Write(w.fileLine(f)); err != nil {
				return err
			}
		}
		w.files += len(files)
		done := w.files
		k.setExchange(false, func(x *api.Exchange) { x.Done = done })
	}
	return w.body.Flush()
}

// fileLine is a file as the export writes it, and notes the tags and the
// batch it names.
func (w *exportWriter) fileLine(f c.ExportFile) exchange.File {
	root, rel := w.vocab.roots.place(f.Path)
	w.vocab.roots.count(root)
	line := exchange.File{
		Type: exchange.TypeFile, Root: root, Path: rel, Size: f.Size, MD5: f.MD5,
		Created: unixMs(f.Created), Modified: unixMs(f.Modified), Note: f.Note, Turn: f.Turn,
		Collections: w.vocab.places[f.ID], Batch: int(f.Batch), Answers: w.vocab.answers[f.ID], NotAlike: w.vocab.notAlike[f.ID],
	}
	for _, t := range f.Tags {
		line.Tags = append(line.Tags, exchange.TagMark{Tag: int(t.Tag), State: string(t.State)})
		w.tags[t.Tag] = true
	}
	if f.Batch != 0 {
		w.batches[f.Batch] = true
	}
	for _, s := range f.Sources {
		line.Sources = append(line.Sources, sourceLine(s))
	}
	if f.Origin != nil {
		line.Origin = &exchange.Origin{Zone: f.Origin.Zone, HostURL: f.Origin.HostURL, ReferrerURL: f.Origin.ReferrerURL}
	}
	return line
}

func sourceLine(s c.Source) exchange.Source {
	return exchange.Source{
		Site: s.Site, PostURL: s.PostURL, MediaURL: s.MediaURL, Author: s.Author, AuthorHandle: s.AuthorHandle,
		Caption: s.Caption, Hashtags: s.Hashtags, PostedAt: unixMs(s.PostedAt),
	}
}

// finishExport writes the header and the vocabulary, then the file lines,
// and gives the file its name.
func (k *Core) finishExport(job exportJob, part *exchange.Part, scratch *os.File, w *exportWriter) (api.ExportResult, error) {
	tags := w.tags
	if job.in == 0 {
		tags = nil // every tag of the library
	} else {
		w.vocab.withSeries(tags)
	}
	lines := w.vocab.vocabLines(tags, w.batches)
	header := k.exportHeader(job, w, lines)
	out := exchange.NewWriter(part.File())
	for _, line := range append([]any{header}, lines...) {
		if err := out.Write(line); err != nil {
			part.Abandon()
			return api.ExportResult{}, exportUnwritten(job.path, err)
		}
	}
	err := out.Flush()
	if err == nil {
		err = exchange.CopyInto(part.File(), scratch)
	}
	if err != nil {
		part.Abandon()
		return api.ExportResult{}, exportUnwritten(job.path, err)
	}
	if err := part.Finish(); err != nil {
		return api.ExportResult{}, exportUnwritten(job.path, err)
	}
	result := api.ExportResult{
		Path: job.path, Files: w.files, Tags: header.Counts.Tags, Aliases: header.Counts.Aliases,
		Collections: header.Counts.Collections, Views: header.Counts.Views,
	}
	if info, err := os.Stat(job.path); err == nil {
		result.Bytes = info.Size()
	}
	if job.in == 0 {
		k.recordExport(job.path, time.UnixMilli(header.ExportedAt))
	}
	return result, nil
}

// withSeries adds the series of the characters among the tags.
func (v *exportVocab) withSeries(tags map[c.TagID]bool) {
	for _, t := range v.tags {
		if tags[t.ID] && t.Parent != 0 {
			tags[t.Parent] = true
		}
	}
}

// exportHeader is the first line, counting the lines that follow.
func (k *Core) exportHeader(job exportJob, w *exportWriter, lines []any) exchange.Header {
	h := exchange.Header{
		Format: exchange.Format, Version: exchange.Version, App: k.Version, ExportedAt: time.Now().UnixMilli(),
		Roots: w.vocab.roots.roots, Counts: exchange.Counts{Files: w.files},
	}
	for _, line := range lines {
		switch l := line.(type) {
		case exchange.Tag:
			h.Counts.Tags++
			h.Counts.Aliases += len(l.Aliases)
		case exchange.Collection:
			h.Counts.Collections++
		case exchange.View:
			h.Counts.Views++
		case exchange.Batch:
			h.Counts.Batches++
		}
	}
	if job.in != 0 && len(w.vocab.collections) == 1 {
		h.Collection = w.vocab.collections[0].Name
		if h.Collection == "" {
			h.Collection = w.vocab.collections[0].Builtin
		}
	}
	if h.Roots == nil {
		h.Roots = []exchange.Root{}
	}
	return h
}
