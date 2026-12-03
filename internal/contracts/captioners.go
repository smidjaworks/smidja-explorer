package contracts

import "context"

// Captioners (ADR 0008, 0059 §1)

// The codes of a model server's answer that fail one input alone (ADR
// 0059 §2, board 85), kept on the input's job as its reason. A server
// that cannot be reached or is not ready fails the whole batch instead.
const (
	ErrCut        = "cut"        // the answer was cut at the token limit
	ErrUnreadable = "unreadable" // the answer could not be read: not JSON, not the schema's object, empty
	ErrRefused    = "refused"    // the server refused the request for this input
)

// CaptionResult is a captioner's answer for one input, in the order given.
// Its Caption (evidence.go) is the description, English, two to four
// sentences, and the other fields the entry's output schema asks for, by
// name ("subject", "setting", "style", "text", "people"), each as the
// model gave it: a string as it is, a number or a list as its JSON; no
// fields for an entry without a schema (ADR 0059 §2).
type CaptionResult struct {
	File    FileID
	Ref     ViewRef
	Caption Caption
	Err     error // this input only: a missing or corrupt file; the others stand
}

// Captioner describes image views: the UI's "Description model".
type Captioner interface {
	Info() ModelInfo
	// Describe answers a batch, one result per input in order. Its error is
	// for the whole batch (no server, ctx cancelled); one bad input sets
	// only its own Err.
	Describe(ctx context.Context, in []Input) ([]CaptionResult, error)
}
