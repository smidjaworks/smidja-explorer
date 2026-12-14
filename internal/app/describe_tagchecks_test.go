package app

import (
	"strconv"
	"testing"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The checks of "Suggest tags" in the describe lane, on the fake server
// with the fake matcher (ADR 0036): one tag's check on files, its plan and
// its estimate.

const rimDescription = "A bright edge of light along the outline of the subject."

// describedTag makes a general tag with a description.
func (r *modelRig) describedTag(t *testing.T, name, description string) c.TagID {
	t.Helper()
	id, err := r.lib.PutTag(tctx, 0, c.Tag{Type: c.TagGeneral, Name: name, Description: description})
	must(t, err)
	return id
}

// One tag's check on files ("Find images for this tag", step 2): a yes is
// the matcher's evidence and a suggestion; a no writes nothing against
// the tag; a changed description makes the check stale.
func TestATagsCheckBecomesSuggestions(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	rim := r.describedTag(t, "rim light", rimDescription)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	role, _ := r.core.matcherRole()
	must(t, r.core.queueChecks(tctx, role, r.files, strconv.FormatInt(int64(rim), 10), api.JobNow{}))
	r.drain(t)
	r.mergeAll(t)
	for _, f := range r.files {
		if r.states(t, f)[rim] != c.TagSuggested {
			t.Errorf("file %d: %v", f, r.states(t, f))
		}
	}
	st, err := NewSuggestService(r.core).Status()
	must(t, err)
	if st.State != api.JobIdle || st.Done != 2 || st.Total != 2 {
		t.Errorf("the checks' progress: %+v", st)
	}
	must(t, NewTagService(r.core).SetDescription(int64(rim), "Light from behind the subject."))
	r.mergeAll(t)
	if r.states(t, r.files[0])[rim] == c.TagSuggested {
		t.Error("a check against the old description still suggests")
	}
}

func TestACheckAnsweredNoWritesNothingAgainstTheTag(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	rim := r.describedTag(t, "rim light", rimDescription)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.matcher.No[rim] = true
	role, _ := r.core.matcherRole()
	must(t, r.core.queueChecks(tctx, role, r.files, strconv.FormatInt(int64(rim), 10), api.JobNow{}))
	r.drain(t)
	r.mergeAll(t)
	if _, ok := r.states(t, r.files[0])[rim]; ok || r.unsureOf(t, r.files[0], rim) {
		t.Error("a no made a suggestion or an item")
	}
	// checked against this description: not asked again
	checks, err := r.core.tagChecks(tctx, []c.Job{{ID: 1, File: r.files[0], Arg: strconv.FormatInt(int64(rim), 10)}})
	must(t, err)
	if len(checks[1]) != 0 {
		t.Errorf("asked again: %+v", checks[1])
	}
}

// classified gives the rig an image similarity model whose phrase rule of
// the tag scores the first file high and the others low, as step 1.
func (r *modelRig) classified(t *testing.T, tag c.TagID) {
	t.Helper()
	const model = "siglip-fake"
	dim := 4
	for i, f := range r.files {
		v := make([]float32, dim)
		v[min(i, 1)] = 1 // the first file on one axis, the others on another
		must(t, r.vecs.PutVector(tctx, model, f, c.ViewRef{Kind: c.ViewImage}, v))
	}
	must(t, r.lib.PutClassifierRule(tctx, c.ClassifierRule{
		Tag: tag, Model: model, Kind: c.RulePhrase, Weights: []float32{1, 0, 0, 0}, CalibA: 20, CalibB: -10, Version: classify.Version,
	}))
	cl := NewClassifier(r.lib, r.vecs, vectors.NewLoader(r.vecs))
	emb := modeltest.NewFakeEmbedder(c.ModelInfo{ID: model, Producer: c.ProducerEmbedder, Inputs: []c.ViewKind{c.ViewImage, c.ViewText}, Dim: dim})
	cl.Model = func() (ClassifierModel, bool) { return ClassifierModel{Embedder: emb}, true }
	r.core.Classifier = cl
}

func TestSuggestTagsPlansWithTheCountAndTheTime(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 25)
	rim := r.describedTag(t, "rim light", rimDescription)
	svc := NewSuggestService(r.core)
	if _, err := svc.Plan(conv64(r.files)); err == nil {
		t.Error("planned without an image similarity model")
	}
	r.classified(t, rim)
	plan, err := svc.Plan(conv64(r.files))
	must(t, err)
	if plan.Files != 25 || !plan.Ask || plan.Model || plan.Reason != api.ReasonNoDescriptionModel || plan.Seconds != 1 {
		t.Errorf("step 1 alone: %+v", plan)
	}
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	plan, err = svc.Plan(conv64(r.files[:3]))
	must(t, err)
	if plan.Files != 3 || plan.Ask || !plan.Model || plan.Checks != 1 || plan.Seconds != int(checkSeconds+serverLoad.Seconds()) {
		t.Errorf("with the description model: %+v", plan)
	}
	run, err := svc.Run(conv64(r.files[:3]))
	must(t, err)
	if run.Queued != 3 || run.Scored != 3 {
		t.Errorf("the run: %+v", run)
	}
	r.drain(t)
	if len(r.matcher.Batches()) != 1 || len(r.matcher.Batches()[0]) != 1 {
		t.Errorf("checked %v; want the first file alone", r.matcher.Batches())
	}
	r.mergeAll(t)
	if r.states(t, r.files[0])[rim] != c.TagSuggested {
		t.Error("the check made no suggestion")
	}
}

func TestATagsPlanNeedsItsDescriptionAndTheModel(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 3)
	rim := r.describedTag(t, "rim light", rimDescription)
	bare := r.putTag(t, c.TagGeneral, "plain")
	r.classified(t, rim)
	svc := NewSuggestService(r.core)
	if _, err := svc.PlanForTag(int64(rim)); err == nil {
		t.Error("planned without the description model")
	}
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	if _, err := svc.PlanForTag(int64(bare)); err == nil {
		t.Error("planned a tag without a description")
	}
	plan, err := svc.PlanForTag(int64(rim))
	must(t, err)
	if plan.Files != 3 || plan.Checks != 3 || !plan.Model {
		t.Errorf("the tag's plan: %+v", plan)
	}
	run, err := svc.RunForTag(int64(rim))
	must(t, err)
	r.drain(t)
	r.mergeAll(t)
	if run.Queued != 3 || r.states(t, r.files[2])[rim] != c.TagSuggested {
		t.Errorf("the tag's run: %+v, %v", run, r.states(t, r.files[2]))
	}
}

func TestTheEstimateFollowsThePaceSeen(t *testing.T) {
	t.Parallel()
	var d Describe
	if got := d.estimate(models.Role{}, 3); got != 3*int(checkSeconds) {
		t.Errorf("before a check was seen: %d", got)
	}
	d.pace.note(c.JobDescribe, 2e9, 1)
	if got := d.estimate(models.Role{}, 3); got != 6 {
		t.Errorf("at the descriptions' pace: %d", got)
	}
	d.pace.note(c.JobMatch, 1e9, 1)
	if got := d.estimate(models.Role{}, 3); got != 3 {
		t.Errorf("at the checks' pace: %d", got)
	}
	if got := d.estimate(models.Role{}, 0); got != 0 {
		t.Errorf("nothing to check: %d", got)
	}
}
