package thumbwork

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"reflib/internal/app/job"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The repair of vectors.db at start (ADR 0027, 0047 §17). library.db keeps
// a marker row for each embedded view; the vector itself is in vectors.db.
// No transaction spans the two files, and vectors.db may have been set
// aside or deleted, so at start each model's markers are counted against
// its vectors; when the counts differ, the two lists of files are walked
// side by side a page at a time: a marker without a vector is deleted, so
// the file is due again, and a vector without a marker gets its marker when
// library.db has its file; the vector of a file it does not have goes, as
// one keyed by a file ID an older library never had (review 2026-12-04,
// A5): it is never taken for embedded. A vector of a file whose content
// changed since (StaleVectors) is left alone: Describe deletes it, and the
// file is embedded again. The face models' markers are
// compared the same way (ADR 0065 §5): a detector's with the pictures it
// has looked at, a recogniser's with its faces' vectors.

// repairPage is how many files of each side one step reads.
const repairPage = 5_000

// EmbeddingMarkers is what the repair reads and writes in library.db: the
// marker rows of the embeddings, evidence of kind embedding.
type EmbeddingMarkers interface {
	// MarkerModels lists the models with a marker row.
	MarkerModels(ctx context.Context) ([]string, error)
	// CountMarkers counts the marker rows of a model.
	CountMarkers(ctx context.Context, model string) (int, error)
	// MarkedFiles lists the files with a marker of model, in order of ID
	// after the given one, at most limit of them.
	MarkedFiles(ctx context.Context, model string, after c.FileID, limit int) ([]c.FileID, error)
	DeleteEvidenceOf(ctx context.Context, files []c.FileID, producer, model string) error
	PutEvidenceIfSame(ctx context.Context, e []c.Evidence, read []c.FileVersion) ([]c.FileID, error)
	// Files returns the rows of those of the files library.db has.
	Files(ctx context.Context, ids []c.FileID) ([]c.File, error)
	StaleVectors(ctx context.Context, limit int) ([]c.FileID, error)
}

// VectorRepair runs the repair once, in the background. The zero value is
// not usable; call NewVectorRepair.
type VectorRepair struct {
	job.Loop // runs once, at the start: a kick does nothing

	marks EmbeddingMarkers
	store c.VectorStore
	held  func() bool
	// Takes says the store is where the model's vectors go: vectors.db
	// takes the image models', textvectors.db the text model's, each
	// leaving the other's markers alone. nil takes every model.
	Takes func(ctx context.Context, model string) bool
}

// NewVectorRepair repairs store against marks. held says whether
// background work is held; the repair waits while it is. nil holds never.
func NewVectorRepair(marks EmbeddingMarkers, store c.VectorStore, held func() bool) *VectorRepair {
	r := &VectorRepair{marks: marks, store: store, held: held}
	r.Loop = job.NewLoop(job.KindVectorFix, r.loop)
	return r
}

// ForTexts names the repair textvectors.db's, of the two the app runs.
func (r *VectorRepair) ForTexts() *VectorRepair {
	r.Loop = job.NewLoop(job.KindTextFix, r.loop)
	return r
}

// loop is the repair, once.
func (r *VectorRepair) loop(ctx context.Context) {
	if err := r.Run(ctx); err != nil && ctx.Err() == nil {
		logger.Error("the repair of vectors.db", "err", err)
	}
}

// Run repairs every model that has markers or vectors.
func (r *VectorRepair) Run(ctx context.Context) error {
	models, err := r.models(ctx)
	if err != nil {
		return err
	}
	for _, model := range models {
		if err := r.repair(ctx, model); err != nil {
			return err
		}
	}
	return nil
}

// models are the models of either side, each once.
func (r *VectorRepair) models(ctx context.Context) ([]string, error) {
	marked, err := r.marks.MarkerModels(ctx)
	if err != nil {
		return nil, err
	}
	stored, err := r.store.Models(ctx)
	if err != nil {
		return nil, err
	}
	all := slices.Concat(marked, stored)
	slices.Sort(all)
	all = slices.Compact(all)
	if r.Takes != nil {
		all = slices.DeleteFunc(all, func(m string) bool { return !r.Takes(ctx, m) })
	}
	return all, nil
}

// repair compares one model's markers with its vectors, and walks both
// when their counts differ.
func (r *VectorRepair) repair(ctx context.Context, model string) error {
	marked, err := r.marks.CountMarkers(ctx, model)
	if err != nil {
		return err
	}
	stored, err := r.stored(ctx, model)
	if err != nil || marked == stored {
		return err
	}
	logger.Info("repair comparing markers and vectors", "model", model, "markers", marked, "vectors", stored)
	w := r.walker(model)
	if err := w.walk(ctx); err != nil {
		return err
	}
	logger.Info("repair done", "model", model, "unmarked", w.unmarked, "marked", w.marked)
	return nil
}

// stored is what vectors.db holds of a model that a marker stands for:
// its vectors, and for a detector the pictures it has looked at.
func (r *VectorRepair) stored(ctx context.Context, model string) (int, error) {
	n, err := r.store.CountVectors(ctx, model)
	if err != nil {
		return 0, err
	}
	looks, err := r.store.CountFaces(ctx, model)
	return n + looks.Files, err
}

// walker walks the files of one model's markers and vectors side by side.
type walker struct {
	r                *VectorRepair
	model            string
	marks, vecs      idCursor
	unmarked, marked int
	toMark           []c.FileID // vectors without a marker, written a page at a time
	toUnmark         []c.FileID // markers without a vector, deleted a page at a time
}

func (r *VectorRepair) walker(model string) *walker {
	turned := func(page func(context.Context, string, c.FileID, int) ([]c.FileID, error)) idCursor {
		return idCursor{page: func(ctx context.Context, after c.FileID) ([]c.FileID, error) {
			if err := job.WaitWhile(ctx, r.held); err != nil {
				return nil, err
			}
			return page(ctx, model, after, repairPage)
		}}
	}
	return &walker{r: r, model: model, marks: turned(r.marks.MarkedFiles), vecs: turned(r.store.FilesOf)}
}

// walk goes through both lists in order of file ID.
func (w *walker) walk(ctx context.Context) error {
	for {
		m, hasM, err := w.marks.peek(ctx)
		if err != nil {
			return err
		}
		v, hasV, err := w.vecs.peek(ctx)
		if err != nil {
			return err
		}
		if !hasM && !hasV {
			if err := w.unmark(ctx); err != nil {
				return err
			}
			return w.flush(ctx)
		}
		if err := w.step(ctx, m, hasM, v, hasV); err != nil {
			return err
		}
	}
}

// step settles the lower of the two files at the head of the lists.
func (w *walker) step(ctx context.Context, m c.FileID, hasM bool, v c.FileID, hasV bool) error {
	switch {
	case hasM && hasV && m == v:
		w.marks.pop()
		w.vecs.pop()
	case hasM && (!hasV || m < v):
		w.marks.pop()
		w.toUnmark = append(w.toUnmark, m)
		if len(w.toUnmark) >= repairPage {
			return w.unmark(ctx)
		}
	default:
		w.vecs.pop()
		w.toMark = append(w.toMark, v)
		if len(w.toMark) >= repairPage {
			return w.flush(ctx)
		}
	}
	return nil
}

// unmark deletes the markers without a vector gathered so far, in one
// transaction: one a file took 150,000 of them after vectors.db was lost.
func (w *walker) unmark(ctx context.Context) error {
	if len(w.toUnmark) == 0 {
		return nil
	}
	w.unmarked += len(w.toUnmark)
	defer func() { w.toUnmark = w.toUnmark[:0] }()
	for _, producer := range c.MarkerProducers { // a model is of one of them; the others have no row of it
		if err := w.r.marks.DeleteEvidenceOf(ctx, w.toUnmark, producer, w.model); err != nil {
			return err
		}
	}
	return nil
}

// flush writes the markers of the vectors gathered so far, one per view,
// for the files library.db has; the vectors of the others go. The files'
// rows are read first, then which are stale, then the vectors: a file that
// changes after the first is refused by the write, one that changed before
// is stale or has had its vector deleted.
func (w *walker) flush(ctx context.Context) error {
	if len(w.toMark) == 0 {
		return nil
	}
	known, err := w.dropGone(ctx)
	if err != nil {
		return err
	}
	stale, err := w.r.marks.StaleVectors(ctx, -1)
	if err != nil {
		return err
	}
	old := conv.Set(stale)
	known = slices.DeleteFunc(known, func(f c.File) bool { return old[f.ID] })
	files := conv.Map(known, func(f c.File) c.FileID { return f.ID })
	views, err := w.r.store.GetVectors(ctx, w.model, files)
	if err != nil {
		return err
	}
	looks, err := w.r.store.FacesSeen(ctx, w.model, files)
	if err != nil {
		return err
	}
	at := time.Now()
	var rows []c.Evidence
	for _, file := range files {
		for _, v := range views[file] {
			rows = append(rows, VectorMarker(file, v.View, w.model, at))
		}
		if n, ok := looks[file]; ok {
			rows = append(rows, LookMarker(file, w.model, n, at))
		}
	}
	w.marked += len(rows)
	w.toMark = w.toMark[:0]
	_, err = w.r.marks.PutEvidenceIfSame(ctx, rows, conv.Map(known, c.VersionOf))
	return err
}

// dropGone deletes the vectors of the files of toMark library.db does not
// have, and gives the files it has.
func (w *walker) dropGone(ctx context.Context) ([]c.File, error) {
	existing, err := w.r.marks.Files(ctx, w.toMark)
	if err != nil {
		return nil, err
	}
	have := make(map[c.FileID]bool, len(existing))
	for _, f := range existing {
		have[f.ID] = true
	}
	gone := slices.DeleteFunc(slices.Clone(w.toMark), func(id c.FileID) bool { return have[id] })
	if len(gone) > 0 {
		logger.Info("repair deleted vectors of files the library does not have", "model", w.model, "n", len(gone))
		if err := w.r.store.DeleteFileVectors(ctx, gone); err != nil {
			return nil, err
		}
	}
	return existing, nil
}

// markerPayload is what a marker row holds: nothing, the vector is in
// vectors.db.
var markerPayload = json.RawMessage(`{}`)

// EmbeddingMarker is the marker row of one embedded view.
func EmbeddingMarker(file c.FileID, view c.ViewRef, model string, at time.Time) c.Evidence {
	return c.Evidence{
		File: file, View: view, Producer: c.ProducerEmbedder, Model: model,
		Kind: c.EvidenceEmbedding, Payload: markerPayload, CreatedAt: at,
	}
}

// VectorMarker is the marker row of a stored vector: an embedder's of a
// picture's view, a recogniser's of a face.
func VectorMarker(file c.FileID, view c.ViewRef, model string, at time.Time) c.Evidence {
	row := EmbeddingMarker(file, view, model, at)
	if view.Kind == c.ViewFace {
		row.Producer = c.ProducerFaceRecogniser
	}
	return row
}

// idCursor reads a list of file IDs in order, a page at a time.
type idCursor struct {
	page  func(ctx context.Context, after c.FileID) ([]c.FileID, error)
	buf   []c.FileID
	after c.FileID
	ended bool
}

// peek returns the next ID without taking it; ok is false at the end.
func (u *idCursor) peek(ctx context.Context) (id c.FileID, ok bool, err error) {
	if len(u.buf) == 0 && !u.ended {
		u.buf, err = u.page(ctx, u.after)
		if err != nil {
			return 0, false, err
		}
		u.ended = len(u.buf) < repairPage
		if len(u.buf) > 0 {
			u.after = u.buf[len(u.buf)-1]
		}
	}
	if len(u.buf) == 0 {
		return 0, false, nil
	}
	return u.buf[0], true, nil
}

// pop takes the ID peek returned.
func (u *idCursor) pop() { u.buf = u.buf[1:] }

// TextModel says the model is a text model, its vectors in
// textvectors.db: its installed row is in the role embedder:text. A model
// no longer installed is not one.
func TextModel(lib c.ModelStore) func(ctx context.Context, model string) bool {
	return func(ctx context.Context, model string) bool {
		m, err := lib.Model(ctx, model)
		return err == nil && m.Role == c.RoleEmbedderText
	}
}

// LookMarker is the marker row of a picture a detector looked at, with
// the count of the faces it found (ADR 0065 §5).
func LookMarker(file c.FileID, model string, faces int, at time.Time) c.Evidence {
	payload, _ := json.Marshal(struct {
		Faces int `json:"faces"`
	}{faces}) // the describe's facesMark
	return c.Evidence{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerFaceDetector, Model: model,
		Kind: c.EvidenceEmbedding, Payload: payload, CreatedAt: at,
	}
}
