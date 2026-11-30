package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The comparison of the taggers (ADR 0047 §3, board 47) on the in-memory
// library with fake taggers: the 200 gate, the report with hand-checked
// numbers, nothing written to the library, the holds and the cancel.

// compareRig is a model rig with the comparison over its roles.
type compareRig struct {
	*modelRig
	cmp  *Comparison
	tags map[string]c.TagID
}

func newCompareRig(t *testing.T, n int, run models.Runners) *compareRig {
	t.Helper()
	r := &compareRig{modelRig: newModelRig(t, n), tags: map[string]c.TagID{}}
	if run.Tagger == nil {
		run = models.Runners{Tagger: r.tagger}
	}
	roles := NewModelRoles(r.lib, r.read, run)
	must(t, roles.Rebuild(context.Background()))
	r.roles = roles
	r.cmp = NewComparison(r.lib, roles, r.core.mergeRules, filepath.Join(t.TempDir(), ComparisonFile))
	r.cmp.Governor = r.gov
	t.Cleanup(r.cmp.Stop)
	return r
}

// installed installs a tagger, ready, with labels; active puts it in the
// tagger's role.
func (r *compareRig) installed(t *testing.T, info c.ModelInfo, labels []c.Label, active bool) {
	t.Helper()
	ctx := context.Background()
	r.infos[info.ID] = info
	must(t, r.lib.PutModel(ctx, c.InstalledModel{
		ID: info.ID, Role: c.RoleTaggerImage, Manifest: json.RawMessage(`{}`), Labels: labels, State: c.ModelReady,
	}))
	if active {
		must(t, r.lib.SetActive(ctx, c.RoleTaggerImage, info.ID))
	}
	must(t, r.roles.Rebuild(ctx))
}

// answer sets the owner's answer of a tag on the files from to to.
func (r *compareRig) answer(t *testing.T, typ c.TagType, name string, from, to int, s c.TagState) {
	t.Helper()
	ctx := context.Background()
	id, ok := r.tags[name]
	if !ok {
		var err error
		id, err = r.lib.PutTag(ctx, 0, c.Tag{Type: typ, Name: name})
		must(t, err)
		r.tags[name] = id
	}
	must(t, r.lib.SetState(ctx, 0, r.files[from:to], id, s))
}

// finished waits for the comparison to end and returns its last state.
func (r *compareRig) finished(t *testing.T) api.ComparisonProgress {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		r.cmp.mu.Lock()
		running := r.cmp.cancel != nil
		r.cmp.mu.Unlock()
		if !running {
			return r.cmp.State()
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the comparison never ended")
	return api.ComparisonProgress{}
}

// scripted is a tagger whose tags are set per file number (img012.png
// is 12) by a function.
type scripted struct {
	info c.ModelInfo
	tags func(n int) []c.RawTag
}

func (s scripted) Info() c.ModelInfo { return s.info }

func (s scripted) Tag(_ context.Context, in []c.Input) ([]c.TagResult, error) {
	out := make([]c.TagResult, len(in))
	for i, input := range in {
		base := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(input.View.ImagePath), "img"), ".png")
		n, err := strconv.Atoi(base)
		out[i] = c.TagResult{File: input.File, Ref: input.View.Ref, Err: err}
		if err == nil {
			out[i].Tags = s.tags(n)
		}
	}
	return out, nil
}

func tag(name, ns string) c.RawTag { return c.RawTag{Text: name, Namespace: ns, Score: 0.9} }

// scriptedRig is 200 files answered in two kinds, PixAI active and WD
// installed, each a scripted tagger:
//
//	general: 1girl confirmed on all 200, smile rejected on 0-99,
//	landscape confirmed on 0-9 (neither tagger knows it);
//	character: hatsune miku confirmed on all 200.
//	PixAI says 1girl everywhere, smile on the even files, hatsune_miku on
//	0-149. WD says 1girl on 0-99 and has no characters.
func scriptedRig(t *testing.T) *compareRig {
	t.Helper()
	pixai, wd := taggerInfo(pixaiID, 0.9), taggerInfo(wdID, 0.9)
	pixai.Vocabulary.Labels = testLabels
	wd.Vocabulary.Labels = []c.Label{{Name: "1girl", NS: "general"}, {Name: "smile", NS: "general"}}
	wd.Vocabulary.Namespaces = map[string]c.TagType{"general": c.TagGeneral}
	pixai.Vocabulary.Namespaces = map[string]c.TagType{"general": c.TagGeneral, "character": c.TagCharacter}
	run := models.Runners{Tagger: func(e models.Entry) c.Tagger {
		if e.Info.ID == pixaiID {
			return scripted{e.Info, func(n int) []c.RawTag {
				out := []c.RawTag{tag("1girl", "general")}
				if n%2 == 0 {
					out = append(out, tag("smile", "general"))
				}
				if n < 150 {
					out = append(out, tag("hatsune_miku", "character"))
				}
				return out
			}}
		}
		return scripted{e.Info, func(n int) []c.RawTag {
			if n < 100 {
				return []c.RawTag{tag("1girl", "general")}
			}
			return []c.RawTag{}
		}}
	}}
	r := newCompareRig(t, 200, run)
	r.installed(t, pixai, pixai.Vocabulary.Labels, true)
	r.installed(t, wd, wd.Vocabulary.Labels, false)
	r.answer(t, c.TagGeneral, "1girl", 0, 200, c.TagConfirmed)
	r.answer(t, c.TagGeneral, "smile", 0, 100, c.TagRejected)
	r.answer(t, c.TagGeneral, "landscape", 0, 10, c.TagConfirmed)
	r.answer(t, c.TagCharacter, "hatsune miku", 0, 200, c.TagConfirmed)
	return r
}

func TestTheComparisonWaitsFor200AnsweredFiles(t *testing.T) {
	r := newCompareRig(t, 210, models.Runners{})
	r.installed(t, taggerInfo(pixaiID, 0.9), testLabels, true)
	r.installed(t, taggerInfo(wdID, 0.9), testLabels, false)
	r.answer(t, c.TagGeneral, "1girl", 0, 199, c.TagConfirmed)
	r.answer(t, c.TagCharacter, "hatsune miku", 0, 37, c.TagRejected)
	err := r.cmp.Start(context.Background(), wdID)
	var apiErr *api.APIError
	if !errors.As(err, &apiErr) || apiErr.Reason != api.ReasonCompareFew || apiErr.Values["count"] != "199" || apiErr.Values["needed"] != "200" {
		t.Fatalf("199 answered: got %v, want %s with 199 of 200", err, api.ReasonCompareFew)
	}
	r.answer(t, c.TagGeneral, "1girl", 199, 200, c.TagConfirmed)
	must(t, r.cmp.Start(context.Background(), wdID))
	if st := r.finished(t); st.State != api.ComparisonIdle {
		t.Errorf("ended %+v, want idle", st)
	}
}

func TestTheComparisonRefusesAWrongCandidate(t *testing.T) {
	r := newCompareRig(t, 4, models.Runners{})
	ctx := context.Background()
	if err := r.cmp.Start(ctx, wdID); !hasReason(err, api.ReasonCompareNoTagger) {
		t.Errorf("no active tagger: got %v", err)
	}
	r.installed(t, taggerInfo(pixaiID, 0.9), testLabels, true)
	if err := r.cmp.Start(ctx, pixaiID); !hasReason(err, api.ReasonCompareSame) {
		t.Errorf("the active one: got %v", err)
	}
	if err := r.cmp.Start(ctx, wdID); !hasReason(err, api.ReasonModelState) {
		t.Errorf("not installed: got %v", err)
	}
	r.installed(t, taggerInfo(wdID, 0.9), testLabels, false)
	must(t, r.lib.SetModelState(ctx, wdID, c.ModelDownloading, ""))
	if err := r.cmp.Start(ctx, wdID); !hasReason(err, api.ReasonModelState) {
		t.Errorf("downloading: got %v", err)
	}
}

func hasReason(err error, reason string) bool {
	var apiErr *api.APIError
	return errors.As(err, &apiErr) && apiErr.Reason == reason
}

func TestTheReportScoresEachTaggerPerKind(t *testing.T) {
	r := scriptedRig(t)
	must(t, r.cmp.Start(context.Background(), wdID))
	if st := r.finished(t); st.State != api.ComparisonIdle {
		t.Fatalf("ended %+v", st)
	}
	rep, err := r.cmp.Report()
	must(t, err)
	if rep.At == 0 || rep.Files != 200 || rep.Skipped != 0 || rep.Active.ID != pixaiID || rep.Candidate.ID != wdID {
		t.Fatalf("report %+v", rep)
	}
	yes, no := true, false
	score := func(right, wrong int, given bool) api.ComparisonScore {
		return api.ComparisonScore{Right: right, Wrong: wrong, Given: given}
	}
	want := []api.ComparisonRow{
		{Kind: "character", Confirmed: 200, Active: score(150, 0, yes), Candidate: score(0, 0, no)},
		{Kind: "general", Confirmed: 210, Rejected: 100, Unknown: 10, Active: score(200, 50, yes), Candidate: score(100, 0, yes)},
	}
	if !reflect.DeepEqual(rep.Kinds, want) {
		t.Errorf("kinds:\n got %+v\nwant %+v", rep.Kinds, want)
	}
	all := api.ComparisonRow{Confirmed: 410, Rejected: 100, Unknown: 10, Active: score(350, 50, yes), Candidate: score(100, 0, yes)}
	if !reflect.DeepEqual(rep.All, all) {
		t.Errorf("all: got %+v, want %+v", rep.All, all)
	}
	var groups []string
	for _, g := range rep.Groups {
		groups = append(groups, fmt.Sprintf("%s %s %s %d %d", g.Kind, g.What, g.Tagger, g.Count, len(g.Files)))
	}
	wantGroups := []string{"character found active 150 150", "general found active 100 100", "general wrong active 50 50"}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Errorf("groups: got %v, want %v", groups, wantGroups)
	}
	if g := rep.Groups[1]; g.Files[0] != int64(r.files[100]) {
		t.Errorf("PixAI found 1girl alone first on %d, want file 100 (%d)", g.Files[0], r.files[100])
	}
}

// snapshot is everything of the library a comparison could have written.
type snapshot struct {
	evidence    map[c.FileID][]c.Evidence
	assignments map[c.FileID][]c.TagAssignment
	reviews     []c.ReviewItem
	jobs        []c.Job
	tags        []c.Tag
	due         []c.MergeTicket
}

func snapshotOf(t *testing.T, r *compareRig) snapshot {
	t.Helper()
	ctx := context.Background()
	s := snapshot{evidence: map[c.FileID][]c.Evidence{}, assignments: map[c.FileID][]c.TagAssignment{}}
	for _, f := range r.files {
		ev, err := r.lib.EvidenceFor(ctx, f)
		must(t, err)
		s.evidence[f] = ev
		as, err := r.lib.Assignments(ctx, f)
		must(t, err)
		s.assignments[f] = as
	}
	var err error
	s.reviews, err = r.lib.ReviewItems(ctx, "", 10_000)
	must(t, err)
	s.jobs, err = r.lib.Jobs(ctx)
	must(t, err)
	s.tags, err = r.lib.Tags(ctx, "")
	must(t, err)
	s.due, err = r.lib.MergeDue(ctx, 10_000)
	must(t, err)
	return s
}

func TestTheComparisonWritesNothingToTheLibrary(t *testing.T) {
	r := newCompareRig(t, 230, models.Runners{})
	r.installed(t, taggerInfo(pixaiID, 0.9), testLabels, true)
	r.installed(t, taggerInfo(wdID, 0.9), testLabels, false)
	r.answer(t, c.TagGeneral, "1girl", 0, 220, c.TagConfirmed)
	r.answer(t, c.TagGeneral, "smile", 100, 230, c.TagRejected)
	before := snapshotOf(t, r)
	var unloaded []string
	r.cmp.Unload = func(_ context.Context, model string) error {
		unloaded = append(unloaded, model)
		return nil
	}
	must(t, r.cmp.Start(context.Background(), wdID))
	r.finished(t)
	if !reflect.DeepEqual(unloaded, []string{wdID}) {
		t.Errorf("unloaded %v, want the candidate alone, which holds no role", unloaded)
	}
	if after := snapshotOf(t, r); !reflect.DeepEqual(before, after) {
		t.Error("the comparison changed the library")
	}
	for _, id := range []string{pixaiID, wdID} {
		seen := 0
		for _, b := range r.taggers[id].Batches() {
			if len(b) > describeBatch {
				t.Errorf("%s: a batch of %d", id, len(b))
			}
			seen += len(b)
		}
		if seen != 230 {
			t.Errorf("%s read %d files, want the 230 answered", id, seen)
		}
	}
	rep, err := r.cmp.Report()
	must(t, err)
	if rep.Files != 230 || len(rep.Kinds) != 1 || rep.Kinds[0].Kind != "general" {
		t.Errorf("report: %d files, kinds %+v", rep.Files, rep.Kinds)
	}
}

func TestTheComparisonIsHeldLikeAnyGPUWork(t *testing.T) {
	r := scriptedRigWithFakes(t)
	r.gov.hold()
	must(t, r.cmp.Start(context.Background(), wdID))
	deadline := time.Now().Add(5 * time.Second)
	for r.cmp.State().State != api.ComparisonHeld && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if st := r.cmp.State(); st.State != api.ComparisonHeld || st.Reason != reasonGPU {
		t.Fatalf("state %+v, want held for the card", st)
	}
	if n := len(r.taggers[pixaiID].Batches()); n != 0 {
		t.Errorf("%d batches ran while held", n)
	}
	r.gov.mu.Lock()
	r.gov.paused = false
	r.gov.mu.Unlock()
	if st := r.finished(t); st.State != api.ComparisonIdle {
		t.Errorf("ended %+v", st)
	}
	if rep, _ := r.cmp.Report(); rep.Files != 200 {
		t.Errorf("after the hold: %d files compared, want 200", rep.Files)
	}
}

func TestTheOwnersPauseHoldsTheComparison(t *testing.T) {
	r := scriptedRigWithFakes(t)
	paused := true
	r.cmp.Held = func() bool { return paused }
	must(t, r.cmp.Start(context.Background(), wdID))
	deadline := time.Now().Add(5 * time.Second)
	for r.cmp.State().State != api.ComparisonHeld && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if st := r.cmp.State(); st.Reason != api.ReasonUserPause {
		t.Errorf("state %+v, want held by the pause", st)
	}
	r.cmp.Cancel()
	if st := r.finished(t); st.State != api.ComparisonIdle {
		t.Errorf("cancelled while held: %+v", st)
	}
}

func TestACancelledComparisonKeepsTheLastReport(t *testing.T) {
	r := scriptedRigWithFakes(t)
	must(t, r.cmp.Start(context.Background(), wdID))
	r.finished(t)
	first, err := r.cmp.Report()
	must(t, err)
	ran := len(r.taggers[wdID].Batches())
	r.taggers[wdID].Delay = 50 * time.Millisecond
	var sent []api.ComparisonProgress
	r.cmp.Emit = func(name string, data any) {
		if st, ok := data.(api.ComparisonProgress); ok && name == api.EvComparisonProgress {
			sent = append(sent, st)
		}
	}
	must(t, r.cmp.Start(context.Background(), wdID))
	if err := r.cmp.Start(context.Background(), wdID); !hasReason(err, api.ReasonCompareRunning) {
		t.Errorf("a second start: got %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for len(r.taggers[wdID].Batches()) < ran+3 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	r.cmp.Cancel()
	if st := r.finished(t); st.State != api.ComparisonIdle {
		t.Errorf("after the cancel: %+v", st)
	}
	if n := len(r.taggers[wdID].Batches()) - ran; n >= 200/describeBatch {
		t.Errorf("%d batches of WD ran; the cancel should have ended it early", n)
	}
	again, err := r.cmp.Report()
	must(t, err)
	if again.At != first.At {
		t.Error("the cancelled comparison replaced the report")
	}
	if len(sent) < 2 || sent[0].State != api.ComparisonRunning || sent[len(sent)-1].State != api.ComparisonIdle {
		t.Errorf("events: %+v", sent)
	}
}

// scriptedRigWithFakes is 200 answered files with the fakes of modeltest
// as both taggers.
func scriptedRigWithFakes(t *testing.T) *compareRig {
	t.Helper()
	r := newCompareRig(t, 200, models.Runners{})
	r.installed(t, taggerInfo(pixaiID, 0.9), testLabels, true)
	r.installed(t, taggerInfo(wdID, 0.9), testLabels, false)
	r.answer(t, c.TagGeneral, "1girl", 0, 200, c.TagConfirmed)
	return r
}

var _ c.Tagger = scripted{}

func TestTheComparisonHasALineInTheQueueWhileItRuns(t *testing.T) {
	r := scriptedRigWithFakes(t)
	b := NewJobBoard(memlib.New())
	t.Cleanup(b.Close)
	r.cmp.Line = b.Line(api.JobCompare, "")
	lineOf := func() (api.JobStatus, bool) {
		jobs, err := b.Status(context.Background())
		must(t, err)
		for _, j := range jobs {
			if j.Kind == api.JobCompare {
				return j, true
			}
		}
		return api.JobStatus{}, false
	}
	if _, ok := lineOf(); ok {
		t.Error("an idle comparison has a line")
	}
	var seen []api.JobStatus // the line as each compare.progress goes out
	r.cmp.Emit = func(name string, _ any) {
		if l, ok := lineOf(); ok && name == api.EvComparisonProgress {
			seen = append(seen, l)
		}
	}
	must(t, r.cmp.Start(context.Background(), wdID))
	r.finished(t)
	working := false
	for _, l := range seen {
		working = working || (l.State == api.JobWorking && l.Total == 400 && l.Now.Code == api.NowCompare && l.Now.Path == wdID)
	}
	if !working {
		t.Errorf("no line said the comparison works: %+v", seen)
	}
	if _, ok := lineOf(); ok {
		t.Error("the line stays after the comparison ended")
	}
	if a := b.Activity(1); len(a) != 1 || a[0].Kind != api.JobCompare || a[0].Result != api.ActivityDone {
		t.Errorf("the pass: %+v", a)
	}
}
