package app

import (
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// suggestedIn counts the suggestions on the rig's files.
func suggestedIn(t *testing.T, r *mergeRig) int {
	t.Helper()
	var all []c.FileID
	for g := range 10 {
		all = append(all, r.files[g]...)
	}
	got, err := r.lib.SuggestedTagsOf(tctx, all)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, tags := range got {
		n += len(tags)
	}
	return n
}

// A pass counts the suggestions it adds, for Recent activity; a pass
// again over the same evidence adds none.
func TestAMergePassCountsItsNewSuggestions(t *testing.T) {
	t.Parallel()
	r := newMergeRig(t)
	r.core.Jobs.Join = 0 // each pass a row of its own
	r.run(t)
	r.merge.Line.End(nil)
	want := suggestedIn(t, r)
	passes := r.core.Jobs.Activity(api.ActivityKept)
	if want == 0 || len(passes) == 0 || passes[0].Kind != api.JobMerge || passes[0].Made != want {
		t.Fatalf("the first pass: %+v, want %d new suggestions", passes, want)
	}
	if err := r.lib.MarkAllMergeDue(tctx); err != nil {
		t.Fatal(err)
	}
	r.run(t)
	r.merge.Line.End(nil)
	if passes = r.core.Jobs.Activity(api.ActivityKept); len(passes) < 2 || passes[0].Made != 0 || passes[0].Files != doneFiles() {
		t.Errorf("a pass again over the same evidence: %+v", passes[0])
	}
}

// A chunk says the folder whose suggestions it updates, and the model when
// a tagger's evidence is its newest.
func TestTheMergeSaysWhatItUpdates(t *testing.T) {
	t.Parallel()
	r := newMergeRig(t)
	files := r.files[0][:3]
	dir, err := r.lib.EnsureDir(tctx, filepath.Dir(mustPath(t, r, files[0])))
	if err != nil {
		t.Fatal(err)
	}
	at := time.Unix(1_000, 0)
	inputs := []c.MergeInput{
		{File: files[0], Evidence: []c.Evidence{{Producer: c.ProducerSidecar, CreatedAt: at}}},
		{File: files[1], Evidence: []c.Evidence{{Producer: c.ProducerTagger, Model: "pixai-tagger-v0.9", CreatedAt: at.Add(time.Minute)}}},
		{File: files[2]},
	}
	r.merge.updating(tctx, inputs)
	want := api.JobNow{Code: api.NowFromModel, Path: dir.Path, Model: "pixai-tagger-v0.9"}
	if got := r.merge.Line.Snapshot().Now; got != want {
		t.Errorf("from a tagger: %+v, want %+v", got, want)
	}
	inputs[0].Evidence[0].CreatedAt = at.Add(time.Hour) // the sidecar is newer
	r.merge.updating(tctx, inputs)
	want = api.JobNow{Code: api.NowFolder, Path: dir.Path}
	if got := r.merge.Line.Snapshot().Now; got != want {
		t.Errorf("from a sidecar: %+v, want %+v", got, want)
	}
}

// mustPath is a file's path.
func mustPath(t *testing.T, r *mergeRig, id c.FileID) string {
	t.Helper()
	p, err := r.lib.Path(tctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAddedTagsCountsOnlyNewOnes(t *testing.T) {
	t.Parallel()
	before := map[c.FileID][]c.TagID{1: {1, 2}, 2: {3}}
	after := map[c.FileID][]c.TagID{1: {2, 4}, 2: {3}, 3: {1, 3}}
	if n := addedTags(before, after); n != 3 {
		t.Errorf("added %d, want 3: tag 4 on file 1, tags 1 and 3 on file 3", n)
	}
}
