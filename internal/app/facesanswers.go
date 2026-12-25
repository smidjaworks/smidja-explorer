package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// The owner's answers in the Faces view (ADR 0070 §4): Name… and This
// is…, which say who faces are, and Not the same person. Each is one step
// of undo, and the groups are made again at once.

func errFaceGone() error {
	return fail(api.APINotFound, api.ReasonFaceGone, "This face is no longer among those found", nil)
}

// spots are the faces as the answers name them, by picture and box.
func (fc *faceCensus) spots(refs []api.FaceRef) ([]c.FaceSpot, error) {
	out := make([]c.FaceSpot, len(refs))
	for i, r := range refs {
		box, ok := fc.box(faceRefOf(r))
		if !ok {
			return nil, errFaceGone()
		}
		out[i] = c.FaceSpot{File: c.FileID(r.File), Box: box}
	}
	return out, nil
}

// answering is the census the answers are given on: the one the view
// reads, which names the faces the owner sees, or, with none made yet,
// one read now.
func (k *Core) answering(ctx context.Context) (*faceCensus, error) {
	if k.FaceGroups == nil {
		return nil, errNoFaceModels()
	}
	if m, ok := k.faceModels(); ok {
		if made := k.FaceGroups.kept(m); made != nil {
			return made.census, nil
		}
	}
	cen, err := k.faceCensus(ctx)
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	if cen == nil {
		return nil, errNoFaceModels()
	}
	return cen, nil
}

// Name says who the faces are (FacesAPI.Name).
func (s *FacesService) Name(faces []api.FaceRef, tag int64, name string) (int64, error) {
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
	var made c.Tag
	if tag == 0 {
		if made, err = k.tagVocab().newTag(string(c.TagPerson), name); err != nil {
			return 0, err
		}
	}
	info := k.tagStep(ctx, "faces.name", len(spots), tagArg{api.ValueTag, c.TagID(tag)})
	if tag == 0 {
		info.Args[api.ValueTag], info.Args["tagKind"] = made.Name, string(c.TagPerson)
	}
	id, others := c.TagID(tag), []c.TagID{}
	err = k.InStepPartly(ctx, info, func(step c.StepID) error {
		t, err := k.namedTag(ctx, step, c.TagID(tag), made)
		id = t.ID
		if err != nil {
			return err
		}
		return k.answerFaces(ctx, step, t, spots, c.FaceYes, &others)
	}, func() {
		k.personMade(id, made)
		k.facesPartly(ctx, spots, append(others, id)...)
	})
	if err != nil {
		return 0, err
	}
	k.personMade(id, made)
	k.named(ctx, spots, append(others, id))
	return int64(id), nil
}

// namedTag is the person the faces are named for: made new in the step,
// or the tag given, a person, with Recognise by face switched on.
func (k *Core) namedTag(ctx context.Context, step c.StepID, tag c.TagID, made c.Tag) (c.Tag, error) {
	t := made
	if tag == 0 {
		id, err := k.Lib.PutTag(ctx, step, made)
		if err != nil {
			return t, tagError(err)
		}
		t.ID = id
	} else {
		known, err := k.knownTag(ctx, int64(tag))
		if err != nil {
			return t, err
		}
		if known.Type != c.TagPerson {
			return t, errTagFaceNotPerson(known.Name)
		}
		t = known
	}
	if t.ByFace {
		return t, nil
	}
	t.ByFace = true
	return t, faceError(k.Lib.SetTagByFace(ctx, step, t.ID, true), t)
}

// takeBackOthers takes back a Yes another person has for the face, and
// adds that person to others: a face is one person's.
func (k *Core) takeBackOthers(ctx context.Context, step c.StepID, sp c.FaceSpot, tag c.TagID, others *[]c.TagID) error {
	answers, err := k.Lib.FileTagFaces(ctx, sp.File)
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	for _, a := range answers {
		if a.Tag == tag || a.Answer != c.FaceYes || !a.Box.SameFace(sp.Box) {
			continue
		}
		if err := k.Lib.ClearTagFace(ctx, step, sp.File, a.Tag, a.Box); err != nil {
			return storeError(err, errFileUnknown())
		}
		*others = append(*others, a.Tag)
	}
	return nil
}

// personMade tells the vocabulary of the person Name… made; nothing for
// one that was there, or that was not made.
func (k *Core) personMade(tag c.TagID, made c.Tag) {
	if made.Name != "" && tag != 0 {
		logError("faces: a new person's name", k.tagVocab().vocabularyChanged(nil, tag, tagkey.Alias(made.Name)))
	}
}

// named tells what Name… changed: the files' tags, the fits of the person
// and of those the faces were taken from, and the groups made again.
func (k *Core) named(ctx context.Context, spots []c.FaceSpot, tags []c.TagID) {
	k.TagsChanged.Add(conv.Plain(filesOf(spots))...)
	k.MergeDue()
	for _, tag := range conv.Distinct(tags) {
		k.faceChanged(ctx, tag)
	}
	logError("faces: the groups after an answer", k.FaceGroups.Regroup(ctx))
}

// Apart says the faces are not the same person as the face from
// (FacesAPI.Apart).
func (s *FacesService) Apart(faces []api.FaceRef, from api.FaceRef) error {
	ctx := context.Background()
	k := s.core
	cen, err := k.answering(ctx)
	if err != nil {
		return err
	}
	spots, err := cen.spots(append([]api.FaceRef{from}, faces...))
	if err != nil || len(spots) < 2 {
		return err
	}
	pairs := make([]c.FaceApart, 0, len(spots)-1)
	for _, sp := range spots[1:] {
		pairs = append(pairs, c.FaceApart{A: spots[0], B: sp})
	}
	err = k.InStep(ctx, stepOf("faces.apart", len(pairs)), func(step c.StepID) error {
		return faceError(k.Lib.SetFacesApart(ctx, step, pairs), c.Tag{})
	})
	if err != nil {
		return err
	}
	if err := k.FaceGroups.Regroup(ctx); err != nil {
		facesLog.Error("the groups after an answer", "err", err)
	}
	return nil
}
