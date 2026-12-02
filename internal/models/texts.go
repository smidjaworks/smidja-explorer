package models

import (
	"context"
	"errors"
	"fmt"

	c "reflib/internal/contracts"
)

// ErrNoAnswer is an embedder that answered a batch of texts with fewer or
// more vectors than texts.
var ErrNoAnswer = errors.New("embed: no answer for every text")

// TextFailed is a text the embedder answered with an error, and which.
type TextFailed struct {
	At  int
	Err error
}

func (e *TextFailed) Error() string { return fmt.Sprintf("embed text %d: %v", e.At, e.Err) }
func (e *TextFailed) Unwrap() error { return e.Err }

// EmbedTexts are the texts' vectors, in order, embedded in one call, as
// the embedder gives them. A text the embedder fails is a *TextFailed.
func EmbedTexts(ctx context.Context, e c.Embedder, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	in := make([]c.Input, len(texts))
	for i, text := range texts {
		in[i] = c.Input{View: c.View{Ref: c.ViewRef{Kind: c.ViewText}, Text: text}}
	}
	res, err := e.Embed(ctx, in)
	switch {
	case err != nil:
		return nil, err
	case len(res) != len(texts):
		return nil, ErrNoAnswer
	}
	out := make([][]float32, len(res))
	for i, r := range res {
		if r.Err != nil {
			return nil, &TextFailed{At: i, Err: r.Err}
		}
		out[i] = r.Vector
	}
	return out, nil
}
