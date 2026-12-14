package exchanges

import (
	"context"
	"errors"
	"path/filepath"
	"slices"

	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// The owner's answers an import writes once the files are matched (ADR
// 0046 §5), in its step and never over what the library holds: the pairs
// said not to be a sequence whose two files are both matched, and a tag's
// picture where the tag has none.

// pendingNot is a pair said not to be a sequence: a matched file and
// another line of the export.
type pendingNot struct {
	file  c.FileID
	other string
}

// takeAnswers keeps a matched line's answers for after the files.
func (w *importWriter) takeAnswers(line *exchange.File, id c.FileID) {
	for _, a := range line.NotSequence {
		w.nots = append(w.nots, pendingNot{file: id, other: lineKey(a.Root, a.Path)})
	}
}

// boxRead is the part cut for a tag's picture as the store takes it.
func boxRead(b exchange.Box) c.FaceBox { return c.FaceBox{X: b.X, Y: b.Y, W: b.W, H: b.H} }

// settleSequenceNots keeps the pairs said not to be a sequence whose two
// files are both matched.
func (k *Exchanges) settleSequenceNots(ctx context.Context, w *importWriter) error {
	var pairs []c.DuplicatePair
	for _, n := range w.nots {
		if other, ok := w.keyHere[n.other]; ok && other != n.file {
			pairs = append(pairs, c.PairOf(n.file, other))
		}
	}
	for part := range slices.Chunk(pairs, importChunk) {
		if err := k.Lib.AddSequenceNots(ctx, w.step, part); err != nil {
			return err
		}
	}
	return nil
}

// settleTagPictures gives each tag of the export with a picture that
// picture, where the tag here has none.
func (k *Exchanges) settleTagPictures(ctx context.Context, w *importWriter) error {
	for _, t := range w.run.vocab.tags {
		tag, ok := w.run.vocab.tagHere[t.ID]
		if t.Picture == nil || !ok {
			continue
		}
		_, err := k.Lib.TagPicture(ctx, tag)
		if err == nil {
			continue
		}
		if !errors.Is(err, c.ErrNoRow) {
			return err
		}
		p, ok := w.pictureHere(tag, *t.Picture)
		if !ok {
			continue
		}
		if err := k.Lib.SetTagPicture(ctx, w.step, p); err != nil && !errors.Is(err, c.ErrBadTagPicture) && !errors.Is(err, c.ErrNoRow) {
			return err
		}
	}
	return nil
}

// pictureHere is a tag's picture of the export as this library keeps it:
// cut from the file matched here, or, with that file not matched, from
// where it is on disk below the folder chosen for its root; false when
// neither is known.
func (w *importWriter) pictureHere(tag c.TagID, line exchange.TagPicture) (c.TagPicture, bool) {
	p := c.TagPicture{Tag: tag, From: c.TagPictureDisk, Box: boxRead(line.Box), Turn: line.Turn, Cut: line.Cut}
	switch {
	case line.From == exchange.PictureDisk:
		p.Path = line.Path
	case line.From != exchange.PictureLibrary || line.Path == "":
		return p, false
	default:
		if id, ok := w.keyHere[lineKey(line.Root, line.Path)]; ok {
			p.From, p.File = c.TagPictureLibrary, id
		} else if folder := w.run.job.here[line.Root]; folder != "" {
			p.Path = filepath.Join(folder, filepath.FromSlash(line.Path))
		}
	}
	return p, p.File != 0 || p.Path != ""
}
