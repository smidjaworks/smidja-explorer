package models

import (
	"context"
	"fmt"

	c "reflib/internal/contracts"
	"reflib/internal/tokenize"
	"reflib/internal/vectors"
)

// WorkerTagger is a tagger the worker runs: PixAI, WD or JoyTag, which
// differ only in their entries. The floors per namespace are the entry's
// vocabulary's.
type WorkerTagger struct {
	entry Entry
	w     Worker
}

var _ c.Tagger = (*WorkerTagger)(nil)

// NewWorkerTagger is the tagger of an entry, answered by w.
func NewWorkerTagger(e Entry, w Worker) *WorkerTagger {
	return &WorkerTagger{entry: e, w: w}
}

func (t *WorkerTagger) Info() c.ModelInfo { return t.entry.Info }

// Tag answers a batch with one tag request per input, all at once.
func (t *WorkerTagger) Tag(ctx context.Context, in []c.Input) ([]c.TagResult, error) {
	tags, errs, err := runBatch(ctx, t.w, t.entry.Load, in, t.one)
	if err != nil {
		return nil, err
	}
	return results(in, tags, errs, tagResult), nil
}

func tagResult(in c.Input, tags []c.RawTag, err error) c.TagResult {
	return c.TagResult{File: in.File, Ref: in.View.Ref, Tags: tags, Err: err}
}

func (t *WorkerTagger) one(ctx context.Context, in c.Input) ([]c.RawTag, error) {
	if in.View.Ref.Kind != c.ViewImage || !t.entry.Info.Reads(c.ViewImage) {
		return nil, inputError(in, "%s reads images only", t.entry.Info.ID)
	}
	vocab := t.entry.Info.Vocabulary
	r, err := t.w.Tag(ctx, c.TagParams{
		Model:      t.entry.Load.Model,
		Input:      c.InputParams{Kind: c.InputImage, Path: in.View.ImagePath},
		Threshold:  vocab.Floor,
		Thresholds: vocab.Thresholds,
	})
	return r.Tags, err
}

// WorkerEmbedder is an embedder the worker runs: SigLIP 2, for images and,
// with a tokenizer, for text, which it tokenizes in Go (ADR 0047 §2).
// Vectors come back at half precision, as vectors.db keeps them.
type WorkerEmbedder struct {
	entry Entry
	w     Worker
	tok   *tokenize.Tokenizer
}

var _ c.Embedder = (*WorkerEmbedder)(nil)

// NewWorkerEmbedder is the embedder of an entry, answered by w. tok turns
// its text inputs into tokens; nil for an entry of images only.
func NewWorkerEmbedder(e Entry, w Worker, tok *tokenize.Tokenizer) *WorkerEmbedder {
	return &WorkerEmbedder{entry: e, w: w, tok: tok}
}

func (e *WorkerEmbedder) Info() c.ModelInfo { return e.entry.Info }

// TextFits reports whether the model reads the whole of a text: false when
// its tokenizer cuts it (ADR 0059 §3). An embedder without a tokenizer
// reads no text, and says true.
func (e *WorkerEmbedder) TextFits(text string) bool { return e.tok == nil || e.tok.Fits(text) }

// Embed answers a batch with one embed request per input, all at once.
func (e *WorkerEmbedder) Embed(ctx context.Context, in []c.Input) ([]c.EmbedResult, error) {
	vecs, errs, err := runBatch(ctx, e.w, e.entry.Load, in, e.one)
	if err != nil {
		return nil, err
	}
	return results(in, vecs, errs, embedResult), nil
}

func embedResult(in c.Input, vec []float32, err error) c.EmbedResult {
	return c.EmbedResult{File: in.File, Ref: in.View.Ref, Vector: vec, Err: err}
}

func (e *WorkerEmbedder) one(ctx context.Context, in c.Input) ([]float32, error) {
	wire, err := e.wireInput(in)
	if err != nil {
		return nil, err
	}
	r, err := e.w.Embed(ctx, c.EmbedParams{Model: e.entry.Load.Model, Input: wire, Encoding: c.EncodingF16})
	if err != nil {
		return nil, err
	}
	vec, err := vectors.Decode(r.VectorF16)
	if err == nil && len(vec) != e.entry.Info.Dim {
		err = fmt.Errorf("%d numbers, the entry says %d", len(vec), e.entry.Info.Dim)
	}
	if err != nil {
		return nil, &c.WorkerError{Code: c.ErrInternal, Message: "embed: " + err.Error()}
	}
	return vec, nil
}

// wireInput is a view as the worker takes it: an image's path, or a
// text's tokens.
func (e *WorkerEmbedder) wireInput(in c.Input) (c.InputParams, error) {
	kind := in.View.Ref.Kind
	switch {
	case !e.entry.Info.Reads(kind):
		return c.InputParams{}, inputError(in, "%s does not read it", e.entry.Info.ID)
	case kind == c.ViewImage:
		return c.InputParams{Kind: c.InputImage, Path: in.View.ImagePath}, nil
	case kind == c.ViewText && e.tok != nil:
		return c.InputParams{Kind: c.InputTokens, IDs: e.tok.Encode(in.View.Text)}, nil
	}
	return c.InputParams{}, inputError(in, "%s has no way to read it", e.entry.Info.ID)
}
