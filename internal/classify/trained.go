package classify

import (
	"context"
	"embed"
	"encoding/binary"
	"hash/fnv"
	"math"
	"slices"
	"strconv"

	c "reflib/internal/contracts"
)

// The media's trained rule (ADR 0085, board 263): two ways to score a
// picture's vector against six media at once, a linear function and a small
// neural network, taught beforehand on openly licensed pictures, and their
// blend, which is the probability. The numbers come from the sister
// repository smidja-explorer-research (medium/train.py), one file an
// embedding model.

//go:embed trained/*.bin
var trainedFiles embed.FS

// TrainedMedium is a medium the trained rule speaks of: the tag by its name
// and the description the app gave it, which the rule stands for.
type TrainedMedium struct{ Name, Description string }

// trainedMedia are the media in the order of the rule's classes. The last,
// past the classes, is told apart by no class of its own: the pictures it
// was taught on have sketches among the illustrations.
var trainedMedia = []TrainedMedium{
	{"photo", "a photograph"},
	{"illustration", "a digital illustration or painting"},
	{"3D render", "a 3D rendered image"},
	{"screenshot", "a screenshot of a computer screen, an app or a game"},
	{"pixel art", "pixel art"},
	{"AI-generated", "an AI-generated image"},
	{"sketch", "a rough pencil or ink sketch"},
}

// Trained is the media's trained rule of one embedding model.
type Trained struct {
	Media []TrainedMedium
	pack  []float32
	head  head
}

// TrainedFor is the embedding model's trained rule; nil when it has none.
func TrainedFor(embedding string) *Trained {
	data, err := trainedFiles.ReadFile("trained/" + embedding + ".bin")
	if err != nil {
		return nil
	}
	pack := make([]float32, len(data)/4)
	for i := range pack {
		pack[i] = math.Float32frombits(binary.LittleEndian.Uint32(data[4*i:]))
	}
	return newTrained(pack, trainedMedia)
}

// newTrained is the rule of a file's numbers; nil when they are not one.
func newTrained(pack []float32, media []TrainedMedium) *Trained {
	h, ok := unpack(pack)
	if !ok {
		return nil
	}
	return &Trained{Media: media, pack: pack, head: h}
}

// Class is the class of a medium by its place in Media, -1 for one the rule
// has no class for.
func (t *Trained) Class(medium int) int {
	if medium < 0 || medium >= t.head.classes {
		return -1
	}
	return medium
}

// Mark names the rule's numbers, so that another version of them has the
// rules fitted again.
func (t *Trained) Mark() string {
	f := fnv.New64a()
	_ = binary.Write(f, binary.LittleEndian, t.pack) // a hash never fails
	return strconv.FormatUint(f.Sum64(), 36)
}

// TrainedClass is a medium's part of a trained rule: Class is -1 for a
// medium the rule has no class for.
type TrainedClass struct {
	Rule  *Trained
	Class int
}

// fitTrained packs the rule whole, its class and the numbers all its media
// share, so a stored rule scores by itself.
func fitTrained(_ context.Context, _ Fitting, ex Examples, rule *c.ClassifierRule) error {
	rule.Weights = append([]float32{float32(ex.Trained.Class)}, ex.Trained.Rule.pack...)
	rule.CalibA = 1
	return nil
}

// taught folds the trained rule into one learned from the owner's examples
// (rivalry.fold): its class, how much it counts beside the examples, its
// numbers and the examples' weights.
func taught(rule c.ClassifierRule, weight float64, t TrainedClass) c.ClassifierRule {
	rule.Kind = c.RuleTaught
	rule.Weights = slices.Concat([]float32{float32(t.Class), float32(weight)}, t.Rule.pack, rule.Weights)
	return rule
}

// trainedPart is what a stored rule has of a trained one: the pack its
// media share, its class, how much it counts, and the weights of the
// owner's examples beside it, none for a trained rule alone.
type trainedPart struct {
	pack     []float32
	class    int
	weight   float64
	examples []float32
}

// partOf reads the trained part of a rule; ok is false for a rule without.
func partOf(r c.ClassifierRule) (t trainedPart, ok bool) {
	w := r.Weights
	switch {
	case r.Kind == c.RuleTrained && len(w) > 1:
		t = trainedPart{class: int(w[0]), weight: 1, pack: w[1:]}
	case r.Kind == c.RuleTaught && len(w) > 2:
		n := packLen(w[2:])
		if n == 0 || len(w) < 2+n {
			return t, false
		}
		t = trainedPart{class: int(w[0]), weight: float64(w[1]), pack: w[2 : 2+n], examples: w[2+n:]}
	default:
		return t, false
	}
	return t, t.class >= 0 && packLen(t.pack) == len(t.pack) && t.class < int(t.pack[0])
}

// logit is the rule's log-odds, or a medium's share of the media's softmax,
// where the trained rule gives its class the log-probability p.
func (t trainedPart) logit(r c.ClassifierRule, v []float32, p float64) float64 {
	if t.examples == nil {
		return p
	}
	return r.CalibA*(dot(t.examples, v)+r.Bias) + r.CalibB + t.weight*p
}

// trainedLogit is linearLogit for a rule with a trained part, scored alone:
// a Set scores the media together.
func trainedLogit(r c.ClassifierRule, v []float32) float64 {
	t, ok := partOf(r)
	if !ok {
		return math.Inf(-1)
	}
	h, _ := unpack(t.pack)
	p := h.score(v).p[t.class]
	return t.logit(r, v, p) - logRest(p)
}

// layer is a linear step: a row of weights and a bias for each output.
type layer struct {
	rows [][]float32
	bias []float32
}

// of writes the layer's outputs for v into out.
func (l layer) of(v []float32, out []float32) {
	for i, r := range l.rows {
		out[i] = float32(dot(r, v)) + l.bias[i]
	}
}

// head is a trained rule's numbers, as views of its pack: classes, dim,
// hidden and each class's count of phrases, then
//
//	phrases  each phrase's text vector, at the model's logit scale
//	words    classes × classes, the linear function's weights of the phrases
//	linear   classes × dim, and its bias
//	first    hidden × dim, and its bias: the network, a ReLU after it
//	second   classes × hidden, and its bias
//	blend    classes × (classes of the function, classes of the network)
//	alone    the function's and the network's own calibration, classes ×
//	         classes each
//
// every matrix by rows with its bias after it but the words, whose bias is
// the linear one's.
type head struct {
	classes, dim, hidden int
	phrases              [][][]float32
	words                [][]float32
	linear               layer
	first, second        layer
	blend                layer
	alone                [2]layer
}

// packLen is how many numbers the head that starts w has; 0 when none can
// start so.
func packLen(w []float32) int {
	if len(w) < 3 {
		return 0
	}
	k, dim, hidden, total := int(w[0]), int(w[1]), int(w[2]), 0
	if k < 2 || dim < 1 || hidden < 1 || max(k, dim, hidden) > len(w) || len(w) < 3+k {
		return 0
	}
	for _, n := range w[3 : 3+k] {
		if n < 1 || int(n) > len(w) {
			return 0
		}
		total += int(n)
	}
	return 3 + k + total*dim + k*k + k*(dim+1) + hidden*(dim+1) + k*(hidden+1) + k*(2*k+1) + 2*k*(k+1)
}

// unpack reads a head; ok is false when the numbers are not one.
func unpack(w []float32) (h head, ok bool) {
	if n := packLen(w); n == 0 || n != len(w) {
		return head{}, false
	}
	h.classes, h.dim, h.hidden = int(w[0]), int(w[1]), int(w[2])
	k, counts := h.classes, w[3:3+int(w[0])]
	r := reader{rest: w[3+k:]}
	for _, n := range counts {
		h.phrases = append(h.phrases, r.rows(int(n), h.dim))
	}
	h.words = r.rows(k, k)
	h.linear = r.layer(k, h.dim)
	h.first, h.second = r.layer(h.hidden, h.dim), r.layer(k, h.hidden)
	h.blend = r.layer(k, 2*k)
	h.alone = [2]layer{r.layer(k, k), r.layer(k, k)}
	return h, true
}

// reader takes matrices off the front of a list of numbers.
type reader struct{ rest []float32 }

func (r *reader) take(n int) []float32 {
	out := r.rest[:n:n]
	r.rest = r.rest[n:]
	return out
}

func (r *reader) rows(n, width int) [][]float32 {
	out := make([][]float32, n)
	for i := range out {
		out[i] = r.take(width)
	}
	return out
}

func (r *reader) layer(n, width int) layer {
	rows := r.rows(n, width)
	return layer{rows: rows, bias: r.take(n)}
}

// outcome is what a head says of a vector, class by class: p is the blend's
// log-probability, least the lesser of the two ways' own probabilities.
type outcome struct{ p, least []float64 }

// leastLog bounds each way's log-probability in the blend, as taught.
var leastLog = math.Log(1e-6)

// score is the head's outcome for a unit vector.
func (h head) score(v []float32) outcome {
	k := h.classes
	words, both, hidden := h.wordScores(v), make([]float32, 2*k), make([]float32, h.hidden)
	h.linear.of(v, both[:k])
	for i, row := range h.words {
		both[i] += float32(dot(row, words))
	}
	h.first.of(v, hidden)
	for i, x := range hidden {
		hidden[i] = max(x, 0)
	}
	h.second.of(hidden, both[k:])
	for _, part := range [][]float32{both[:k], both[k:]} {
		for i, x := range logShares(part) {
			part[i] = float32(max(x, leastLog))
		}
	}
	out, room := outcome{least: make([]float64, k)}, make([]float32, k)
	h.blend.of(both, room)
	out.p = logShares(room)
	for way, l := range h.alone {
		l.of(both[way*k:(way+1)*k], room)
		for i, x := range logShares(room) {
			if p := math.Exp(x); way == 0 || p < out.least[i] {
				out.least[i] = p
			}
		}
	}
	return out
}

// wordScores are the classes' scores by their phrases, the log-mean of each
// phrase's, less the classes' mean.
func (h head) wordScores(v []float32) []float32 {
	out, mean := make([]float32, h.classes), float32(0)
	for i, phrases := range h.phrases {
		z := make([]float64, len(phrases))
		for j, t := range phrases {
			z[j] = dot(t, v)
		}
		out[i] = float32(logSum(z) - math.Log(float64(len(z))))
		mean += out[i] / float32(h.classes)
	}
	for i := range out {
		out[i] -= mean
	}
	return out
}

// logShares are the logs of the softmax of z.
func logShares(z []float32) []float64 {
	out := make([]float64, len(z))
	for i, x := range z {
		out[i] = float64(x)
	}
	sum := logSum(out)
	for i := range out {
		out[i] -= sum
	}
	return out
}

// logSum is log Σ e^z.
func logSum(z []float64) float64 {
	most := slices.Max(z)
	sum := 0.0
	for _, x := range z {
		sum += math.Exp(x - most)
	}
	return most + math.Log(sum)
}

// logRest is log(1 − e^p): what a class of log-probability p leaves the
// others, held off nothing.
func logRest(p float64) float64 { return math.Log(max(-math.Expm1(p), 1e-6)) }
