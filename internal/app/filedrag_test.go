package app

import (
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
)

func TestDraggedFilesHaveTheTypesTheSearchFieldReads(t *testing.T) {
	t.Parallel()
	got := DraggedTypes([]string{
		`C:\pics\a.PNG`,       // an image: its type
		`C:\pics\raw.cr2`,     // an image the system's table may lack: still an image
		`C:\pics\doc.pdf`,     // not an image
		`C:\pics\Sub`,         // a folder: no type, as Explorer gives none
		`C:\pics\notes.qqqzz`, // a type nobody knows: none, let through to Go
	})
	// The system's table may name a raw file's type its own way.
	if !strings.HasPrefix(got[1], "image/") {
		t.Fatalf("a raw file is %q, want an image type", got[1])
	}
	got[1] = "image/…"
	want := []string{"image/png", "image/…", "application/pdf", "", ""}
	if !slices.Equal(got, want) {
		t.Fatalf("types %q, want %q", got, want)
	}
}

func TestThePagesAnswerIsKeptForTheDropTarget(t *testing.T) {
	t.Parallel()
	core, _, _ := newCore(t)
	s := &AppService{core: core}
	if err := s.FileDragTaken(true); err != nil || !core.DragTaken.Load() {
		t.Fatalf("taken not kept: %v", err)
	}
	_ = s.FileDragTaken(false)
	if core.DragTaken.Load() {
		t.Fatal("not taken is not kept")
	}
}

func TestADropWithoutTheModelsSaysWhy(t *testing.T) {
	t.Parallel()
	d := RefusedOutside(api.ReasonNoEmbedder)
	if d.Reason != api.ReasonNoEmbedder || d.Image.Files == nil || d.Values == nil {
		t.Fatalf("refusal %+v: the page reads a reason, an empty list and values", d)
	}
}
