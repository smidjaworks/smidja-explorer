package app

import (
	"context"
	"errors"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// A person recognised by face (ADR 0065 §6): the tag's switch, and the
// owner's answers for a face (board 147).

// SetByFace switches Recognise by face on or off for a tag, as one step.
func (s *TagService) SetByFace(tag int64, on bool) error {
	ctx := context.Background()
	t, err := s.core.knownTag(ctx, tag)
	if err != nil {
		return err
	}
	if on && t.Type != c.TagPerson {
		return errTagFaceNotPerson(t.Name)
	}
	if t.ByFace == on {
		return nil
	}
	info := s.core.tagStep(ctx, "tag.by_face", 0, tagArg{api.ValueTag, t.ID})
	info.Args["state"] = byFaceState(on) // its toast says which way it went (board 214)
	err = s.core.InStep(ctx, info, func(step c.StepID) error {
		return faceError(s.core.Lib.SetTagByFace(ctx, step, t.ID, on), t)
	})
	if err == nil {
		s.core.faceAnswered(ctx, t.ID)
	}
	return err
}

// byFaceState is the switch's state as a step keeps it: on or off.
func byFaceState(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

// knownTag is the tag of the ID, or that it is not known.
func (k *Core) knownTag(ctx context.Context, tag int64) (c.Tag, error) {
	vocab, err := k.Vocabulary(ctx)
	if err != nil {
		return c.Tag{}, tagError(err)
	}
	t, ok := vocab[c.TagID(tag)]
	if !ok {
		return c.Tag{}, errTagUnknown()
	}
	return t, nil
}

// faceError is a store's error of the tag's switch or of an answer for a
// face as the UI gets it; a row not found is the file's, the tag being
// known.
func faceError(err error, t c.Tag) error {
	switch {
	case errors.Is(err, c.ErrTagNotPerson):
		return errTagFaceNotPerson(t.Name)
	case errors.Is(err, c.ErrBadTagFace):
		return errTagFaceRefused()
	}
	return storeError(err, errFileUnknown())
}

// SetFace stores the owner's answer for a face of a file, as one step:
// yes also confirms the tag on the file, as Review's Confirm does, takes
// back another person's yes for the face, and takes the face out of the
// faces hidden (ADR 0070 §4).
func (s *TagService) SetFace(file, tag int64, box api.FaceBox, answer string) error {
	ctx := context.Background()
	face := c.TagFace{File: c.FileID(file), Tag: c.TagID(tag), Box: c.FaceBox(box), Answer: c.FaceAnswer(answer)}
	if !face.Box.Valid() || !face.Answer.Valid() {
		return errTagFaceRefused()
	}
	t, err := s.core.faceTag(ctx, tag)
	if err != nil {
		return err
	}
	info := s.core.tagStep(ctx, "face."+answer, 1, tagArg{api.ValueTag, t.ID})
	return s.core.answerStep(ctx, info, t, []c.FaceSpot{{File: face.File, Box: face.Box}}, face.Answer)
}

// answerStep writes the answers for the faces and the person as one step
// and tells what they changed; after a failure half way the groups are read
// again from what was written, in the background.
func (k *Core) answerStep(ctx context.Context, info c.StepInfo, t c.Tag, spots []c.FaceSpot, said c.FaceAnswer) error {
	var others []c.TagID
	err := k.InStepPartly(ctx, info, func(step c.StepID) error {
		return k.answerFaces(ctx, step, t, spots, said, &others)
	}, func() { k.facesPartly(ctx, spots, append(others, t.ID)...) })
	if err != nil {
		return err
	}
	k.facesAnswered(ctx, t.ID, spots, said == c.FaceYes)
	for _, other := range conv.Distinct(others) {
		k.faceChanged(ctx, other)
	}
	return nil
}

// facesPartly tells what a step of answers for faces that failed half way
// may have changed: the files' tags, the persons' fits, and the groups,
// made again in the background from what was written.
func (k *Core) facesPartly(ctx context.Context, spots []c.FaceSpot, tags ...c.TagID) {
	k.TagsChanged.Add(conv.Plain(filesOf(spots))...)
	k.MergeDue()
	for _, tag := range conv.Distinct(tags) {
		k.faceChanged(ctx, tag)
	}
	k.faceGroupsTurned()
}

// faceSaid tells what a Yes or a No for faces changed: the faces are put
// where the answer has them in what the Faces view reads, at once and
// with nothing made again on the caller's path (FaceGroups.Said), and
// the person's fit is due; the suggestions of the new fit follow it in
// the background.
func (k *Core) faceSaid(ctx context.Context, tag c.TagID, spots []c.FaceSpot, yes bool) {
	k.FaceGroups.Said(faceSaid{tag: tag, spots: spots, yes: yes})
	k.faceChanged(ctx, tag)
}

// faceAnswered tells what a tag's switch or an answer taken back
// changed: the person's fit, and the groups made again at once, since
// where the faces go then is read from the stores.
func (k *Core) faceAnswered(ctx context.Context, tag c.TagID) {
	k.faceChanged(ctx, tag)
	logError("faces: the groups after an answer", k.FaceGroups.Regroup(ctx))
}

// faceTag is the tag of the ID when a face may be answered for it: a
// person with Recognise by face on.
func (k *Core) faceTag(ctx context.Context, tag int64) (c.Tag, error) {
	t, err := k.knownTag(ctx, tag)
	switch {
	case err != nil:
		return c.Tag{}, err
	case t.Type != c.TagPerson:
		return c.Tag{}, errTagFaceNotPerson(t.Name)
	case !t.ByFace:
		return c.Tag{}, errTagFaceOff(t.Name)
	}
	return t, nil
}

// ClearFace takes the owner's answer for a face of a file and a tag away,
// as one step; the tag stays on the file as it is.
func (s *TagService) ClearFace(file, tag int64, box api.FaceBox) error {
	ctx := context.Background()
	t, err := s.core.knownTag(ctx, tag)
	if err != nil {
		return err
	}
	err = s.core.InStep(ctx, s.core.tagStep(ctx, "face.clear", 1, tagArg{api.ValueTag, t.ID}), func(step c.StepID) error {
		return faceError(s.core.Lib.ClearTagFace(ctx, step, c.FileID(file), t.ID, c.FaceBox(box)), t)
	})
	if err == nil {
		s.core.faceAnswered(ctx, t.ID)
	}
	return err
}

// FacesOf lists the owner's answers for the faces of a file.
func (s *TagService) FacesOf(file int64) ([]api.TagFace, error) {
	faces, err := s.core.Lib.FileTagFaces(context.Background(), c.FileID(file))
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	return conv.Map(faces, func(f c.TagFace) api.TagFace {
		return api.TagFace{File: int64(f.File), Tag: int64(f.Tag), Box: api.FaceBox(f.Box), Answer: string(f.Answer)}
	}), nil
}

func errTagFaceNotPerson(name string) error {
	return fail(api.APIInvalid, api.ReasonTagFaceNotPerson, "Only a person tag is recognised by face, not "+name,
		map[string]string{api.ValueName: name})
}

func errTagFaceOff(name string) error {
	return fail(api.APIInvalid, api.ReasonTagFaceOff, name+" is not recognised by face",
		map[string]string{api.ValueName: name})
}

func errTagFaceRefused() error {
	return fail(api.APIInvalid, api.ReasonTagFaceRefused, "A face's box lies in the picture and its answer is yes or no", nil)
}
