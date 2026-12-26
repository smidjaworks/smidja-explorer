package metafiles

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Undoing a writing of metadata files (ADR 0061 §5.4): the new files go to
// the recycle bin, which needs deleting to be allowed (ADR 0033), as the
// copies of a copy do; a file written again gets back what it held,
// written in place over the app's own file once more, and is another
// program's again when it was before the writing merged into it. Doing
// it again writes the step's own files again, and no other, from the
// library as it is then, with what the step says went in them.

// TurnMetadata undoes a writing (back) or does it again.
func (k *Metafiles) TurnMetadata(ctx context.Context, st c.Step, paths []c.PathChange, back bool) (api.UndoResult, error) {
	if back {
		return k.unwriteMeta(ctx, st.ID, paths)
	}
	return k.rewriteMeta(ctx, st, paths)
}

// unwriteMeta sends the new files to the bin and writes back what the
// files written again held.
func (k *Metafiles) unwriteMeta(ctx context.Context, step c.StepID, paths []c.PathChange) (api.UndoResult, error) {
	var made, again []c.PathChange
	for _, p := range paths {
		if p.Before == "" {
			made = append(made, p)
		} else {
			again = append(again, p)
		}
	}
	if len(made) > 0 && !k.DeleteAllowed(ctx) {
		return api.UndoResult{Reason: api.UndoDeleteOff}, nil
	}
	recs, err := k.Lib.WrittenFiles(ctx, conv.Map(paths, func(p c.PathChange) string { return p.After }))
	if err != nil {
		return api.UndoResult{}, apierr.Store(err, apierr.StepUnknown())
	}
	held, err := k.Lib.HeldBefore(ctx, step)
	if err != nil {
		return api.UndoResult{}, apierr.Store(err, apierr.StepUnknown())
	}
	var r api.UndoResult
	if err := k.putBackOwn(ctx, &r, again, recs, held); err != nil {
		return r, err
	}
	return r, k.binMade(ctx, &r, made, recs)
}

// asWritten says whether the file at path is as the app last wrote it, by
// the MD5 its record keeps: a file another program changed since is left,
// even one of the same size changed within the same second. A file of the
// app's own an undo wrote back is the app's too, so the time the step
// recorded is not asked for.
func (k *Metafiles) asWritten(ctx context.Context, path string, recs map[string]c.WrittenFile) string {
	rec, ok := recs[c.PathKey(path)]
	e, err := k.Files.Stat(ctx, path)
	if !ok || err != nil || e.Dir || e.Link || e.Size != rec.Size {
		return api.UndoFileChanged
	}
	if sum, err := k.fileMD5(ctx, path); err != nil || !strings.EqualFold(sum, rec.MD5) {
		return api.UndoFileChanged
	}
	return ""
}

// fileMD5 reads a file through the gateway and gives its MD5.
func (k *Metafiles) fileMD5(ctx context.Context, path string) (string, error) {
	f, err := k.Files.Open(ctx, path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// putBackOwn writes back what each file written again held, as its step
// keeps it by path, while it is as the writing left it. One that was
// another program's is forgotten: it is no file of the app's own to write
// over in place, nor for an older step to undo.
func (k *Metafiles) putBackOwn(ctx context.Context, r *api.UndoResult, again []c.PathChange, recs map[string]c.WrittenFile, held map[string]c.HeldFile) error {
	var back []c.WrittenFile
	var theirs []string
	for _, p := range again {
		rec := recs[c.PathKey(p.After)]
		before, kept := held[p.After]
		why := k.asWritten(ctx, p.After, recs)
		if why == "" && !kept {
			why = api.UndoFileChanged
		}
		if why == "" {
			why = ownError(writeOwn(ctx, k.Files, p.After, rec.MD5, before.Data))
		}
		if why != "" {
			base.Leave(r, p.After, why)
			continue
		}
		if before.Theirs {
			theirs = append(theirs, p.After)
		} else {
			back = append(back, k.rewritten(ctx, rec, p.After, before.Data))
		}
		r.Done++
	}
	err := errors.Join(k.Lib.RecordWritten(ctx, back), k.Lib.ForgetWritten(ctx, theirs))
	return apierr.Store(err, apierr.StepUnknown())
}

// ownError is why a file of the app's own was not written again; empty
// when it was.
func ownError(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, c.ErrChangedSince), errors.Is(err, fs.ErrNotExist):
		return api.UndoFileChanged
	}
	logger.Error("undo: writing a metadata file back", "err", err)
	return api.UndoFileFailed
}

// rewritten is the record of a file of the app's own written back: what
// it describes is the record's it had.
func (k *Metafiles) rewritten(ctx context.Context, was c.WrittenFile, path string, data []byte) c.WrittenFile {
	rec := idOf(was).record(path)
	rec.MD5, rec.Size = md5Hex(data), int64(len(data))
	if e, err := k.Files.Stat(ctx, path); err == nil {
		rec.Size, rec.Modified = e.Size, e.Changed
	}
	rec.WrittenAt = rec.Modified
	return rec
}

// binMade sends the new files to the bin, those still as written, and
// forgets them.
func (k *Metafiles) binMade(ctx context.Context, r *api.UndoResult, made []c.PathChange, recs map[string]c.WrittenFile) error {
	var still []string
	for _, p := range made {
		if why := k.asWritten(ctx, p.After, recs); why != "" {
			base.Leave(r, p.After, why)
			continue
		}
		still = append(still, p.After)
	}
	going := k.DoomedAll(ctx, still)
	moved, err := k.Recycle(ctx, going)
	r.Done += len(moved)
	var gone []string
	for _, d := range going {
		if k.Gone(ctx, d.Path) {
			gone = append(gone, d.Path)
		}
	}
	if ferr := k.Lib.ForgetWritten(ctx, gone); ferr != nil {
		logger.Error("undo: forgetting metadata files", "n", len(gone), "err", ferr)
	}
	if err != nil {
		return base.TrashError(err)
	}
	return nil
}

// rewriteMeta writes the step's files again, each at the path the step
// keeps and no file beside them: each sidecar from its picture, each
// sequence's file from its sequence, as the library has them now. A file
// whose picture or sequence is gone is left. A step that merged into another
// program's file sends it to the recycle bin again, so it needs deleting to
// be allowed, as the writing did.
func (k *Metafiles) rewriteMeta(ctx context.Context, st c.Step, paths []c.PathChange) (api.UndoResult, error) {
	held, err := k.Lib.HeldBefore(ctx, st.ID)
	if err != nil {
		return api.UndoResult{}, apierr.Store(err, apierr.StepUnknown())
	}
	if anyTheirs(held) && !k.DeleteAllowed(ctx) {
		return api.UndoResult{Reason: api.UndoDeleteOff}, nil
	}
	t, seqs, left, err := k.metaTargetsOf(ctx, paths)
	if err != nil {
		return api.UndoResult{}, apierr.Store(err, apierr.StepUnknown())
	}
	choices := choicesOf(st.Args[metaChoicesArg])
	sidecars, xmps := writtenKinds(paths)
	choices.Sidecars, choices.XMP = sidecars && len(t.pictures) > 0, xmps && len(t.pictures) > 0
	choices.SequenceFiles, choices.Again = len(seqs.of) > 0, true
	run, err := k.newMetaRun(ctx, t, choices)
	if err != nil {
		return api.UndoResult{}, apierr.Store(err, apierr.StepUnknown())
	}
	run.only = conv.Set(conv.Map(paths, func(p c.PathChange) string { return c.PathKey(p.After) }))
	if err := run.writePictures(ctx, t.pictures, t.seqs); err != nil {
		return api.UndoResult{}, err
	}
	if len(seqs.of) > 0 {
		if err := run.writeSequences(ctx, seqs.of, seqs.at); err != nil {
			return api.UndoResult{}, err
		}
	}
	run.record(ctx, st.ID)
	r := api.UndoResult{Done: run.result.Written + run.result.Again}
	for _, path := range left {
		base.Leave(&r, path, api.UndoFileChanged)
	}
	for _, f := range run.result.Failures {
		base.Leave(&r, f.Path, api.UndoFileFailed)
	}
	return r, nil
}

// anyTheirs says whether a step wrote into another program's file.
func anyTheirs(held map[string]c.HeldFile) bool {
	for _, h := range held {
		if h.Theirs {
			return true
		}
	}
	return false
}

// writtenSequences are the sequences whose files a step wrote, and the path
// of each one's file, by the same index.
type writtenSequences struct {
	of []c.Sequence
	at []string
}

// metaTargetsOf finds what the step's files were written for: the
// pictures of the sidecars and the sequences of the sequences' files; the
// paths whose picture or sequence is gone are left.
func (k *Metafiles) metaTargetsOf(ctx context.Context, paths []c.PathChange) (Targets, writtenSequences, []string, error) {
	var t Targets
	var seqs writtenSequences
	var pictures, companions, left []string
	for _, p := range paths {
		if strings.HasSuffix(c.NameKey(p.After), c.SequenceFileSuffix) {
			seq, ok, err := k.sequenceAt(ctx, p.After)
			if err != nil {
				return t, seqs, nil, err
			}
			if ok {
				seqs.of, seqs.at = append(seqs.of, seq), append(seqs.at, p.After)
			} else {
				left = append(left, p.After)
			}
			continue
		}
		if picture, _, ok := c.CompanionOf(p.After); ok {
			pictures, companions = append(pictures, picture), append(companions, p.After)
		}
	}
	found, err := k.Lib.FilesAt(ctx, pictures)
	if err != nil {
		return t, seqs, nil, err
	}
	t.pictures = conv.Map(found, func(f c.FileAt) c.FileID { return f.ID })
	if len(found) < len(pictures) {
		left = append(left, missingOf(pictures, companions, found)...)
	}
	t.seqs, err = k.ConfirmedSequences(ctx, t.pictures)
	return t, seqs, left, err
}

// missingOf are the files written for the pictures not found: each
// picture's companion, by the same index.
func missingOf(pictures, companions []string, found []c.FileAt) []string {
	at := conv.Set(conv.Map(found, func(f c.FileAt) string { return c.PathKey(f.Path) }))
	var out []string
	for i, p := range pictures {
		if !at[c.PathKey(p)] {
			out = append(out, companions[i])
		}
	}
	return out
}

// writtenKinds say which kinds of a picture's files a step wrote: JSON
// sidecars, XMP files.
func writtenKinds(paths []c.PathChange) (sidecars, xmps bool) {
	for _, p := range paths {
		if _, suffix, ok := c.CompanionOf(p.After); ok {
			sidecars = sidecars || suffix == c.AppMetaSuffix
			xmps = xmps || suffix == c.XMPSuffix
		}
	}
	return sidecars, xmps
}

// sequenceAt is the confirmed sequence whose file is at path: one with a
// step in that folder and that file's name, its UID's start after its
// name first, then its name alone.
func (k *Metafiles) sequenceAt(ctx context.Context, path string) (c.Sequence, bool, error) {
	d, err := k.Lib.DirByPath(ctx, filepath.Dir(path))
	if errors.Is(err, c.ErrNoRow) {
		return c.Sequence{}, false, nil
	}
	if err != nil {
		return c.Sequence{}, false, err
	}
	seqs, err := k.Lib.SequencesIn(ctx, d.ID)
	if err != nil {
		return c.Sequence{}, false, err
	}
	name := filepath.Base(path)
	var plain []c.Sequence
	for _, s := range seqs {
		s.Steps = confirmedSteps(s.Steps)
		if s.State != c.SequenceConfirmed || len(s.Steps) < 2 {
			continue
		}
		if c.SameName(sequenceFileApart(s), name) {
			return s, true, nil
		}
		if c.SameName(sequenceFileName(s), name) {
			plain = append(plain, s)
		}
	}
	if len(plain) == 0 {
		return c.Sequence{}, false, nil
	}
	return plain[0], true, nil
}
