package app

import (
	"context"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// Not a face on the People page (board 212): on the faces ticked or the
// face under the cursor, in one call and one step of undo, a confirmed
// face's Yes taken back in the same step; and the faces marked, found
// again in the row Marked not a face of The others, each with It is a
// face (TagService.IsFace).

// stepFacesNotFace is the action of a step of Not a face on many faces.
const stepFacesNotFace = "faces.notFaces"

// NotFace marks the faces not a face (FacesAPI.NotFace).
func (s *FacesService) NotFace(faces []api.FaceRef) (int, error) {
	ctx := context.Background()
	k := s.core
	cen, err := k.answering(ctx)
	if err != nil {
		return 0, err
	}
	spots, err := cen.foundSpots(faces)
	if err != nil || len(spots) == 0 {
		return 0, err
	}
	err = k.InStep(ctx, stepOf(stepFacesNotFace, len(spots)), func(step c.StepID) error {
		return k.markNotFaces(ctx, step, spots)
	})
	if err != nil {
		return 0, err
	}
	k.facesMarked(ctx, filesOf(spots))
	return len(spots), nil
}

// foundSpots are the faces as Not a face names them, by picture and box:
// those the detector found, never one the owner drew.
func (fc *faceCensus) foundSpots(refs []api.FaceRef) ([]c.FaceSpot, error) {
	spots, err := fc.spots(refs)
	if err != nil {
		return nil, err
	}
	out := spots[:0]
	for i, sp := range spots {
		ref := faceRefOf(refs[i])
		if !fc.found[ref.File].Faces[ref.Face-1].Drawn {
			out = append(out, sp)
		}
	}
	return out, nil
}

// markNotFaces writes the marks in the step, and takes the owner's Yes
// for each face back: a face that is no face is no one's (board 212, N3).
func (k *Core) markNotFaces(ctx context.Context, step c.StepID, spots []c.FaceSpot) error {
	for _, sp := range spots {
		mark := c.FaceMark{File: sp.File, Kind: c.FaceNotFace, Box: sp.Box, At: time.Now()}
		if err := faceError(k.Lib.SetFaceMark(ctx, step, mark), c.Tag{}); err != nil {
			return err
		}
	}
	return k.takeBackYes(ctx, step, spots)
}

// takeBackYes takes away the owner's Yes for each face, of any person.
func (k *Core) takeBackYes(ctx context.Context, step c.StepID, spots []c.FaceSpot) error {
	for _, file := range filesOf(spots) {
		said, err := k.Lib.FileTagFaces(ctx, file)
		if err != nil {
			return storeError(err, errFileUnknown())
		}
		for _, a := range said {
			if a.Answer != c.FaceYes || !slices.ContainsFunc(spots, func(sp c.FaceSpot) bool { return sp.File == file && sp.Box.SameFace(a.Box) }) {
				continue
			}
			if err := faceError(k.Lib.ClearTagFace(ctx, step, file, a.Tag, a.Box), c.Tag{}); err != nil {
				return err
			}
		}
	}
	return nil
}

// notFaceRefs are the faces the detector in its role found that the owner
// marked not a face, by picture and number, with the pictures' faces.
func (k *Core) notFaceRefs(ctx context.Context, m FaceModels) ([]c.FaceRef, map[c.FileID]c.FileFaces, error) {
	files, err := k.Lib.FaceMarkFiles(ctx, c.FaceNotFace)
	if err == nil {
		files, err = k.ShownFiles(ctx, files)
	}
	if err != nil || len(files) == 0 || m.Detector == "" {
		return nil, nil, err
	}
	found, err := markedFaces(ctx, k.Vectors, k.Lib, m.Detector, files)
	if err != nil {
		return nil, nil, err
	}
	var out []c.FaceRef
	for _, file := range files {
		for i, f := range found[file].Faces {
			if f.Declined && !f.Drawn {
				out = append(out, c.FaceRef{File: file, Face: i + 1})
			}
		}
	}
	return out, found, nil
}

// notFaceCount is how many faces the row Marked not a face holds.
func (k *Core) notFaceCount(ctx context.Context, m FaceModels) (int, error) {
	refs, _, err := k.notFaceRefs(ctx, m)
	return len(refs), storeError(err, errNotBuilt())
}

// notFacesPage is a page of the faces marked not a face, by picture and
// number, of those whose picture is still in the library.
func (k *Core) notFacesPage(ctx context.Context, offset, limit int) (api.FacesPage, error) {
	out := api.FacesPage{Faces: []api.ShownFace{}}
	m, ok := k.faceModels()
	if !ok {
		return out, nil
	}
	refs, found, err := k.notFaceRefs(ctx, m)
	if err != nil {
		return out, storeError(err, errNotBuilt())
	}
	out.Total = len(refs)
	page := conv.Window(refs, max(offset, 0), pageLimit(limit, facesPageLimit, facesPageMax))
	files := slices.Compact(conv.Map(page, func(r c.FaceRef) c.FileID { return r.File }))
	rows, err := k.Rows(ctx, files)
	if err != nil {
		return out, err
	}
	byID := keyed(rows, func(r api.FileRow) int64 { return r.ID })
	for _, ref := range page {
		row, ok := byID[int64(ref.File)]
		if !ok {
			continue
		}
		ff := found[ref.File]
		box := ff.Faces[ref.Face-1].Box()
		out.Faces = append(out.Faces, api.ShownFace{File: row, Number: ref.Face, Box: api.FaceBox(box), Width: ff.Width, Height: ff.Height})
	}
	return out, nil
}
