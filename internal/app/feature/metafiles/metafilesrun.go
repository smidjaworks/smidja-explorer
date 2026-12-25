package metafiles

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// Writing the metadata files (ADR 0061 §5.4): a job of the core, one at a
// time with the export and the import, held by the pause and the governor
// between two chunks, stopped there. A new file goes through
// Files.CreateNew; a file of the app's own, unchanged since it was
// written, is written again through Files.ReplaceOwn only when the owner
// chose to; anything else there is skipped. What was written is one step
// of undo, kept also when the job is stopped.

// StepMetadata is the action of a writing's step of undo.
const StepMetadata = "file.metadata"

// metaChoicesArg is the step's argument naming what went in the files, so
// a redo writes them the same way.
const metaChoicesArg = "choices"

// maxOwnFile bounds what is read of a file of the app's own before it is
// written again: a sidecar is a few kilobytes.
const maxOwnFile = 4 << 20

// startMetadata checks there is something to write and starts the job.
func (k *Metafiles) startMetadata(scope api.MetadataScope, choices api.MetadataChoices) error {
	if !choices.Sidecars && !choices.SequenceFiles && !choices.XMP {
		return errMetadataNothing()
	}
	asked := k.Run.Acting(context.Background(), c.ByMetadata, api.JobMetadata)
	t, err := k.TargetsOf(asked, scope)
	if err != nil {
		return err
	}
	if len(t.pictures) == 0 {
		return errMetadataNothing()
	}
	return k.StartExchange(asked, api.ExchangeMetadata, "", func(ctx context.Context) error {
		return k.RunWriting(ctx, t, choices)
	})
}

// metaRun is one writing: what it wrote, for its step and the record.
type metaRun struct {
	k       *Metafiles
	choices api.MetadataChoices
	look    *metaLook
	content *metaContent
	result  api.MetadataResult
	done    int
	changes []c.PathChange
	records []c.WrittenFile
	held    map[string]c.HeldFile // what the files written again held before, by path
	// steps are the pictures of the sequences' steps, read with the rest.
	steps map[c.FileID]metaPicture
	// mergeTheirs merges into another program's XMP files: ticked, and
	// deleting allowed (ADR 0033).
	mergeTheirs bool
	// progress says how far it is; nil says nothing (a redo).
	progress func(done int)
	// only are the files it may write, by c.PathKey: those of the step a
	// redo does again; nil is every one.
	only map[string]bool
	// turn waits between two chunks while the work is held; false once
	// ctx ends.
	turn func(ctx context.Context) bool
}

// newMetaRun reads what the writing's files share.
func (k *Metafiles) newMetaRun(ctx context.Context, t Targets, choices api.MetadataChoices) (*metaRun, error) {
	content, err := k.newMetaContent(ctx, choices, t)
	if err != nil {
		return nil, err
	}
	return &metaRun{
		k: k, choices: choices, look: newMetaLook(k), content: content,
		result: api.MetadataResult{Failures: []api.MetadataFailure{}}, steps: map[c.FileID]metaPicture{}, held: map[string]c.HeldFile{},
		turn:        func(ctx context.Context) bool { return ctx.Err() == nil },
		mergeTheirs: choices.XMP && choices.MergeXMP && k.DeleteAllowed(ctx),
	}, nil
}

// RunWriting writes the files, and keeps what it wrote as one step even
// when stopped.
func (k *Metafiles) RunWriting(ctx context.Context, t Targets, choices api.MetadataChoices) error {
	r, err := k.newMetaRun(ctx, t, choices)
	if err != nil {
		return err
	}
	total := 0
	if choices.Sidecars {
		total += len(t.pictures)
	}
	if choices.XMP {
		total += len(t.pictures)
	}
	if choices.SequenceFiles {
		total += len(t.seqs)
	}
	k.SetExchange(true, func(x *api.Exchange) { x.State, x.Total = api.ExchangeWriting, total })
	r.progress = func(done int) { k.SetExchange(false, func(x *api.Exchange) { x.Done = done }) }
	r.turn = k.ExchangeTurn
	err = r.writeAll(ctx, t)
	result := r.finish(ctx)
	k.SetExchange(true, func(x *api.Exchange) { x.Metadata = &result })
	return err
}

// writeAll writes the pictures' files, then the sequences'.
func (r *metaRun) writeAll(ctx context.Context, t Targets) error {
	if err := r.writePictures(ctx, t.pictures, t.seqs); err != nil {
		return err
	}
	if !r.choices.SequenceFiles {
		return nil
	}
	paths, err := r.k.sequencePaths(ctx, t.seqs)
	if err != nil {
		return err
	}
	return r.writeSequences(ctx, t.seqs, paths)
}

// writes says whether the file at path is one the run may write.
func (r *metaRun) writes(path string) bool { return r.only == nil || r.only[c.PathKey(path)] }

// writePictures writes the sidecars a chunk at a time, keeping the
// pictures that are steps of the sequences.
func (r *metaRun) writePictures(ctx context.Context, ids []c.FileID, seqs []c.Sequence) error {
	wanted := map[c.FileID]bool{}
	for _, s := range seqs {
		for _, st := range s.Steps {
			wanted[st.File] = true
		}
	}
	for part := range slices.Chunk(ids, metaChunk) {
		if !r.turn(ctx) {
			return ctx.Err()
		}
		pics, err := r.k.metaPictures(ctx, part)
		if err != nil {
			return err
		}
		for _, p := range pics {
			if wanted[p.id] {
				r.steps[p.id] = p
			}
		}
		if err := r.writeChunk(ctx, pics); err != nil {
			return err
		}
	}
	return nil
}

// writeChunk writes the files beside one chunk's pictures, their facts
// read once for both kinds.
func (r *metaRun) writeChunk(ctx context.Context, pics []metaPicture) error {
	if !r.choices.Sidecars && !r.choices.XMP {
		return nil
	}
	if err := r.content.readChunk(ctx, r.k, pics); err != nil {
		return err
	}
	if r.choices.Sidecars {
		if err := r.writeSidecars(ctx, pics); err != nil {
			return err
		}
	}
	if r.choices.XMP {
		return r.writeXMPs(ctx, pics)
	}
	return nil
}

// writeSidecars writes the JSON sidecars of one chunk, whose facts are
// read.
func (r *metaRun) writeSidecars(ctx context.Context, pics []metaPicture) error {
	targets := conv.Map(pics, func(p metaPicture) metaTarget { return p.target(c.WrittenSidecar) })
	if err := r.look.records(ctx, targets); err != nil {
		return err
	}
	for i, p := range pics {
		if !r.writes(targets[i].path) {
			continue
		}
		data, err := exchange.MarshalMeta(r.content.sidecarOf(p))
		if err != nil {
			return err
		}
		r.put(ctx, targets[i], data)
		r.advance()
	}
	return nil
}

// advance counts a file done and says how far the writing is.
func (r *metaRun) advance() {
	r.done++
	if r.progress != nil {
		r.progress(r.done)
	}
}

// writeSequences writes the sequences' files, each at its path of paths,
// reading first the steps not among the pictures.
func (r *metaRun) writeSequences(ctx context.Context, seqs []c.Sequence, paths []string) error {
	if err := r.readSteps(ctx, seqs); err != nil {
		return err
	}
	targets := make([]metaTarget, len(seqs))
	for i, s := range seqs {
		targets[i] = sequenceTarget(s, paths[i], r.steps[s.Steps[0].File].missing)
	}
	if err := r.look.records(ctx, targets); err != nil {
		return err
	}
	for i, s := range seqs {
		if !r.turn(ctx) {
			return ctx.Err()
		}
		data, err := exchange.MarshalMeta(r.content.sequenceFileOf(s, r.steps))
		if err != nil {
			return err
		}
		r.put(ctx, targets[i], data)
		r.advance()
	}
	return nil
}

// readSteps reads the steps of the sequences not read with the pictures.
func (r *metaRun) readSteps(ctx context.Context, seqs []c.Sequence) error {
	var ids []c.FileID
	for _, s := range seqs {
		for _, st := range s.Steps {
			if _, ok := r.steps[st.File]; !ok {
				ids = append(ids, st.File)
			}
		}
	}
	pics, err := r.k.metaPictures(ctx, ids)
	for _, p := range pics {
		r.steps[p.id] = p
	}
	return err
}

// put writes one file at its place, as what is there allows.
func (r *metaRun) put(ctx context.Context, t metaTarget, data []byte) {
	place := r.look.place(ctx, t)
	switch {
	case place.state == metaMissing:
		r.failed(t.path, api.MetaMissing, nil)
	case place.state == metaReadOnly:
		r.failed(t.path, api.MetaReadOnly, nil)
	case place.state == metaTheirs, place.state == metaOurs && !r.choices.Again:
		r.result.Skipped++
	case place.state == metaOurs:
		r.rewrite(ctx, t, data, place.rec)
	default:
		r.create(ctx, t, data)
	}
}

// create writes a new file.
func (r *metaRun) create(ctx context.Context, t metaTarget, data []byte) {
	err := writeNew(ctx, r.k.Files, t.path, data)
	switch {
	case errors.Is(err, c.ErrNameTaken):
		r.result.Skipped++
	case err != nil:
		r.failed(t.path, metaReason(err), err)
	default:
		r.written(ctx, t, data, nil)
		r.result.Written++
	}
}

// rewrite writes a file of the app's own again, keeping what it held for
// an undo; one changed since is skipped.
func (r *metaRun) rewrite(ctx context.Context, t metaTarget, data []byte, rec c.WrittenFile) {
	old, err := readOwn(ctx, r.k.Files, t.path, rec.MD5)
	if err == nil {
		err = writeOwn(ctx, r.k.Files, t.path, rec.MD5, data)
	}
	switch {
	case errors.Is(err, c.ErrChangedSince), errors.Is(err, fs.ErrNotExist):
		r.result.Skipped++
	case err != nil:
		r.failed(t.path, metaReason(err), err)
	default:
		r.written(ctx, t, data, &c.HeldFile{Data: old})
		r.result.Again++
	}
}

// written notes a file written: its record, by what it describes, and its
// change for the step; before is what the file held, nil for a new one.
func (r *metaRun) written(ctx context.Context, t metaTarget, data []byte, before *c.HeldFile) {
	e, err := r.k.Files.Stat(ctx, t.path)
	if err != nil {
		logger.Warn("file written but cannot be read", "path", t.path, "err", err)
		return
	}
	now := time.Now()
	rec := t.id.record(t.path)
	rec.MD5, rec.Size, rec.Modified, rec.WrittenAt = md5Hex(data), e.Size, e.Changed, now
	r.records = append(r.records, rec)
	r.look.noted(rec, e)
	change := c.PathChange{Kind: c.PathFile, After: t.path, Size: e.Size, Modified: e.Changed, At: now}
	if before != nil {
		change.Before = t.path
		r.held[t.path] = *before
	}
	r.changes = append(r.changes, change)
}

// failed counts a file not written, listing the first ones.
func (r *metaRun) failed(target, reason string, err error) {
	if reason == api.MetaFailed {
		logger.Error("file not written", "path", target, "err", err)
	}
	r.result.Failed++
	if len(r.result.Failures) < api.MetadataFailuresKept {
		r.result.Failures = append(r.result.Failures, api.MetadataFailure{Path: target, Reason: reason})
	}
}

// finish keeps what the writing wrote as one step and records each file.
func (r *metaRun) finish(ctx context.Context) api.MetadataResult {
	ctx = context.WithoutCancel(ctx)
	n := len(r.changes)
	info := base.StepOf(StepMetadata, n, "count", strconv.Itoa(n), metaChoicesArg, choicesArg(r.choices))
	step := r.k.FileStep(ctx, info, r.changes)
	r.record(ctx, step)
	r.result.Step = int64(step)
	return r.result
}

// record records the files written, with the step that wrote them, which
// keeps what those written again held: each step its own, so several
// writings of one file are undone one after the other.
func (r *metaRun) record(ctx context.Context, step c.StepID) {
	for i := range r.records {
		r.records[i].Step = step
	}
	if err := r.k.Lib.KeepHeld(ctx, step, r.held); err != nil {
		logger.Error("what the files written again held", "n", len(r.held), "err", err)
	}
	if err := r.k.Lib.RecordWritten(ctx, r.records); err != nil {
		logger.Error("the record of the written files", "n", len(r.records), "err", err)
	}
}

// metaReason is why a file could not be written, as a code.
func metaReason(err error) string {
	switch {
	case errors.Is(err, c.ErrDenied):
		return api.MetaReadOnly
	case errors.Is(err, c.ErrDiskFull):
		return api.MetaDiskFull
	case errors.Is(err, c.ErrTooLong):
		return api.MetaTooLong
	}
	return api.MetaFailed
}

// writeNew writes a new file through Files.CreateNew.
func writeNew(ctx context.Context, files c.Files, path string, data []byte) error {
	n, err := files.CreateNew(ctx, path)
	if err != nil {
		return err
	}
	return commitPart(n, data)
}

// writeOwn writes over a file of the app's own through Files.ReplaceOwn.
func writeOwn(ctx context.Context, files c.Files, path, md5 string, data []byte) error {
	n, err := files.ReplaceOwn(ctx, path, md5)
	if err != nil {
		return err
	}
	return commitPart(n, data)
}

// commitPart writes the data to a part and gives it its name.
func commitPart(n c.NewFile, data []byte) error {
	if _, err := n.Write(data); err != nil {
		n.Abandon()
		return err
	}
	return n.Commit()
}

// readOwn reads a file of the app's own: ErrChangedSince when it is not
// the file the app wrote, with the MD5 want.
func readOwn(ctx context.Context, files c.Files, path, want string) ([]byte, error) {
	f, err := files.Open(ctx, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, maxOwnFile+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxOwnFile || md5Hex(data) != want {
		return nil, c.ErrChangedSince
	}
	return data, nil
}

// md5Hex is the hex MD5 of data.
func md5Hex(data []byte) string {
	sum := md5.Sum(data)
	return hex.EncodeToString(sum[:])
}

// The choices a step keeps, by name.
var choiceNames = []struct {
	name string
	of   func(*api.MetadataChoices) *bool
}{
	{"tags", func(ch *api.MetadataChoices) *bool { return &ch.Tags }},
	{"sources", func(ch *api.MetadataChoices) *bool { return &ch.Sources }},
	{"description", func(ch *api.MetadataChoices) *bool { return &ch.Description }},
	{"model", func(ch *api.MetadataChoices) *bool { return &ch.ModelDescription }},
	{"note", func(ch *api.MetadataChoices) *bool { return &ch.Note }},
	{"sequence", func(ch *api.MetadataChoices) *bool { return &ch.Sequence }},
	{"mergeXmp", func(ch *api.MetadataChoices) *bool { return &ch.MergeXMP }},
}

// choicesArg is what went in the files as the step keeps it: the names
// ticked, with commas between.
func choicesArg(ch api.MetadataChoices) string {
	var on []string
	for _, n := range choiceNames {
		if *n.of(&ch) {
			on = append(on, n.name)
		}
	}
	return strings.Join(on, ",")
}

// choicesOf reads choicesArg back.
func choicesOf(arg string) api.MetadataChoices {
	var ch api.MetadataChoices
	on := strings.Split(arg, ",")
	for _, n := range choiceNames {
		*n.of(&ch) = slices.Contains(on, n.name)
	}
	return ch
}
