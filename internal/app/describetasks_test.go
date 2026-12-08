package app

import (
	"slices"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The description model's two lines of the Queue, its failures by model,
// the whole-library switch and the resolver's reading of a new name
// (boards 92 and 93).

// taskLineOf finds a line of the kind among the describe lines.
func taskLineIn(t *testing.T, r *modelRig, kind string) (api.JobStatus, bool) {
	t.Helper()
	lines, err := r.describe.Lines(tctx)
	must(t, err)
	i := slices.IndexFunc(lines, func(l api.JobStatus) bool { return l.Kind == kind })
	if i < 0 {
		return api.JobStatus{}, false
	}
	return lines[i], true
}

func TestTheTaskLinesComeWithTheDescriptionModel(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	if _, ok := taskLineIn(t, r, api.JobMatch); ok {
		t.Fatal("a Tag checks line without a description model")
	}
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	lines, err := r.describe.Lines(tctx)
	must(t, err)
	kinds := make([]string, len(lines))
	for i, l := range lines {
		kinds[i] = l.Kind
	}
	if n := len(kinds); n < 3 || kinds[n-2] != api.JobMatch || kinds[n-1] != api.JobResolve {
		t.Fatalf("the lines: %v; want Tag checks and New names last", kinds)
	}
	match := lines[len(lines)-2]
	if match.Model != captionerID || match.Role != string(c.RoleCaptionerImage) || match.State != api.JobIdle || match.Reason != api.JobNotAsked {
		t.Errorf("Tag checks with the switch off: %+v", match)
	}
}

func TestTagChecksNameWhatAskedAndCount(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	rim := r.describedTag(t, "rim light", rimDescription)
	r.classified(t, rim)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	svc := NewSuggestService(r.core)
	_, err := svc.Run(conv64(r.files))
	must(t, err)
	st, _ := taskLineIn(t, r, api.JobMatch)
	if st.State == api.JobIdle || st.Now.Code != api.NowPicked || st.Now.Count != 3 || st.Total != 3 {
		t.Errorf("while the picked files wait: %+v", st)
	}
	r.drain(t)
	st, _ = taskLineIn(t, r, api.JobMatch)
	if st.State != api.JobIdle || st.Done != 3 || st.Now.Code != "" {
		t.Errorf("once they ran out: %+v", st)
	}
	_, err = svc.RunForTag(int64(rim))
	must(t, err)
	st, _ = taskLineIn(t, r, api.JobMatch)
	if st.Now.Code != api.NowTag || st.Now.Path != "rim light" {
		t.Errorf("for a tag: %+v", st.Now)
	}
}

func TestTheFailuresOfATaskAreNamedByItsModel(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		in    string
		kind  c.JobKind
		model string
	}{
		{"describe:m", c.JobDescribe, "m"},
		{"match:m", c.JobMatch, "m"},
		{"resolve:m", c.JobResolve, "m"},
	} {
		kind, model, ok := modelKindOf(tc.in)
		if !ok || kind != tc.kind || model != tc.model {
			t.Errorf("%s: %s %s %v", tc.in, kind, model, ok)
		}
		if got := failureKind(c.Job{Kind: tc.kind, Model: "m"}); got != tc.in {
			t.Errorf("the failure of a %s job: %s", tc.kind, got)
		}
	}
	if _, _, ok := modelKindOf("thumbnail"); ok {
		t.Error("thumbnails named by a model")
	}
}

func TestFoundFromNamesTheDescriptionModelsTwoWays(t *testing.T) {
	t.Parallel()
	for code, producer := range map[string]string{"matcher:m": c.ProducerMatcher, "resolver:m": c.ProducerResolver, "tagger:m": c.ProducerTagger} {
		from, models, rules := fromFilter(code)
		if !slices.Equal(from, []string{producer}) || !slices.Equal(models, []string{"m"}) || rules != nil {
			t.Errorf("%s: %v %v %v", code, from, models, rules)
		}
	}
}

func TestTheWholeLibrarySwitch(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	svc := NewSuggestService(r.core)
	plan, err := svc.PlanLibrary()
	must(t, err)
	if plan.On || plan.Reason != api.ReasonNoDescriptionModel {
		t.Errorf("without a description model: %+v", plan)
	}
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	plan, err = svc.PlanLibrary()
	must(t, err)
	if plan.Reason != api.ReasonNoEmbedder {
		t.Errorf("without image similarity: %+v", plan)
	}
	rim := r.describedTag(t, "rim light", rimDescription)
	r.classified(t, rim)
	plan, err = svc.PlanLibrary()
	must(t, err)
	if plan.Reason != "" || plan.Checks != 1 || plan.Seconds == 0 {
		t.Errorf("the library's plan: %+v", plan)
	}
	must(t, svc.SetLibrary(true))
	r.drain(t)
	if b := r.matcher.Batches(); len(b) != 1 || len(b[0]) != 1 || b[0][0].File != r.files[0] {
		t.Errorf("the library's checks: %v; want the first file alone", b)
	}
	st, _ := taskLineIn(t, r, api.JobMatch)
	if st.State != api.JobIdle || st.Reason != "" {
		t.Errorf("Tag checks with the switch on: %+v", st)
	}
	if on, err := readSetting[bool](tctx, r.lib, settingLibrary); err != nil || !on {
		t.Errorf("the switch was not kept: %v, %v", on, err)
	}
}

func TestANewNamesReadingIsOfferedWithItsFiles(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	rim := r.putTag(t, c.TagGeneral, "rim light")
	for _, f := range r.files {
		r.sidecarTags(t, f, c.RawTag{Text: "rim_lighting", Score: 1})
	}
	r.mergeAll(t)
	svc := NewReviewService(r.core)
	if got, err := svc.NameRead("rim lighting"); err != nil || got.Tag != 0 {
		t.Errorf("read without a description model: %+v, %v", got, err)
	}
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drain(t)
	got, err := svc.NameRead("rim lighting")
	must(t, err)
	if got.Model != captionerID || got.Tag != int64(rim) || got.Files != 2 {
		t.Errorf("the reading: %+v", got)
	}
	if svc.Sources().Describer != captionerID {
		t.Errorf("Found from without the description model: %+v", svc.Sources())
	}
}
