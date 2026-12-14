package app

import (
	"context"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// A pass of many chunks says what changed when it starts and then at most
// every m.every, and at its end: each time makes the UI read the tags of
// those files again. Every file it changed is named.
func TestAPassSaysWhatChangedNotAfterEachChunk(t *testing.T) {
	t.Parallel()
	r := newMergeRig(t)
	r.merge.every = time.Hour
	var told int
	named := map[c.FileID]bool{}
	r.merge.Changed = func(files []c.FileID) {
		told++
		for _, f := range files {
			named[f] = true
		}
	}
	if err := r.merge.pass(tctx); err != nil {
		t.Fatal(err)
	}
	if doneFiles() <= 2*mergeChunk {
		t.Fatalf("the rig has %d files, too few for several chunks", doneFiles())
	}
	if told != 2 {
		t.Fatalf("told %d times over %d chunks, want 2: the first chunk, then the end",
			told, (doneFiles()+mergeChunk-1)/mergeChunk)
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
	ctx := tctx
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

// changingTags is a library whose tags change while they are read: the
// vocabulary is told to be read again in the middle of a read.
type changingTags struct {
	mergeStores
	during func()
}

func (l changingTags) Tags(ctx context.Context, kind c.TagType) ([]c.Tag, error) {
	tags, err := l.mergeStores.Tags(ctx, kind)
	l.during()
	return tags, err
}

// A vocabulary read while a change was told is used once, never kept:
// the next chunk reads the vocabulary as it is after the change.
func TestAVocabularyReadDuringAChangeIsNotKept(t *testing.T) {
	t.Parallel()
	r := newMergeRig(t)
	m := r.merge
	m.lib = changingTags{mergeStores: m.lib, during: m.VocabularyChanged}
	if _, err := m.vocabulary(tctx); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	kept := m.vocab
	m.mu.Unlock()
	if kept != nil {
		t.Error("a vocabulary read during a change was kept")
	}
}
