package sequencing

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/datafiles"
	"reflib/internal/sequences"

	c "reflib/internal/contracts"
)

// fixedFinder finds one set, as sure as it is told.
type fixedFinder struct {
	set  []c.FileID
	sure float64
}

func (fixedFinder) Name() string { return "fixed" }
func (fixedFinder) Version() int { return 1 }
func (f fixedFinder) Find(_ context.Context, _ []c.SequencePicture, _ func(a, b c.FileID) bool) ([]c.FoundSequence, error) {
	steps := make([]c.SequenceStep, len(f.set))
	for i, id := range f.set {
		steps[i] = c.SequenceStep{File: id}
	}
	return []c.FoundSequence{{Name: "fixed", FoundBy: "likeness", Confidence: f.sure, Steps: steps}}, nil
}

func TestALookSuggestsMaybesTheBackgroundKeeps(t *testing.T) {
	t.Parallel()
	s := newSeqLibWith(t)
	s.images(t, map[string]int{"a.png": 0, "b.png": 200, "c.png": 400})
	unsure := fixedFinder{set: []c.FileID{s.ids["a.png"], s.ids["b.png"]}, sure: 0.6}
	s.job.finders, s.job.with = []c.SequenceFinder{sequences.Rules{}, unsure}, sequences.Refs([]c.SequenceFinder{sequences.Rules{}, unsure})
	s.pass(t)
	if s.suggestedCount(t) != 0 {
		t.Fatal("the background suggested what it is not sure of")
	}
	got, err := s.api.LookHere(int64(s.dirID(t)))
	must(t, err)
	if got != (api.SequenceLook{Suggested: 1, Maybe: 1}) {
		t.Fatalf("looked: %+v; want one maybe", got)
	}
	page, err := s.api.Suggested(tctx, api.SequenceQuery{}, 0, 0)
	must(t, err)
	if len(page.Groups) != 1 || page.Groups[0].Sure != api.SureMaybe {
		t.Fatalf("listed %+v; want the maybe", page.Groups)
	}
	if s.of(t, "a.png") != nil {
		t.Error("a maybe shown outside the Sequences tab")
	}
	s.pass(t)
	if s.suggestedCount(t) != 1 {
		t.Error("the background dropped the owner's maybe")
	}
	sure := fixedFinder{set: []c.FileID{s.ids["b.png"], s.ids["c.png"]}, sure: 0.9}
	s.job.finders, s.job.with = []c.SequenceFinder{sure}, sequences.Refs([]c.SequenceFinder{sure})
	s.pass(t)
	if q := s.of(t, "c.png"); q == nil || len(q.Steps) != 2 || s.suggestedCount(t) != 1 {
		t.Errorf("a sure set taking a picture of the maybe: %+v; want it in the maybe's place", q)
	}
}

func (s *seqLib) suggestedCount(t *testing.T) int {
	t.Helper()
	n, err := s.api.SuggestedCount()
	must(t, err)
	return n
}

func TestExplainSaysEachClueAndTheSum(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.images(t, map[string]int{"knight_rough.png": 0, "knight_final.png": 1, "tree.png": 2})
	got, err := s.api.Explain([]int64{int64(s.ids["knight_rough.png"]), int64(s.ids["knight_final.png"]), int64(s.ids["tree.png"])})
	must(t, err)
	if len(got.Pairs) != 2 || got.Sure != sequences.Default.Sure || got.Fitted {
		t.Fatalf("explained %+v", got)
	}
	knight, tree := got.Pairs[0], got.Pairs[1]
	if len(knight.Clues) != len(sequences.FeatureNames) || !knight.Linked || knight.Never != "" {
		t.Errorf("the knight's steps: %+v; want every clue, linked", knight)
	}
	sum := knight.Bias
	for _, cl := range knight.Clues {
		sum += cl.Part
	}
	if fmt.Sprintf("%.6f", sum) != fmt.Sprintf("%.6f", knight.Total) {
		t.Errorf("the parts add to %v; the total says %v", sum, knight.Total)
	}
	if tree.Linked {
		t.Errorf("a tree with a knight linked: %+v", tree)
	}
	if _, err := s.api.Explain([]int64{int64(s.ids["tree.png"])}); err == nil {
		t.Error("one picture explained")
	}
}

func TestTheTableIsFittedOnTheAnswers(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.core.DataDir = t.TempDir()
	s.job.dataDir = s.core.DataDir
	names := map[string]int{}
	for i := range 90 {
		names[fmt.Sprintf("p%02d.png", i)] = i * 30
	}
	s.images(t, names)
	s.recordSynthetic(t, 90)
	s.job.labelled()
	s.job.fitIfDue(tctx)
	learning, err := s.api.Learning()
	must(t, err)
	if learning.Using != api.UsingAnswers || learning.Yes < sequences.MinLabels || learning.No < sequences.MinLabels || learning.FittedMs == 0 {
		t.Fatalf("learning %+v; want the fitted table used", learning)
	}
	if _, err := os.Stat(filepath.Join(s.core.DataDir, datafiles.SequenceRules)); err != nil {
		t.Errorf("the record is not written: %v", err)
	}
	if s.job.rules().Version() == (sequences.Rules{}).Version() {
		t.Error("the finder's version did not follow the fitted table")
	}
	must(t, s.api.SetLearning(false))
	if back, _ := s.api.Learning(); back.Using != api.UsingStarting || back.Use {
		t.Errorf("gone back: %+v", back)
	}
	if s.job.rules().Version() != (sequences.Rules{}).Version() {
		t.Error("the starting rules are not used again")
	}
	again := NewSequences(s.core, sequences.Rules{})
	again.loadTable()
	if again.rules().Version() != (sequences.Rules{}).Version() {
		t.Error("going back is not kept across a start")
	}
}

// recordSynthetic records pairs of the first n pictures as answers: those
// whose palettes are alike steps of one, the others not.
func (s *seqLib) recordSynthetic(t *testing.T, n int) {
	t.Helper()
	var labels []c.SequenceLabel
	for i := range n - 1 {
		same := i%2 == 0
		f := make([]float64, len(sequences.FeatureNames))
		f[sequences.FeatureNoName] = 1
		if same {
			f[sequences.FeaturePalette], f[sequences.FeatureLayout] = 0.9, 0.8
		}
		raw, err := json.Marshal(sequences.PairRecord{Version: sequences.RulesVersion, Features: f})
		must(t, err)
		a, b := s.ids[fmt.Sprintf("p%02d.png", i)], s.ids[fmt.Sprintf("p%02d.png", i+1)]
		labels = append(labels, c.SequenceLabel{A: min(a, b), B: max(a, b), Same: same, Source: c.LabelConfirm, Finder: "rules@3", Features: string(raw)})
	}
	must(t, s.core.Lib.RecordSequenceLabels(tctx, 0, labels))
}

func TestASidecarWrittenIsNoReasonToLookAgain(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.images(t, map[string]int{"knight_rough.png": 0, "knight_final.png": 1})
	s.pass(t)
	at := time.Unix(1_700_000_000, 0)
	sidecar := c.ScanEntry{Name: "knight_rough.png" + c.AppMetaSuffix, Kind: c.KindText, Size: 9, CreatedAt: at, ModifiedAt: at}
	must(t, s.core.Lib.UpsertScan(tctx, s.dir, []c.ScanEntry{sidecar}))
	s.job.Due([]c.DirID{s.dirID(t)})
	due, err := s.job.take(tctx)
	must(t, err)
	if len(due) != 0 {
		t.Errorf("due after a sidecar was written: %v; want none", due)
	}
	s.images(t, map[string]int{"knight_lines.png": 2})
	s.job.Due([]c.DirID{s.dirID(t)})
	if due, _ := s.job.take(tctx); len(due) != 1 {
		t.Errorf("due after a picture was added: %v; want the folder", due)
	}
}

func TestAnUnreadableTableRecordIsTheStartingTable(t *testing.T) {
	t.Parallel()
	s := newSeqLib(t)
	s.core.DataDir = t.TempDir()
	s.job.dataDir = s.core.DataDir
	must(t, os.WriteFile(filepath.Join(s.core.DataDir, datafiles.SequenceRules), []byte("{not json"), 0o600))
	s.job.loadTable()
	if s.job.rules().Version() != (sequences.Rules{}).Version() {
		t.Error("a broken record changed the rules")
	}
	if got, err := s.api.Learning(); err != nil || got.Using != api.UsingStarting {
		t.Errorf("learning %+v, %v; want the starting rules", got, err)
	}
}
