package app

import (
	"context"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// A pass of many chunks says what changed when it starts and then at most
// every m.every, and at its end: each time makes the UI read its tags and
// counts again. Every file it changed is named.
func TestAPassSaysWhatChangedNotAfterEachChunk(t *testing.T) {
	r := newMergeRig(t)
	r.merge.every = time.Hour
	var told, counted int
	named := map[c.FileID]bool{}
	r.merge.Changed = func(files []c.FileID) {
		told++
		for _, f := range files {
			named[f] = true
		}
	}
	r.merge.Counted = func(context.Context) { counted++ }
	if err := r.merge.pass(context.Background()); err != nil {
		t.Fatal(err)
	}
	if doneFiles <= 2*mergeChunk {
		t.Fatalf("the rig has %d files, too few for several chunks", doneFiles)
	}
	if told != 2 || counted != 2 {
		t.Fatalf("told %d times and counted %d times over %d chunks, want 2 each: the first chunk, then the end",
			told, counted, (doneFiles+mergeChunk-1)/mergeChunk)
	}
	for g := range 10 {
		for _, id := range r.files[g] {
			if waits(t, r, id) && !named[id] {
				t.Fatalf("file %d has suggestions or items but was not named", id)
			}
		}
	}
}

// waits says whether a file has a suggestion or a review item.
func waits(t *testing.T, r *mergeRig, id c.FileID) bool {
	t.Helper()
	ctx := context.Background()
	items, err := r.lib.ReviewOf(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	assigned, err := r.lib.Assignments(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range assigned {
		if a.State == c.TagSuggested {
			return true
		}
	}
	return len(items) > 0
}
