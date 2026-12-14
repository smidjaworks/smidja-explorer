package libtest

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// states is every tag on a file with its state.
func states(t *testing.T, l Store, file c.FileID) map[c.TagID]c.TagState {
	t.Helper()
	as, err := l.Assignments(ctx, file)
	testkit.Must(t, err)
	out := map[c.TagID]c.TagState{}
	for _, a := range as {
		out[a.Tag] = a.State
	}
	return out
}

func testTakingATagOff(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	mine, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "mine"})
	seen, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "seen"})
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a, b}, mine, c.TagConfirmed))
	testkit.Must(t, saveMerge(l, a, c.MergeResult{Assignments: []c.TagAssignment{
		{Tag: seen, Confidence: 0.8, Producers: []string{c.ProducerTagger}},
	}}))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, seen, c.TagConfirmed))
	on, err := l.Assignments(ctx, a)
	testkit.Must(t, err)
	for _, x := range on {
		if x.Tag == seen && !reflect.DeepEqual(x.Producers, []string{c.ProducerTagger, c.ProducerManual}) {
			t.Errorf("a suggestion confirmed by hand has producers %v, want the tagger and manual", x.Producers)
		}
	}

	testkit.Must(t, l.TakeOff(ctx, 0, []c.FileID{a, cc}, mine))
	testkit.Must(t, l.TakeOff(ctx, 0, []c.FileID{a}, seen))
	if got, want := states(t, l, a), map[c.TagID]c.TagState{seen: c.TagRejected}; !reflect.DeepEqual(got, want) {
		t.Errorf("a: got %v, want %v: the owner's own tag goes, one a model saw is rejected", got, want)
	}
	if got, want := states(t, l, b), map[c.TagID]c.TagState{mine: c.TagConfirmed}; !reflect.DeepEqual(got, want) {
		t.Errorf("b: got %v, want %v", got, want)
	}
	if got := states(t, l, cc); len(got) != 0 {
		t.Errorf("c had no tag and got %v", got)
	}
	testkit.Must(t, saveMerge(l, a, c.MergeResult{Assignments: []c.TagAssignment{{Tag: seen}}}))
	if got := states(t, l, a)[seen]; got != c.TagRejected {
		t.Errorf("a rejected tag came back as %q", got)
	}
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, seen, c.TagConfirmed))
	if got := states(t, l, a)[seen]; got != c.TagConfirmed {
		t.Errorf("added again by hand: %q", got)
	}
	if err := l.TakeOff(ctx, 0, []c.FileID{a}, 999); err == nil {
		t.Error("an unknown tag was taken off")
	}
}

func testCountingTags(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	red, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "red"})
	blue, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "blue"})
	gone, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "gone"})
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a, b, cc}, red, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{cc}, blue, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, gone, c.TagRejected))
	testkit.Must(t, l.PutAlias(ctx, 0, c.Alias{Text: "crimson", Tag: red}))

	got, err := l.CountTags(ctx, []c.FileID{a, cc, cc})
	testkit.Must(t, err)
	if want := map[c.TagID]int{red: 2, blue: 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("of a selection: got %v, want %v", got, want)
	}
	if got, _ := l.CountTags(ctx, nil); len(got) != 0 {
		t.Errorf("of nothing: %v", got)
	}
	top, _ := l.EnsureDir(ctx, p("/lib/a"))
	got, err = l.CountTagsIn(ctx, c.Query{Dirs: []c.DirID{top.ID}})
	testkit.Must(t, err)
	if want := map[c.TagID]int{red: 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("in a folder: got %v, want %v", got, want)
	}
	got, err = l.CountTagsIn(ctx, c.Query{})
	testkit.Must(t, err)
	if want := map[c.TagID]int{red: 3, blue: 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("in the library: got %v, want %v", got, want)
	}
	bySimilarity := c.Query{Order: []c.SortBy{{Key: c.SortSimilarity}}}
	if got, err := l.CountTagsIn(ctx, bySimilarity); err != nil || !reflect.DeepEqual(got, map[c.TagID]int{red: 3, blue: 1}) {
		t.Errorf("a count reads no order: got %v, %v", got, err)
	}
	if uses, err := l.CountTagUsesIn(ctx, bySimilarity); err != nil || uses[red].Confirmed != 3 {
		t.Errorf("uses read no order: got %v, %v", uses, err)
	}
	aliases, err := l.Aliases(ctx)
	testkit.Must(t, err)
	if want := []c.Alias{{Text: "crimson", Tag: red}}; !reflect.DeepEqual(aliases, want) {
		t.Errorf("aliases: got %v, want %v", aliases, want)
	}
}

func testCountingAnswers(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	red, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "red"})
	blue, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "blue"})
	miku, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagCharacter, Name: "miku"})
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a, b}, red, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, blue, c.TagRejected))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{cc}, miku, c.TagRejected))
	testkit.Must(t, saveMerge(l, cc, c.MergeResult{Assignments: []c.TagAssignment{
		{File: cc, Tag: blue, State: c.TagSuggested, Confidence: 0.6, Producers: []string{"tagger"}},
	}}))
	got, err := l.CountAnswered(ctx)
	testkit.Must(t, err)
	if want := map[c.TagType]int{c.TagGeneral: 2, c.TagCharacter: 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v (a suggestion is not an answer; a file counts once a type)", got, want)
	}
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{b}, time.Unix(100, 0)))
	got, err = l.CountAnswered(ctx)
	testkit.Must(t, err)
	if want := map[c.TagType]int{c.TagGeneral: 1, c.TagCharacter: 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("after a deletion: got %v, want %v", got, want)
	}
	files, err := l.FilesAnswered(ctx, c.TagGeneral)
	testkit.Must(t, err)
	if want := []c.FileID{a}; !reflect.DeepEqual(files, want) {
		t.Errorf("general answered: got %v, want %v (a once, b deleted, cc only suggested)", files, want)
	}
	files, err = l.FilesAnswered(ctx, c.TagSeries)
	testkit.Must(t, err)
	if len(files) != 0 {
		t.Errorf("series answered: got %v, want none", files)
	}
}

func testTagDescriptionAndTagsOf(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	rim, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	dusk, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "dusk"})
	const said = "Light from behind that outlines the subject."
	testkit.Must(t, l.SetTagDescription(ctx, 0, rim, said))
	if _, err := l.PutTag(ctx, 0, c.Tag{ID: rim, Type: c.TagGeneral, Name: "rim lighting"}); err != nil {
		t.Fatal(err)
	}
	tags, _ := l.Tags(ctx, "")
	byID := map[c.TagID]c.Tag{}
	for _, x := range tags {
		byID[x.ID] = x
	}
	if got := byID[rim]; got.Description != said || got.Name != "rim lighting" {
		t.Errorf("renamed tag: %+v; the description must stay", got)
	}
	if byID[dusk].Description != "" {
		t.Errorf("dusk: %+v", byID[dusk])
	}
	if err := l.SetTagDescription(ctx, 0, 999, "x"); err == nil {
		t.Error("described an unknown tag")
	}

	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a, b}, rim, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, dusk, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{b}, dusk, c.TagRejected))
	got, err := l.TagsOf(ctx, []c.FileID{a, b, cc})
	testkit.Must(t, err)
	want := map[c.FileID][]c.TagID{a: {rim, dusk}, b: {rim}}
	if rim > dusk {
		want[a] = []c.TagID{dusk, rim}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tags of: got %v, want %v", got, want)
	}
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{cc}, dusk, c.TagSuggested))
	sugg, err := l.SuggestedTagsOf(ctx, []c.FileID{a, b, cc})
	testkit.Must(t, err)
	if !reflect.DeepEqual(sugg, map[c.FileID][]c.TagID{cc: {dusk}}) {
		t.Errorf("suggested tags of: got %v", sugg)
	}
}

// A tag is for any file until told otherwise; SetTagMedia changes only
// that, a rename keeps it, and the merge reads each file's kind.
func testTagMediaAndTheFileKind(t *testing.T, l Store) {
	a, _, _ := fill(t, l)
	clip := entry("clip.mp4", 40, t0)
	clip.Kind = c.KindVideo
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/v"), []c.ScanEntry{clip}))
	var video c.FileID
	for _, id := range query(t, l, c.Query{}) {
		if fileOf(t, l, id).Kind == c.KindVideo {
			video = id
		}
	}
	walk, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "walk cycle"})
	still, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "still", Media: c.TagForImage})
	if got := tagByID(t, l)[walk].Media; got != c.TagForAny {
		t.Errorf("a new tag is for %q, want any", got)
	}
	if got := tagByID(t, l)[still].Media; got != c.TagForImage {
		t.Errorf("a new tag made for images is for %q", got)
	}
	testkit.Must(t, l.SetTagMedia(ctx, 0, walk, c.TagForVideo))
	_, err := l.PutTag(ctx, 0, c.Tag{ID: walk, Type: c.TagGeneral, Name: "walk cycles", Media: c.TagForAny})
	testkit.Must(t, err)
	if got := tagByID(t, l)[walk]; got.Media != c.TagForVideo || got.Name != "walk cycles" {
		t.Errorf("renamed tag %+v: the media must stay", got)
	}
	if err := l.SetTagMedia(ctx, 0, walk, "sound"); !errors.Is(err, c.ErrBadTagMedia) {
		t.Errorf("an unknown media: %v, want ErrBadTagMedia", err)
	}
	if err := l.SetTagMedia(ctx, 0, 999, c.TagForImage); err == nil {
		t.Error("set the media of an unknown tag")
	}
	in, err := l.MergeInputs(ctx, []c.FileID{a, video})
	testkit.Must(t, err)
	if len(in) != 2 || in[0].Kind != c.KindImage || in[1].Kind != c.KindVideo {
		t.Errorf("the merge read the kinds %+v", in)
	}
}

func testAnswersByProducer(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	knight, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "knight"})
	snow, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "snow"})
	for _, f := range []c.FileID{a, b, cc} {
		testkit.Must(t, saveMerge(l, f, c.MergeResult{Assignments: []c.TagAssignment{
			{File: f, Tag: knight, State: c.TagSuggested, Confidence: 0.6, Producers: []string{c.ProducerCaptionMatch, "tagger"}},
		}}))
	}
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, knight, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{b}, knight, c.TagRejected))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, snow, c.TagConfirmed)) // by hand: not the producer's
	got, err := l.AnsweredBy(ctx, c.ProducerCaptionMatch)
	testkit.Must(t, err)
	if len(got) != 2 || got[0].File != a || got[0].State != c.TagConfirmed || got[1].File != b || got[1].State != c.TagRejected {
		t.Fatalf("got %+v, want knight confirmed on a and rejected on b (cc only suggested, snow by hand)", got)
	}
	if got[0].Tag != knight || !slices.Contains(got[1].Producers, c.ProducerCaptionMatch) {
		t.Errorf("got %+v, want the tag and its producers", got)
	}
	testkit.Must(t, l.MarkDeleted(ctx, []c.FileID{b}, time.Unix(100, 0)))
	if got, err = l.AnsweredBy(ctx, c.ProducerCaptionMatch); err != nil || len(got) != 1 {
		t.Errorf("after a deletion: got %+v, %v, want a's alone", got, err)
	}
	if got, err = l.AnsweredBy(ctx, c.ProducerSidecar); err != nil || len(got) != 0 {
		t.Errorf("another producer: got %+v, %v, want none", got, err)
	}
}
