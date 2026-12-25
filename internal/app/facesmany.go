package app

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The answers of the Faces view on many faces at once (ADR 0070 §4,
// board 163): Confirm and Reject of the suggested faces ticked, Not
// <name> and Take back your answer of the confirmed. Each is one call,
// one step of undo and one toast, as Review's. Confirm and Reject make
// nothing again before they return (faceSaid); an answer taken back
// regroups at once.

// The actions of the steps, which the history names.
const (
	stepFacesYes   = "faces.yes"
	stepFacesNo    = "faces.no"
	stepFacesClear = "faces.clear"
)

// Answer says yes or no for the faces and a person (FacesAPI.Answer).
func (s *FacesService) Answer(faces []api.FaceRef, tag int64, answer string) (int, error) {
	ctx := context.Background()
	k := s.core
	said := c.FaceAnswer(answer)
	if !said.Valid() {
		return 0, errTagFaceRefused()
	}
	cen, err := k.answering(ctx)
	if err != nil {
		return 0, err
	}
	spots, err := cen.spots(faces)
	if err != nil || len(spots) == 0 {
		return 0, err
	}
	t, err := k.faceTag(ctx, tag)
	if err != nil {
		return 0, err
	}
	action := stepFacesNo
	if said == c.FaceYes {
		action = stepFacesYes
	}
	info := k.tagStep(ctx, action, len(spots), tagArg{api.ValueTag, t.ID})
	if err := k.answerStep(ctx, info, t, spots, said); err != nil {
		return 0, err
	}
	return len(spots), nil
}

// answerFaces writes the answers in the step: a yes confirms the tag on
// the pictures and takes the faces out of the faces hidden first, and each
// face from the other persons it was said to be, who are added to others.
func (k *Core) answerFaces(ctx context.Context, step c.StepID, t c.Tag, spots []c.FaceSpot, said c.FaceAnswer, others *[]c.TagID) error {
	if said == c.FaceYes {
		confirm := []c.TagDecision{{Tag: t.ID, State: c.TagConfirmed}}
		if err := faceError(k.Lib.SettleTags(ctx, step, filesOf(spots), confirm), t); err != nil {
			return err
		}
		if err := k.unhide(ctx, step, spots); err != nil {
			return err
		}
	}
	for _, sp := range spots {
		if said == c.FaceYes {
			if err := k.takeBackOthers(ctx, step, sp, t.ID, others); err != nil {
				return err
			}
		}
		face := c.TagFace{File: sp.File, Tag: t.ID, Box: sp.Box, Answer: said}
		if err := faceError(k.Lib.SetTagFace(ctx, step, face), t); err != nil {
			return err
		}
	}
	return nil
}

// filesOf are the pictures of the faces, each once, by ID.
func filesOf(spots []c.FaceSpot) []c.FileID {
	return slices.Compact(slices.Sorted(slices.Values(conv.Map(spots, func(s c.FaceSpot) c.FileID { return s.File }))))
}

// facesAnswered tells what the answers changed: the files' tags after a
// yes, the faces in what the view reads, and the person's fit (faceSaid).
func (k *Core) facesAnswered(ctx context.Context, tag c.TagID, spots []c.FaceSpot, yes bool) {
	if yes {
		k.TagsChanged.Add(conv.Plain(filesOf(spots))...)
		k.MergeDue()
	}
	k.faceSaid(ctx, tag, spots, yes)
}

// TakeBack takes the owner's answers for the faces and a person away
// (FacesAPI.TakeBack).
func (s *FacesService) TakeBack(faces []api.FaceRef, tag int64) (int, error) {
	ctx := context.Background()
	k := s.core
	cen, err := k.answering(ctx)
	if err != nil {
		return 0, err
	}
	spots, err := cen.spots(faces)
	if err != nil || len(spots) == 0 {
		return 0, err
	}
	t, err := k.knownTag(ctx, tag)
	if err != nil {
		return 0, err
	}
	stored, err := k.storedAnswers(ctx, cen, spots, t.ID)
	if err != nil || len(stored) == 0 {
		return 0, err
	}
	info := k.tagStep(ctx, stepFacesClear, len(stored), tagArg{api.ValueTag, t.ID})
	err = k.InStepPartly(ctx, info, func(step c.StepID) error {
		for _, a := range stored {
			if err := faceError(k.Lib.ClearTagFace(ctx, step, a.File, t.ID, a.Box), t); err != nil {
				return err
			}
		}
		return nil
	}, func() { k.facesPartly(ctx, spots, t.ID) })
	if err != nil {
		return 0, err
	}
	k.faceAnswered(ctx, t.ID)
	return len(stored), nil
}

// storedAnswers are the owner's answers for the faces and the tag, each
// with the box it was stored with, which ClearTagFace takes.
func (k *Core) storedAnswers(ctx context.Context, cen *faceCensus, spots []c.FaceSpot, tag c.TagID) ([]c.TagFace, error) {
	want := map[c.FaceRef]bool{}
	for _, sp := range spots {
		if ref, ok := cen.refAt(sp.File, sp.Box); ok {
			want[ref] = true
		}
	}
	var out []c.TagFace
	for _, file := range filesOf(spots) {
		said, err := k.Lib.FileTagFaces(ctx, file)
		if err != nil {
			return nil, storeError(err, errFileUnknown())
		}
		for _, a := range said {
			if ref, ok := cen.refAt(a.File, a.Box); ok && a.Tag == tag && want[ref] {
				out = append(out, a)
			}
		}
	}
	return out, nil
}
