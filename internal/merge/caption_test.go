package merge

import (
	"encoding/json"
	"math"
	"testing"

	c "reflib/internal/contracts"
)

// captionRow is a caption_match row of the model.
func captionRow(t *testing.T, model string, tags []c.TagID, scores []uint16, descs []uint32) c.Evidence {
	t.Helper()
	payload, err := json.Marshal(c.TagScores{Tags: tags, Scores: scores, Descs: descs})
	if err != nil {
		t.Fatal(err)
	}
	return c.Evidence{File: 1, Producer: c.ProducerCaptionMatch, Model: model, Kind: c.EvidenceTagScores, Payload: payload}
}

// captionVocab is six general tags, 1 to 6, the first described.
func captionVocab() (*Vocabulary, uint32) {
	const desc = "Armour of shaped steel plates."
	tags := []c.Tag{{ID: 1, Type: c.TagGeneral, Name: "plate armor", Description: desc}}
	for id := c.TagID(2); id <= 6; id++ {
		tags = append(tags, c.Tag{ID: id, Type: c.TagGeneral, Name: string(rune('a' + id))})
	}
	return NewVocabulary(tags, nil, nil), c.DescriptionHash(desc)
}

func TestADescriptionsTwoSignalsMakeASuggestion(t *testing.T) {
	v, h := captionVocab()
	none := c.DescriptionHash("")
	vectors := c.CaptionMatchVectors + "qwen3-embedding-0.6b"
	ev := []c.Evidence{
		captionRow(t, vectors, []c.TagID{1, 2}, []uint16{1000, 900}, []uint32{h, none}),
		captionRow(t, c.CaptionMatchWords, []c.TagID{1, 3}, []uint16{1000, 1000}, []uint32{h, none}),
	}
	out := Merge(c.MergeInput{File: 1, Kind: c.KindImage, Evidence: ev}, v, DefaultRules())
	if len(out.Assignments) != 1 || out.Assignments[0].Tag != 1 || math.Abs(float64(out.Assignments[0].Confidence)-0.6) > 1e-6 {
		t.Fatalf("suggested %+v; want plate armor alone at the rank's cap, 60%%", out.Assignments)
	}
	if got := out.Assignments[0].Producers; len(got) != 1 || got[0] != c.ProducerCaptionMatch {
		t.Errorf("producers %v", got)
	}
	unsure := map[c.TagID]bool{}
	for _, r := range out.Review {
		if r.Kind == c.ReviewUnsure {
			unsure[r.Candidates[0].Tag] = true
		}
	}
	if !unsure[2] || !unsure[3] || len(unsure) != 2 {
		t.Errorf("unsure items %+v; want the vectors' 2 and the words' 3, each alone", out.Review)
	}
}

func TestOnlyTheBestFiveByTheVectorsCount(t *testing.T) {
	v, _ := captionVocab()
	none := c.DescriptionHash("")
	ev := []c.Evidence{captionRow(t, c.CaptionMatchVectors+"m",
		[]c.TagID{2, 3, 4, 5, 6, 99}, []uint16{700, 900, 800, 950, 600, 990},
		[]uint32{none, none, none, none, none, none})}
	got := map[c.TagID]bool{}
	for _, cand := range Candidates(ev, v, DefaultRules()) {
		got[cand.Tag] = true
	}
	if !got[3] || !got[4] || !got[5] || !got[2] || got[6] {
		t.Errorf("candidates %v; want the best five (99, deleted, among them), so not 6", got)
	}
}

func TestAMatchOfAnotherDescriptionIsLeftOut(t *testing.T) {
	v, _ := captionVocab()
	ev := []c.Evidence{captionRow(t, c.CaptionMatchWords, []c.TagID{1}, []uint16{1000}, []uint32{c.DescriptionHash("the old one")})}
	if got := Candidates(ev, v, DefaultRules()); len(got) != 0 {
		t.Errorf("candidates %+v; a match against an older description counts for nothing", got)
	}
}
