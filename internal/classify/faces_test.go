package classify

import (
	"context"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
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
	hits, err := ScanFaces(context.Background(), views, []c.ClassifierRule{faceRule(7)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := hits[1]; len(got) != 1 || got[0].Face != 2 || got[0].Tag != 7 || got[0].P < 0.9 {
		t.Errorf("the picture of two faces: %+v", got)
	}
	if len(hits[2]) != 0 || len(hits[3]) != 0 {
		t.Errorf("a face under the floor, or of another size, is a hit: %+v", hits)
	}
	refused := Refused{7: {{File: 1, Face: 2}: true}, 8: {{File: 1, Face: 1}: true}}
	hits, err = ScanFaces(context.Background(), views, []c.ClassifierRule{faceRule(7), faceRule(8)}, refused)
	if err != nil {
		t.Fatal(err)
	}
	got := hits[1]
	if len(got) != 2 || got[0].Tag != 7 || got[0].Face != 1 || got[1].Tag != 8 || got[1].Face != 2 {
		t.Errorf("a face refused for a tag still gives that tag its score, or is lost to another: %+v", got)
	}
	refused[7][c.FaceRef{File: 1, Face: 1}] = true
	hits, _ = ScanFaces(context.Background(), views, []c.ClassifierRule{faceRule(7)}, refused)
	if len(hits[1]) != 0 {
		t.Errorf("a picture whose faces are all refused is a hit: %+v", hits[1])
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := ScanFaces(ctx, views, []c.ClassifierRule{faceRule(7)}, nil); err == nil {
		t.Error("a scan after its end gave no error")
	}
}

// "Find images for this tag" of a person: every picture with a face that
// counts, by its best face, those under the floor last and named still.
func TestPicturesAreRankedByTheirBestFace(t *testing.T) {
	views := GivenFaces(map[c.FileID][]c.ViewVector{
		1: {faceVec(1, 0.2, 0), faceVec(2, 0.9, 0)},
		2: {faceVec(1, -0.5, 0)},
		3: {faceVec(1, 0.9, 0, 0)}, // another model's size
		4: {faceVec(1, 0.95, 0), faceVec(2, 0.4, 0)},
	})
	rank := func(refused map[c.FaceRef]bool, n int) []c.FaceRef {
		t.Helper()
		got, err := RankFaces(context.Background(), views, faceRule(7), refused, n)
		if err != nil {
			t.Fatal(err)
		}
		return conv.Map(got, func(m FaceMatch) c.FaceRef { return c.FaceRef{File: m.File, Face: m.Face} })
	}
	if got, want := rank(nil, 10), []c.FaceRef{{File: 4, Face: 1}, {File: 1, Face: 2}, {File: 2, Face: 1}}; !slices.Equal(got, want) {
		t.Errorf("ranked %v, want %v", got, want)
	}
	if got, want := rank(map[c.FaceRef]bool{{File: 4, Face: 1}: true}, 2), []c.FaceRef{{File: 1, Face: 2}, {File: 4, Face: 2}}; !slices.Equal(got, want) {
		t.Errorf("with a face refused %v, want %v", got, want)
	}
	if got := rank(nil, 0); len(got) != 0 {
		t.Errorf("none asked for, %v given", got)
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
	u := FaceUpdate{Recogniser: "sface", Box: box, Exact: true}
	rw := UpdateFaces(nil, 5, hits, u)
	if len(rw.Put) != 2 || len(rw.Drop) != 0 {
		t.Fatalf("a row per rule kind: %+v", rw)
	}
	got := MatchedFaces(rw.Put, "sface")
	if m := got[7]; len(got) != 2 || m.Kind != c.RuleCentroid || m.P != 0.8 || !m.Box.SameFace(c.FaceBox{X: 0.2, Y: 0.2, W: 0.25, H: 0.25}) {
		t.Errorf("the faces read back: %+v", got)
	}
	if again := UpdateFaces(rw.Put, 5, hits, u); !again.Empty() {
		t.Errorf("the same hits written again: %+v", again)
	}
	u.Redone = func(tag c.TagID) bool { return tag == 9 }
	rw = UpdateFaces(rw.Put, 5, nil, u)
	if len(rw.Put) != 0 || len(rw.Drop) != 1 || rw.Drop[0] != EvidenceModel(c.RuleLinear, "sface") {
		t.Errorf("a tag scored again with no hit leaves its row dropped and the other alone: %+v", rw)
	}
}

// A row is written again when a score moved by Moved or more, a tag came
// or went, or another face gives the score; with Exact, on any change.
func TestAScoreThatHardlyMovedIsNotWrittenAgain(t *testing.T) {
	box := func(face int) (c.FaceBox, bool) {
		return c.FaceBox{X: 0.1 * float64(face), Y: 0.2, W: 0.25, H: 0.25}, true
	}
	hit := func(p float64, face int) []FaceHit {
		return []FaceHit{{Hit: Hit{Tag: 7, Kind: c.RuleCentroid, P: p}, Face: face}}
	}
	u := FaceUpdate{Recogniser: "sface", Box: box}
	have := UpdateFaces(nil, 5, hit(0.8, 1), u).Put
	if len(have) != 1 {
		t.Fatalf("the first row: %+v", have)
	}
	if rw := UpdateFaces(have, 5, hit(0.81, 1), u); !rw.Empty() {
		t.Errorf("a score that moved by a hundredth is written again: %+v", rw)
	}
	exact := u
	exact.Exact = true
	if rw := UpdateFaces(have, 5, hit(0.81, 1), exact); len(rw.Put) != 1 {
		t.Errorf("an exact update left a moved score: %+v", rw)
	}
	if rw := UpdateFaces(have, 5, hit(0.77, 1), u); len(rw.Put) != 1 {
		t.Errorf("a score that moved by three hundredths is left: %+v", rw)
	}
	if rw := UpdateFaces(have, 5, hit(0.8, 2), u); len(rw.Put) != 1 {
		t.Errorf("another face is no change: %+v", rw)
	}
	if rw := UpdateFaces(have, 5, nil, u); len(rw.Drop) != 1 {
		t.Errorf("a hit lost is no change: %+v", rw)
	}
	if got := FaceTrusts("sface", 0.85); len(got) != 2 || got[0].Model != "centroid:sface" || got[1].Trust != 0.85 {
		t.Errorf("the match's counted models: %+v", got)
	}
}
