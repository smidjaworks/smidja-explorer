package app

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/faces"

	c "reflib/internal/contracts"
)

// The owner's marks on a picture's faces (ADR 0065 §8, board 156): Not a
// face, It is a face, Draw a face and Remove this box, each one step of
// undo. The marks live in library.db; vectors.db keeps a face drawn among
// the detector's faces, so the recogniser reads it as a found face. A face
// marked not a face, or drawn and taken away, keeps its place and number
// in vectors.db and is declined as the faces are read (markedFaces): it
// counts for nothing, and its vector, if it had one, is no face's.

func errFaceNotLooked() error {
	return fail(api.APIUnavailable, api.ReasonFaceNotLooked, "This photo has not been looked at for faces yet", nil)
}

func errFaceTooSmall() error {
	side := strconv.Itoa(faces.LeastSide)
	return fail(api.APIInvalid, api.ReasonFaceTooSmall, "A face is drawn at least "+side+" pixels of the picture a side",
		map[string]string{"side": side})
}

func errFaceThere() error {
	return fail(api.APIInvalid, api.ReasonFaceThere, "A face is found or drawn there already", nil)
}

// facesSource is what the faces are read from: vectors.db.
type facesSource interface {
	Faces(ctx context.Context, model string, files []c.FileID) (map[c.FileID]c.FileFaces, error)
}

// faceMarkSource is what the owner's marks are read from: library.db.
type faceMarkSource interface {
	FaceMarks(ctx context.Context, files []c.FileID) (map[c.FileID][]c.FaceMark, error)
}

// markedFaces are the faces the detector found in the files with the
// owner's marks read into them (faces.Marked), a page of files at a time:
// what every reader of the faces reads, but the writes of vectors.db.
func markedFaces(ctx context.Context, vecs facesSource, lib faceMarkSource, detector string, files []c.FileID) (map[c.FileID]c.FileFaces, error) {
	out := map[c.FileID]c.FileFaces{}
	for page := range slices.Chunk(files, faceCensusPage) {
		found, err := vecs.Faces(ctx, detector, page)
		if err != nil || len(found) == 0 {
			if err != nil {
				return nil, err
			}
			continue
		}
		marks, err := lib.FaceMarks(ctx, slices.Sorted(maps.Keys(found)))
		if err != nil {
			return nil, err
		}
		for file, ff := range found {
			out[file] = faces.Marked(ff, marks[file])
		}
	}
	return out, nil
}

// declinedOf are the faces of the pictures that are no faces: marked not
// a face, or drawn and taken away.
func declinedOf(found map[c.FileID]c.FileFaces) map[c.FaceRef]bool {
	out := map[c.FaceRef]bool{}
	for file, ff := range found {
		for i, f := range ff.Faces {
			if f.Declined {
				out[c.FaceRef{File: file, Face: i + 1}] = true
			}
		}
	}
	return out
}

// dropDeclined takes the vectors of the faces declined out of the
// pictures' vectors.
func dropDeclined(vecs map[c.FileID][]c.ViewVector, declined map[c.FaceRef]bool) {
	if len(declined) == 0 {
		return
	}
	for file, list := range vecs {
		vecs[file] = slices.DeleteFunc(slices.Clone(list), func(v c.ViewVector) bool {
			return v.View.Kind == c.ViewFace && declined[c.FaceRef{File: file, Face: v.View.Index}]
		})
	}
}

// NotFace marks a face found in a file not a face (board 156), as one
// step: it is no longer shown, read, matched, grouped or taken as an
// example, on this picture and for every detector's box of the same face;
// the owner's Yes for it is taken back in the same step (board 212, N3).
func (s *TagService) NotFace(file int64, box api.FaceBox) error {
	ctx := context.Background()
	k := s.core
	id, b := c.FileID(file), c.FaceBox(box)
	ff, err := k.facesToMark(ctx, id, b)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(ff.Faces, func(f c.Face) bool { return !f.Drawn && !f.Declined && f.Box().SameFace(b) }) {
		return errFaceGone()
	}
	return k.markStep(ctx, "faces.notFace", id, func(step c.StepID) error {
		return k.markNotFaces(ctx, step, []c.FaceSpot{{File: id, Box: b}})
	})
}

// IsFace takes the owner's Not a face for a face of a file back, as one
// step.
func (s *TagService) IsFace(file int64, box api.FaceBox) error {
	ctx := context.Background()
	k := s.core
	id, b := c.FileID(file), c.FaceBox(box)
	if _, err := k.facesToMark(ctx, id, b); err != nil {
		return err
	}
	return k.markStep(ctx, "faces.isFace", id, func(step c.StepID) error {
		return k.Lib.ClearFaceMark(ctx, step, id, c.FaceNotFace, b)
	})
}

// DrawFace keeps a face the owner drew on a photo the detector looked at,
// as one step, and returns its number among the picture's faces. The
// detector looks inside the box for the face's five points first; with
// none found the face is read by its box alone. A box smaller than the
// least the models read, or on a face found or drawn, is refused.
func (s *TagService) DrawFace(file int64, box api.FaceBox) (int, error) {
	ctx := context.Background()
	k := s.core
	id, b := c.FileID(file), c.FaceBox(box)
	ff, err := k.facesToMark(ctx, id, b)
	if err != nil {
		return 0, err
	}
	if min(b.W*float64(ff.Width), b.H*float64(ff.Height)) < faces.LeastSide {
		return 0, errFaceTooSmall()
	}
	if slices.ContainsFunc(ff.Faces, func(f c.Face) bool { return (!f.Drawn || !f.Declined) && f.Box().SameFace(b) }) {
		return 0, errFaceThere()
	}
	mark := c.FaceMark{File: id, Kind: c.FaceDrawn, Box: b, Points: k.drawnPoints(ctx, id, ff, b), At: time.Now()}
	err = k.markStep(ctx, "faces.draw", id, func(step c.StepID) error { return k.Lib.SetFaceMark(ctx, step, mark) })
	if err != nil {
		return 0, err
	}
	return k.drawnNumber(ctx, id, b)
}

// RemoveFace takes a face the owner drew away, as one step.
func (s *TagService) RemoveFace(file int64, box api.FaceBox) error {
	ctx := context.Background()
	k := s.core
	id, b := c.FileID(file), c.FaceBox(box)
	if _, err := k.facesToMark(ctx, id, b); err != nil {
		return err
	}
	return k.markStep(ctx, "faces.removeDrawn", id, func(step c.StepID) error {
		return k.Lib.ClearFaceMark(ctx, step, id, c.FaceDrawn, b)
	})
}

// facesToMark are a file's faces as read, when a mark may be given on it:
// the face models' detector holds its role, the box lies in the picture,
// and the detector looked at the picture.
func (k *Core) facesToMark(ctx context.Context, file c.FileID, box c.FaceBox) (c.FileFaces, error) {
	m, _ := k.faceModels()
	if m.Detector == "" {
		return c.FileFaces{}, errNoFaceModels()
	}
	if !box.Valid() {
		return c.FileFaces{}, errTagFaceRefused()
	}
	found, err := markedFaces(ctx, k.Vectors, k.Lib, m.Detector, []c.FileID{file})
	if err != nil {
		return c.FileFaces{}, storeError(err, errFileUnknown())
	}
	ff, ok := found[file]
	if !ok {
		return c.FileFaces{}, errFaceNotLooked()
	}
	return ff, nil
}

// markStep writes a mark in a step of its own, then has what follows
// from it done (facesMarked).
func (k *Core) markStep(ctx context.Context, action string, file c.FileID, write func(step c.StepID) error) error {
	err := k.InStep(ctx, stepOf(action, 1), func(step c.StepID) error { return faceError(write(step), c.Tag{}) })
	if err != nil {
		return err
	}
	k.facesMarked(ctx, []c.FileID{file})
	return nil
}

// drawnPoints are the five points of the face inside a box drawn, as the
// detector in its role finds it there; nil when it finds none, or cannot
// look, and the face is read by its box alone.
func (k *Core) drawnPoints(ctx context.Context, file c.FileID, ff c.FileFaces, box c.FaceBox) *[c.FacePoints]c.FacePoint {
	if k.Describe == nil {
		return nil
	}
	found, err := k.Describe.lookInside(k.Browsing(ctx), file, ff, box) // the picture is read for the worker as a screen reads it
	if err != nil {
		facesLog.Error("the face inside a drawn box", "file", file, "err", err)
		return nil
	}
	face, ok := faces.Inside(found, box)
	if !ok {
		return nil
	}
	return &face.Points
}

// drawnNumber is the number of the face drawn in the box among the
// picture's faces.
func (k *Core) drawnNumber(ctx context.Context, file c.FileID, box c.FaceBox) (int, error) {
	m, _ := k.faceModels()
	found, err := k.Vectors.Faces(ctx, m.Detector, []c.FileID{file})
	if err != nil {
		return 0, storeError(err, errFileUnknown())
	}
	at := slices.IndexFunc(found[file].Faces, func(f c.Face) bool { return f.Drawn && f.Box().SameFace(box) })
	if at < 0 {
		return 0, errFaceGone()
	}
	return at + 1, nil
}

// facesMarked has what follows from a change of the marks of the files
// done: the faces drawn that vectors.db lacks put there and read, the
// pictures scored again by face, the tags whose examples they are fitted
// again, and the groups made again. After a mark, and after an undo or a
// redo of one.
func (k *Core) facesMarked(ctx context.Context, files []c.FileID) {
	m, _ := k.faceModels()
	if m.Detector == "" || len(files) == 0 {
		return
	}
	for _, file := range files {
		logError("faces: the faces drawn on a picture", k.keepDrawn(ctx, m, file))
	}
	logError("faces: the tags whose pictures' faces were marked", k.examplesMarked(ctx, files))
	if k.FaceMatch != nil {
		k.FaceMatch.Enqueue(files)
	}
	k.faceLeft.forget()
	if k.Classifier != nil {
		k.Classifier.Kick()
	}
	if k.FaceGroups != nil {
		logError("faces: the groups after a mark", k.FaceGroups.Regroup(ctx))
	}
	k.TagsChanged.Add(conv.Plain(files)...)
}

// keepDrawn puts each face drawn on a picture that vectors.db lacks among
// its faces, after them, and has the recogniser read the picture again.
func (k *Core) keepDrawn(ctx context.Context, m FaceModels, file c.FileID) error {
	found, err := k.Vectors.Faces(ctx, m.Detector, []c.FileID{file})
	if err != nil {
		return err
	}
	ff, looked := found[file]
	if !looked {
		return nil
	}
	marks, err := k.Lib.FaceMarks(ctx, []c.FileID{file})
	if err != nil {
		return err
	}
	added := false
	for _, mark := range marks[file] {
		if mark.Kind != c.FaceDrawn || slices.ContainsFunc(ff.Faces, func(f c.Face) bool { return f.Drawn && f.Box().SameFace(mark.Box) }) {
			continue
		}
		face := faces.DrawnFace(mark)
		if _, err := k.Vectors.AddFace(ctx, m.Detector, file, face); err != nil {
			return err
		}
		ff.Faces, added = append(ff.Faces, face), true
	}
	if !added || k.Describe == nil {
		return nil
	}
	return k.Describe.readFacesAgain(ctx, file)
}

// examplesMarked marks due the tags recognised by face that are confirmed
// or rejected on the files: a face of their pictures came or went, so their
// examples or negatives may have.
func (k *Core) examplesMarked(ctx context.Context, files []c.FileID) error {
	asked, err := k.Lib.TagsByFace(ctx)
	if err != nil || len(asked) == 0 {
		return err
	}
	byFace := map[c.TagID]bool{}
	for _, t := range asked {
		byFace[t] = true
	}
	due := map[c.TagID]bool{}
	for _, file := range files {
		states, err := k.Lib.Assignments(ctx, file)
		if err != nil {
			return err
		}
		for _, a := range states {
			if byFace[a.Tag] && (a.State == c.TagConfirmed || a.State == c.TagRejected) {
				due[a.Tag] = true
			}
		}
	}
	if len(due) == 0 {
		return nil
	}
	return k.Lib.MarkClassifierDue(ctx, slices.Sorted(maps.Keys(due)))
}

// facesMarksTurned has what follows from an undo or a redo of the marks
// done for the files it touched.
func (k *Core) facesMarksTurned(ctx context.Context, res c.UndoResult) {
	k.facesMarked(ctx, res.Files)
}
