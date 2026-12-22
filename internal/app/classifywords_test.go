package app

import (
	"testing"

	"reflib/internal/classify"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The words of a tag: a line of its description a phrase, or the ready-made
// rule that stands for the description it came with.
func TestATagsWords(t *testing.T) {
	t.Parallel()
	m := ClassifierModel{Ready: []models.ReadyRule{{
		Kind: c.TagMedium, Name: "photo", Description: "a photograph", Phrases: []string{"a photo", "a snapshot"}, Against: []string{"a drawing"}, Slope: 30, Bias: 1,
	}}}
	photo := func(description string) tagWords {
		return m.wordsOf(c.Tag{Type: c.TagMedium, Name: "Photo", Description: description})
	}
	for _, came := range []string{"", "a photograph"} {
		if w := photo(came); w.ready == nil || len(w.phrases) != 2 || len(w.against) != 1 || w.ready.Logit != 30 {
			t.Errorf("as it came (%q): %+v", came, w)
		}
	}
	if w := photo("a holiday photo\n\n  a selfie \r\n"); w.ready != nil || len(w.phrases) != 2 || w.phrases[1] != "a selfie" {
		t.Errorf("described by the owner: %+v", w)
	}
	if w := m.wordsOf(c.Tag{Type: c.TagGeneral, Name: "photo"}); !w.none() {
		t.Errorf("another kind's tag of the name: %+v", w)
	}
}

// From a model's ready-made rule to a tag on a file: the rule scores the
// files, the owner's rule has the merge put the tag on, and what it put on
// does not teach the classifier.
func TestAReadyRuleAndAnAutomaticTag(t *testing.T) {
	t.Parallel()
	r := newClassifyRig(t)
	base, _ := r.k.Model()
	r.k.Model = func() (ClassifierModel, bool) {
		m := base
		m.Ready = []models.ReadyRule{{Kind: c.TagCharacter, Name: "miku", Phrases: []string{"miku", "a girl with teal hair"}, Slope: 0.001, Bias: 4}}
		return m, true
	}
	r.pass(t)
	rule, ok := r.rule(t, r.tag)
	if !ok || rule.Kind != c.RuleReady {
		t.Fatalf("the rule %+v", rule)
	}
	mg := NewMerge(r.lib)
	mg.SetModels(classify.Trusts(classifyModel))
	must(t, r.lib.PutAutoRule(r.ctx, c.AutoRule{Tag: r.tag, Percent: 95, On: true}))
	must(t, mg.checkedPass(r.ctx))
	runs, err := r.lib.AutoRuns(r.ctx, r.tag, 10, c.NsfwAll)
	must(t, err)
	if len(runs) != 1 || runs[0].Files != rigFiles {
		t.Fatalf("runs %+v, want one of every file", runs)
	}
	left, err := r.lib.CountMergeDue(r.ctx)
	must(t, err)
	counts, err := r.lib.ReviewCounts(r.ctx, c.NsfwAll)
	must(t, err)
	if left != 0 || counts.Suggested != 0 {
		t.Errorf("%d files due and %d suggestions after the pass", left, counts.Suggested)
	}
	due, err := r.lib.ClassifierDue(r.ctx, 10)
	must(t, err)
	if len(due) != 0 {
		t.Errorf("the tags a rule put on are taken as examples: %+v", due)
	}
}
