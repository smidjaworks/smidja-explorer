package classify

import (
	"cmp"
	"context"
	"encoding/json"
	"iter"
	"maps"
	"math"
	"slices"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/merge"
	"reflib/internal/vectors"
)

// The match by face (ADR 0065 §7): a tag's rule fitted by FitFace on the
// vectors of its example faces, a recogniser's, and every picture scored
// by its best face. The evidence is face_match's: a row per rule kind as
// the classifier's, with the box of the face that gave each score.

// FaceKinds are the kinds a face_match row may have. A rule on faces is a
// centroid (FaceVersion 5); the linear kind is that of the rules of the
// versions before, named here so that their evidence is found and
// dropped when a tag is fitted again, and their rules retired.
var FaceKinds = []c.RuleKind{c.RuleCentroid, c.RuleLinear}

// FaceVersion is the version of the fitting of the rules on faces, stored
// with each and kept apart from Version, the picture classifier's: rules
// of another version are fitted again. 3 scores a face by the
// recogniser's own calibration and no longer by Platt scaling against the
// library's other faces; 4 may give a rule several centres; 5 fits a
// centroid only, the rejected faces changing nothing, on the scale of as
// many examples as the calibration was measured with.
const FaceVersion = 5

// FitFace fits a tag's rule on its example faces (ADR 0065 §7); ok is
// false with fewer than MinPositives, or for a recogniser whose scale is
// not calibrated. A face's score is the recogniser's own calibration,
// f.Scale, of its cosine to the rule's vector, as a phrase rule's is its
// embedding model's: nothing is fitted against the library's other
// faces, so the score does not move with how many the library has.
//
// The rule is a centroid, whatever the owner rejected: its vector is the
// examples' mean on the scale of f.MeasuredWith examples (centreOf);
// with f.Centres, the examples split into clumps of different looks give
// a centre each, held one after another in the weights, and a face is
// scored by its nearest (FaceScore, ADR 0074 §2).
//
// ex.Negatives are counted and no more: a face the owner rejected lies
// along the person's own direction, having scored as a match, so a rule
// pushed away from such faces loses the person's own. A rejected face
// stays out by the owner's answer (ScanFaces' Refused). ex.Background is
// not read. It stops with ctx's error when ctx ends.
func FitFace(ctx context.Context, f Fitting, ex Examples) (c.ClassifierRule, bool, error) {
	if err := ctx.Err(); err != nil {
		return c.ClassifierRule{}, false, err
	}
	if len(ex.Positives) < MinPositives || !f.Scale.Calibrated() {
		return c.ClassifierRule{}, false, nil
	}
	centres, ok := centresOf(ex.Positives, f.Centres, f.MeasuredWith)
	rule := c.ClassifierRule{
		Tag: f.Tag, Model: f.Model, Kind: c.RuleCentroid, Positives: len(ex.Positives), Negatives: len(ex.Negatives),
		CalibA: f.Scale.Logit, CalibB: f.Scale.Bias, Version: FaceVersion, FittedAt: f.At,
		Weights: slices.Concat(centres...),
	}
	return rule, ok, nil
}

// centreOf is the centre of example faces, the rule's vector: their mean
// on the scale of measuredWith examples. ok is false when they have no
// mean.
//
// A face's cosine to the mean of n examples grows with n, a stranger's
// as much as the person's own: with every face a unit vector, the mean m
// of n has the squared length alike + (1 - alike)/n, where alike is the
// examples' mean cosine to one another, and a face's cosine to it is its
// dot product with m over that length. The more examples, the shorter
// the mean and the higher every cosine. The recogniser's calibration was
// measured with rules of measuredWith examples, so the mean is divided
// by the length the mean of measuredWith such examples would have,
// sqrt(alike + (1 - alike)/measuredWith): a face scores as it would
// against that many, however many there are. alike is read from the
// examples themselves, as (n × |m|² - 1) / (n - 1); no other face is
// read. With measuredWith examples or fewer, or none given, the mean is
// of unit length.
func centreOf(examples [][]float32, measuredWith int) ([]float32, bool) {
	unit, ok := vectors.Mean(examples)
	n := float64(len(examples))
	if !ok || measuredWith < 2 || len(examples) <= measuredWith {
		return unit, ok
	}
	sum := sumOf(examples, len(unit))
	var length2 float64 // the mean's squared length
	for _, x := range sum {
		length2 += (x / n) * (x / n)
	}
	alike := (n*length2 - 1) / (n - 1)
	at := alike + (1-alike)/float64(measuredWith)
	if at <= 0 {
		return unit, true
	}
	scale := float32(math.Sqrt(length2 / at))
	for i := range unit {
		unit[i] *= scale
	}
	return unit, true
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

// Refused are the faces the owner said are not a tag's person, by tag: a
// face refused gives its tag no score, so the owner's answer alone keeps
// it out, and the picture's other faces are still matched (ADR 0065 §7).
type Refused map[c.TagID]map[c.FaceRef]bool

// ScanFaces scores every picture's faces with the rules, the faces
// refused for a rule's tag left out. A picture's probability for a rule
// is its best face's, written from ExampleFloor. It stops with ctx's
// error when ctx ends.
func ScanFaces(ctx context.Context, views FaceViews, rules []c.ClassifierRule, refused Refused) (map[c.FileID][]FaceHit, error) {
	out := map[c.FileID][]FaceHit{}
	n := 0
	for file, faces := range views {
		if err := looked(ctx, &n); err != nil {
			return nil, err
		}
		for _, r := range rules {
			if hit, ok := bestFace(r, file, faces, refused[r.Tag]); ok {
				out[file] = append(out[file], hit)
			}
		}
	}
	return out, nil
}

// FaceMatch is a picture a person's rule ranked by its best face: the
// face's probability in Cosine's place, and its number.
type FaceMatch struct {
	Match
	Face int
}

// RankFaces is RankRule for a rule on faces ("Find images for this tag" of
// a person recognised by face): the n pictures whose best face scores
// highest, best first, ties by file, the faces refused left out. A picture
// without a face that counts is not among them; one under the floor is, as
// RankRule's are. It writes nothing.
func RankFaces(ctx context.Context, views FaceViews, r c.ClassifierRule, refused map[c.FaceRef]bool, n int) ([]FaceMatch, error) {
	if n <= 0 {
		return nil, nil
	}
	top := conv.NewTopN(n, func(a, b FaceMatch) int {
		return cmp.Or(cmp.Compare(b.Cosine, a.Cosine), cmp.Compare(a.File, b.File))
	})
	seen := 0
	for file, faces := range views {
		if err := looked(ctx, &seen); err != nil {
			return nil, err
		}
		if best := topFace(r, file, faces, refused); best.Face > 0 {
			top.Push(FaceMatch{Match: Match{File: file, Cosine: best.P}, Face: best.Face})
		}
	}
	return top.Sorted(), nil
}

// bestFace is the rule's hit on a picture's faces (topFace); ok is false
// under the floor.
func bestFace(r c.ClassifierRule, file c.FileID, faces []c.ViewVector, refused map[c.FaceRef]bool) (FaceHit, bool) {
	best := topFace(r, file, faces, refused)
	return best, best.P >= Floor(r.Kind)
}

// topFace is a picture's face that scores best under the rule, those
// refused left out, the lower number of two that score the same; face 0
// for a picture with none.
func topFace(r c.ClassifierRule, file c.FileID, faces []c.ViewVector, refused map[c.FaceRef]bool) FaceHit {
	best := FaceHit{Hit: Hit{Tag: r.Tag, Kind: r.Kind, P: -1}}
	for _, f := range faces {
		if f.View.Kind != c.ViewFace || !centresFit(r, f.Vec) || refused[c.FaceRef{File: file, Face: f.View.Index}] {
			continue
		}
		if p := FaceScore(r, f.Vec); p > best.P || (p == best.P && f.View.Index < best.Face) {
			best.P, best.Face = p, f.View.Index
		}
	}
	return best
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

// faceScore is a tag's entry of a face_match row.
type faceScore struct {
	score uint16
	box   [4]float64
}

// FaceUpdate is what a file's face_match evidence is written again with:
// the recogniser, the box of a face by its number, and which tags were
// scored again (nil is every tag). With Exact a row is written whenever
// a score changed; without, a row whose tags and faces are the same and
// whose scores moved by less than Moved is left as it is.
type FaceUpdate struct {
	Recogniser string
	Box        func(face int) (c.FaceBox, bool)
	Redone     func(c.TagID) bool
	Exact      bool
}

// UpdateFaces is how a file's face_match evidence on a recogniser changes
// when the rules of some tags scored it again, as Update is for the
// classifier's. A hit whose face has no box is left out.
func UpdateFaces(have []c.Evidence, file c.FileID, hits []FaceHit, u FaceUpdate) Rewrite {
	var out Rewrite
	for _, kind := range FaceKinds {
		model := EvidenceModel(kind, u.Recogniser)
		old, stored := storedFaces(have, model)
		next := map[c.TagID]faceScore{}
		for tag, s := range old {
			if u.Redone != nil && !u.Redone(tag) {
				next[tag] = s
			}
		}
		for _, h := range hits {
			if b, ok := u.Box(h.Face); ok && h.Kind == kind {
				b = b.Rounded()
				next[h.Tag] = faceScore{score: thousandths(h.P), box: [4]float64{b.X, b.Y, b.W, b.H}}
			}
		}
		switch {
		case maps.Equal(old, next) || (!u.Exact && sameFaceScores(old, next)):
		case len(next) == 0 && stored:
			out.Drop = append(out.Drop, model)
		case len(next) > 0:
			out.Put = append(out.Put, faceRow(file, model, next))
		}
	}
	return out
}

// sameFaceScores says whether two rows name the same tags by the same
// faces, no score moved by Moved or more.
func sameFaceScores(a, b map[c.TagID]faceScore) bool {
	if len(a) != len(b) {
		return false
	}
	for tag, x := range a {
		y, ok := b[tag]
		if !ok || x.box != y.box || math.Abs(float64(x.score)-float64(y.score)) >= Moved*1000 {
			return false
		}
	}
	return true
}

// storedFaces reads the file's face_match row of the model; stored is
// false when it has none.
func storedFaces(have []c.Evidence, model string) (map[c.TagID]faceScore, bool) {
	ts, stored := StoredScores(have, c.ProducerFaceMatch, model)
	out := map[c.TagID]faceScore{}
	if len(ts.Boxes) == len(ts.Tags) {
		for i, tag := range ts.Tags {
			out[tag] = faceScore{score: ts.Scores[i], box: ts.Boxes[i]}
		}
	}
	return out, stored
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
