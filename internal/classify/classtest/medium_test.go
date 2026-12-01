package classtest

import (
	"math"
	"testing"
	"time"

	"reflib/internal/classify"
	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// media is a generated library of the seeded media, each a broad cluster
// with a phrase, as the seeded medium tags are.
type media struct {
	g       *Gen
	lib     *vectors.Loaded
	centres [][]float32
	of      map[c.FileID]c.TagID // each file's true medium
	rules   []c.ClassifierRule
}

// mediumNames are the seeded media, tag IDs from 1 in this order.
var mediumNames = []string{"photo", "illustration", "sketch", "3D render", "screenshot", "pixel art", "AI-generated"}

// AI-generated images are mostly illustrations: their centre is a
// look-alike of illustration's, at the cosine of two look-alike tags.
const (
	illustration = c.TagID(2)
	aiGenerated  = c.TagID(7)
	aiTwin       = 0.9
)

const perMedium = 200

func newMedia(t *testing.T) *media {
	t.Helper()
	return newMediaAt(t, aiTwin)
}

// newMediaAt is the media with AI-generated's centre at cosine twin to
// illustration's.
func newMediaAt(t *testing.T, twin float64) *media {
	t.Helper()
	g := New(42, 50)
	m := &media{g: g, lib: &vectors.Loaded{Model: model, Dim: Dim}, of: map[c.FileID]c.TagID{}}
	file := c.FileID(1)
	for i := range mediumNames {
		tag := c.TagID(i + 1)
		centre := g.Centre()
		if tag == aiGenerated {
			centre = g.Twin(m.centres[illustration-1], twin)
		}
		m.centres = append(m.centres, centre)
		for _, v := range g.Members(centre, 0.6, perMedium) {
			Append(m.lib, file, v)
			m.of[file] = tag
			file++
		}
		rule, ok := classify.Fit(classify.Fitting{Tag: tag, Model: model, Scale: classify.Scale(SigLIP), At: time.Now()},
			classify.Examples{Phrase: g.Phrase(centre)})
		if !ok {
			t.Fatal("no phrase rule")
		}
		m.rules = append(m.rules, rule)
	}
	return m
}

func isMedium(c.TagID) bool { return true }

// The media compete: each file's probabilities add up to 1, only the
// medium ranked first is a hit, and it is the right one; the watched tag
// (photo, tag 1) has a score for every file, low ones too.
func TestTheMediaCompeteByASoftmax(t *testing.T) {
	m := newMedia(t)
	set := classify.NewSet(m.rules, isMedium)
	p := make([]float64, len(m.rules))
	set.Probabilities(m.lib.Vector(0), p)
	sum := 0.0
	for _, x := range p {
		sum += x
	}
	if math.Abs(sum-1) > 1e-9 {
		t.Errorf("the probabilities add up to %v", sum)
	}

	res := classify.Scan(classify.Held(m.lib), set, []c.TagID{1})
	right := 0
	for file, hits := range res.Hits {
		if len(hits) != 1 {
			t.Fatalf("file %d has %d media", file, len(hits))
		}
		if hits[0].Tag == m.of[file] {
			right++
		}
	}
	accuracy := float64(right) / float64(m.lib.Len())
	t.Logf("the medium ranked first is right for %.3f of %d files", accuracy, m.lib.Len())
	if accuracy < 0.9 {
		t.Errorf("accuracy %.3f", accuracy)
	}
	if got := len(res.Watched[1]); got != m.lib.Len() {
		t.Errorf("photo scored on %d files of %d", got, m.lib.Len())
	}
	low := 0
	for _, s := range res.Watched[1] {
		if s < 0.5 {
			low++
		}
	}
	if low < (len(mediumNames)-2)*perMedium {
		t.Errorf("only %d low photo scores kept", low)
	}
}

// A medium with an example rule gives its own calibrated probability in
// place of its share of the softmax.
func TestAMediumWithExamplesLeavesTheSoftmax(t *testing.T) {
	m := newMedia(t)
	ex := classify.Examples{Positives: m.g.Members(m.centres[0], 0.6, 20)}
	for _, i := range classify.Background(m.lib.Len(), classify.BackgroundSize, nil, 1) {
		ex.Background = append(ex.Background, m.lib.Vector(i))
	}
	photo, _ := classify.Fit(classify.Fitting{Tag: 1, Model: model, At: time.Now()}, ex)
	if photo.Kind != c.RuleCentroid {
		t.Fatalf("photo is a %s rule", photo.Kind)
	}
	rules := append([]c.ClassifierRule{photo}, m.rules[1:]...)
	set := classify.NewSet(rules, isMedium)
	p := make([]float64, len(rules))
	v := m.lib.Vector(0) // a photo
	set.Probabilities(v, p)
	if math.Abs(p[0]-classify.Score(photo, v)) > 1e-12 {
		t.Errorf("photo %v, its rule says %v", p[0], classify.Score(photo, v))
	}
	rest := 0.0
	for _, x := range p[1:] {
		rest += x
	}
	if math.Abs(rest-1) > 1e-9 {
		t.Errorf("the other media's shares add up to %v", rest)
	}
}

// The library's images as weak negatives keep a rule fitted on a tag's
// images and a look-alike's rejections from taking in the rest of the
// library.
func TestTheBackgroundIsWeakNegatives(t *testing.T) {
	w := newWorld(t, 9, 0.7, 0.9)
	with := w.examples(0.7, 20, 10)
	without := with
	without.Background = nil
	q, bare := w.measure(fit(t, with)), w.measure(fit(t, without))
	t.Logf("linear 20+10: precision %.3f with the background, %.3f without", q.precision, bare.precision)
	if q.precision <= bare.precision {
		t.Errorf("the background did not help: %.3f against %.3f", q.precision, bare.precision)
	}
}

// mediumQuality is each medium's precision and recall where the medium
// ranked first is the one written.
func (m *media) mediumQuality(res classify.Result) map[c.TagID]quality {
	tp, written := map[c.TagID]int{}, map[c.TagID]int{}
	for file, hits := range res.Hits {
		for _, h := range hits {
			written[h.Tag]++
			if h.Tag == m.of[file] {
				tp[h.Tag]++
			}
		}
	}
	out := map[c.TagID]quality{}
	for i := range mediumNames {
		tag := c.TagID(i + 1)
		q := quality{recall: float64(tp[tag]) / perMedium}
		if written[tag] > 0 {
			q.precision = float64(tp[tag]) / float64(written[tag])
		}
		out[tag] = q
	}
	return out
}

// AI-generated, a look-alike of illustration, is told from it by the
// phrases alone, and the other media keep their quality. The report goes
// on to closer twins, where the phrases start to fail and the owner's
// examples are needed.
func TestAIGeneratedIsToldFromIllustration(t *testing.T) {
	for _, twin := range []float64{aiTwin, 0.95, 0.97, 0.98} {
		m := newMediaAt(t, twin)
		q := m.mediumQuality(classify.Scan(classify.Held(m.lib), classify.NewSet(m.rules, isMedium), nil))
		for i, name := range mediumNames {
			t.Logf("twin %.2f %-13s precision %.3f recall %.3f", twin, name, q[c.TagID(i+1)].precision, q[c.TagID(i+1)].recall)
		}
		if twin != aiTwin {
			continue
		}
		for tag, got := range q {
			if got.precision < 0.9 || got.recall < 0.9 {
				t.Errorf("%s: %+v", mediumNames[tag-1], got)
			}
		}
	}
}
