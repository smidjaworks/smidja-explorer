package app

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strconv"
	"testing"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/models"
	"reflib/internal/models/modeltest"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The description model's other tasks in the describe lane, on the fake
// server with the fake resolver and matcher (ADR 0012 step 3, 0036): the
// leftover resolver over the new names, and the checks of "Suggest tags".

// resolvedOn is a file's resolver evidence of the description model.
func (r *modelRig) resolvedOn(t *testing.T, file c.FileID) (c.Resolved, bool) {
	t.Helper()
	for _, e := range r.evidenceOf(t, file, captionerID) {
		if e.Producer == c.ProducerResolver {
			var got c.Resolved
			must(t, json.Unmarshal(e.Payload, &got))
			return got, true
		}
	}
	return c.Resolved{}, false
}

func TestTheResolverMapsANewNameToAKnownTag(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	rim := r.putTag(t, c.TagGeneral, "rim light")
	r.sidecarTags(t, r.files[0], c.RawTag{Text: "rim_lighting", Score: 1})
	r.mergeAll(t)
	if !r.hasNewName(t, "rim lighting") {
		t.Fatal("no new name to resolve")
	}
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drain(t)
	got, ok := r.resolvedOn(t, r.files[0])
	if !ok || !slices.Equal(got.Keys, []string{"rim lighting"}) || got.Tags[0] != rim {
		t.Fatalf("the resolver's evidence: %+v, %v", got, ok)
	}
	if _, ok := r.resolvedOn(t, r.files[1]); ok {
		t.Error("a file without a new name was asked about")
	}
	in := r.resolver.Batches()[0][0]
	if len(in.Leftovers[0].Candidates) != 1 || len(in.Captions) != 1 {
		t.Errorf("the model was asked %+v", in)
	}
	r.mergeAll(t)
	if r.states(t, r.files[0])[rim] != c.TagSuggested || math.Abs(r.suggested(t, r.files[0], rim)-0.6) > 1e-9 {
		t.Errorf("the mapped name is not a suggestion at 0.6: %v", r.suggested(t, r.files[0], rim))
	}
	if !r.hasNewName(t, "rim lighting") {
		t.Error("the new name was taken from the owner")
	}
}

// A name no known tag is like has nothing to choose from: it is answered
// none without asking, and the file is not due again.
func TestANameWithoutCandidatesIsAnsweredWithoutAsking(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	r.sidecarTags(t, r.files[0], c.RawTag{Text: "xyz", Score: 1})
	r.mergeAll(t)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drain(t)
	got, ok := r.resolvedOn(t, r.files[0])
	if !ok || len(got.Keys) != 1 || got.Tags[0] != 0 || len(r.resolver.Batches()) != 0 {
		t.Errorf("answered %+v, %v, after %d batches", got, ok, len(r.resolver.Batches()))
	}
	r.describe.Kick()
	r.drain(t)
	if n := len(jobs(t, r.lib)); n != 0 {
		t.Errorf("%d jobs made again", n)
	}
}

// A name the merge leaves new later is asked about, and only it.
func TestANewLeftoverIsAskedAboutAlone(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	r.putTag(t, c.TagGeneral, "rim light")
	r.putTag(t, c.TagGeneral, "soft light")
	r.sidecarTags(t, r.files[0], c.RawTag{Text: "rim_lighting", Score: 1})
	r.mergeAll(t)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.drain(t)
	r.sidecarTags(t, r.files[0], c.RawTag{Text: "rim_lighting", Score: 1}, c.RawTag{Text: "soft_lighting", Score: 1})
	r.mergeAll(t) // the merge's hook makes the job
	if n := len(jobs(t, r.lib)); n != 1 {
		t.Fatalf("%d jobs after a new name", n)
	}
	r.drain(t)
	batches := r.resolver.Batches()
	last := batches[len(batches)-1][0]
	if len(last.Leftovers) != 1 || last.Leftovers[0].Key != "soft lighting" {
		t.Errorf("asked again about %+v", last.Leftovers)
	}
	if got, _ := r.resolvedOn(t, r.files[0]); len(got.Keys) != 2 {
		t.Errorf("the earlier answer was lost: %+v", got)
	}
}

// A server that does not answer holds the resolver's jobs too, without an
// attempt, with the describe line's code (board 85).
func TestTheResolverWaitsForTheServer(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 1)
	r.putTag(t, c.TagGeneral, "rim light")
	r.sidecarTags(t, r.files[0], c.RawTag{Text: "rim_lighting", Score: 1})
	r.mergeAll(t)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.server.fail(errors.New("connection refused"))
	running := r.describe.running()
	must(t, r.describe.fill(tctx, running))
	_, err := r.describe.turn(tctx, running)
	must(t, err)
	found := false
	for _, j := range jobs(t, r.lib) {
		if j.Kind == c.JobResolve {
			found = true
			if j.State != c.JobPending || j.Attempts != 0 || j.LastError != api.ReasonServerDown {
				t.Errorf("the resolve job %+v", j)
			}
		}
	}
	if !found {
		t.Error("no resolve job")
	}
}

// An answer the model cut fails its file alone, with its code.
func TestAResolversCutAnswerFailsItsFileAlone(t *testing.T) {
	t.Parallel()
	r := newModelRig(t, 2)
	r.putTag(t, c.TagGeneral, "rim light")
	r.sidecarTags(t, r.files[0], c.RawTag{Text: "rim_lighting", Score: 1})
	r.sidecarTags(t, r.files[1], c.RawTag{Text: "rim_light_x", Score: 1})
	r.mergeAll(t)
	r.install(t, captionerInfo(), c.RoleCaptionerImage)
	r.resolver.Fail["rim lighting"] = &c.WorkerError{Code: c.ErrCut, Message: "cut"}
	r.drain(t)
	if _, ok := r.resolvedOn(t, r.files[1]); !ok {
		t.Error("the other file was not answered")
	}
	for _, j := range jobs(t, r.lib) {
		if j.File != r.files[0] || j.Kind != c.JobResolve || j.Attempts != 1 || j.LastError != c.ErrCut {
			t.Errorf("the cut one: %+v", j)
		}
	}
}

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
