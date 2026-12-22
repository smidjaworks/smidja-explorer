package merge

import (
	"testing"

	c "reflib/internal/contracts"
)

// A rule goes by the classifier's own probability, whatever the merge makes
// of it; the owner's answers and another medium stand in its way.
func TestARuleTagsByTheClassifiersOwnScore(t *testing.T) {
	t.Parallel()
	const photo, drawing, coat = 1, 2, 3
	v := NewVocabulary([]c.Tag{
		{ID: photo, Type: c.TagMedium, Name: "photo"},
		{ID: drawing, Type: c.TagMedium, Name: "illustration"},
		{ID: coat, Type: c.TagGeneral, Name: "coat"},
	}, nil, nil)
	r := taggerRules(ModelTrust{Producer: c.ProducerClassifier, Model: "phrase:m", Trust: 0.55})
	scores := func(tag c.TagID, thousandths uint16) c.Evidence {
		return c.Evidence{
			Producer: c.ProducerClassifier, Model: "phrase:m", Kind: c.EvidenceTagScores,
			Payload: payload(t, c.TagScores{Tags: []c.TagID{tag}, Scores: []uint16{thousandths}}),
		}
	}
	on := func(tag c.TagID, percent int) []c.AutoRule {
		return []c.AutoRule{{Tag: tag, Percent: percent, On: true}}
	}
	twoWays := func(p, least uint16) c.Evidence {
		return c.Evidence{
			Producer: c.ProducerClassifier, Model: "phrase:m", Kind: c.EvidenceTagScores,
			Payload: payload(t, c.TagScores{Tags: []c.TagID{photo}, Scores: []uint16{p}, Least: []uint16{least}}),
		}
	}
	sure := []c.AutoRule{{Tag: photo, Percent: 95, On: true, Sure: true}}
	answered := func(tag c.TagID, s c.TagState) []c.TagAssignment { return []c.TagAssignment{{Tag: tag, State: s}} }
	drawn := sidecar(t, "txt", raw("illustration"))
	cases := []struct {
		name  string
		in    c.MergeInput
		rules []c.AutoRule
		want  c.TagID
	}{
		{"at its percentage", c.MergeInput{Evidence: []c.Evidence{scores(photo, 950)}}, on(photo, 95), photo},
		{"below it", c.MergeInput{Evidence: []c.Evidence{scores(photo, 949)}}, on(photo, 95), 0},
		{"any tag", c.MergeInput{Evidence: []c.Evidence{scores(coat, 910)}}, on(coat, 90), coat},
		{"a rule that is off", c.MergeInput{Evidence: []c.Evidence{scores(photo, 990)}}, []c.AutoRule{{Tag: photo, Percent: 95}}, 0},
		{"both ways asked, one says less", c.MergeInput{Evidence: []c.Evidence{twoWays(970, 799)}}, sure, 0},
		{"both ways asked, both reach it", c.MergeInput{Evidence: []c.Evidence{twoWays(970, 800)}}, sure, photo},
		{"both ways asked, the blend below", c.MergeInput{Evidence: []c.Evidence{twoWays(940, 900)}}, sure, 0},
		{"both ways not asked", c.MergeInput{Evidence: []c.Evidence{twoWays(970, 100)}}, on(photo, 95), photo},
		{"both ways asked of a tag with one", c.MergeInput{Evidence: []c.Evidence{scores(photo, 970)}}, sure, photo},
		{"another tag's rule", c.MergeInput{Evidence: []c.Evidence{scores(photo, 990)}}, on(coat, 95), 0},
		{"the owner said no", c.MergeInput{Evidence: []c.Evidence{scores(photo, 990)}, Decided: answered(photo, c.TagRejected)}, on(photo, 95), 0},
		{"the owner chose another medium", c.MergeInput{Evidence: []c.Evidence{scores(photo, 990)}, Decided: answered(drawing, c.TagConfirmed)}, on(photo, 95), 0},
		{"another medium is spoken for", c.MergeInput{Evidence: []c.Evidence{scores(photo, 990), drawn}}, on(photo, 95), 0},
	}
	for _, tc := range cases {
		got := Automatic(tc.in, v, r, tc.rules)
		if (tc.want == 0) != (len(got) == 0) || (len(got) == 1 && got[0].Tag != tc.want) {
			t.Errorf("%s: %+v, want tag %d", tc.name, got, tc.want)
		}
	}
}
