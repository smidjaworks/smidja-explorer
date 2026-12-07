package app

import (
	"context"

	"reflib/internal/api"
)

// The comparison of the taggers on the tag service (board 47).

var _ api.ComparisonAPI = (*TagService)(nil)

// ComparisonFile is the report's file in the data folder.
const ComparisonFile = "tagger-comparison.json"

// UseComparison has the comparison of the taggers run through the models
// in their roles, at the merge's rules, its report in the data folder,
// held as the describe jobs are. Call it after UseModels.
func (k *Core) UseComparison() {
	cmp := NewComparison(k.Lib, k.Models, k.mergeRules, k.DataDir, k.Files, k.Run)
	cmp.extract = imageExtractor{files: k.Files, standIns: k.standIns()}
	k.Runner.Add(ownerRuns{kind: api.JobCompare, life: &cmp.life, parts: &cmp.jobParts})
	cmp.UseEmit(k.emit)
	if k.Governor != nil {
		cmp.Governor = k.Governor
	}
	k.Comparison = cmp
}

// CompareTaggers starts the comparison of the active tagger with an
// installed, ready candidate (rule 1).
func (s *TagService) CompareTaggers(candidate string) error {
	if s.core.Comparison == nil {
		return errNotBuilt()
	}
	return s.core.Comparison.Start(context.Background(), candidate)
}

// CancelComparison stops the comparison running; the last report stays.
func (s *TagService) CancelComparison() error {
	if s.core.Comparison == nil {
		return errNotBuilt()
	}
	s.core.Comparison.Cancel()
	return nil
}

// ComparisonState is how far the comparison is.
func (s *TagService) ComparisonState() (api.ComparisonProgress, error) {
	if s.core.Comparison == nil {
		return api.ComparisonProgress{State: api.ComparisonIdle}, nil
	}
	return s.core.Comparison.State(), nil
}

// ComparisonReport is the last report; At is 0 when there is none.
func (s *TagService) ComparisonReport() (api.TaggerComparison, error) {
	if s.core.Comparison == nil {
		return api.TaggerComparison{Kinds: []api.ComparisonRow{}, Groups: []api.ComparisonGroup{}}, nil
	}
	return s.core.Comparison.Report()
}
