package app

import (
	"path/filepath"
	"testing"

	"reflib/internal/classify"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// retiredLib is a library on which the recogniser "old" left its role:
// retired, with a rule of a person's tag and, when evidence says so, a
// file's face_match evidence.
func retiredLib(t *testing.T, evidence bool) *brokenLib {
	t.Helper()
	lib := memlib.New()
	dir := filepath.Join(t.TempDir(), "lib")
	must(t, lib.UpsertScan(tctx, dir, []c.ScanEntry{{Name: "a.png", Kind: c.KindImage}}))
	ids, err := lib.QueryIDs(tctx, c.Query{})
	must(t, err)
	tag, err := lib.PutTag(tctx, 0, c.Tag{Type: c.TagPerson, Name: "anna"})
	must(t, err)
	must(t, lib.PutClassifierRule(tctx, c.ClassifierRule{Tag: tag, Model: "old", Kind: c.RuleCentroid, Weights: []float32{1}}))
	if evidence {
		must(t, lib.PutEvidence(tctx, []c.Evidence{{
			File: ids[0], View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerFaceMatch,
			Model: classify.EvidenceModel(c.RuleCentroid, "old"), Kind: c.EvidenceTagScores, Payload: []byte(`{}`),
		}}))
	}
	must(t, writeSetting(tctx, lib, settingFacesRetired, []string{"old"}))
	must(t, writeSetting(tctx, lib, settingFacesFitted, "old|1"))
	return newBrokenLib(lib)
}

// A step of retiring a recogniser that meets a failing store says so,
// whichever call failed, and the step after it does not run.
func TestRetiringARecogniserFailsWithItsStore(t *testing.T) {
	t.Parallel()
	cases := []struct {
		broken   string
		evidence bool
	}{
		{"Setting " + settingFacesRetired, false},
		{"Roles", false},
		{"EvidenceFiles", true},
		{"DeleteEvidenceOf", true},
		{"ClassifierRules", false},
		{"DeleteClassifierRule", false},
		{"PutSetting", false},
	}
	for _, tc := range cases {
		lib := retiredLib(t, tc.evidence)
		lib.broken[tc.broken] = true
		if n, err := NewFaceMatch(lib, nil).retire(tctx); err == nil {
			t.Errorf("%s failing: retired %d without an error", tc.broken, n)
		}
		lib.broken = map[string]bool{}
		if left, err := readSetting[[]string](tctx, lib, settingFacesRetired); err != nil || len(left) != 1 {
			t.Errorf("%s failing: still retired %v, %v; want old", tc.broken, left, err)
		}
	}
}

// Noting the recogniser that left its role says when the store failed.
func TestNotingARecogniserLeftFailsWithItsStore(t *testing.T) {
	t.Parallel()
	for _, broken := range []string{"Setting " + settingFacesFitted, "Roles", "Setting " + settingFacesRetired, "PutSetting"} {
		lib := retiredLib(t, false)
		must(t, writeSetting(tctx, lib, settingFacesRetired, []string{}))
		lib.broken[broken] = true
		if err := NewFaceMatch(lib, nil).noteLeft(tctx); err == nil {
			t.Errorf("%s failing: no error", broken)
		}
	}
}
