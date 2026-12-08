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
	if len(got) != 4 || got[0].Count != 0 || got[1].Tags[1].Count != 0 {
		t.Errorf("a search that finds nothing: every group at 0: %+v", got)
	}
}
