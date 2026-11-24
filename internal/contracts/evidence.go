package contracts

import (
	"context"
	"encoding/json"
	"time"
)

// Evidence and producers (ADR 0008, 0012, 0016)

// Producer IDs for everything that can say something about a file.
const (
	ProducerManual     = "manual"
	ProducerMetadata   = "embedded_metadata"
	ProducerSidecar    = "sidecar"     // tag .txt, .json or .yaml files next to the file
	ProducerFilename   = "filename"    // site-specific name patterns
	ProducerOrigin     = "origin"      // Zone.Identifier
	ProducerSourcePost = "source_post" // gallery-dl capture or enrichment
	ProducerEmbedder   = "embedder"
	ProducerTagger     = "tagger"
	ProducerCaptioner  = "captioner"
	ProducerClassifier = "classifier" // zero-shot categories, example-based characters
	ProducerResolver   = "resolver"   // leftover resolver
)

// ContentProducers are the producers whose evidence is read from the
// file's bytes: the embedded metadata and every model that looks at the
// image. When the bytes change their evidence is stale and is dropped
// (ADR 0012, amended 2026-11-24). Evidence from beside the file stays: the
// owner's, sidecar files, the name, the recorded origin, a source post.
var ContentProducers = []string{
	ProducerMetadata, ProducerEmbedder, ProducerTagger, ProducerCaptioner, ProducerClassifier,
}

// Locality says whether a producer keeps content on this machine.
type Locality string

const (
	Local  Locality = "local"
	Remote Locality = "remote"
)

// EvidenceKind says how to read Evidence.Payload.
type EvidenceKind string

const (
	EvidenceRawTags   EvidenceKind = "raw_tags"  // []RawTag
	EvidenceCaption   EvidenceKind = "caption"   // Caption; the only stored copy of the text
	EvidenceEmbedding EvidenceKind = "embedding" // marker row; the vector is in the vector table
	EvidenceMetadata  EvidenceKind = "metadata"  // map[string]string
)

// RawTag is a tag exactly as a producer emitted it, before normalisation.
type RawTag struct {
	Text      string  `json:"text"`
	Namespace string  `json:"ns,omitempty"` // producer's own type hint: "character", "artist", "hashtag", ...
	Score     float32 `json:"score"`        // 0..1; 1 when the producer gives no score
}

// Caption is free text about a view, optionally with structured fields the
// prompt asked for.
type Caption struct {
	Text   string            `json:"text"`
	Fields map[string]string `json:"fields,omitempty"`
}

// Evidence is one raw statement about a file, kept so that tags can be
// re-derived at any time without re-running models or re-fetching posts.
//
// A row is identified by (File, View, Producer, Model, Kind, Source). Writing
// the same identity again replaces the row. Source is 0 except for evidence
// that belongs to one particular post, so a file found in two posts keeps both.
type Evidence struct {
	ID        EvidenceID
	File      FileID
	View      ViewRef
	Producer  string // one of the Producer constants
	Model     string // model ID and version for model producers; empty otherwise
	Kind      EvidenceKind
	Source    SourceID
	Payload   json.RawMessage
	CreatedAt time.Time
}

// Description is what a describer returns for one view. Any field may be empty.
type Description struct {
	Tags      []RawTag
	Caption   *Caption
	Embedding []float32
}

// DescriberInfo identifies a describer and what it needs.
type DescriberInfo struct {
	Producer string // ProducerEmbedder, ProducerTagger or ProducerCaptioner
	Model    string
	Input    ViewKind
	Locality Locality
}

// Describer looks at one view and says something about it. Describers are per
// kind of content (image or text), not per file type.
type Describer interface {
	Info() DescriberInfo
	Describe(ctx context.Context, v View) (Description, error)
}

// ViewResult is one describer's output for one view.
type ViewResult struct {
	Ref  ViewRef
	Desc Description
}

// Aggregator combines per-view results into one whole-file description, for
// files with more than one view (video frames, document pages): tags by vote,
// embeddings by average. The per-view results are stored as well.
type Aggregator interface {
	Aggregate(file FileID, perView []ViewResult) (Description, error)
}
