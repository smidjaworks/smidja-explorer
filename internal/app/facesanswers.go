package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// The owner's answers in the Faces view (ADR 0070 §4): Name… and This
// is…, which say who faces are, and Not the same person. Each is one step
// of undo. A name is put into what the view reads before it returns
// (faceSaid, named) and the groups follow in the background; Not the same
// person makes the groups again at once.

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
	id, err := asStep(ctx, k, info, func(step c.StepID) (c.TagID, error) {
		return k.nameFaces(ctx, step, cen, spots, c.TagID(tag), made)
	})
	if err != nil {
		return 0, err
	}
	k.named(ctx, id, made, spots)
	return int64(id), nil
}

// nameFaces writes Name… in the step: the new tag, the switch, and for
// each face the tag confirmed on its picture, another person's Yes for
// it taken back and a Yes for this one; a face hidden leaves the faces
// hidden.
func (k *Core) nameFaces(ctx context.Context, step c.StepID, cen *faceCensus, spots []c.FaceSpot, tag c.TagID, made c.Tag) (c.TagID, error) {
	t, err := k.namedTag(ctx, step, tag, made)
	if err != nil {
		return 0, err
	}
	confirm := []c.TagDecision{{Tag: t.ID, State: c.TagConfirmed}}
	if err := faceError(k.Lib.SettleTags(ctx, step, filesOf(spots), confirm), t); err != nil {
		return 0, err
	}
	for _, sp := range spots {
		if err := k.takeBackOthers(ctx, step, cen, sp, t.ID); err != nil {
			return 0, err
		}
		face := c.TagFace{File: sp.File, Tag: t.ID, Box: sp.Box, Answer: c.FaceYes}
		if err := faceError(k.Lib.SetTagFace(ctx, step, face), t); err != nil {
			return 0, err
		}
	}
	return t.ID, k.unhide(ctx, step, spots)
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

// takeBackOthers takes back a Yes another person has for the face: a face
// is one person's.
func (k *Core) takeBackOthers(ctx context.Context, step c.StepID, cen *faceCensus, sp c.FaceSpot, tag c.TagID) error {
	ref, ok := cen.refAt(sp.File, sp.Box)
	if !ok {
		return nil
	}
	for other, answer := range cen.said[ref] {
		if other != tag && answer == c.FaceYes {
			if err := k.Lib.ClearTagFace(ctx, step, sp.File, other, sp.Box); err != nil {
				return storeError(err, errFileUnknown())
			}
		}
	}
	return nil
}

// named tells what Name… changed: the tag made, the files' tags, the
// faces put into what the view reads, out of their groups, the count of
// the pictures left forgotten (the switch may have come on), and the
// person's fit due; the groups are made again in the background, after
// the fit (faceSaid).
func (k *Core) named(ctx context.Context, tag c.TagID, made c.Tag, spots []c.FaceSpot) {
	if made.Name != "" {
		logError("faces: a new person's name", k.tagVocab().vocabularyChanged(nil, tag, tagkey.Alias(made.Name)))
	}
	k.TagsChanged.Add(conv.Plain(filesOf(spots))...)
	k.MergeDue()
	k.FaceGroups.Said(faceSaid{tag: tag, spots: spots, yes: true, named: true})
	k.faceLeft.forget()
	k.faceChanged(ctx, tag)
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
