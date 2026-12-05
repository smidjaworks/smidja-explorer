package classify

import (
	"context"
	"testing"

	c "reflib/internal/contracts"
)

func faceVec(n int, v ...float32) c.ViewVector {
	return c.ViewVector{View: c.ViewRef{Kind: c.ViewFace, Index: n}, Vec: v}
}

// faceRule scores a face by its first number: 0.5 at 0, more above.
func faceRule(tag c.TagID) c.ClassifierRule {
	return c.ClassifierRule{Tag: tag, Model: "sface", Kind: c.RuleCentroid, Weights: []float32{1, 0}, CalibA: 4}
}

func TestAPicturesScoreIsItsBestFaces(t *testing.T) {
	views := GivenFaces(map[c.FileID][]c.ViewVector{
		1: {faceVec(1, 0.2, 0), faceVec(2, 0.9, 0), {View: c.ViewRef{Kind: c.ViewImage}, Vec: []float32{1, 0}}},
		2: {faceVec(1, -0.5, 0)},
		3: {faceVec(1, 0.9, 0, 0)}, // another model's size
	})
	hits, err := ScanFaces(context.Background(), views, []c.ClassifierRule{faceRule(7)})
	if err != nil {
		t.Fatal(err)
	}
	if got := hits[1]; len(got) != 1 || got[0].Face != 2 || got[0].Tag != 7 || got[0].P < 0.9 {
		t.Errorf("the picture of two faces: %+v", got)
	}
	if len(hits[2]) != 0 || len(hits[3]) != 0 {
		t.Errorf("a face under the floor, or of another size, is a hit: %+v", hits)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ScanFaces(ctx, views, []c.ClassifierRule{faceRule(7)}); err == nil {
		t.Error("a scan after its end gave no error")
	}
}

func TestTheEvidenceOfAFaceNamesItsBox(t *testing.T) {
	box := func(face int) (c.FaceBox, bool) {
		return c.FaceBox{X: 0.1 * float64(face), Y: 0.2, W: 0.25, H: 0.25}, face <= 2
	}
	hits := []FaceHit{
		{Hit: Hit{Tag: 7, Kind: c.RuleCentroid, P: 0.8}, Face: 2},
		{Hit: Hit{Tag: 9, Kind: c.RuleLinear, P: 0.7}, Face: 1},
		{Hit: Hit{Tag: 11, Kind: c.RuleCentroid, P: 0.9}, Face: 3}, // a face the detector no longer has
	}
	rw := UpdateFaces(nil, 5, "sface", hits, box, nil)
	if len(rw.Put) != 2 || len(rw.Drop) != 0 {
		t.Fatalf("a row per rule kind: %+v", rw)
	}
	got := MatchedFaces(rw.Put, "sface")
	if m := got[7]; len(got) != 2 || m.Kind != c.RuleCentroid || m.P != 0.8 || !m.Box.SameFace(c.FaceBox{X: 0.2, Y: 0.2, W: 0.25, H: 0.25}) {
		t.Errorf("the faces read back: %+v", got)
	}
	if again := UpdateFaces(rw.Put, 5, "sface", hits, box, nil); !again.Empty() {
		t.Errorf("the same hits written again: %+v", again)
	}
	only9 := func(tag c.TagID) bool { return tag == 9 }
	rw = UpdateFaces(rw.Put, 5, "sface", nil, box, only9)
	if len(rw.Put) != 0 || len(rw.Drop) != 1 || rw.Drop[0] != EvidenceModel(c.RuleLinear, "sface") {
		t.Errorf("a tag scored again with no hit leaves its row dropped and the other alone: %+v", rw)
	}
}

func TestAnotherFaceIsAChange(t *testing.T) {
	a := map[c.FileID][]FaceHit{1: {{Hit: Hit{Tag: 7, Kind: c.RuleCentroid, P: 0.8}, Face: 1}}}
	b := map[c.FileID][]FaceHit{1: {{Hit: Hit{Tag: 7, Kind: c.RuleCentroid, P: 0.8}, Face: 2}}}
	if got := ChangedFaces(a, a); len(got) != 0 {
		t.Errorf("the same hits changed: %v", got)
	}
	if got := ChangedFaces(a, b); len(got) != 1 {
		t.Errorf("another face is no change: %v", got)
	}
	if got := ChangedFaces(a, nil); len(got) != 1 {
		t.Errorf("a hit lost is no change: %v", got)
	}
	if got := FaceTrusts("sface", 0.85); len(got) != 2 || got[0].Model != "centroid:sface" || got[1].Trust != 0.85 {
		t.Errorf("the match's counted models: %+v", got)
	}
}
