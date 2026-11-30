package tagcompare

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"reflib/internal/merge"

	c "reflib/internal/contracts"
)

func ids(from, to int) []c.FileID {
	var out []c.FileID
	for i := from; i < to; i++ {
		out = append(out, c.FileID(i))
	}
	return out
}

func TestOnlyAKindWithEnoughAnswersIsCompared(t *testing.T) {
	got := Compared(map[c.TagType]int{c.TagGeneral: 199, c.TagCharacter: 200, c.TagArtist: 900})
	if want := []c.TagType{c.TagCharacter}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := Compared(map[c.TagType]int{c.TagGeneral: 37}); len(got) != 0 {
		t.Errorf("37 answered: got %v, want nothing to compare", got)
	}
}

func TestTheSampleIsSeededSpreadAndCapped(t *testing.T) {
	answered := map[c.TagType][]c.FileID{
		c.TagGeneral:   ids(1, 3001), // 3,000 files
		c.TagCharacter: ids(5001, 5301),
	}
	kinds := []c.TagType{c.TagCharacter, c.TagGeneral}
	a := Sample(answered, kinds, SampleSize, Seed)
	b := Sample(answered, kinds, SampleSize, Seed)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("the same seed gave two samples")
	}
	if len(a) != SampleSize || !slices.IsSorted(a) {
		t.Fatalf("got %d files (sorted %v), want %d sorted", len(a), slices.IsSorted(a), SampleSize)
	}
	chars := 0
	for _, f := range a {
		if f > 5000 {
			chars++
		}
	}
	if chars != 300 {
		t.Errorf("got %d character files, want all 300: a kind with few answers is taken whole", chars)
	}
	if other := Sample(answered, kinds, SampleSize, Seed+1); reflect.DeepEqual(a, other) {
		t.Error("another seed gave the same sample")
	}
	small := Sample(map[c.TagType][]c.FileID{c.TagGeneral: {3, 1, 2}, c.TagCharacter: {2, 4}}, kinds, SampleSize, Seed)
	if want := []c.FileID{1, 2, 3, 4}; !reflect.DeepEqual(small, want) {
		t.Errorf("a file in two kinds: got %v, want %v once each", small, want)
	}
}

func TestTheSampleTakesTheKindsInTurn(t *testing.T) {
	answered := map[c.TagType][]c.FileID{c.TagGeneral: ids(1, 1001), c.TagCharacter: ids(2001, 3001)}
	got := Sample(answered, []c.TagType{c.TagCharacter, c.TagGeneral}, 10, Seed)
	general := 0
	for _, f := range got {
		if f <= 1000 {
			general++
		}
	}
	if len(got) != 10 || general != 5 {
		t.Errorf("got %v, want 10 files, 5 of each kind", got)
	}
}

// The hand-checked score: three files, two kinds.
//
//	file 1: confirmed red (general), rejected blue (general), confirmed miku (character)
//	file 2: confirmed red, confirmed rare (general, neither tagger knows it)
//	file 3: rejected blue, confirmed miku
//
// A suggests red and blue on 1, red on 2, blue and miku on 3; B suggests
// red on 1 and 2, nothing on 3, and gives no characters.
func TestTheScoreIsCountedPerKind(t *testing.T) {
	const red, blue, miku, rare = 1, 2, 3, 4
	files := []File{
		{
			ID: 1, Answers: []Answer{{red, c.TagGeneral, true}, {blue, c.TagGeneral, false}, {miku, c.TagCharacter, true}},
			Suggested: [2][]c.TagID{{red, blue}, {red}},
		},
		{
			ID: 2, Answers: []Answer{{red, c.TagGeneral, true}, {rare, c.TagGeneral, true}},
			Suggested: [2][]c.TagID{{red}, {red}},
		},
		{
			ID: 3, Answers: []Answer{{blue, c.TagGeneral, false}, {miku, c.TagCharacter, true}},
			Suggested: [2][]c.TagID{{blue, miku}, {}},
		},
	}
	taggers := [2]Tagger{
		{Knows: map[c.TagID]bool{red: true, blue: true, miku: true}},
		{Knows: map[c.TagID]bool{red: true, blue: true}, Gives: map[c.TagType]bool{c.TagGeneral: true}},
	}
	got := Tally(files, []c.TagType{c.TagCharacter, c.TagGeneral}, taggers)
	want := []Row{
		{Kind: c.TagCharacter, Confirmed: 2, Scores: [2]Score{{Right: 1, Given: true}, {Given: false}}},
		{Kind: c.TagGeneral, Confirmed: 3, Rejected: 2, Unknown: 1, Scores: [2]Score{{Right: 2, Wrong: 2, Given: true}, {Right: 2, Given: true}}},
	}
	if !reflect.DeepEqual(got.Rows, want) {
		t.Errorf("rows:\n got %+v\nwant %+v", got.Rows, want)
	}
	all := Row{Confirmed: 5, Rejected: 2, Unknown: 1, Scores: [2]Score{{Right: 3, Wrong: 2, Given: true}, {Right: 2, Given: true}}}
	if !reflect.DeepEqual(got.All, all) {
		t.Errorf("all: got %+v, want %+v", got.All, all)
	}
	groups := []Group{
		{Kind: c.TagCharacter, What: GroupFound, Tagger: 0, Count: 1, Files: []c.FileID{3}},
		{Kind: c.TagGeneral, What: GroupWrong, Tagger: 0, Count: 2, Files: []c.FileID{1, 3}},
	}
	if !reflect.DeepEqual(got.Groups, groups) {
		t.Errorf("groups:\n got %+v\nwant %+v", got.Groups, groups)
	}
}

func TestATaggerIsReadThroughTheMergeAtItsOwnTrust(t *testing.T) {
	tags := []c.Tag{
		{ID: 1, Type: c.TagGeneral, Name: "1girl"},
		{ID: 2, Type: c.TagCharacter, Name: "hatsune miku"},
		{ID: 3, Type: c.TagSeries, Name: "vocaloid"},
		{ID: 4, Type: c.TagGeneral, Name: "nobody knows"},
	}
	v := merge.NewVocabulary(tags, nil, nil)
	info := c.ModelInfo{ID: "a", Producer: c.ProducerTagger, Trust: 0.9, Vocabulary: c.Vocabulary{
		Labels:     []c.Label{{Name: "1girl", NS: "general"}, {Name: "hatsune_miku", NS: "character", Series: []string{"vocaloid"}}},
		Namespaces: map[string]c.TagType{"general": c.TagGeneral, "character": c.TagCharacter},
	}}
	knows := Knowing(info, v, merge.DefaultRules())
	if want := map[c.TagID]bool{1: true, 2: true, 3: true}; !reflect.DeepEqual(knows.Knows, want) {
		t.Errorf("knows %v, want %v", knows.Knows, want)
	}
	if want := map[c.TagType]bool{c.TagGeneral: true, c.TagCharacter: true, c.TagSeries: true}; !reflect.DeepEqual(knows.Gives, want) {
		t.Errorf("gives %v, want %v", knows.Gives, want)
	}
	// 1girl at 0.9 is 0.81 by the trust, capped at 0.8: suggested; the
	// character at 0.6 is 0.54: unsure, not suggested.
	payload, _ := json.Marshal(c.LabelScores{Labels: []int32{0, 1}, Scores: []uint16{900, 600}})
	ev := []c.Evidence{{Producer: c.ProducerTagger, Model: "a", Kind: c.EvidenceLabelScores, Payload: payload}}
	if got := Suggested(ev, v, Rules(merge.DefaultRules(), info)); !reflect.DeepEqual(got, []c.TagID{1}) {
		t.Errorf("suggested %v, want [1]", got)
	}
	if got := Suggested(ev, v, merge.DefaultRules()); len(got) != 0 {
		t.Errorf("a tagger not counted suggested %v", got)
	}
}
