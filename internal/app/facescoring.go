package app

import (
	"context"
	"sync"
	"time"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/merge"

	c "reflib/internal/contracts"
)

// How recognising by face stands, as the tag's panel reads it (board 146,
// ADR 0065 §7): the face models, what the detector has looked at, and
// each tag with the switch on by what its confirmed pictures gave.

// faceScoring is the state of the tags recognised by face; due are the
// tags waiting to be fitted again. A tag's numbers are those its last fit
// recorded (faceStand), so no tag's pictures are gathered here; a tag not
// fitted yet has the count of its confirmed pictures, all pending.
func (k *Core) faceScoring(ctx context.Context, due map[c.TagID]bool) (api.FaceScoring, error) {
	out := api.FaceScoring{MinFaces: classify.MinPositives, Tags: []api.TagFaceScoring{}}
	tags, err := k.Lib.TagsByFace(ctx)
	if err != nil {
		return out, err
	}
	m, ok := k.faceModels()
	out.Detector, out.Recogniser, out.SuggestsAt = m.Detector, m.Recogniser, k.faceSuggestsAt()
	if !ok || !k.matchesFaces() {
		for _, tag := range tags {
			out.Tags = append(out.Tags, api.TagFaceScoring{Tag: int64(tag), State: api.FaceStateModels})
		}
		return out, k.faceTotals(ctx, m, len(tags) > 0, &out)
	}
	rules, err := k.FaceMatch.faceRules(ctx, m.Recogniser)
	if err != nil {
		return out, err
	}
	stood, err := k.FaceMatch.stood(ctx, m, tags)
	if err != nil {
		return out, err
	}
	for _, tag := range tags {
		rule, fitted := rules[tag]
		out.Tags = append(out.Tags, tagFaceScoring(tag, stood[tag], rule, fitted, due[tag]))
	}
	return out, k.faceTotals(ctx, m, len(tags) > 0, &out)
}

// stood is how each of the tags' pictures stand as examples: as its last
// fit recorded, or, for a tag not fitted yet, its confirmed pictures by
// one count, all still to be looked at.
func (f *FaceMatch) stood(ctx context.Context, m FaceModels, tags []c.TagID) (map[c.TagID]faceCounts, error) {
	stand, err := f.stand(ctx, m)
	if err != nil {
		return nil, err
	}
	var unfitted []c.TagID
	for _, tag := range tags {
		if _, ok := stand.Tags[tag]; !ok {
			unfitted = append(unfitted, tag)
		}
	}
	if len(unfitted) == 0 {
		return stand.Tags, nil
	}
	confirmed, err := f.lib.CountTagsIn(ctx, c.Query{AnyTags: unfitted, ShowHidden: true})
	for _, tag := range unfitted {
		stand.Tags[tag] = faceCounts{Pictures: confirmed[tag], Pending: confirmed[tag]}
	}
	return stand.Tags, err
}

// matchesFaces says whether the match by face runs: the classifier is
// there with the image model it runs beside.
func (k *Core) matchesFaces() bool {
	if k.FaceMatch == nil || k.Classifier == nil {
		return false
	}
	_, ok := k.Classifier.Model()
	return ok
}

// faceTotals fills what the detector has looked at, how many pictures
// wait for a face model now, and, while a tag asks, how many it has still
// to look at and the recogniser to read.
func (k *Core) faceTotals(ctx context.Context, m FaceModels, asked bool, out *api.FaceScoring) error {
	if m.Detector == "" {
		return nil
	}
	n, err := k.Vectors.CountFaces(ctx, m.Detector)
	if err != nil {
		return err
	}
	out.Looked, out.WithFaces, out.Faces = n.Files, n.WithFaces, n.Faces
	for producer, model := range map[string]string{c.ProducerFaceDetector: m.Detector, c.ProducerFaceRecogniser: m.Recogniser} {
		if model == "" {
			continue
		}
		jobs, err := k.Lib.CountModelJobs(ctx, producer, model)
		if err != nil {
			return err
		}
		out.Waiting += jobs.Pending + jobs.Running
	}
	if !asked || k.Describe == nil {
		return nil
	}
	left, err := k.faceLeft.get(m, func() (facesLeft, error) { return k.Describe.facesLeft(ctx) })
	out.Due, out.ToRead = left.due, left.toRead
	return err
}

// facesLeft is how many pictures the detector has still to look at, and
// the recogniser to read.
type facesLeft struct{ due, toRead int }

// faceLeftFor is how long a count of the pictures left is given again:
// each count is a pass over the files' rows of library.db.
const faceLeftFor = 5 * time.Second

// faceLeftCache keeps the last count of the pictures left for the face
// models it was made for; the zero value has none.
type faceLeftCache struct {
	mu     sync.Mutex
	models FaceModels
	at     time.Time
	left   facesLeft
}

// get is the count kept when it is of these models and young enough, else
// a new one from count, kept.
func (h *faceLeftCache) get(m FaceModels, count func() (facesLeft, error)) (facesLeft, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.models == m && !h.at.IsZero() && time.Since(h.at) < faceLeftFor {
		return h.left, nil
	}
	left, err := count()
	if err != nil {
		return facesLeft{}, err
	}
	h.models, h.at, h.left = m, time.Now(), left
	return left, nil
}

// forget drops the count kept: a tag's switch or its examples changed.
func (h *faceLeftCache) forget() {
	h.mu.Lock()
	h.at = time.Time{}
	h.mu.Unlock()
}

// tagFaceScoring is a tag's examples and rule as the panel shows them.
func tagFaceScoring(tag c.TagID, n faceCounts, rule c.ClassifierRule, fitted, due bool) api.TagFaceScoring {
	out := api.TagFaceScoring{
		Tag: int64(tag), Pictures: n.Pictures, Gave: n.Gave, Examples: n.Faces,
		NoFace: n.NoFace, Several: n.Waiting, Unclear: n.Unclear, Pending: n.Pending, Negatives: n.Negatives,
		Due: due,
	}
	switch {
	case fitted:
		out.State, out.Rule = api.FaceStateMatching, string(rule.Kind)
		out.RulePositives, out.RuleNegatives, out.FittedMs = rule.Positives, rule.Negatives, ms(rule.FittedAt)
	case n.Faces >= classify.MinPositives || n.Pending > 0:
		out.State = api.FaceStateFinding // its pictures are being looked at, or its rule is about to be fitted
	default:
		out.State = api.FaceStateFew
	}
	return out
}

// faceTrust is the merge's trust in a face: the recogniser's, 0 without
// one.
func (k *Core) faceTrust() float64 {
	if k.Models == nil {
		return 0
	}
	role, ok := k.Models.Registry().FaceRecogniser()
	if !ok {
		return 0
	}
	return role.Info().Trust
}

// faceSuggestsAt is the score from which a face alone suggests its tag:
// the merge's floor over the recogniser's trust, 1 when it never does or
// there is no recogniser.
func (k *Core) faceSuggestsAt() float64 {
	trust := k.faceTrust()
	if trust <= 0 {
		return 1
	}
	return min(1, merge.DefaultRules().Suggest/trust)
}
