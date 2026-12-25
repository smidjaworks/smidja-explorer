package facts

import (
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

var knight = File{
	Tags: []Tag{
		{ID: 3, Name: "sketch", Kind: "meta", State: c.TagConfirmed, By: ByAccepted},
		{ID: 1, Name: "Shen He", Kind: "character", State: c.TagConfirmed, By: ByHand, Series: []string{"Genshin Impact", "Teyvat"}, SeriesIDs: []c.TagID{7, 8}},
		{ID: 2, Name: "dog", Kind: "general", State: c.TagRejected},
	},
	Sequence: &Place{
		Name: "knight", Step: 2, Steps: 3, Role: "lines",
		Files: []c.FileID{10, 11, 12}, Names: []string{"k1.png", "k2.png", "k3.png"},
	},
}

func TestAPlaceKnowsTheStepsAroundIt(t *testing.T) {
	p := *knight.Sequence
	if p.Previous() != "k1.png" || p.Next() != "k3.png" || !slices.Equal(p.Others(), []string{"k1.png", "k3.png"}) {
		t.Errorf("around step 2: %q %q %q", p.Previous(), p.Next(), p.Others())
	}
	p.Step = 1
	if p.Previous() != "" || p.Next() != "k2.png" {
		t.Errorf("around step 1: %q %q", p.Previous(), p.Next())
	}
	p.Step = 3
	if p.Next() != "" {
		t.Errorf("after the last: %q", p.Next())
	}
}

func TestTheShapeTakesConfirmedTagsByName(t *testing.T) {
	got := ShapeTags(knight, nil)
	if len(got) != 2 || got[0].Name != "Shen He" || got[0].Series[0] != "Genshin Impact" || got[1].By != ByAccepted {
		t.Errorf("tags: %+v", got)
	}
	if got := ShapeTags(knight, func(id c.TagID) bool { return id != 1 }); len(got) != 1 || got[0].Name != "sketch" {
		t.Errorf("a tag not shown: %+v", got)
	}
	got = ShapeTags(knight, func(id c.TagID) bool { return id != 7 })
	if len(got) != 2 || !slices.Equal(got[0].Series, []string{"Teyvat"}) {
		t.Errorf("a series not shown: %+v", got)
	}
	if all := ShapeTags(knight, nil); len(all[0].Series) != 2 {
		t.Errorf("the facts themselves keep the series: %+v", all)
	}
}

func TestTheShapeNamesOnlyTheStepsShown(t *testing.T) {
	s := ShapeSequence(knight, func(id c.FileID) bool { return id != 12 })
	if s.Step != 2 || s.Of != 2 || s.Role != "lines" || !slices.Equal(s.Others, []string{"k1.png"}) {
		t.Errorf("sequence: %+v", s)
	}
	if s = ShapeSequence(knight, func(id c.FileID) bool { return id != 10 }); s.Step != 1 || s.Of != 2 {
		t.Errorf("a step before it not shown: %+v; the steps shown alone count", s)
	}
	if ShapeSequence(File{}, nil) != nil {
		t.Error("a file in no sequence has one")
	}
}

func TestATagsPathStartsWithItsKind(t *testing.T) {
	for _, tc := range []struct {
		tag  Tag
		want string
	}{
		{Tag{Name: "Shen He", Kind: "character"}, "Character|Shen He"},
		{Tag{Name: "rim light", Kind: "general"}, "General|rim light"},
		{Tag{Name: "x"}, "General|x"},
	} {
		if got := tc.tag.Path(); got != tc.want {
			t.Errorf("%+v: %q, want %q", tc.tag, got, tc.want)
		}
	}
}
