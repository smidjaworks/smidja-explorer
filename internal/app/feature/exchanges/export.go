package exchanges

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/exchange"
	"reflib/internal/facts"

	c "reflib/internal/contracts"
)

// The export (ADR 0046 §4): one JSON Lines file, written where the owner
// picks and never into a library folder, through Files.CreateNew (ADR 0050):
// under a part name of its own, given its name when whole and only if the
// name is still free, so no file of the owner's is emptied or replaced. The files are read exportChunk at a time, each chunk in its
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
	written map[c.FileID]bool // the files of the file lines
	nsfw    map[string]bool   // the marked folders they lie in
	answers faceAnswers       // about the faces of the chunk written
	files   int
}

// startExport checks where the export goes and starts it.
func (k *Exchanges) startExport(in c.CollectionID, folder, name string) error {
	asked := k.Run.Acting(context.Background(), c.ByExport, api.JobExport)
	path, err := k.exportPath(asked, folder, name)
	if err != nil {
		return err
	}
	job := exportJob{in: in, path: path}
	return k.Start(asked, api.ExchangeExport, path, func(ctx context.Context) error { return k.runExport(ctx, job) })
}

// exportPath is where the export is written: a full path, not in a library
// folder or the data folder, and not over a file that is there.
func (k *Exchanges) exportPath(ctx context.Context, folder, name string) (string, error) {
	name = filepath.Base(filepath.Clean(name))
	if !filepath.IsAbs(folder) || name == "." || name == string(filepath.Separator) {
		return "", apierr.PathNotFull()
	}
	path := filepath.Join(folder, name)
	dirs, err := k.Lib.LibraryDirs(ctx)
	if err != nil {
		return "", apierr.Store(err, apierr.FolderUnknown())
	}
	for _, d := range dirs {
		if c.Within(folder, d.Path) {
			return "", apierr.New(api.APIInvalid, api.ReasonExportInLibrary, "The export is not written into a library folder", map[string]string{api.ValuePath: folder})
		}
	}
	if _, err := k.Files.Stat(ctx, path); err == nil {
		return "", apierr.NameTaken(name)
	}
	return path, nil
}

// runExport writes the export.
func (k *Exchanges) runExport(ctx context.Context, job exportJob) error {
	vocab, err := k.readVocab(ctx, job.in)
	if err != nil {
		return err
	}
	ids, err := k.Lib.ExportIDs(ctx, job.in)
	if err != nil {
		return err
	}
	if job.in == 0 { // the steps of the confirmed sequences, as files of the owner's work
		ids = slices.Compact(slices.Sorted(slices.Values(append(ids, vocab.stepFiles()...))))
	}
	k.Set(true, func(x *api.Exchange) { x.State, x.Total = api.ExchangeWriting, len(ids) })
	part, err := k.Files.CreateNew(ctx, job.path)
	if err != nil {
		return exportUnwritten(job.path, err)
	}
	scratch, err := k.NewScratch()
	if err != nil {
		part.Abandon()
		return exportUnwritten(job.path, err)
	}
	defer base.DropScratch(scratch)
	w := &exportWriter{
		vocab: vocab, body: exchange.NewWriter(scratch), tags: map[c.TagID]bool{}, batches: map[c.BatchID]bool{},
		written: map[c.FileID]bool{}, nsfw: map[string]bool{},
	}
	if err := k.writeFiles(ctx, w, ids); err != nil {
		part.Abandon()
		return err
	}
	result, err := k.finishExport(job, part, scratch, w)
	if err != nil {
		return err
	}
	k.Set(true, func(x *api.Exchange) { x.Export = &result })
	return nil
}

// exportUnwritten is a write of the export that failed.
func exportUnwritten(path string, err error) error {
	if errors.Is(err, c.ErrNameTaken) {
		return apierr.NameTaken(filepath.Base(path))
	}
	return apierr.New(api.APIFileSystem, api.ReasonExportUnwritten, "Could not write the export",
		map[string]string{api.ValuePath: path, api.ValueDetail: err.Error()})
}

// writeFiles writes the file lines, a chunk at a time.
func (k *Exchanges) writeFiles(ctx context.Context, w *exportWriter, ids []c.FileID) error {
	for part := range slices.Chunk(ids, exportChunk) {
		if !k.Turn(ctx) {
			return ctx.Err()
		}
		files, err := k.Lib.ExportFiles(ctx, part)
		if err != nil {
			return err
		}
		if w.answers, err = k.readFaceAnswers(ctx, part); err != nil {
			return err
		}
		for _, f := range files {
			if err := w.body.Write(w.fileLine(f)); err != nil {
				return err
			}
			w.written[f.ID] = true
		}
		w.files += len(files)
		done := w.files
		k.Set(false, func(x *api.Exchange) { x.Done = done })
	}
	return w.body.Flush()
}

// fileLine is a file as the export writes it, a view of its facts (ADR
// 0066) with its place and the vocabulary's parts, and notes the tags and
// the batch it names.
func (w *exportWriter) fileLine(f c.ExportFile) exchange.File {
	root, rel := w.vocab.roots.place(f.Path)
	w.vocab.roots.count(root)
	fact := base.FileFacts(f, c.File{})
	if f.Own.Text != "" {
		fact.Description = &facts.Description{Text: f.Own.Text, By: facts.ByOwner, At: f.Own.At}
	}
	line := exchange.FileLineOf(fact)
	line.Root, line.Path = root, rel
	line.Collections, line.Answers, line.NotAlike = w.vocab.places[f.ID], w.vocab.answers[f.ID], w.vocab.notAlike[f.ID]
	line.NotSequence = w.vocab.notSequence[f.ID]
	w.putFaces(&line, f.ID)
	for _, t := range f.Tags {
		w.tags[t.Tag] = true
	}
	w.noteNsfw(f.Path)
	if f.Batch != 0 {
		w.batches[f.Batch] = true
	}
	return line
}

// finishExport writes the header and the vocabulary, then the file lines,
// and gives the file its name. A failure drops the part.
func (k *Exchanges) finishExport(job exportJob, part c.NewFile, scratch *os.File, w *exportWriter) (api.ExportResult, error) {
	tags, marked := w.tags, w.nsfw
	if job.in == 0 {
		tags, marked = nil, nil // every tag and marked folder of the library
	} else {
		w.vocab.withSeries(tags)
	}
	lines := append(w.vocab.vocabLines(tags, w.batches), w.vocab.sequenceLines(w.written)...)
	lines = append(lines, w.vocab.nsfwLines(marked)...)
	header := k.exportHeader(job, w, lines)
	counted := &countingWriter{w: part}
	if err := writeExport(counted, scratch, append([]any{header}, lines...)); err != nil {
		part.Abandon()
		return api.ExportResult{}, exportUnwritten(job.path, err)
	}
	if err := part.Commit(); err != nil {
		return api.ExportResult{}, exportUnwritten(job.path, err)
	}
	result := api.ExportResult{
		Path: job.path, Files: w.files, Tags: header.Counts.Tags, Aliases: header.Counts.Aliases,
		Collections: header.Counts.Collections, Views: header.Counts.Views, Bytes: counted.n,
	}
	if job.in == 0 {
		k.recordExport(job.path, time.UnixMilli(header.ExportedAt))
	}
	return result, nil
}

// writeExport writes the header and vocabulary lines, then the file lines
// the scratch holds.
func writeExport(to io.Writer, scratch *os.File, lines []any) error {
	out := exchange.NewWriter(to)
	for _, line := range lines {
		if err := out.Write(line); err != nil {
			return err
		}
	}
	if err := out.Flush(); err != nil {
		return err
	}
	return base.CopyScratch(to, scratch)
}

// countingWriter counts the bytes written through it.
type countingWriter struct {
	w io.Writer
	n int64
}

func (cw *countingWriter) Write(p []byte) (int, error) {
	n, err := cw.w.Write(p)
	cw.n += int64(n)
	return n, err
}

// withSeries adds the series of the characters among the tags.
func (v *exportVocab) withSeries(tags map[c.TagID]bool) {
	for _, t := range v.tags {
		if tags[t.ID] {
			for _, s := range t.Series {
				tags[s] = true
			}
		}
	}
}

// exportHeader is the first line, counting the lines that follow.
func (k *Exchanges) exportHeader(job exportJob, w *exportWriter, lines []any) exchange.Header {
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
