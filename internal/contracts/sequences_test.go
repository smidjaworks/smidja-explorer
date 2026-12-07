package contracts_test

import (
	"errors"
	"maps"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

func steps(n int) []c.SequenceStep {
	out := make([]c.SequenceStep, n)
	for i := range out {
		out[i] = c.SequenceStep{File: c.FileID(i + 1)}
	}
	return out
}

func TestCheckSequenceWantsANameAndTwoToFiftyDifferentPictures(t *testing.T) {
	cases := []struct {
		name  string
		seq   string
		steps []c.SequenceStep
		ok    bool
	}{
		{"two steps", "knight", steps(2), true},
		{"the most steps", "knight", steps(c.MaxSequenceSteps), true},
		{"every role of the list", "knight", []c.SequenceStep{{File: 1, Role: c.RoleSketch}, {File: 2, Role: c.RoleFinal}}, true},
		{"an offered step", "knight", []c.SequenceStep{{File: 1}, {File: 2, Offered: true}}, true},
		{"no name", "", steps(2), false},
		{"one step", "knight", steps(1), false},
		{"no step", "knight", nil, false},
		{"one more than the most", "knight", steps(c.MaxSequenceSteps + 1), false},
		{"a picture twice", "knight", []c.SequenceStep{{File: 1}, {File: 2}, {File: 1}}, false},
		{"a role not of the list", "knight", []c.SequenceStep{{File: 1}, {File: 2, Role: "inks"}}, false},
	}
	for _, tc := range cases {
		err := c.CheckSequence(tc.seq, tc.steps)
		if tc.ok && err != nil || !tc.ok && !errors.Is(err, c.ErrBadSequence) {
			t.Errorf("%s: CheckSequence = %v, ok wanted %v", tc.name, err, tc.ok)
		}
	}
}

func TestKnownRoleIsARoleOfTheList(t *testing.T) {
	for _, r := range c.StepRoles {
		if !c.KnownRole(r) {
			t.Errorf("KnownRole(%q) = false", r)
		}
	}
	if c.KnownRole("inks") {
		t.Error(`KnownRole("inks") = true`)
	}
}

func TestParseFindersReadsFindersKeyBack(t *testing.T) {
	cases := []struct {
		in   string
		want []c.FinderRef
	}{
		{"", nil},
		{"rules@1", []c.FinderRef{{Name: "rules", Version: 1}}},
		{"rules@1,other@12", []c.FinderRef{{Name: "rules", Version: 1}, {Name: "other", Version: 12}}},
		{"rules@1,,other@2", []c.FinderRef{{Name: "rules", Version: 1}, {Name: "other", Version: 2}}},
		{"rules", nil},
		{"@3", nil},
		{"rules@", nil},
		{"rules@one,other@2", []c.FinderRef{{Name: "other", Version: 2}}},
		{"a@b@1,rules@4", []c.FinderRef{{Name: "rules", Version: 4}}},
	}
	for _, tc := range cases {
		if got := c.ParseFinders(tc.in); !slices.Equal(got, tc.want) {
			t.Errorf("ParseFinders(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	refs := []c.FinderRef{{Name: "rules", Version: 3}, {Name: "faces", Version: 1}}
	if key := c.FindersKey(refs); key != "rules@3,faces@1" || !slices.Equal(c.ParseFinders(key), refs) {
		t.Errorf("FindersKey = %q, read back as %v", key, c.ParseFinders(key))
	}
	if key := c.FindersKey(nil); key != "" {
		t.Errorf("FindersKey of none = %q", key)
	}
}

func TestMarksOfAreTheMarksOfTheFilesThatAreSteps(t *testing.T) {
	seqs := []c.Sequence{
		{ID: 7, Name: "knight", State: c.SequenceConfirmed, Steps: []c.SequenceStep{
			{File: 1, Role: c.RoleSketch}, {File: 2}, {File: 3, Role: c.RoleFinal, Offered: true},
		}},
		{ID: 8, Name: "dragon", State: c.SequenceSuggested, Steps: []c.SequenceStep{{File: 4}, {File: 5}}},
	}
	got := c.MarksOf(seqs, []c.FileID{3, 1, 5, 9})
	want := map[c.FileID]c.SequenceMark{
		1: {Sequence: 7, Name: "knight", Step: 1, Steps: 3, Role: c.RoleSketch, State: c.SequenceConfirmed},
		3: {Sequence: 7, Name: "knight", Step: 3, Steps: 3, Role: c.RoleFinal, State: c.SequenceConfirmed, Offered: true},
		5: {Sequence: 8, Name: "dragon", Step: 2, Steps: 2, State: c.SequenceSuggested},
	}
	if !maps.Equal(got, want) {
		t.Errorf("MarksOf = %+v, want %+v", got, want)
	}
	if none := c.MarksOf(seqs, nil); none == nil || len(none) != 0 {
		t.Errorf("MarksOf of no file = %v", none)
	}
	if none := c.MarksOf(nil, []c.FileID{1}); len(none) != 0 {
		t.Errorf("MarksOf of no sequence = %v", none)
	}
}
