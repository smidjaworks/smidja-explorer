package exchanges

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"

	"reflib/internal/app/base"
	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// The owner's answers an import writes once the files are matched (ADR
// 0046 §5), in its step and never over what the library holds: the
// answers for faces and the faces marked where this library has none for
// that face, the pairs said not to be a sequence whose two files are both
// matched, and a tag's picture where the tag has none.

// pendingNot is a pair said not to be a sequence: a matched file and
// another line of the export.
type pendingNot struct {
	file  c.FileID
	other string
}

// faceLines are the answers about faces of the matched files, by file.
type faceLines struct {
	faces map[c.FileID][]c.TagFace
	marks map[c.FileID][]c.FaceMark
}

// takeAnswers keeps a matched line's answers for after the files.
func (w *importWriter) takeAnswers(line *exchange.File, id c.FileID) {
	for _, a := range line.NotSequence {
		w.nots = append(w.nots, pendingNot{file: id, other: lineKey(a.Root, a.Path)})
	}
	for _, f := range line.Faces {
		if tag, ok := w.run.vocab.tagHere[f.Tag]; ok {
			w.faceIn.faces[id] = append(w.faceIn.faces[id], c.TagFace{File: id, Tag: tag, Box: boxRead(f.Box), Answer: c.FaceAnswer(f.Answer)})
		}
	}
	for _, m := range line.FaceMarks {
		w.faceIn.marks[id] = append(w.faceIn.marks[id], markRead(id, m))
	}
}

// markRead is a face's mark as the store takes it; points only when all
// five are there.
func markRead(id c.FileID, m exchange.FaceMark) c.FaceMark {
	mark := c.FaceMark{File: id, Kind: c.FaceMarkKind(m.Kind), Box: boxRead(m.Box), At: base.TimeOfMs(m.At)}
	if len(m.Points) == c.FacePoints {
		var pts [c.FacePoints]c.FacePoint
		for i, p := range m.Points {
			pts[i] = c.FacePoint{X: p.X, Y: p.Y}
		}
		mark.Points = &pts
	}
	return mark
}

// boxRead is a box of the export as the store takes it.
func boxRead(b exchange.Box) c.FaceBox { return c.FaceBox{X: b.X, Y: b.Y, W: b.W, H: b.H} }

// settleFaces writes the answers for faces of each matched file that has
// none here for that tag and face, and the marks of a kind it has none of
// on that face. One the store refuses as not valid is passed over.
func (k *Exchanges) settleFaces(ctx context.Context, w *importWriter) error {
	for _, id := range slices.Sorted(maps.Keys(w.faceIn.faces)) {
		have, err := k.Lib.FileTagFaces(ctx, id)
		if err != nil {
			return err
		}
		for _, f := range w.faceIn.faces[id] {
			if slices.ContainsFunc(have, func(h c.TagFace) bool { return h.Tag == f.Tag && h.Box.SameFace(f.Box) }) {
				continue
			}
			if err := passBad(k.Lib.SetTagFace(ctx, w.step, f)); err != nil {
				return err
			}
			have = append(have, f)
		}
	}
	return k.settleMarks(ctx, w)
}

// settleMarks writes the faces marked, as settleFaces does the answers.
func (k *Exchanges) settleMarks(ctx context.Context, w *importWriter) error {
	if len(w.faceIn.marks) == 0 {
		return nil
	}
	files := slices.Sorted(maps.Keys(w.faceIn.marks))
	have, err := k.Lib.FaceMarks(ctx, files)
	if err != nil {
		return err
	}
	for _, id := range files {
		for _, m := range w.faceIn.marks[id] {
			if slices.ContainsFunc(have[id], func(h c.FaceMark) bool { return h.Marks(m.Kind, m.Box) }) {
				continue
			}
			if err := passBad(k.Lib.SetFaceMark(ctx, w.step, m)); err != nil {
				return err
			}
			have[id] = append(have[id], m)
		}
	}
	return nil
}

// passBad is a write's error, nil for an answer the store refuses as not
// valid: the rest of the import stands.
func passBad(err error) error {
	if errors.Is(err, c.ErrBadTagFace) {
		logger.Warn("import face answer passed over", "err", err)
		return nil
	}
	return err
}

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
