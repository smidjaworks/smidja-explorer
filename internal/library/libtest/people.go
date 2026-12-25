package libtest

import (
	"maps"
	"slices"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// A person searched by name (board 159): confirmed, or suggested by the
// match by face; never by another producer's suggestion, never a Not sure
// item; a minus takes out both; FaceUnsure finds the Not sure items by
// face; Best match puts the tagged first, then the surest face.
func testSearchingAPersonByFace(t *testing.T, l Store) {
	ids := libFiles(t, l, 6)
	mira := makeTags(t, l, "Mira")[0]
	byFace := func(conf float32) c.TagAssignment {
		return c.TagAssignment{Tag: mira, Confidence: conf, Producers: []string{c.ProducerFaceMatch}}
	}
	unsure := func(producer string) c.ReviewItem {
		return c.ReviewItem{
			Kind: c.ReviewUnsure, Type: c.TagPerson, Key: c.ReviewKey([]c.TagID{mira}), Score: 0.4,
			Candidates: []c.TagAssignment{{Tag: mira, Confidence: 0.4, Producers: []string{producer}}},
		}
	}
	testkit.Must(t, l.SetState(ctx, 0, ids[:1], mira, c.TagConfirmed))
	_, err := l.SaveMerges(ctx, []c.MergeOutput{
		{File: ids[1], Result: c.MergeResult{Assignments: []c.TagAssignment{byFace(0.7)}, Review: []c.ReviewItem{}}},
		{File: ids[2], Result: c.MergeResult{Assignments: []c.TagAssignment{byFace(0.9)}, Review: []c.ReviewItem{}}},
		{File: ids[3], Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(mira, 0.9)}, Review: []c.ReviewItem{}}},
		{File: ids[4], Result: c.MergeResult{Assignments: []c.TagAssignment{}, Review: []c.ReviewItem{unsure(c.ProducerFaceMatch)}}},
		{File: ids[5], Result: c.MergeResult{Assignments: []c.TagAssignment{}, Review: []c.ReviewItem{unsure(c.ProducerSidecar)}}},
	})
	testkit.Must(t, err)
	set := []c.TagID{mira}
	sameSet(t, "the person", query(t, l, c.Query{People: [][]c.TagID{set}}), ids[0], ids[1], ids[2])
	sameSet(t, "not the person", query(t, l, c.Query{NoPeople: set}), ids[3], ids[4], ids[5])
	sameSet(t, "Not sure by face", query(t, l, c.Query{FaceUnsure: set}), ids[4])
	sameSet(t, "by face, not tagged", query(t, l, c.Query{People: [][]c.TagID{set}, NoTags: set}), ids[1], ids[2])
	other := makeTags(t, l, "Kai")[0]
	found, err := l.CountFoundByFace(ctx, c.Query{WholeLibrary: true}, []c.TagID{mira, other})
	testkit.Must(t, err)
	if want := map[c.TagID]int{mira: 2}; !maps.Equal(found, want) {
		t.Errorf("found by face: got %v, want %v (not the one confirmed, nor the one another producer suggests)", found, want)
	}
	if found, err := l.CountFoundByFace(ctx, c.Query{Only: ids[2:3]}, set); err != nil || found[mira] != 1 {
		t.Errorf("found by face in one file: %v, %v", found, err)
	}
	if found, err := l.CountFoundByFace(ctx, c.Query{WholeLibrary: true}, nil); err != nil || len(found) != 0 {
		t.Errorf("found by face of no tag: %v, %v", found, err)
	}
	best := query(t, l, c.Query{People: [][]c.TagID{set}, Order: []c.SortBy{{Key: c.SortMatch}}})
	if want := []c.FileID{ids[0], ids[2], ids[1]}; !slices.Equal(best, want) {
		t.Errorf("best match: got %v, want %v (tagged, then the surest face)", best, want)
	}
}

// sameSet fails unless got holds the files of want, in any order.
func sameSet(t *testing.T, what string, got []c.FileID, want ...c.FileID) {
	t.Helper()
	got, want = slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))
	if !slices.Equal(got, want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}
