package metafiles

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/exchange/xmp"

	c "reflib/internal/contracts"
)

// The XMP sidecar beside each picture (ADR 0061 §5.4, board 133): a view
// of the picture's facts (internal/exchange/xmp). A new file through
// Files.CreateNew; the app's own, unchanged since, written again in place
// through Files.ReplaceOwn, merged with what it holds; another program's,
// only with the dialog's tick and while deleting is allowed, read and
// merged, sent to the recycle bin and the merged file written in its
// place, brought back from the bin if that write fails. Its bytes are kept
// with the step, so an undo writes them back in place; the file is then
// theirs again.

// writeXMPs writes the XMP files of one chunk, whose facts are read.
func (r *metaRun) writeXMPs(ctx context.Context, pics []metaPicture) error {
	targets := conv.Map(pics, func(p metaPicture) metaTarget { return p.target(c.WrittenXMP) })
	if err := r.look.records(ctx, targets); err != nil {
		return err
	}
	for i, p := range pics {
		if !r.writes(targets[i].path) {
			continue
		}
		r.putXMP(ctx, targets[i], xmp.Of(r.content.factsOf(p)))
		r.advance()
	}
	return nil
}

// putXMP writes one XMP file at its place, as what is there allows.
func (r *metaRun) putXMP(ctx context.Context, t metaTarget, p xmp.Packet) {
	place := r.look.place(ctx, t)
	switch {
	case place.state == metaMissing:
		r.failed(t.path, api.MetaMissing, nil)
	case place.state == metaReadOnly:
		r.failed(t.path, api.MetaReadOnly, nil)
	case place.state == metaOurs && r.choices.Again:
		r.mergeOwn(ctx, t, p, place.rec)
	case place.state == metaTheirs && r.mergeTheirs:
		r.mergeInto(ctx, t, p)
	case place.state == metaOurs, place.state == metaTheirs:
		r.result.Skipped++
	default:
		r.create(ctx, t, xmp.New(p))
	}
}

// mergeOwn writes the app's own XMP file again, merged with what it
// holds, keeping that for an undo; one changed since is skipped.
func (r *metaRun) mergeOwn(ctx context.Context, t metaTarget, p xmp.Packet, rec c.WrittenFile) {
	old, err := readOwn(ctx, r.k.Files, t.path, rec.MD5)
	var data []byte
	if err == nil {
		data, err = xmp.MergeOwn(old, p)
	}
	if err == nil {
		err = writeOwn(ctx, r.k.Files, t.path, rec.MD5, data)
	}
	switch {
	case errors.Is(err, c.ErrChangedSince), errors.Is(err, fs.ErrNotExist):
		r.result.Skipped++
	case errors.Is(err, xmp.ErrNotXMP):
		r.failed(t.path, api.MetaNotXMP, nil)
	case err != nil:
		r.failed(t.path, metaReason(err), err)
	default:
		r.written(ctx, t, data, &c.HeldFile{Data: old})
		r.result.Again++
	}
}

// mergeInto merges the app's properties into another program's XMP file:
// theirs to the recycle bin, the merged file in its place.
func (r *metaRun) mergeInto(ctx context.Context, t metaTarget, p xmp.Packet) {
	old, err := readTheirs(ctx, r.k.Files, t.path)
	if err != nil {
		r.failed(t.path, metaReason(err), err)
		return
	}
	data, err := xmp.Merge(old, p)
	if err != nil {
		r.failed(t.path, api.MetaNotXMP, nil)
		return
	}
	if err := r.replaceTheirs(ctx, t.path, data); err != nil {
		r.failed(t.path, metaReason(err), err)
		return
	}
	r.written(ctx, t, data, &c.HeldFile{Data: old, Theirs: true})
	r.result.Written++
}

// replaceTheirs sends the file at path to the recycle bin and writes data
// there; when the write fails, theirs comes back from the bin.
func (r *metaRun) replaceTheirs(ctx context.Context, path string, data []byte) error {
	at := time.Now()
	if err := r.k.Files.Trash(ctx, []string{path}); err != nil {
		return err
	}
	err := writeNew(ctx, r.k.Files, path, data)
	if err == nil {
		return nil
	}
	if rerr := r.k.Files.Restore(context.WithoutCancel(ctx), path, at); rerr != nil {
		logger.Error("file left in the recycle bin; bringing it back failed", "path", path, "err", rerr)
	}
	return err
}

// readTheirs reads another program's XMP file, a byte more than a packet
// may be: xmp.Merge refuses a larger one.
func readTheirs(ctx context.Context, files c.Files, path string) ([]byte, error) {
	f, err := files.Open(ctx, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(io.LimitReader(f, maxOwnFile+1))
}
