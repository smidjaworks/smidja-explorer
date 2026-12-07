package app

import (
	"context"
	"slices"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/vectors"
)

// fakeMarkers is the marker rows of library.db, by model and file.
type fakeMarkers struct {
	rows    map[string]map[c.FileID][]c.Evidence
	deleted []c.FileID
	deletes int               // calls of DeleteEvidenceOf
	gone    map[c.FileID]bool // files library.db does not have
}

func (f *fakeMarkers) ExistingFiles(_ context.Context, ids []c.FileID) ([]c.FileID, error) {
	return slices.DeleteFunc(slices.Clone(ids), func(id c.FileID) bool { return f.gone[id] }), nil
}

func newFakeMarkers() *fakeMarkers {
	return &fakeMarkers{rows: map[string]map[c.FileID][]c.Evidence{}}
}

func (f *fakeMarkers) MarkerModels(context.Context) ([]string, error) {
	var out []string
	for m, files := range f.rows {
		if len(files) > 0 {
			out = append(out, m)
		}
	}
	return out, nil
}

func (f *fakeMarkers) CountMarkers(_ context.Context, model string) (int, error) {
	n := 0
	for _, rows := range f.rows[model] {
		n += len(rows)
	}
	return n, nil
}

func (f *fakeMarkers) MarkedFiles(_ context.Context, model string, after c.FileID, limit int) ([]c.FileID, error) {
	var ids []c.FileID
	for id := range f.rows[model] {
		if id > after {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids[:min(limit, len(ids))], nil
}

func (f *fakeMarkers) DeleteEvidenceOf(_ context.Context, files []c.FileID, producer, model string) error {
	if producer == c.ProducerEmbedder {
		f.deletes++
		for _, file := range files {
			delete(f.rows[model], file)
			f.deleted = append(f.deleted, file)
		}
	}
	return nil
}

func (f *fakeMarkers) PutEvidence(_ context.Context, rows []c.Evidence) error {
	for _, e := range rows {
		if f.rows[e.Model] == nil {
			f.rows[e.Model] = map[c.FileID][]c.Evidence{}
		}
		f.rows[e.Model][e.File] = append(f.rows[e.Model][e.File], e)
	}
	return nil
}

func (f *fakeMarkers) mark(model string, files ...c.FileID) {
	for _, file := range files {
		_ = f.PutEvidence(tctx, []c.Evidence{embeddingMarker(file, c.ViewRef{Kind: c.ViewImage}, model, time.Time{})})
	}
}

func putVectors(t *testing.T, s c.VectorStore, model string, files ...c.FileID) {
	t.Helper()
	for _, f := range files {
		if err := s.PutVector(tctx, model, f, c.ViewRef{Kind: c.ViewImage}, []float32{1, 0}); err != nil {
			t.Fatal(err)
		}
	}
}

func markedFiles(f *fakeMarkers, model string) []c.FileID {
	ids, _ := f.MarkedFiles(tctx, model, 0, 1<<30)
	return ids
}

func TestTheRepairMatchesMarkersAndVectors(t *testing.T) {
	marks, store := newFakeMarkers(), vectors.NewMemory()
	marks.mark("m", 1, 2, 3, 5)        // 2 and 5 have no vector
	putVectors(t, store, "m", 1, 3, 4) // 4 has no marker
	marks.mark("only-markers", 7)      // vectors.db was made anew
	putVectors(t, store, "only-vectors", 8)
	if err := NewVectorRepair(marks, store, nil).Run(tctx); err != nil {
		t.Fatal(err)
	}
	if got := markedFiles(marks, "m"); !slices.Equal(got, []c.FileID{1, 3, 4}) {
		t.Errorf("files marked for m: %v; want 1, 3, 4", got)
	}
	if len(markedFiles(marks, "only-markers")) != 0 {
		t.Errorf("a marker without a vector was kept")
	}
	if got := markedFiles(marks, "only-vectors"); !slices.Equal(got, []c.FileID{8}) {
		t.Errorf("files marked for only-vectors: %v; want 8", got)
	}
	row := marks.rows["m"][4][0]
	if row.Kind != c.EvidenceEmbedding || row.Producer != c.ProducerEmbedder || row.View.Kind != c.ViewImage {
		t.Errorf("the marker written: %+v", row)
	}
	if n, _ := store.CountVectors(tctx, "m"); n != 3 {
		t.Errorf("the repair changed the vectors: %d left", n)
	}
	if marks.deletes != 2 {
		t.Errorf("the markers without a vector were deleted in %d calls; want one a model", marks.deletes)
	}
}

// A vector of a file library.db does not have, one an older library's file
// IDs left after a restore, is deleted, never marked embedded (review
// 2026-12-04, A5).
func TestTheRepairDropsTheVectorsOfFilesTheLibraryLacks(t *testing.T) {
	marks, store := newFakeMarkers(), vectors.NewMemory()
	marks.gone = map[c.FileID]bool{9: true}
	putVectors(t, store, "m", 4, 9)
	if err := NewVectorRepair(marks, store, nil).Run(tctx); err != nil {
		t.Fatal(err)
	}
	if got := markedFiles(marks, "m"); !slices.Equal(got, []c.FileID{4}) {
		t.Errorf("files marked: %v; want 4 only", got)
	}
	if has, _ := store.HasVectors(tctx, "m", []c.FileID{9}); has[9] {
		t.Error("the vector of a file the library lacks stayed")
	}
}

func TestTheRepairLeavesEqualCountsAlone(t *testing.T) {
	marks, store := newFakeMarkers(), vectors.NewMemory()
	marks.mark("m", 1, 2)
	putVectors(t, store, "m", 1, 3) // differ, but the counts agree (ADR 0027)
	if err := NewVectorRepair(marks, store, nil).Run(tctx); err != nil {
		t.Fatal(err)
	}
	if len(marks.deleted) != 0 || !slices.Equal(markedFiles(marks, "m"), []c.FileID{1, 2}) {
		t.Errorf("equal counts were walked: deleted %v", marks.deleted)
	}
}

// The walk crosses pages on both sides.
func TestTheRepairWalksPageByPage(t *testing.T) {
	marks, store := newFakeMarkers(), vectors.NewMemory()
	var odd, all []c.FileID
	for f := c.FileID(1); f <= repairPage+repairPage/2; f++ {
		all = append(all, f)
		if f%2 == 1 {
			odd = append(odd, f)
		}
	}
	marks.mark("m", odd...)
	putVectors(t, store, "m", all...)
	if err := NewVectorRepair(marks, store, nil).Run(tctx); err != nil {
		t.Fatal(err)
	}
	if got := markedFiles(marks, "m"); !slices.Equal(got, all) {
		t.Errorf("%d files marked; want %d", len(got), len(all))
	}
}

// A second Start runs nothing more, and Stop ends the repair under way
// however often it was started: held for good, it waits until then.
func TestStopEndsTheRepairStartedTwice(t *testing.T) {
	marks, store := newFakeMarkers(), vectors.NewMemory()
	marks.mark("m", 1) // no vector: the repair walks, and waits while held
	r := NewVectorRepair(marks, store, func() bool { return true })
	r.Start()
	r.Start()
	stopped := make(chan struct{})
	go func() {
		r.Stop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("Stop did not end the repair")
	}
	r.Start() // after Stop: nothing
	r.Stop()
}

// Each file of vectors is repaired of its own models only: the text
// model's markers are not vectors.db's to delete, nor the image model's
// textvectors.db's (ADR 0027).
func TestEachFileOfVectorsRepairsItsOwnModels(t *testing.T) {
	marks := newFakeMarkers()
	marks.mark("image", 1, 2)
	marks.mark("text", 1, 2)
	images, texts := vectors.NewMemory(), vectors.NewMemory()
	putVectors(t, images, "image", 1, 2)
	putVectors(t, texts, "text", 1, 2)
	isText := func(_ context.Context, m string) bool { return m == "text" }
	r := NewVectorRepair(marks, images, nil)
	r.Takes = func(ctx context.Context, m string) bool { return !isText(ctx, m) }
	must(t, r.Run(tctx))
	tr := NewVectorRepair(marks, texts, nil)
	tr.Takes = isText
	must(t, tr.Run(tctx))
	if len(marks.deleted) != 0 || len(markedFiles(marks, "text")) != 2 || len(markedFiles(marks, "image")) != 2 {
		t.Errorf("markers deleted %v", marks.deleted)
	}
}

func TestTheTextModelIsKnownByItsRole(t *testing.T) {
	core, _, _ := newCore(t)
	must(t, core.Lib.PutModel(tctx, c.InstalledModel{ID: "t", Role: c.RoleEmbedderText, State: c.ModelReady, Manifest: []byte(`{}`)}))
	must(t, core.Lib.PutModel(tctx, c.InstalledModel{ID: "i", Role: c.RoleEmbedderImage, State: c.ModelReady, Manifest: []byte(`{}`)}))
	is := TextModel(core.Lib)
	if !is(tctx, "t") || is(tctx, "i") || is(tctx, "gone") {
		t.Error("the text model is not told apart")
	}
}
