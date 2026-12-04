package app

import (
	"encoding/json"
	"testing"

	"reflib/internal/sequences"

	c "reflib/internal/contracts"
)

// labelsNow are the labelled pairs kept.
func (s *seqLib) labelsNow(t *testing.T) []c.SequenceLabel {
	t.Helper()
	got, err := s.core.Lib.SequenceLabels(tctx)
	must(t, err)
	return got
}

func TestTheOwnersAnswersAreKeptAsLabelledPairs(t *testing.T) {
	s := newSeqLib(t)
	s.images(t, map[string]int{"knight_rough.png": 0, "knight_lines.png": 1, "knight_final.png": 2, "fox 1.png": 500, "fox 2.png": 900})
	s.pass(t)
	knight := s.of(t, "knight_rough.png")
	must(t, s.api.Confirm(knight.ID))
	got := s.labelsNow(t)
	if len(got) != 3 || got[0].Source != c.LabelConfirm || !got[0].Same || got[0].Missed || got[0].Finder != c.RefOf(sequences.Rules{}).String() {
		t.Fatalf("confirmed: %+v", got)
	}
	var rec sequences.PairRecord
	must(t, json.Unmarshal([]byte(got[0].Features), &rec))
	if len(rec.Features) != len(sequences.FeatureNames) || rec.Features[sequences.FeatureRole] != 1 {
		t.Errorf("the features: %+v", rec)
	}
	must(t, s.api.NotStep(knight.ID, int64(s.ids["knight_lines.png"])))
	if got := s.labelsNow(t); len(got) != 5 || got[4].Same || got[4].Source != c.LabelNotStep {
		t.Fatalf("not a step: %+v", got)
	}
	made, err := s.api.Make([]int64{int64(s.ids["fox 1.png"]), int64(s.ids["fox 2.png"])})
	must(t, err)
	if got := s.labelsNow(t); len(got) != 6 || !got[5].Missed || got[5].Source != c.LabelMakeSequence {
		t.Fatalf("made: %+v", got)
	}
	must(t, s.api.Add(made.ID, []int64{int64(s.ids["knight_lines.png"])}))
	if got := s.labelsNow(t); len(got) != 8 || got[7].Source != c.LabelAdd || !got[7].Same {
		t.Fatalf("added: %+v", got)
	}
	undo := NewUndoService(s.core)
	_, err = undo.Undo()
	must(t, err)
	if got := s.labelsNow(t); len(got) != 6 {
		t.Errorf("the add undone, its pairs stay: %+v", got)
	}
}

func TestAnAnswerStandsWhenItsPairsCannotBeKept(t *testing.T) {
	s := newSeqLib(t)
	s.images(t, map[string]int{"elf_sketch.png": 0, "elf_final.png": 1})
	s.pass(t)
	elf := s.of(t, "elf_sketch.png")
	s.core.recordLabels(tctx, 0, labelPlan{source: c.LabelConfirm, same: true, pairs: []c.DuplicatePair{{A: 1, B: 99999}}})
	must(t, s.api.NotSequence(elf.ID))
	if s.of(t, "elf_sketch.png") != nil {
		t.Error("the answer did not stand")
	}
	if got := s.labelsNow(t); len(got) != 1 || got[0].Source != c.LabelNotSequence {
		t.Errorf("labels: %+v", got)
	}
}
