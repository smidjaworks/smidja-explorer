package app

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// The description model's leftover resolver over the new names, in the
// describe lane, on the fake server with the fake resolver (ADR 0012 step
// 3, 0036).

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
