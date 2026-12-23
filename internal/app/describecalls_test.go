package app

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/tags/tagtext"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// "Tags like this sentence" names the describing tags nearest it, the best
// first, without one removed since they were read; none, and no failure,
// before there is a text model.
func TestTheTagsLikeASentenceAreNamedBestFirst(t *testing.T) {
	t.Parallel()
	r := newCaptionRig(t)
	core := newBareCore(t)
	core.Lib = r.lib
	svc := NewDescriptionsService(core)
	like := func(what string) []api.TagLike {
		t.Helper()
		got, err := svc.LikeTags(tagtext.Passage("rim light", nil, ""))
		must(t, err)
		if got == nil {
			t.Errorf("%s: no list", what)
		}
		return got
	}
	if got := like("without the match"); len(got) != 0 {
		t.Errorf("without the match: %+v", got)
	}
	core.CaptionMatch = r.k
	model := r.k.Model
	r.k.Model = func() (CaptionModel, bool) { return CaptionModel{}, false }
	if got := like("without a text model"); len(got) != 0 {
		t.Errorf("without a text model: %+v", got)
	}
	r.k.Model = model
	must(t, r.k.pass(tctx))
	got := like("the tags")
	if len(got) != likeTagsTop || got[0].Tag != int64(r.rim) || got[0].Name != "rim light" || got[0].Type != string(c.TagGeneral) || got[0].Score < 0.9 {
		t.Fatalf("the tags like it: %+v", got)
	}
	if !slices.IsSortedFunc(got, func(a, b api.TagLike) int { return cmp.Compare(b.Score, a.Score) }) {
		t.Errorf("not the best first: %+v", got)
	}
	if slices.ContainsFunc(got, func(l api.TagLike) bool { return l.Tag == int64(r.miku) }) {
		t.Errorf("a character is named as describing: %+v", got)
	}
	must(t, r.lib.DeleteTag(tctx, 0, r.rim))
	if got = like("a tag removed"); slices.ContainsFunc(got, func(l api.TagLike) bool { return l.Tag == int64(r.rim) }) {
		t.Errorf("a tag removed is named: %+v", got)
	}
}

// The whole-library switch comes with what is described, hidden files too,
// and the time the rest takes; with why it can do nothing without a
// description model.
func TestTheLibrarySwitchSaysWhatIsLeft(t *testing.T) {
	t.Parallel()
	bare, err := NewDescribeService(newBareCore(t)).Library()
	must(t, err)
	if bare != (api.DescribeLibrary{Reason: api.ReasonNoDescriptionModel}) {
		t.Errorf("without the models: %+v", bare)
	}
	r := newModelRig(t, 3)
	svc := NewDescribeService(r.core)
	library := func(want api.DescribeLibrary) {
		t.Helper()
		got, err := svc.Library()
		must(t, err)
		if (got.Seconds > 0) != (want.Images > want.Described) {
			t.Errorf("%d seconds for %d of %d left", got.Seconds, want.Images-want.Described, want.Images)
		}
		if got.Seconds = 0; got != want {
			t.Errorf("the switch: %+v, want %+v", got, want)
		}
	}
	library(api.DescribeLibrary{On: true, Reason: api.ReasonNoDescriptionModel})
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	must(t, r.lib.SetDirsNsfw(tctx, 0, []c.DirID{r.dir}, true))
	r.core.ShowNsfw(false)
	library(api.DescribeLibrary{On: true, Images: 3})
	r.describe.describeAll.Store(false)
	_, err = r.describe.Now(tctx, r.files[:1])
	must(t, err)
	r.drainAsks(t)
	library(api.DescribeLibrary{Images: 3, Described: 1})
	_, err = r.describe.Now(tctx, r.files[1:])
	must(t, err)
	r.drainAsks(t)
	library(api.DescribeLibrary{Images: 3, Described: 3})
}

// Cancel answers for an ask that is over, or never was, with its code.
func TestAnAskIsCancelledOnce(t *testing.T) {
	t.Parallel()
	wantReason(t, "without the models", NewDescribeService(newBareCore(t)).Cancel(1), api.ReasonNoDescriptionModel)
	r := offRig(t, 2)
	svc := NewDescribeService(r.core)
	wantReason(t, "an ask never made", svc.Cancel(99), api.ReasonAskUnknown)
	ask, err := r.describe.AskOf(tctx, api.DescribeScope{Kind: api.ScopeDir, Dir: int64(r.dir)}, "d", r.files)
	must(t, err)
	must(t, svc.Cancel(ask.ID))
	wantReason(t, "cancelled already", svc.Cancel(ask.ID), api.ReasonAskUnknown)
	r.drainAsks(t)
	if got := r.described(); len(got) != 0 {
		t.Errorf("described %v after Cancel", got)
	}
}

// The rows on screen say how the person searched was found (board 159):
// tagged, by face with its score and box, or not at all; and nothing of a
// file hidden as NSFW, or while no person is searched.
func TestTheRowsOnScreenSayHowThePersonWasFound(t *testing.T) {
	t.Parallel()
	r := faceRig(t, 4, 4)
	r.core.Vectors = vectors.NewMemory()
	tagged, byFace, neither, hidden := r.files[0], r.files[1], r.files[2], r.files[3]
	anna := r.person(t, "anna", tagged, hidden)
	_, err := r.lib.SaveMerges(tctx, []c.MergeOutput{{File: byFace, Result: c.MergeResult{
		Assignments: []c.TagAssignment{{Tag: anna, Confidence: 0.8, Producers: []string{c.ProducerFaceMatch}}}, Review: []c.ReviewItem{},
	}}})
	must(t, err)
	must(t, r.lib.PutEvidence(tctx, []c.Evidence{faceEvidence(byFace, anna, 930), faceEvidence(neither, anna, 200)}))
	_, err = NewNsfwService(r.core).ToggleFiles([]int64{int64(hidden)})
	must(t, err)
	r.core.ShowNsfw(false)
	svc := NewLibraryService(r.core)
	rows := []int64{int64(byFace), int64(neither), int64(hidden), int64(tagged)}
	got, err := svc.PersonMatches(rows, "person:anna")
	must(t, err)
	want := []api.PersonMatch{
		{ID: int64(byFace), Face: true, Score: 0.93, Box: api.FaceBox{X: 0.1, Y: 0.2, W: 0.3, H: 0.4}},
		{ID: int64(tagged), Tagged: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("found %+v, want %+v", got, want)
	}
	for _, text := range []string{"", "tag:anna", "-person:anna"} {
		if got, err := svc.PersonMatches(rows, text); err != nil || got == nil || len(got) != 0 {
			t.Errorf("searched %q: %+v, %v", text, got, err)
		}
	}
}

// faceEvidence is the match by face's evidence of the tag in a file, its
// score in thousandths.
func faceEvidence(file c.FileID, tag c.TagID, score int) c.Evidence {
	return c.Evidence{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerFaceMatch, Model: "centroid:" + sfaceID, Kind: c.EvidenceTagScores,
		Payload: fmt.Appendf(nil, `{"t":[%d],"s":[%d],"b":[[0.1,0.2,0.3,0.4]]}`, tag, score),
	}
}
