package libtest

import (
	"reflect"
	"slices"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// The medium filter (board 58): a file is in a medium by its medium tag
// confirmed, or by its suggested or Not sure one while it has none
// confirmed, as "Tags in this view" counts a tag (board 53).
var mediaTests = map[string]func(*testing.T, Store){
	"FilteringAndCountingMedia": testFilteringAndCountingMedia,
	"NotSureMediaCountAsTagsDo": testNotSureMediaCountAsTagsDo,
	"AVideoIsAMediumOfItsOwn":   testAVideoIsAMediumOfItsOwn,
}

// unsureOf is a Not sure item of a medium tag.
func unsureOf(tag c.TagID) c.ReviewItem {
	return c.ReviewItem{
		Kind: c.ReviewUnsure, Type: c.TagMedium, Key: c.ReviewKey([]c.TagID{tag}), Score: 0.5,
		Candidates: []c.TagAssignment{suggestion(tag, 0.5)},
	}
}

// A medium only Not sure counts in its group and is found by the filter,
// as "Tags in this view" counts it; not on a file with a medium confirmed,
// nor once the owner rejected it.
func testNotSureMediaCountAsTagsDo(t *testing.T, l Store) {
	a, b, cc := fill(t, l)
	var ids []c.TagID
	for _, n := range []string{"m photo", "m illustration"} {
		id, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagMedium, Name: n})
		testkit.Must(t, err)
		ids = append(ids, id)
	}
	photo, illus := ids[0], ids[1]
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{b}, photo, c.TagConfirmed))
	_, err := l.SaveMerges(ctx, []c.MergeOutput{
		{File: a, Result: c.MergeResult{Assignments: []c.TagAssignment{}, Review: []c.ReviewItem{unsureOf(illus)}}},
		{File: b, Result: c.MergeResult{Assignments: []c.TagAssignment{}, Review: []c.ReviewItem{unsureOf(illus)}}},
		{File: cc, Result: c.MergeResult{Assignments: []c.TagAssignment{}, Review: []c.ReviewItem{unsureOf(illus)}}},
	})
	testkit.Must(t, err)
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{cc}, illus, c.TagRejected))
	sorted := func(q c.Query) []c.FileID { ids := query(t, l, q); slices.Sort(ids); return ids }
	testkit.Same(t, "illustration, Not sure", sorted(c.Query{Media: []c.TagID{illus}}), []c.FileID{a})
	testkit.Same(t, "without illustration", sorted(c.Query{NoMedia: []c.TagID{illus}}), []c.FileID{b, cc})
	got, err := l.CountMediaIn(ctx, c.Query{}, [][]c.TagID{{photo}, {illus}, {photo, illus}})
	testkit.Must(t, err)
	if want := []int{1, 1, 2}; !reflect.DeepEqual(got, want) {
		t.Errorf("counts with Not sure media: got %v, want %v", got, want)
	}
	uses, err := l.CountTagUsesIn(ctx, c.Query{Only: []c.FileID{a, cc}})
	testkit.Must(t, err)
	media, err := l.CountMediaIn(ctx, c.Query{Only: []c.FileID{a, cc}}, [][]c.TagID{{illus}})
	testkit.Must(t, err)
	if in := uses[illus]; in.Confirmed+in.Suggested != media[0] {
		t.Errorf("tags in view count %+v of illustration, the medium %d", in, media[0])
	}
}

// mediaFixture: a has sketch confirmed and photo suggested (a sketch); b
// has photo suggested and a general tag confirmed (a photo, suggested); cc
// has illustration suggested and sketch rejected (an illustration).
func mediaFixture(t *testing.T, l Store) (files [3]c.FileID, photo, sketch, illus c.TagID) {
	t.Helper()
	a, b, cc := fill(t, l)
	var ids []c.TagID
	for _, n := range []string{"m photo", "m sketch", "m illustration"} {
		id, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagMedium, Name: n})
		testkit.Must(t, err)
		ids = append(ids, id)
	}
	photo, sketch, illus = ids[0], ids[1], ids[2]
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{a}, sketch, c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{b}, makeTags(t, l, "night")[0], c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{cc}, sketch, c.TagRejected))
	_, err := l.SaveMerges(ctx, []c.MergeOutput{
		{File: a, Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(photo, 0.7)}, Review: []c.ReviewItem{}}},
		{File: b, Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(photo, 0.9)}, Review: []c.ReviewItem{}}},
		{File: cc, Result: c.MergeResult{Assignments: []c.TagAssignment{suggestion(illus, 0.8)}, Review: []c.ReviewItem{}}},
	})
	testkit.Must(t, err)
	return [3]c.FileID{a, b, cc}, photo, sketch, illus
}

func testFilteringAndCountingMedia(t *testing.T, l Store) {
	files, photo, sketch, illus := mediaFixture(t, l)
	a, b, cc := files[0], files[1], files[2]
	check := func(what string, q c.Query, want ...c.FileID) {
		t.Helper()
		got := query(t, l, q)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", what, got, want)
		}
	}
	ids := func(t ...c.TagID) []c.TagID { return t }
	check("photo: suggested where none is confirmed", c.Query{Media: ids(photo)}, b)
	check("art", c.Query{Media: ids(sketch, illus)}, a, cc)
	check("two groups take either", c.Query{Media: ids(photo, sketch)}, a, b)
	check("without photo", c.Query{NoMedia: ids(photo)}, a, cc)
	check("art without sketch", c.Query{Media: ids(sketch, illus), NoMedia: ids(sketch)}, cc)
	got, err := l.CountMediaIn(ctx, c.Query{}, [][]c.TagID{ids(photo), ids(sketch, illus), ids(sketch), ids(illus), nil})
	testkit.Must(t, err)
	if want := []int{1, 2, 1, 1, 0}; !reflect.DeepEqual(got, want) {
		t.Errorf("counts in the library: got %v, want %v", got, want)
	}
	top, _ := l.EnsureDir(ctx, p("/lib/a"))
	got, err = l.CountMediaIn(ctx, c.Query{Dirs: []c.DirID{top.ID}}, [][]c.TagID{ids(photo), ids(sketch, illus)})
	testkit.Must(t, err)
	if want := []int{1, 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("counts in a folder: got %v, want %v", got, want)
	}
	// A tag of another kind is no file's medium, though confirmed on b.
	night := makeTags(t, l, "pose")[0]
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{b}, night, c.TagConfirmed))
	check("a tag that is not a medium", c.Query{Media: ids(night)})
	check("without a tag that is not a medium", c.Query{NoMedia: ids(night)}, a, b, cc)
	got, err = l.CountMediaIn(ctx, c.Query{}, [][]c.TagID{ids(night), ids(night, photo)})
	testkit.Must(t, err)
	if want := []int{0, 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("a tag that is not a medium counts no file: got %v, want %v", got, want)
	}
	got, err = l.CountMediaIn(ctx, c.Query{Only: []c.FileID{b, cc}}, [][]c.TagID{ids(photo), ids(sketch, illus)})
	testkit.Must(t, err)
	if want := []int{1, 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("counts over the files named (Query.Only): got %v, want %v", got, want)
	}
}

// A video is a medium by its kind (ADR 0082 §4): taken beside a medium by
// tag or left out, and in no medium by tag whatever tag it has.
func testAVideoIsAMediumOfItsOwn(t *testing.T, l Store) {
	files, photo, _, _ := mediaFixture(t, l)
	a, b, cc := files[0], files[1], files[2]
	clip := entry("walk.mp4", 9, t0)
	clip.Kind = c.KindVideo
	testkit.Must(t, l.UpsertScan(ctx, p("/films"), []c.ScanEntry{clip}))
	film := query(t, l, c.Query{Kinds: []c.MediaKind{c.KindVideo}})
	if len(film) != 1 {
		t.Fatalf("videos: got %v, want one", film)
	}
	testkit.Must(t, l.SetState(ctx, 0, film, photo, c.TagConfirmed))
	video, tagged := []c.MediaKind{c.KindVideo}, []c.TagID{photo}
	sorted := func(q c.Query) []c.FileID { ids := query(t, l, q); slices.Sort(ids); return ids }
	testkit.Same(t, "video", sorted(c.Query{MediaKinds: video}), film)
	testkit.Same(t, "photo", sorted(c.Query{Media: tagged}), []c.FileID{b})
	testkit.Same(t, "video or photo", sorted(c.Query{Media: tagged, MediaKinds: video}), []c.FileID{b, film[0]})
	testkit.Same(t, "not a video", sorted(c.Query{NoMediaKinds: video}), []c.FileID{a, b, cc})
	testkit.Same(t, "not a photo", sorted(c.Query{NoMedia: tagged}), []c.FileID{a, cc, film[0]})
	got, err := l.CountMediaIn(ctx, c.Query{}, [][]c.TagID{tagged})
	testkit.Must(t, err)
	testkit.Same(t, "counts", got, []int{1})
}
