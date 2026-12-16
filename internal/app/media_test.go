package app

import (
	"reflect"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// mediumRig is three files: a sketch confirmed with photo suggested, a
// photo suggested, and one with no medium yet; the medium tags are those a
// new library has.
func mediumRig(t *testing.T) (*identityRig, map[string]c.TagID) {
	t.Helper()
	r := newIdentityRig(t, 3)
	media, err := r.lib.Tags(tctx, c.TagMedium)
	must(t, err)
	byName := map[string]c.TagID{}
	for _, m := range media {
		byName[m.Name] = m.ID
	}
	must(t, r.lib.SetState(tctx, 0, r.files[:1], byName["sketch"], c.TagConfirmed))
	_, err = r.lib.SaveMerges(tctx, []c.MergeOutput{
		{File: r.files[0], Result: c.MergeResult{Assignments: []c.TagAssignment{{Tag: byName["photo"], Confidence: 0.9}}}},
		{File: r.files[1], Result: c.MergeResult{Assignments: []c.TagAssignment{{Tag: byName["photo"], Confidence: 0.9}}}},
	})
	must(t, err)
	return r, byName
}

func TestMediumGroupsAreSearched(t *testing.T) {
	t.Parallel()
	r, _ := mediumRig(t)
	svc := NewLibraryService(r.core)
	find := func(text string) ([]c.FileID, api.SearchState) {
		t.Helper()
		res, err := svc.Query(tctx, api.Filter{Text: text, Dirs: []int64{int64(r.dir)}})
		must(t, err)
		got := conv.Typed[c.FileID](res.IDs)
		slices.Sort(got)
		return got, res.Search
	}
	f := r.files
	for text, want := range map[string][]c.FileID{
		"medium:art":                  {f[0]},
		"medium:PHOTO":                {f[1]},
		"medium:photo medium:art":     {f[0], f[1]},
		"-medium:photo":               {f[0], f[2]},
		"medium:sketch":               {f[0]},
		"medium:art -medium:sketch":   nil,
		`medium:"3D render"`:          nil,
		"medium:ai medium:screenshot": nil,
	} {
		if got, _ := find(text); !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", text, got, want)
		}
	}
	if _, state := find("medium:watercolour"); !slices.Equal(state.UnknownTags, []string{"watercolour"}) {
		t.Errorf("a medium no tag has is unknown: %+v", state.UnknownTags)
	}
}

func TestMediaInViewCountEachGroupAndTag(t *testing.T) {
	t.Parallel()
	r, m := mediumRig(t)
	want := []api.MediumInView{
		{Key: "photo", Count: 1, Tags: []api.MediumTagInView{{Tag: int64(m["photo"]), Count: 1}}},
		{Key: "art", Count: 1, Tags: []api.MediumTagInView{
			{Tag: int64(m["illustration"])},
			{Tag: int64(m["sketch"]), Count: 1},
			{Tag: int64(m["3D render"])},
			{Tag: int64(m["pixel art"])},
		}},
		{Key: "ai", Tags: []api.MediumTagInView{{Tag: int64(m["AI-generated"])}}},
		{Key: "screenshot", Tags: []api.MediumTagInView{{Tag: int64(m["screenshot"])}}},
		{Key: "video", Tags: []api.MediumTagInView{}},
	}
	for _, text := range []string{"", "medium:art"} {
		got, err := r.tags.MediaInView(api.Filter{Text: text, Dirs: []int64{int64(r.dir)}})
		must(t, err)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q, its own medium left out: got %+v, want %+v", text, got, want)
		}
	}
	got, err := r.tags.MediaInView(api.Filter{Text: "tag:nothing", Dirs: []int64{int64(r.dir)}})
	must(t, err)
	if len(got) != 5 || got[0].Count != 0 || got[1].Tags[1].Count != 0 {
		t.Errorf("a search that finds nothing: every group at 0: %+v", got)
	}
}

// A video is found and counted by its kind, beside the media by tag, and no
// tag makes it another medium (ADR 0082 §4).
func TestAVideoIsItsOwnMedium(t *testing.T) {
	t.Parallel()
	r, m := mediumRig(t)
	dir, err := r.lib.Dir(tctx, r.dir)
	must(t, err)
	must(t, r.lib.UpsertScan(tctx, dir.Path, []c.ScanEntry{{Name: "walk.mp4", Kind: c.KindVideo, Size: 9}}))
	film, err := r.lib.QueryIDs(tctx, c.Query{Kinds: []c.MediaKind{c.KindVideo}})
	must(t, err)
	if len(film) != 1 {
		t.Fatalf("videos: %v", film)
	}
	in := []int64{int64(r.dir)}
	res, err := NewLibraryService(r.core).Query(tctx, api.Filter{Text: "medium:video medium:photo", Dirs: in})
	must(t, err)
	if len(res.IDs) != 2 || !slices.Contains(res.IDs, int64(film[0])) {
		t.Errorf("video or photo: %v", res.IDs)
	}
	if got := refusal(r.tags.SetMedium([]int64{int64(film[0])}, int64(m["photo"]))); got != api.ReasonMediumVideo {
		t.Errorf("a video made a photo: %s", got)
	}
	must(t, r.tags.SetMedium([]int64{int64(r.files[2]), int64(film[0])}, int64(m["photo"])))
	if n := confirmedOn(t, r.tags, []int64{int64(r.files[2]), int64(film[0])}, m["photo"]); n != 1 {
		t.Errorf("photo on %d, want the picture alone", n)
	}
	got, err := r.tags.MediaInView(api.Filter{Text: "medium:art", Dirs: in})
	must(t, err)
	if last := got[len(got)-1]; last.Key != "video" || last.Count != 1 {
		t.Errorf("Video in view: %+v", last)
	}
}
