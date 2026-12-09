package contracts

import "context"

// Taggers, embedders and captioners (ADR 0047 §15, 0059 §1)
//
// A model that looks at a file's views is a Tagger, an Embedder or a
// Captioner, described
// by its catalogue entry. One type per place a model runs (the worker, a
// model server, Go) implements them; nothing here names a model or a file
// kind.

// ModelInfo is what a model's catalogue entry says, as installed.
type ModelInfo struct {
	ID         string      // catalogue ID with its version, "pixai-tagger-v0.9": the evidence's model
	Name       string      // shown in the manager and in review's "Found from"
	Producer   string      // ProducerTagger or ProducerEmbedder: the evidence's producer
	FileKinds  []MediaKind // the file kinds it reads
	Inputs     []ViewKind  // the views it reads: image; text too for an embedder
	Vocabulary Vocabulary  // taggers only
	Dim        int         // embedders only: the vector's length
	Trust      float64     // the merge's trust for its evidence, 0 to 1 (ADR 0045)
	Licence    Licence
	// PromptVersion is a captioner's prompt's version: with ID, the key of
	// its evidence, so a new prompt is new evidence beside the old (ADR
	// 0059 §2).
	PromptVersion int
	// Steps names a face model's steps (ADR 0074 §4): a detector's views
	// and filters, a recogniser's embed views and centres. What the model
	// made with other steps is made again.
	Steps string
}

// Accepts reports whether the model reads files of this kind.
func (m ModelInfo) Accepts(k MediaKind) bool {
	for _, have := range m.FileKinds {
		if have == k {
			return true
		}
	}
	return false
}

// Reads reports whether the model reads views of this kind.
func (m ModelInfo) Reads(k ViewKind) bool {
	for _, have := range m.Inputs {
		if have == k {
			return true
		}
	}
	return false
}

// Vocabulary is how a tagger's raw names map onto the library's tags.
type Vocabulary struct {
	// Labels are the model's names in its output order, from its labels
	// file; a LabelScores payload indexes them.
	Labels []Label
	// Namespaces gives a namespace's tag kind: "character" TagCharacter,
	// "copyright" TagSeries. A namespace not in it matches any kind.
	Namespaces map[string]TagType
	Ignored    []string           // namespaces never stored, such as "rating"
	Thresholds map[string]float32 // per namespace, the floor below which nothing is evidence
	Floor      float32            // the floor of a namespace not in Thresholds
}

// Label is one of a tagger's names: its text and namespace as the labels
// file gives them, and for a character the series its labels file names
// (PixAI's ips column; it has no series namespace of its own).
type Label struct {
	Name   string
	NS     string
	Series []string
}

// Licence is a model's terms, as shown before download and in About.
type Licence struct {
	SPDX    string // "Apache-2.0", or "LicenseRef-..." for one without an ID
	Summary string // the message key of the catalogue's plain line
	CardURL string
	Text    string // the path of the text kept with the model's files
	SHA256  string // of the text: an acceptance holds for this text only
}

// Input is one view of one file, as an extractor made it.
type Input struct {
	File FileID // 0 for text of no file: a tag's description, a category's phrase
	View View   // its Ref.Kind says which payload is set
}

// TagResult is a tagger's answer for one input, in the order given.
type TagResult struct {
	File FileID
	Ref  ViewRef
	Tags []RawTag // name, namespace and score, highest first
	Err  error    // this input only: a missing or corrupt file; the others stand
}

// Tagger gives raw tags for views.
type Tagger interface {
	Info() ModelInfo
	// Tag answers a batch, one result per input in order. Its error is for
	// the whole batch (no runtime, ctx cancelled); one bad input sets only
	// its own Err.
	Tag(ctx context.Context, in []Input) ([]TagResult, error)
}

// EmbedResult is an embedder's answer for one input, L2-normalised.
type EmbedResult struct {
	File   FileID
	Ref    ViewRef
	Vector []float32
	Err    error
}

// Embedder gives vectors for views; a text view lands in the same space as
// the images of the same model. The embedder tokenizes text itself.
type Embedder interface {
	Info() ModelInfo
	Embed(ctx context.Context, in []Input) ([]EmbedResult, error)
	// TextFits reports whether the model reads the whole of a text: false
	// when its token limit cuts it (ADR 0059 §3). An embedder that reads no
	// text says true; so does one that cannot tell by ctx's end.
	TextFits(ctx context.Context, text string) bool
}

// QueryPrefixer is an embedder of text that puts an instruction before a
// sentence searched, never before a passage it stores (ADR 0059 §4).
type QueryPrefixer interface {
	QueryPrefix() string
}
