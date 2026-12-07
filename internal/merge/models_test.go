package merge

import (
	"math"
	"testing"

	c "reflib/internal/contracts"
)

var pixaiLabels = []c.Label{
	{Name: "1girl", NS: "general"},
	{Name: "hatsune_miku", NS: "character", Series: []string{"vocaloid"}},
	{Name: "portrait", NS: "general"},
	{Name: "explicit", NS: "rating"},
}

func taggerRules(models ...ModelTrust) Rules {
	r := DefaultRules()
	r.Models = models
	return r
}

func pixaiTrust(trust float64) ModelTrust {
	return ModelTrust{
		Producer: c.ProducerTagger, Model: "pixai", Trust: trust,
		Vocabulary: c.Vocabulary{
			Labels: pixaiLabels, Namespaces: map[string]c.TagType{"character": c.TagCharacter}, Ignored: []string{"rating"},
		},
	}
}

func labelScores(t *testing.T, model string, labels []int32, scores []uint16) c.Evidence {
	return c.Evidence{
		Producer: c.ProducerTagger, Model: model, Kind: c.EvidenceLabelScores,
		Payload: payload(t, c.LabelScores{Labels: labels, Scores: scores}),
	}
}

func confidenceOf(cands []Candidate, tag c.TagID) float64 {
	for _, cand := range cands {
		if cand.Tag == tag {
			return cand.Confidence
		}
	}
	return -1
}

func TestLabelScoresAreReadAtTheModelsTrust(t *testing.T) {
	ev := []c.Evidence{labelScores(t, "pixai", []int32{1, 2, 3, 9}, []uint16{850, 500, 990, 999})}
	cands := Candidates(ev, vocab(false), taggerRules(pixaiTrust(0.9)))
	if got := confidenceOf(cands, miku); math.Abs(got-0.765) > 1e-6 {
		t.Errorf("the character at 0.85 × 0.9: %v", got)
	}
	if got := confidenceOf(cands, vocaloid); math.Abs(got-0.85*0.9*0.9) > 1e-6 {
		t.Errorf("its series at 0.9 of it: %v", got)
	}
	if got := confidenceOf(cands, portrait); math.Abs(got-0.45) > 1e-6 {
		t.Errorf("a general name: %v", got)
	}
	for _, cand := range cands {
		if cand.Key == "explicit" {
			t.Errorf("an ignored namespace was read: %+v", cand)
		}
	}
}

func TestAModelNotCountedGivesNothing(t *testing.T) {
	ev := []c.Evidence{labelScores(t, "pixai", []int32{1}, []uint16{900})}
	if cands := Candidates(ev, vocab(false), DefaultRules()); len(cands) != 0 {
		t.Errorf("a model in no role counted: %+v", cands)
	}
}

func TestTwoTaggersAreTwoProducers(t *testing.T) {
	joy := ModelTrust{Producer: c.ProducerTagger, Model: "joytag", Trust: 0.8, Vocabulary: c.Vocabulary{Labels: pixaiLabels}}
	ev := []c.Evidence{
		labelScores(t, "pixai", []int32{2}, []uint16{500}),
		labelScores(t, "joytag", []int32{2}, []uint16{500}),
	}
	got := confidenceOf(Candidates(ev, vocab(false), taggerRules(pixaiTrust(0.9), joy)), portrait)
	if want := 1 - (1-0.45)*(1-0.4); math.Abs(got-want) > 1e-6 {
		t.Errorf("two taggers: %v, want %v", got, want)
	}
}

func TestAnUnknownLabelIsANewGeneralName(t *testing.T) {
	ev := []c.Evidence{labelScores(t, "pixai", []int32{0}, []uint16{800})}
	cands := Candidates(ev, vocab(false), taggerRules(pixaiTrust(0.9)))
	if len(cands) != 1 || cands[0].Tag != 0 || cands[0].Type != c.TagGeneral || cands[0].Key != "1girl" {
		t.Errorf("an unknown general name: %+v", cands)
	}
}

func TestTagScoresAreReadByTagID(t *testing.T) {
	phrase := ModelTrust{Producer: c.ProducerClassifier, Model: "phrase:siglip", Trust: 0.55}
	ev := []c.Evidence{{
		Producer: c.ProducerClassifier, Model: "phrase:siglip", Kind: c.EvidenceTagScores,
		Payload: payload(t, c.TagScores{Tags: []c.TagID{portrait, 99}, Scores: []uint16{800, 900}}),
	}}
	cands := Candidates(ev, vocab(false), taggerRules(phrase))
	if len(cands) != 1 || math.Abs(confidenceOf(cands, portrait)-0.44) > 1e-6 {
		t.Errorf("a known tag at 0.8 × 0.55, a deleted one left out: %+v", cands)
	}
	if got := Candidates(ev, vocab(false), DefaultRules()); len(got) != 0 {
		t.Errorf("an embedding model in no role counted: %+v", got)
	}
}

func TestAFaceCountsWithTheTaggersAtTheRecognisersTrust(t *testing.T) {
	face := ModelTrust{Producer: c.ProducerFaceMatch, Model: "centroid:sface", Trust: 0.85}
	row := func(score uint16) []c.Evidence {
		return []c.Evidence{{
			Producer: c.ProducerFaceMatch, Model: "centroid:sface", Kind: c.EvidenceTagScores,
			Payload: payload(t, c.TagScores{
				Tags: []c.TagID{portrait}, Scores: []uint16{score}, Boxes: [][4]float64{{0.1, 0.2, 0.3, 0.3}},
			}),
		}}
	}
	if got := confidenceOf(Candidates(row(800), vocab(false), taggerRules(face)), portrait); math.Abs(got-0.68) > 1e-6 {
		t.Errorf("a face at 0.8 × 0.85: %v", got)
	}
	if got := confidenceOf(Candidates(row(1000), vocab(false), taggerRules(face)), portrait); math.Abs(got-0.8) > 1e-6 {
		t.Errorf("a sure face is held to the cap of rank 4, 0.8: %v", got)
	}
	if got := Candidates(row(800), vocab(false), DefaultRules()); len(got) != 0 {
		t.Errorf("a recogniser in no role counted: %+v", got)
	}
}
