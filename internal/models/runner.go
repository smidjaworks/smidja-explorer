// Package models holds the taggers and embedders of phase 4 (ADR 0047 §15):
// the worker runners, which answer contracts.Tagger and contracts.Embedder
// through the worker, one type for every model the worker runs, each
// parameterised by its catalogue entry; the catalogue, the models folder's
// layout and the registry, the scheduler's view of the roles. The model
// servers are serve, the downloader fetch, and the model manager is the
// feature internal/app/feature/modelmanager (ADR 0071).
//
// The face runners WorkerFaceDetector and WorkerFaceRecogniser, the entry's
// faces part, their roles apart in the registry (FaceDetector,
// FaceRecogniser, FaceRoles) and the known answers on a public-domain
// portrait the model manager checks them with are faces.go and
// knownanswer.go (ADR 0065 §2). The catalogue's licence texts are
// licences.go, the folder's layout and names layout.go, the registry's
// reader ReadInstalled, the state details' codes details.go; CatalogueURL;
// the entry's server part. The root makes no request and starts no program
// (depguard models-root). modeltest also holds the fake llama-server.
package models

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"reflib/internal/applog"
	c "reflib/internal/contracts"
	"reflib/internal/worker"
)

// logger is the log of this package (ADR 0075).
var logger = applog.For("models")

// Entry is what a runner needs of a model's catalogue entry, as installed:
// its info, and the load_model params handed to the worker (with dir set to
// the model's folder).
type Entry struct {
	Info  c.ModelInfo
	Load  c.LoadModelParams
	Faces FaceSpec // a face detector's or recogniser's part (ADR 0065 §2)
}

// Worker is the part of the supervised worker a runner calls:
// *worker.Supervisor, which loads the runtime first, replays the models
// after a restart and counts its exits per model.
type Worker interface {
	LoadModel(ctx context.Context, p c.LoadModelParams) error
	Embed(ctx context.Context, p c.EmbedParams) (c.EmbedReply, error)
	Tag(ctx context.Context, p c.TagParams) (c.TagReply, error)
	Detect(ctx context.Context, p c.DetectParams) (c.DetectReply, error)
}

var _ Worker = (*worker.Supervisor)(nil)

// InputError is the error of one input the runner refuses itself, coded as
// the worker would.
func InputError(in c.Input, format string, args ...any) error {
	return &c.WorkerError{Code: c.ErrUnsupported, Message: fmt.Sprintf("view %s: ", in.View.Ref.Kind) + fmt.Sprintf(format, args...)}
}

// OwnError reports whether err belongs to one input alone: the file is
// missing, corrupt or of a kind the model cannot read, or the worker failed
// on it. Anything else (no runtime, a model not ready or disabled, the card
// out of memory, a cancelled context) is the whole batch's.
func OwnError(err error) bool {
	var werr *c.WorkerError
	if !errors.As(err, &werr) {
		return false
	}
	switch werr.Code {
	case c.ErrNotFound, c.ErrDecodeFailed, c.ErrUnsupported, c.ErrNoPreview, c.ErrBadRequest, c.ErrInternal,
		c.ErrCut, c.ErrUnreadable, c.ErrRefused:
		return true
	}
	return false
}

// runBatch answers a batch through the worker: the model loaded (a no-op
// when it is), then one request per input, all at once, so the worker can
// fill its GPU batches. When the worker went away with some of them in
// flight, those are sent again one at a time, so the file that stops it is
// found and fails alone, and the supervisor counts each exit against the
// model (ADR 0047 §13).
func runBatch[I, R any](ctx context.Context, w Worker, load c.LoadModelParams, in []I,
	one func(context.Context, I) (R, error),
) ([]R, []error, error) {
	if ok, err := ReadyBatch(ctx, in, func(ctx context.Context) error { return w.LoadModel(ctx, load) }); !ok {
		return nil, nil, err
	}
	out, errs := make([]R, len(in)), make([]error, len(in))
	var wg sync.WaitGroup
	for i := range in {
		wg.Go(func() { out[i], errs[i] = one(ctx, in[i]) })
	}
	wg.Wait()
	if err := rerunStopped(ctx, w, load, in, out, errs, one); err != nil {
		return nil, nil, err
	}
	for _, err := range errs {
		if err != nil && !OwnError(err) && !errors.Is(err, worker.ErrStopped) {
			return nil, nil, err
		}
	}
	return out, errs, nil
}

// ReadyBatch is the start of every runner's batch: nothing once ctx has
// ended or for no input, else the model made ready (loaded in the worker,
// or its server started). ok says there is a batch to run; err why not.
func ReadyBatch[I any](ctx context.Context, in []I, ready func(context.Context) error) (ok bool, err error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if len(in) == 0 {
		return false, nil
	}
	if err := ready(ctx); err != nil {
		return false, err
	}
	return true, nil
}

// rerunStopped sends again, one at a time, the inputs whose worker went
// away; in a batch of one, the input was sent alone already.
func rerunStopped[I, R any](ctx context.Context, w Worker, load c.LoadModelParams, in []I,
	out []R, errs []error, one func(context.Context, I) (R, error),
) error {
	var stopped []int
	for i, err := range errs {
		if errors.Is(err, worker.ErrStopped) {
			stopped = append(stopped, i)
		}
	}
	if len(stopped) == 0 || len(in) == 1 {
		return nil
	}
	for _, i := range stopped {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := w.LoadModel(ctx, load); err != nil {
			return err
		}
		out[i], errs[i] = one(ctx, in[i])
	}
	return nil
}

// AnswerError is an input's error for an answer that cannot be read.
func AnswerError(format string, args ...any) error {
	return &c.WorkerError{Code: c.ErrUnreadable, Message: fmt.Sprintf(format, args...)}
}

// VectorError is an input's error for a vector of got numbers where the
// entry says want: an answer that does not read, whichever runner had it.
func VectorError(got, want int) error {
	return AnswerError("an embedding of %d numbers, the entry says %d", got, want)
}

// Results are a batch's answers as results, one per input in order.
func Results[I, V, R any](in []I, vals []V, errs []error, of func(I, V, error) R) []R {
	out := make([]R, len(in))
	for i, input := range in {
		out[i] = of(input, vals[i], errs[i])
	}
	return out
}

// Imager makes the image a captioner is sent: the file shrunk to the
// entry's long edge as a JPEG. *worker.Supervisor's thumbnail does it, so
// the worker reads the owner's file, as it does for every model.
type Imager interface {
	Thumbnail(ctx context.Context, p c.ThumbnailParams) (c.ThumbnailResult, error)
}

var _ Imager = (*worker.Supervisor)(nil)
