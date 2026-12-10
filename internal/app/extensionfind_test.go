package app

import (
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

// A background line's files leave out those the never-send rules hold
// back: under a never-send folder, with a never-send tag.
func TestTheBackgroundLinesFilesLeaveOutTheHeldBack(t *testing.T) {
	t.Parallel()
	r := newAssistantRig(t)
	for _, id := range r.ids {
		must(t, r.k.Lib.SaveSourceRead(tctx, c.SourceRead{File: id, Version: "1"}))
	}
	got, err := r.k.extensionFindFiles(tctx, nil)
	must(t, err)
	if !slices.Equal(got, []c.FileID{r.ids["a.png"]}) {
		t.Fatalf("files %v, want only a.png's %d of %v", got, r.ids["a.png"], r.ids)
	}
}
