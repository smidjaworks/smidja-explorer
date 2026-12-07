package sequencing

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/datafiles"
	"reflib/internal/sequences"
	"reflib/internal/smallfile"

	c "reflib/internal/contracts"
)

// The sequence finder's table fitted on the owner's answers (ADR 0061 §2,
// board 128): once the labelled pairs hold sequences.MinLabels of each
// answer, the table is fitted again each time sequences.RefitAfter more
// are recorded, between two passes of the job. The fitted table is used
// only when it does no worse than the starting one, and while the owner
// lets it ("Go back to the starting rules" stops it). The record is a
// small file of the data folder, datafiles.SequenceRules; the finder's
// version follows the table's hash, so a new table has every folder
// looked at again.

// tableRecord is the file: the last fitting and whether its table is used.
type tableRecord struct {
	Version  int                  `json:"version"` // sequences.RulesVersion it was fitted for
	NotUsed  bool                 `json:"notUsed"` // the owner went back to the starting rules
	Labels   int                  `json:"labels"`  // the labelled pairs read at the last fitting
	FittedAt int64                `json:"fittedAt"`
	Outcome  sequences.FitOutcome `json:"outcome"`
	Yes      int                  `json:"yes"`
	No       int                  `json:"no"`
	Table    *sequences.Weights   `json:"table,omitempty"` // the fitted table, when it did no worse
	Fit      sequences.Scores     `json:"fit"`
	Starting sequences.Scores     `json:"starting"`
}

// fitted is the table the record says to use; ok is false for the
// starting one.
func (r tableRecord) fitted() (sequences.Weights, bool) {
	if r.NotUsed || r.Table == nil || r.Version != sequences.RulesVersion {
		return sequences.Weights{}, false
	}
	return *r.Table, true
}

// tablePath is the record's file, "" without a data folder.
func (s *Sequences) tablePath() string {
	if s.core.DataDir == "" {
		return ""
	}
	return filepath.Join(s.core.DataDir, datafiles.SequenceRules)
}

// loadTable reads the record and uses its table; a file not there or not
// readable is the starting table.
func (s *Sequences) loadTable() {
	path := s.tablePath()
	if path == "" {
		return
	}
	var r tableRecord
	data, err := smallfile.Read(s.core.DataDir, path)
	if err == nil {
		err = json.Unmarshal(data, &r)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("sequences: the fitted table is not read, the starting one is used: %v", err)
		r = tableRecord{}
	}
	s.setTable(r)
}

// setTable keeps the record and gives the rules finder its table; when
// the finders' versions change, the folders they did not look at last
// are due.
func (s *Sequences) setTable(r tableRecord) {
	w, ok := r.fitted()
	s.mu.Lock()
	s.table = r
	finders := slices.Clone(s.finders)
	for i, f := range finders {
		if _, is := f.(sequences.Rules); is {
			if ok {
				finders[i] = sequences.Rules{Table: w}
			} else {
				finders[i] = sequences.Rules{}
			}
		}
	}
	with := sequences.Refs(finders)
	if c.FindersKey(with) != c.FindersKey(s.with) {
		s.finders, s.with, s.stale = finders, with, true
	}
	s.mu.Unlock()
}

// saveTable writes the record and uses it; a write that fails is logged
// and the record used until the app quits.
func (s *Sequences) saveTable(r tableRecord) {
	if path := s.tablePath(); path != "" {
		data, err := json.Marshal(r)
		if err == nil {
			err = base.WriteReplace(s.core.DataDir, path, data)
		}
		if err != nil {
			log.Printf("sequences: the fitted table's record is not written: %v", err)
		}
	}
	s.setTable(r)
}

// rules is the rules finder in use, else the starting one.
func (s *Sequences) rules() sequences.Rules {
	finders, _ := s.current()
	for _, f := range finders {
		if r, ok := f.(sequences.Rules); ok {
			return r
		}
	}
	return sequences.Rules{}
}

// sure is the confidence a chain needs to be suggested by the background.
func (s *Sequences) sure() float64 { return s.rules().InUse().Sure }

// labelled has the table fitted again at the next pass when enough new
// pairs were recorded.
func (s *Sequences) labelled() {
	s.mu.Lock()
	s.refit = true
	s.mu.Unlock()
	s.Kick()
}

// fitIfDue fits the table when RefitAfter pairs were recorded since the
// last fitting; a read that fails is logged and tried at the next label.
func (s *Sequences) fitIfDue(ctx context.Context) {
	s.mu.Lock()
	due, r := s.refit, s.table
	s.refit = false
	s.mu.Unlock()
	if !due {
		return
	}
	labels, err := s.core.labelsForFit(ctx)
	if err != nil {
		log.Printf("sequences: the labelled pairs are not read for a fitting: %v", err)
		return
	}
	seen := r.Labels
	if r.Version != sequences.RulesVersion {
		seen = 0 // pairs of other rules are not read
	}
	if len(labels) < seen+sequences.RefitAfter {
		return
	}
	got := sequences.Fit(labels, sequences.Default)
	next := tableRecord{
		Version: sequences.RulesVersion, NotUsed: r.NotUsed, Labels: len(labels), FittedAt: r.FittedAt,
		Outcome: got.Outcome, Yes: got.Yes, No: got.No, Fit: got.Fit, Starting: got.Starting,
	}
	if got.Outcome != sequences.FitTooFew {
		next.FittedAt = time.Now().UnixMilli()
	}
	if got.Outcome == sequences.FitUsed {
		next.Table = &got.Table
	}
	s.saveTable(next)
}

// labelsForFit are the labelled pairs as the fitting reads them: the last
// answer about each pair, of the rules of today.
func (k *Sequencing) labelsForFit(ctx context.Context) ([]sequences.Label, error) {
	all, err := k.Lib.SequenceLabels(ctx)
	if err != nil {
		return nil, err
	}
	var out []sequences.Label
	for _, l := range lastPerPair(all) {
		var rec sequences.PairRecord
		if json.Unmarshal([]byte(l.Features), &rec) != nil {
			continue
		}
		if label, ok := sequences.LabelOf(rec, l.Same, int64(l.A), int64(l.B)); ok {
			out = append(out, label)
		}
	}
	return out, nil
}

// lastPerPair keeps the last label of each pair, in the order of the
// pairs' files.
func lastPerPair(all []c.SequenceLabel) []c.SequenceLabel {
	last := map[c.DuplicatePair]c.SequenceLabel{}
	for _, l := range all {
		last[c.PairOf(l.A, l.B)] = l
	}
	out := make([]c.SequenceLabel, 0, len(last))
	for _, l := range last {
		out = append(out, l)
	}
	slices.SortFunc(out, func(a, b c.SequenceLabel) int { return cmp.Or(cmp.Compare(a.A, b.A), cmp.Compare(a.B, b.B)) })
	return out
}

// Learning says how the rules learn from the answers (board 128).
func (s *SequenceService) Learning() (api.SequenceLearning, error) {
	if s.core.Sequences == nil {
		return api.SequenceLearning{Needed: sequences.MinLabels, Using: api.UsingStarting, Use: true}, nil
	}
	all, err := s.core.Lib.SequenceLabels(context.Background())
	if err != nil {
		return api.SequenceLearning{}, sequenceError(err)
	}
	out := api.SequenceLearning{Needed: sequences.MinLabels, Using: api.UsingStarting}
	for _, l := range lastPerPair(all) {
		if l.Same {
			out.Yes++
		} else {
			out.No++
		}
	}
	s.core.Sequences.mu.Lock()
	r := s.core.Sequences.table
	s.core.Sequences.mu.Unlock()
	out.FittedAt, out.FittedOn, out.Outcome, out.Use = r.FittedAt, r.Yes+r.No, string(r.Outcome), !r.NotUsed
	if _, ok := r.fitted(); ok {
		out.Using = api.UsingAnswers
	}
	return out, nil
}

// SetLearning uses the table fitted on the answers, or goes back to the
// starting rules; the folders are looked at again with the table chosen.
func (s *SequenceService) SetLearning(use bool) error {
	q := s.core.Sequences
	if q == nil {
		return nil
	}
	q.mu.Lock()
	r := q.table
	q.mu.Unlock()
	r.NotUsed = !use
	q.saveTable(r)
	q.Kick()
	return nil
}
