package exchanges

import (
	"context"

	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/exchange"

	c "reflib/internal/contracts"
)

// The owner's answers the export writes besides the tags and the
// duplicates (ADR 0046 §4): the pictures given to tags (ADR 0078), on
// their tag's line; and the pairs said not to be a sequence (ADR 0061 §3),
// on the line of each pair's first file. Nothing of faces goes out (ADR
// 0065 §1, 0081).

// readTagPictures reads the tags' pictures with their copies, and where
// the file of each one cut from the library is.
func (k *Exchanges) readTagPictures(ctx context.Context, v *exportVocab, _ c.CollectionID) error {
	list, err := k.Lib.TagPictures(ctx)
	if err != nil || len(list) == 0 {
		return err
	}
	v.pictures = map[c.TagID]exchange.TagPicture{}
	var files []c.FileID
	for _, p := range list {
		if p.From == c.TagPictureLibrary {
			files = append(files, p.File)
		}
	}
	places, err := k.anchors(ctx, v, files)
	if err != nil {
		return err
	}
	for _, p := range list {
		whole, err := k.Lib.TagPicture(ctx, p.Tag)
		if err != nil {
			return err
		}
		v.pictures[p.Tag] = pictureLine(whole, places)
	}
	return nil
}

// pictureLine is a tag's picture as the export writes it.
func pictureLine(p c.TagPicture, places map[c.FileID]exchange.Anchor) exchange.TagPicture {
	line := exchange.TagPicture{
		From: string(p.From), Box: boxLine(p.Box), Turn: p.Turn, Cut: p.Cut, SetAt: base.Ms(p.SetAt),
	}
	if p.From == c.TagPictureDisk {
		line.Path = p.Path
	} else if at, ok := places[p.File]; ok {
		line.Root, line.Path, line.MD5 = at.Root, at.Path, at.MD5
	}
	return line
}

// readSequenceNots reads the pairs said not to be a sequence, each kept
// on the line of its first file and naming the other by its root, path
// and MD5.
func (k *Exchanges) readSequenceNots(ctx context.Context, v *exportVocab, _ c.CollectionID) error {
	pairs, err := k.Lib.SequenceNotPairs(ctx)
	if err != nil || len(pairs) == 0 {
		return err
	}
	places, err := k.anchors(ctx, v, conv.Map(pairs, func(p c.DuplicatePair) c.FileID { return p.B }))
	if err != nil {
		return err
	}
	v.notSequence = map[c.FileID][]exchange.Anchor{}
	for _, p := range pairs {
		if other, ok := places[p.B]; ok {
			v.notSequence[p.A] = append(v.notSequence[p.A], other)
		}
	}
	return nil
}

// anchors are the files given as an answer names another file: by root,
// path and MD5. A file without a row is left out.
func (k *Exchanges) anchors(ctx context.Context, v *exportVocab, files []c.FileID) (map[c.FileID]exchange.Anchor, error) {
	out := map[c.FileID]exchange.Anchor{}
	if len(files) == 0 {
		return out, nil
	}
	rows, err := k.Lib.ExportFiles(ctx, files)
	if err != nil {
		return nil, err
	}
	for _, f := range rows {
		root, rel := v.roots.place(f.Path)
		out[f.ID] = exchange.Anchor{Root: root, Path: rel, MD5: f.MD5}
	}
	return out, nil
}

// boxLine is the part cut for a tag's picture as the export writes it.
func boxLine(b c.FaceBox) exchange.Box { return exchange.Box{X: b.X, Y: b.Y, W: b.W, H: b.H} }
