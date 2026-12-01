package classtest

import (
	"fmt"
	"testing"
	"time"

	"reflib/internal/classify"
	c "reflib/internal/contracts"
)

// photo is the first seeded medium.
const photo = c.TagID(1)

// lesson is a medium the owner teaches: confirms of fresh images of it,
// and rejections of fresh images of another medium.
type lesson struct {
	name     string
	tag      c.TagID
	twin     float64 // AI-generated's centre's cosine to illustration's
	pos      int
	rejected c.TagID
	neg      int
	// blurred gives the medium a phrase that cannot tell it from the
	// medium it rejects: that medium's own.
	blurred bool
	// noisy gives the medium a phrase of a centre at this cosine to its
	// own: a description that says only part of what the medium is.
	noisy float64
	// least is the precision and recall the taught medium reaches, the
	// other media keeping 0.9 where the phrases had it; 0 only reports.
	least float64
}

var lessons = []lesson{
	{name: "photo, 20 confirms", tag: photo, twin: aiTwin, pos: 20, least: 0.9},
	{name: "photo, 5 confirms", tag: photo, twin: aiTwin, pos: 5, least: 0.9},
	{name: "AI-generated 20+10", tag: aiGenerated, twin: aiTwin, pos: 20, rejected: illustration, neg: 10, least: 0.9},
	{name: "AI-generated 20 at 0.95", tag: aiGenerated, twin: 0.95, pos: 20, rejected: illustration, neg: 10},
	{name: "AI-generated 20 at 0.97", tag: aiGenerated, twin: 0.97, pos: 20, rejected: illustration, neg: 10},
	{name: "AI-generated, blurred", tag: aiGenerated, twin: aiTwin, pos: 20, rejected: illustration, neg: 10, blurred: true, least: 0.8},
	{name: "AI-generated 50+20, bl.", tag: aiGenerated, twin: aiTwin, pos: 50, rejected: illustration, neg: 20, blurred: true, least: 0.9},
	{name: "photo 20, noisy 0.5", tag: photo, twin: aiTwin, pos: 20, noisy: 0.5},
	{name: "photo 20, noisy 0.3", tag: photo, twin: aiTwin, pos: 20, noisy: 0.3, least: 0.9},
	{name: "AI 20+10, noisy 0.5", tag: aiGenerated, twin: aiTwin, pos: 20, rejected: illustration, neg: 10, noisy: 0.5},
	{name: "AI 20+10, noisy 0.3", tag: aiGenerated, twin: aiTwin, pos: 20, rejected: illustration, neg: 10, noisy: 0.3},
}

// shareSlack is how far a taught medium's mean share on its own images
// may fall below the phrase's: Platt scaling's targets are pulled in from
// 1 (platt), so a share the phrase put at 1.000 is calibrated to 0.99.
const shareSlack = 0.01

// blur gives the lesson's medium the phrase of the medium it rejects.
func (m *media) blur(t *testing.T, l lesson) {
	t.Helper()
	rule, ok := classify.Fit(classify.Fitting{Tag: l.tag, Model: model, Scale: classify.Scale(SigLIP), At: time.Now()},
		classify.Examples{Phrase: m.g.Phrase(m.centres[l.rejected-1])})
	if !ok {
		t.Fatal("no phrase rule")
	}
	m.rules[l.tag-1] = rule
}

// noise gives the lesson's medium the phrase of a centre at the lesson's
// cosine to its own.
func (m *media) noise(t *testing.T, l lesson) {
	t.Helper()
	rule, ok := classify.Fit(classify.Fitting{Tag: l.tag, Model: model, Scale: classify.Scale(SigLIP), At: time.Now()},
		classify.Examples{Phrase: m.g.Phrase(m.g.At(m.centres[l.tag-1], l.noisy))})
	if !ok {
		t.Fatal("no phrase rule")
	}
	m.rules[l.tag-1] = rule
}

// examples are the lesson's examples, a share of the confirms wrong, with
// the library's background as the job picks it.
func (m *media) examples(l lesson) classify.Examples {
	ex := classify.Examples{Positives: m.g.Mislabel(m.g.Members(m.centres[l.tag-1], 0.6, l.pos), wrongShare)}
	if l.neg > 0 {
		ex.Negatives = m.g.Members(m.centres[l.rejected-1], 0.6, l.neg)
	}
	for _, i := range classify.Background(m.lib.Len(), classify.BackgroundSize, nil, uint64(l.tag)) {
		ex.Background = append(ex.Background, m.lib.Vector(i))
	}
	ex.Rivals = m.rules
	return ex
}

// taught is the media's rules with the lesson's medium fitted on its
// examples.
func (m *media) taught(t *testing.T, l lesson) []c.ClassifierRule {
	t.Helper()
	rule, ok := classify.Fit(classify.Fitting{Tag: l.tag, Model: model, Scale: classify.Scale(SigLIP), At: time.Now()}, m.examples(l))
	if !ok || rule.Kind == c.RulePhrase {
		t.Fatalf("%s: a %s rule", l.name, rule.Kind)
	}
	rules := append([]c.ClassifierRule(nil), m.rules...)
	rules[l.tag-1] = rule
	return rules
}

// share is the medium's mean probability on its own images.
func (m *media) share(res classify.Result, tag c.TagID) float64 {
	sum := 0.0
	for file, p := range res.Watched[tag] {
		if m.of[file] == tag {
			sum += float64(p)
		}
	}
	return sum / perMedium
}

// Teaching a medium makes it win more on its own images, never less: its
// mean share on them does not fall, and where a lesson promises it, its
// precision and recall reach its least and the other media keep 0.9 where
// the phrases had it. The report goes on to closer twins, where the
// phrases are near their limit, to a phrase that cannot tell the medium
// from the one it rejects, where the examples alone tell them, and to
// noisy phrases, of a centre at cosine 0.5 or 0.3 to the medium's own:
// there the phrase's weight is learned below 1, so photo taught by 20
// confirms reaches recall 0.9 (0.82 with the phrase at full weight).
func TestTeachingAMediumMakesItWinMore(t *testing.T) {
	report := "\nlesson                  | phrase: share recall precision | taught: share recall precision\n"
	for _, l := range lessons {
		m := newMediaAt(t, l.twin)
		if l.blurred {
			m.blur(t, l)
		}
		if l.noisy > 0 {
			m.noise(t, l)
		}
		watch := []c.TagID{l.tag}
		before := classify.Scan(classify.Held(m.lib), classify.NewSet(m.rules, isMedium), watch)
		after := classify.Scan(classify.Held(m.lib), classify.NewSet(m.taught(t, l), isMedium), watch)
		qb, qa := m.mediumQuality(before), m.mediumQuality(after)
		sb, sa := m.share(before, l.tag), m.share(after, l.tag)
		report += fmt.Sprintf("%-23s | %12.3f %6.3f %9.3f | %12.3f %6.3f %9.3f\n", l.name,
			sb, qb[l.tag].recall, qb[l.tag].precision, sa, qa[l.tag].recall, qa[l.tag].precision)
		if sa < sb-shareSlack {
			t.Errorf("%s: its share on its images fell from %.3f to %.3f", l.name, sb, sa)
		}
		if l.least > 0 {
			m.holds(t, l, qb, qa)
		}
	}
	t.Log(report)
}

// holds checks a lesson's promise: the taught medium at its least, the
// others at 0.9 where the phrases had it.
func (m *media) holds(t *testing.T, l lesson, before, after map[c.TagID]quality) {
	t.Helper()
	for tag, got := range after {
		want := min(0.9, before[tag].recall, before[tag].precision)
		if tag == l.tag {
			want = l.least
		}
		if got.recall < want || got.precision < want {
			t.Errorf("%s: %s at precision %.3f recall %.3f, want %.2f", l.name, mediumNames[tag-1], got.precision, got.recall, want)
		}
	}
}
