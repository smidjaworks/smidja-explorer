package app

import (
	"context"
	"path/filepath"
	"time"

	"reflib/internal/models"
	"reflib/internal/tokenize"
	"reflib/internal/worker"

	c "reflib/internal/contracts"
)

// The worker's model methods, for the worker runners (ADR 0047 §13, §15):
// the host hands them to the supervisor of the worker running now.

var _ models.Worker = (*WorkerHost)(nil)

// supervisor is the supervisor now, or nil before Start.
func (h *WorkerHost) supervisor() *worker.Supervisor {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.super
}

// LoadModel loads a model into the worker (a no-op when it is loaded with
// the same params), the runtime first.
func (h *WorkerHost) LoadModel(ctx context.Context, p c.LoadModelParams) error {
	super := h.supervisor()
	if super == nil {
		return worker.ErrStopped
	}
	return super.LoadModel(ctx, p)
}

// Embed asks the worker for one input's embedding.
func (h *WorkerHost) Embed(ctx context.Context, p c.EmbedParams) (c.EmbedReply, error) {
	super := h.supervisor()
	if super == nil {
		return c.EmbedReply{}, worker.ErrStopped
	}
	return super.Embed(ctx, p)
}

// Tag asks the worker for one input's tags.
func (h *WorkerHost) Tag(ctx context.Context, p c.TagParams) (c.TagReply, error) {
	super := h.supervisor()
	if super == nil {
		return c.TagReply{}, worker.ErrStopped
	}
	return super.Tag(ctx, p)
}

// Detect asks the worker for one picture's faces, as a detector's outputs.
func (h *WorkerHost) Detect(ctx context.Context, p c.DetectParams) (c.DetectReply, error) {
	super := h.supervisor()
	if super == nil {
		return c.DetectReply{}, worker.ErrStopped
	}
	return super.Detect(ctx, p)
}

// freeCardWithin is how long freeing the card waits for the batch in
// flight to end.
const freeCardWithin = time.Minute

// FreeCard frees the graphics card at once (ADR 0047 §12): once the batch
// in flight has ended, the worker starts again without the runtime, which
// ends its CUDA context. The governor calls it when heavy work becomes
// held. ctx ending while it waits leaves the worker and its models as they
// are.
func (h *WorkerHost) FreeCard(ctx context.Context) {
	super := h.supervisor()
	if super == nil || super.State().Runtime != worker.RuntimeLoaded {
		return // no CUDA context to end
	}
	within, cancel := context.WithTimeout(ctx, freeCardWithin)
	defer cancel()
	if err := super.RestartWithoutRuntime(within); err != nil && ctx.Err() == nil {
		workerLog.Error("freeing the graphics card", "err", err)
	}
}

// tokenizerFile is the tokenizer an embedder of text keeps in its folder
// (ADR 0047 §2), and tokenizerLength the tokens it makes.
const (
	tokenizerFile   = "tokenizer.model"
	tokenizerLength = 64
)

// WorkerRunners run the models of the registry in the worker: one tagger,
// one embedder, one face detector and one face recogniser type for every
// entry. An embedder whose folder holds a tokenizer embeds text too.
func WorkerRunners(w models.Worker) models.Runners {
	return models.Runners{
		Tagger: func(e models.Entry) c.Tagger { return models.NewWorkerTagger(e, w) },
		Embedder: func(e models.Entry) c.Embedder {
			return models.NewWorkerEmbedder(e, w, openTokenizer(e))
		},
		FaceDetector:   func(e models.Entry) c.FaceDetector { return models.NewWorkerFaceDetector(e, w) },
		FaceRecogniser: func(e models.Entry) c.FaceRecogniser { return models.NewWorkerFaceRecogniser(e, w) },
	}
}

// openTokenizer is the tokenizer in the entry's folder, nil when it has
// none or it cannot be read.
func openTokenizer(e models.Entry) *tokenize.Tokenizer {
	if e.Load.Dir == "" {
		return nil
	}
	path := filepath.Join(e.Load.Dir, tokenizerFile)
	if !models.FileExists(path) {
		return nil
	}
	tok, err := tokenize.Open(path, tokenizerLength)
	if err != nil {
		workerLog.Error("the tokenizer of a model", "model", e.Info.ID, "err", err)
		return nil
	}
	return tok
}
