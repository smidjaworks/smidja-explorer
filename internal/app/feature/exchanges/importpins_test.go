package exchanges

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// own gives a file the owner's own description.
func (r *exportRig) own(t *testing.T, id c.FileID, text string, at time.Time) {
	t.Helper()
	must(t, r.core.Lib.PutEvidence(tctx, []c.Evidence{c.OwnCaptionEvidence(id, c.OwnCaption{Text: text, At: at})}))
}

// ownOf is the owner's own description of a file.
func (r *exportRig) ownOf(t *testing.T, id c.FileID) c.OwnCaption {
	t.Helper()
	files, err := r.core.Lib.ExportFiles(tctx, []c.FileID{id})
	must(t, err)
	return files[0].Own
}

// The owner's descriptions go out with the export and come back on another
// computer with the day they were written; a model's stays behind, and the
// owner's own here is kept, counted, whichever is newer.
func TestOwnDescriptionsSurviveTheExport(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	rootA, rootB := filepath.Join(base, "a", "Refs"), filepath.Join(base, "b", "Refs 2")
	rels := writeFiles(t, rootA, 4)
	a := newExportRig(t, rootA)
	idsA := a.ids(t)
	at := time.UnixMilli(1_790_000_000_000)
	a.own(t, idsA[rels[0]], "A knight at dusk.", at)
	a.own(t, idsA[rels[1]], "From the export.", at)
	must(t, a.core.Lib.PutEvidence(tctx, []c.Evidence{{
		File: idsA[rels[2]], Producer: c.ProducerCaptioner, Model: "qwen", Kind: c.EvidenceCaption, Payload: []byte(`{"text":"a model's words"}`),
	}}))
	out := filepath.Join(base, "export.jsonl")
	must(t, a.core.runExport(tctx, exportJob{path: out}))
	body, err := os.ReadFile(out)
	must(t, err)
	if strings.Contains(string(body), "a model's words") {
		t.Error("a model's description is in the export")
	}

	copyTree(t, rootA, rootB, rels, nil)
	b := newExportRig(t, rootB)
	var told []c.FileID
	b.core.Described = func(files ...c.FileID) { told = append(told, files...) }
	idsB := b.ids(t)
	b.own(t, idsB[rels[1]], "Mine here.", at.Add(-time.Hour))
	b.importInto(t, out)
	if got := b.ownOf(t, idsB[rels[0]]); got.Text != "A knight at dusk." || !got.At.Equal(at) {
		t.Errorf("imported %+v", got)
	}
	if got := b.ownOf(t, idsB[rels[1]]); got.Text != "Mine here." {
		t.Errorf("the owner's own here became %+v", got)
	}
	if res := b.core.Now().Import; res.DescriptionsKept != 1 || len(told) != 2 {
		t.Errorf("result %+v, told of %v", res, told)
	}
	undoLast(t, b.core.Lib)
	if got := b.ownOf(t, idsB[rels[0]]); got.Text != "" {
		t.Errorf("undone, still %+v", got)
	}
}

// The pins go out in their order and come back below the folders chosen
// here; one outside the library keeps its path, one below a folder left out
// is left out and counted. An export of one collection has none.
func TestPinsSurviveTheExport(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	rootA, rootB := filepath.Join(base, "a", "Refs"), filepath.Join(base, "b", "Refs 2")
	rels := writeFiles(t, rootA, 4)
	a := newExportRig(t, rootA)
	outside := filepath.Join(base, "Elsewhere")
	for i, p := range []c.Pin{
		{Kind: c.PinDir, Path: filepath.Join(rootA, "sub1"), Label: "Poses", Icon: "star", Tint: "warm"},
		{Kind: c.PinDir, Path: outside, Icon: "folder", Tint: "ink"},
		{Kind: c.PinFile, Path: filepath.Join(rootA, filepath.FromSlash(rels[0])), Icon: "image", Tint: "ink"},
	} {
		_, err := a.core.Lib.AddPin(tctx, p, i)
		must(t, err)
	}
	out := filepath.Join(base, "export.jsonl")
	must(t, a.core.runExport(tctx, exportJob{path: out}))

	copyTree(t, rootA, rootB, rels, nil)
	b := newExportRig(t, rootB)
	var got []c.Pin
	b.core.AddPins = func(_ context.Context, pins []c.Pin) (int, int, error) {
		got = pins
		return len(pins), 1, nil
	}
	b.importInto(t, out)
	want := []c.Pin{
		{Kind: c.PinDir, Path: filepath.Join(rootB, "sub1"), Label: "Poses", Icon: "star", Tint: "warm"},
		{Kind: c.PinDir, Path: outside, Icon: "folder", Tint: "ink"},
		{Kind: c.PinFile, Path: filepath.Join(rootB, filepath.FromSlash(rels[0])), Icon: "image", Tint: "ink"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("pins:\n got %+v\nwant %+v", got, want)
	}
	if res := b.core.Now().Import; res.PinsAdded != 3 || res.PinsAway != 1 || res.PinsLeftOut != 0 {
		t.Errorf("result %+v", res)
	}

	f, h, _, err := b.core.openExport(tctx, out)
	must(t, err)
	_ = f.Close()
	must(t, b.core.runImport(tctx, importJob{path: out, header: h, here: map[int]string{}}))
	if res := b.core.Now().Import; len(got) != 1 || got[0].Path != outside || res.PinsLeftOut != 2 {
		t.Errorf("the folder left out: pins %+v, result %+v", got, res)
	}
}
