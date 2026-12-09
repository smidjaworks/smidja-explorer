package classify

import (
	"context"
	"encoding/json"
	"iter"
	"maps"
	"math"
	"slices"

	c "reflib/internal/contracts"
	"reflib/internal/merge"
)

// The match by face (ADR 0065 §7): a tag's rule fitted by FitFace on the
// vectors of its example faces, a recogniser's, and every picture scored
// by its best face. The evidence is face_match's: a row per rule kind as
// the classifier's, with the box of the face that gave each score.

// FaceKinds are the kinds a rule on faces has: there is no phrase for a
// face.
var FaceKinds = []c.RuleKind{c.RuleCentroid, c.RuleLinear}

// FaceVersion is the version of the fitting of the rules on faces, stored
// with each and kept apart from Version, the picture classifier's: rules
// of another version are fitted again. 3 scores a face by the
// recogniser's own calibration and no longer by Platt scaling against the
// library's other faces; 4 may give a rule several centres.
const FaceVersion = 4

// RejectedCeiling is the most a face the owner rejected scores under the
// tag's linear rule: well under ExampleFloor, so faces much like it fall
// under the floor with it.
const RejectedCeiling = 0.3

// FitFace fits a tag's rule on its example faces (ADR 0065 §7); ok is
// false with fewer than MinPositives, or for a recogniser whose scale is
// not calibrated. A face's score is the recogniser's own calibration,
// f.Scale, of its cosine to the rule's vector, as a phrase rule's is its
// embedding model's: nothing is fitted against the library's other
// faces, so the score does not move with how many the library has.
//
//   - The centroid's vector is the examples' normalised mean; with
//     f.Centres, the examples split into clumps of different looks give a
//     centre each, held one after another in the weights, and a face is
//     scored by its nearest (FaceScore, ADR 0074 §2).
//   - The linear rule's, from negatives enough, is the vector nearest
//     that mean under which no negative scores more than RejectedCeiling
//     (vetoed): the centroid, less what the rejected faces share with it.
//     A face rejected as a wrong match is lowered, and faces like it with
//     it; the person's own faces lose only what they share with those.
//
// ex.Background is not read. It stops with ctx's error when ctx ends.
func FitFace(ctx context.Context, f Fitting, ex Examples) (c.ClassifierRule, bool, error) {
	if err := ctx.Err(); err != nil {
		return c.ClassifierRule{}, false, err
	}
	if len(ex.Positives) < MinPositives || !f.Scale.Calibrated() {
		return c.ClassifierRule{}, false, nil
	}
	centres, ok := centresOf(ex.Positives, f.Centres)
	rule := c.ClassifierRule{
		Tag: f.Tag, Model: f.Model, Kind: c.RuleCentroid, Positives: len(ex.Positives), Negatives: len(ex.Negatives),
		CalibA: f.Scale.Logit, CalibB: f.Scale.Bias, Version: FaceVersion, FittedAt: f.At,
	}
	if ok && linearReady(len(ex.Positives), len(ex.Negatives)) {
		// The cosine at which the calibration gives the ceiling.
		most := (logit(RejectedCeiling) - f.Scale.Bias) / f.Scale.Logit
		rule.Kind = c.RuleLinear
		for i, ce := range centres {
			centres[i] = vetoed(ce, ex.Negatives, most)
		}
	}
	rule.Weights = slices.Concat(centres...)
	return rule, ok, nil
}

// logit is the log-odds of a probability.
func logit(p float64) float64 { return math.Log(p / (1 - p)) }

// vetoRounds bounds vetoed's passes over the negatives; it settles in a
// few.
const vetoRounds = 200

// vetoed is the vector nearest centre whose dot product with every
// negative is at most the given one: centre less a share of each negative
// that would score more, found by Hildreth's method, a pass over the
// negatives at a time until none moves.
func vetoed(centre []float32, negatives [][]float32, most float64) []float32 {
	w := make([]float64, len(centre))
	addScaled(w, centre, 1)
	held := make([]float64, len(negatives)) // each negative's share taken out so far
	for range vetoRounds {
		moved := 0.0
		for j, n := range negatives {
			size := dot(n, n)
			if len(n) != len(w) || size == 0 {
				continue
			}
			over := -most
			for i, x := range n {
				over += w[i] * float64(x)
			}
			next := max(0, held[j]+over/size)
			addScaled(w, n, held[j]-next)
			moved, held[j] = max(moved, math.Abs(next-held[j])), next
		}
		if moved < 1e-7 {
			break
		}
	}
	out := make([]float32, len(w))
	for i, x := range w {
		out[i] = float32(x)
	}
	return out
}

// FaceTrusts are the match's counted models on a recogniser, for
// merge.Rules.Models: one per rule kind, at the recogniser's trust.
func FaceTrusts(recogniser string, trust float64) []merge.ModelTrust {
	out := make([]merge.ModelTrust, 0, len(FaceKinds))
	for _, k := range FaceKinds {
		out = append(out, merge.ModelTrust{Producer: c.ProducerFaceMatch, Model: EvidenceModel(k, recogniser), Trust: trust})
	}
	return out
}

// FaceViews are the face vectors of pictures, a picture at a time: each
// vector's view names its face by number.
type FaceViews = iter.Seq2[c.FileID, []c.ViewVector]

// GivenFaces are the faces of a store's answer (VectorStore.GetVectors),
// by file ID.
func GivenFaces(m map[c.FileID][]c.ViewVector) FaceViews {
	return func(yield func(c.FileID, []c.ViewVector) bool) {
		for _, file := range slices.Sorted(maps.Keys(m)) {
			if !yield(file, m[file]) {
				return
			}
		}
	}
}

// FaceHit is a tag a picture's faces name: the rule's kind, its best
// face's probability and that face's number.
type FaceHit struct {
	Hit
	Face int
}

// ScanFaces scores every picture's faces with the rules. A picture's
// probability for a rule is its best face's, written from ExampleFloor. It
// stops with ctx's error when ctx ends.
func ScanFaces(ctx context.Context, views FaceViews, rules []c.ClassifierRule) (map[c.FileID][]FaceHit, error) {
	out := map[c.FileID][]FaceHit{}
	n := 0
	for file, faces := range views {
		if err := looked(ctx, &n); err != nil {
			return nil, err
		}
		for _, r := range rules {
			if hit, ok := bestFace(r, faces); ok {
				out[file] = append(out[file], hit)
			}
		}
	}
	return out, nil
}

// bestFace is the rule's hit on the faces: the one that scores best, the
// lower number of two that score the same; ok is false under the floor.
func bestFace(r c.ClassifierRule, faces []c.ViewVector) (FaceHit, bool) {
	best := FaceHit{Hit: Hit{Tag: r.Tag, Kind: r.Kind, P: -1}}
	for _, f := range faces {
		if f.View.Kind != c.ViewFace || !centresFit(r, f.Vec) {
			continue
		}
		if p := FaceScore(r, f.Vec); p > best.P || (p == best.P && f.View.Index < best.Face) {
			best.P, best.Face = p, f.View.Index
		}
	}
	return best, best.P >= Floor(r.Kind)
}

// FaceScore is a face's probability under a rule on faces: that of the
// rule's centre the face is nearest. A rule of several centres holds
// them one after another in its weights (ADR 0074 §2); a face whose
// vector does not fit them scores 0.
func FaceScore(r c.ClassifierRule, v []float32) float64 {
	if !centresFit(r, v) {
		return 0
	}
	best := math.Inf(-1)
	for at := 0; at < len(r.Weights); at += len(v) {
		best = max(best, r.CalibA*(dot(r.Weights[at:at+len(v)], v)+r.Bias)+r.CalibB)
	}
	return sigmoid(best)
}

// centresFit says whether the rule's weights are whole centres of the
// face's vector's length.
func centresFit(r c.ClassifierRule, v []float32) bool {
	return len(v) > 0 && len(r.Weights) >= len(v) && len(r.Weights)%len(v) == 0
}

// ChangedFaces lists, by ID, the files whose hits differ between two
// scans: a tag gained or lost, another face, or a probability moved by
// Moved or more.
func ChangedFaces(before, after map[c.FileID][]FaceHit) []c.FileID {
	var out []c.FileID
	for file, hits := range after {
		if !sameFaceHits(before[file], hits) {
			out = append(out, file)
		}
	}
	for file := range before {
		if _, ok := after[file]; !ok {
			out = append(out, file)
		}
	}
	slices.Sort(out)
	return out
}

func sameFaceHits(a, b []FaceHit) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		i := slices.IndexFunc(b, func(y FaceHit) bool { return y.Tag == x.Tag })
		if i < 0 || b[i].Kind != x.Kind || b[i].Face != x.Face || abs(b[i].P-x.P) >= Moved {
			return false
		}
	}
	return true
}

// faceScore is a tag's entry of a face_match row.
type faceScore struct {
	score uint16
	box   [4]float64
}

// UpdateFaces is how a file's face_match evidence on a recogniser changes
// when the rules of some tags scored it again, as Update is for the
// classifier's: box gives the box of a face by its number, and a hit
// whose face has none is left out. redone says which tags were scored
// again; nil is every tag.
func UpdateFaces(have []c.Evidence, file c.FileID, recogniser string, hits []FaceHit, box func(face int) (c.FaceBox, bool), redone func(c.TagID) bool) Rewrite {
	var out Rewrite
	for _, kind := range FaceKinds {
		model := EvidenceModel(kind, recogniser)
		old, stored := storedFaces(have, model)
		next := map[c.TagID]faceScore{}
		for tag, s := range old {
			if redone != nil && !redone(tag) {
				next[tag] = s
			}
		}
		for _, h := range hits {
			if b, ok := box(h.Face); ok && h.Kind == kind {
				b = b.Rounded()
				next[h.Tag] = faceScore{score: thousandths(h.P), box: [4]float64{b.X, b.Y, b.W, b.H}}
			}
		}
		switch {
		case maps.Equal(old, next):
		case len(next) == 0 && stored:
			out.Drop = append(out.Drop, model)
		case len(next) > 0:
			out.Put = append(out.Put, faceRow(file, model, next))
		}
	}
	return out
}

// storedFaces reads the file's face_match row of the model; stored is
// false when it has none.
func storedFaces(have []c.Evidence, model string) (map[c.TagID]faceScore, bool) {
	out := map[c.TagID]faceScore{}
	for _, e := range have {
		if e.Producer != c.ProducerFaceMatch || e.Model != model || e.Kind != c.EvidenceTagScores {
			continue
		}
		var ts c.TagScores
		if json.Unmarshal(e.Payload, &ts) == nil && len(ts.Tags) == len(ts.Scores) && len(ts.Tags) == len(ts.Boxes) {
			for i, tag := range ts.Tags {
				out[tag] = faceScore{score: ts.Scores[i], box: ts.Boxes[i]}
			}
		}
		return out, true
	}
	return out, false
}

// faceRow is the evidence row of a model's scores and faces, by tag ID.
func faceRow(file c.FileID, model string, scores map[c.TagID]faceScore) c.Evidence {
	ts := c.TagScores{Tags: slices.Sorted(maps.Keys(scores))}
	for _, tag := range ts.Tags {
		ts.Scores = append(ts.Scores, scores[tag].score)
		ts.Boxes = append(ts.Boxes, scores[tag].box)
	}
	payload, _ := json.Marshal(ts) // a struct of slices of numbers always marshals
	return c.Evidence{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerFaceMatch,
		Model: model, Kind: c.EvidenceTagScores, Payload: payload,
	}
}

// MatchedFaces reads the faces behind a file's face_match evidence on a
// recogniser: for each tag its score, 0 to 1, and the box of the face
// that gave it.
func MatchedFaces(have []c.Evidence, recogniser string) map[c.TagID]MatchedFace {
	out := map[c.TagID]MatchedFace{}
	for _, kind := range FaceKinds {
		scores, _ := storedFaces(have, EvidenceModel(kind, recogniser))
		for tag, s := range scores {
			out[tag] = MatchedFace{
				Kind: kind, P: float64(s.score) / 1000,
				Box: c.FaceBox{X: s.box[0], Y: s.box[1], W: s.box[2], H: s.box[3]},
			}
		}
	}
	return out
}

// MatchedFace is a tag's match on a picture: the rule's kind, the
// probability and the face's box.
type MatchedFace struct {
	Kind c.RuleKind
	P    float64
	Box  c.FaceBox
}
