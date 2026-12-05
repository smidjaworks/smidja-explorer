package app

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/merge"

	c "reflib/internal/contracts"
)

// How recognising by face stands, as the tag's panel reads it (board 146,
// ADR 0065 §7): the face models, what the detector has looked at, and
// each tag with the switch on by what its confirmed pictures gave.

// faceScoring is the state of the tags recognised by face; due are the
// tags waiting to be fitted again.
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
		return out, k.faceTotals(ctx, m, &out)
	}
	rules, err := k.FaceMatch.faceRules(ctx, m.Recogniser)
	if err != nil {
		return out, err
	}
	for _, tag := range tags {
		g, err := k.FaceMatch.gather(ctx, m, tag)
		if err != nil {
			return out, err
		}
		rule, fitted := rules[tag]
		out.Tags = append(out.Tags, tagFaceScoring(tag, g.counts(), rule, fitted, due[tag]))
	}
	return out, k.faceTotals(ctx, m, &out)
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

// faceTotals fills what the detector has looked at and how many pictures
// wait for a face model now.
func (k *Core) faceTotals(ctx context.Context, m FaceModels, out *api.FaceScoring) error {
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
	return nil
}

// tagFaceScoring is a tag's examples and rule as the panel shows them.
func tagFaceScoring(tag c.TagID, n faceCounts, rule c.ClassifierRule, fitted, due bool) api.TagFaceScoring {
	out := api.TagFaceScoring{
		Tag: int64(tag), Pictures: n.pictures, Gave: n.gave, Examples: n.faces,
		NoFace: n.noFace, Several: n.waiting, Unclear: n.unclear, Pending: n.pending, Negatives: n.negatives,
		Due: due,
	}
	switch {
	case fitted:
		out.State, out.Rule = api.FaceStateMatching, string(rule.Kind)
		out.RulePositives, out.RuleNegatives, out.FittedMs = rule.Positives, rule.Negatives, ms(rule.FittedAt)
	case n.faces >= classify.MinPositives || n.pending > 0:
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
