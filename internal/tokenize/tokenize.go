// Package tokenize turns text into the token IDs of a SentencePiece text
// model: SigLIP 2's Gemma tokenizer (ADR 0047 §2). The text is taken as
// written: no lower-casing, no BOS, EOS appended, then padded or cut to the
// model's length with EOS kept last. Control strings typed as text (`<eos>`,
// `<pad>`) are spelled out as characters, never read as the tokens.
//
// The tokenizer file is the model's own `tokenizer.model`, read from the
// model's folder at run time; it is not embedded.
package tokenize

import (
	"errors"
	"fmt"

	"github.com/eliben/go-sentencepiece"
)

// Tokenizer turns text into a text model's token IDs. It only reads after
// Open, so one Tokenizer may be shared between goroutines.
type Tokenizer struct {
	proc   *sentencepiece.Processor
	length int
	eos    int32
	pad    int32
}

// Open reads the SentencePiece model at path for a text model that takes
// length IDs. The model must name an EOS and a pad piece.
func Open(path string, length int) (*Tokenizer, error) {
	if length < 1 {
		return nil, fmt.Errorf("tokenize: length %d is less than 1", length)
	}
	proc, err := sentencepiece.NewProcessorFromPath(path)
	if err != nil {
		return nil, fmt.Errorf("tokenize: %w", err)
	}
	info := proc.ModelInfo()
	if info.EndOfSentenceID < 0 || info.PadID < 0 {
		return nil, errors.New("tokenize: the model has no EOS or no pad piece")
	}
	return &Tokenizer{
		proc:   proc,
		length: length,
		eos:    int32(info.EndOfSentenceID),
		pad:    int32(info.PadID),
	}, nil
}

// Length is the number of IDs Encode returns.
func (t *Tokenizer) Length() int { return t.length }

// Fits reports whether the whole of text is read: its pieces and EOS
// within Length. Encode cuts a text that does not fit.
func (t *Tokenizer) Fits(text string) bool { return len(t.proc.Encode(text)) <= t.length-1 }

// Encode returns exactly Length IDs for text: its pieces, cut to leave room
// for EOS, then EOS, then the pad ID to the end.
func (t *Tokenizer) Encode(text string) []int32 {
	pieces := t.proc.Encode(text)
	if len(pieces) > t.length-1 {
		pieces = pieces[:t.length-1]
	}
	ids := make([]int32, t.length)
	for i, p := range pieces {
		ids[i] = int32(p.ID)
	}
	ids[len(pieces)] = t.eos
	for i := len(pieces) + 1; i < t.length; i++ {
		ids[i] = t.pad
	}
	return ids
}
