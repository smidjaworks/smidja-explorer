package contracts

import (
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
	ProducerSourcePost = "source_post" // reserved for a source post; nothing writes it now (ADR 0032)
	ProducerEmbedder   = "embedder"
	ProducerTagger     = "tagger"
	ProducerCaptioner  = "captioner"
	ProducerClassifier = "classifier" // zero-shot categories, example-based characters
	ProducerResolver   = "resolver"   // leftover resolver (ADR 0012 step 3)
	ProducerMatcher    = "matcher"    // the description model's check of described tags (ADR 0036)
	// ProducerCaptionMatch is the tags matched against a file's description
	// (ADR 0036, board 111): by the text model's vectors and by their words.
	ProducerCaptionMatch = "caption_match"
	// ProducerExtension is an extension's source claims, kept as its
	// results (ADR 0072, step 2.3): model "<id>@<version>". It is not one
	// of SourceProducers: a read of the sources keeps its evidence, which
	// the extensions write when a result is kept or dropped.
	ProducerExtension = "extension"
	// The face models' markers (ADR 0065 §5): a picture a detector looked
	// at, with the count of its faces, and one whose faces a recogniser
	// read.
	ProducerFaceDetector   = "face_detector"
	ProducerFaceRecogniser = "face_recogniser"
	// ProducerFaceMatch is the tags a picture's faces name (ADR 0065 §7):
	// the rules fitted on a recogniser's vectors of the example faces. Its
	// rows are tag_scores with the box of the face behind each score.
	ProducerFaceMatch = "face_match"
)

// The models of ProducerCaptionMatch's evidence (board 111): a file's
// tag_scores row of its description's vector against the tags' vectors,
// "vectors:" and the text model's ID, and a row of the tags whose words
// its description has. Each entry carries the DescriptionHash of the
// tag's description it was matched against.
const (
	CaptionMatchVectors = "vectors:"
	CaptionMatchWords   = "words"
	// CaptionMatchTop is how many of a description's best tags by the
	// vectors count; CaptionMatchFloor the least estimate kept.
	CaptionMatchTop   = 5
	CaptionMatchFloor = 0.3
)

// ContentProducers are the producers whose evidence is read from the
// file's bytes: the embedded metadata and every model that looks at the
// image. When the bytes change their evidence is stale and is dropped
// (ADR 0012, amended 2026-11-24). Evidence from beside the file stays: the
// owner's, sidecar files, the name, the recorded origin, a source post.
var ContentProducers = []string{
	ProducerMetadata, ProducerEmbedder, ProducerTagger, ProducerCaptioner, ProducerClassifier, ProducerMatcher,
	ProducerCaptionMatch, ProducerFaceDetector, ProducerFaceRecogniser, ProducerFaceMatch,
}

// DescribedProducers are the content producers that are models looking
// at the image: what DropDescribedByExtension deletes.
var DescribedProducers = []string{
	ProducerEmbedder, ProducerTagger, ProducerCaptioner, ProducerClassifier, ProducerMatcher, ProducerCaptionMatch,
	ProducerFaceDetector, ProducerFaceRecogniser, ProducerFaceMatch,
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
	EvidenceRawTags EvidenceKind = "raw_tags" // []RawTag
	// EvidenceLabelScores is a tagger's answer in short form (ADR 0047 §3):
	// LabelScores, indexes into the labels stored with the model's row.
	EvidenceLabelScores EvidenceKind = "label_scores"
	// EvidenceTagScores is the classifier's answer for a file (ADR 0047
	// §8): TagScores, the library's tags by ID. Its Model is
	// "<rule kind>:<embedding model ID>".
	EvidenceTagScores EvidenceKind = "tag_scores"
	// EvidenceResolved is the leftover resolver's answer for a file
	// (Resolved, merge.go).
	EvidenceResolved  EvidenceKind = "resolved"
	EvidenceCaption   EvidenceKind = "caption"   // Caption; the only stored copy of the text
	EvidenceEmbedding EvidenceKind = "embedding" // marker row; the vector is in the vector table
	EvidenceMetadata  EvidenceKind = "metadata"  // map[string]string
	// EvidenceFaces is a recogniser's row for a picture whose faces it has
	// read, with how many got a vector, none included (ADR 0065 §5): what
	// makes the picture done for it. Each vector has its own marker beside
	// it, as an embedding's has.
	EvidenceFaces EvidenceKind = "faces"
)

// Marker says a row of the kind only records work done in vectors.db: it
// names no tag, and writing it leaves the file's merge as it is (ADR 0047
// §10).
func (k EvidenceKind) Marker() bool { return k == EvidenceEmbedding || k == EvidenceFaces }

// MarkerProducers are the producers whose rows of kind EvidenceEmbedding
// each stand for something in vectors.db, which the repair at start
// compares them with: a picture's vector of a view, a detector's look at
// a picture, a face's vector (ADR 0027, 0065 §5).
var MarkerProducers = []string{ProducerEmbedder, ProducerFaceDetector, ProducerFaceRecogniser}

// RawTag is a tag exactly as a producer emitted it, before normalisation.
type RawTag struct {
	Text      string  `json:"text"`
	Namespace string  `json:"ns,omitempty"` // producer's own type hint: "character", "artist", "hashtag", ...
	Score     float32 `json:"score"`        // 0..1; 1 when the producer gives no score
	// What a read of sources says of the name (ADR 0049 §5), for the merge
	// and Review; all empty on a model's tags.
	Kind       TagType    `json:"kind,omitempty"`       // stated by the source, or guessed by Rule; "" for a bare name
	KindSource KindSource `json:"kindSource,omitempty"` // KindStated or KindGuessed; "" for a bare name
	Rule       KindRule   `json:"rule,omitempty"`       // the rule of a guess
	From       NameFrom   `json:"from,omitempty"`       // where in the source the name was
	Site       string     `json:"site,omitempty"`       // a site ID, for a site's account
	Of         string     `json:"of,omitempty"`         // the name this one is proposed as another name of: an artist's account
	Pair       string     `json:"pair,omitempty"`       // the translated name it came with (a pixiv tag and its translation)
}

// LabelScores is a tagger's evidence for one view: Labels[i] is an index
// into the model's labels, in its output order, and Scores[i] its score in
// thousandths. About 500 bytes for 50 tags, against 2.5 KB as RawTag.
type LabelScores struct {
	Labels []int32  `json:"i"`
	Scores []uint16 `json:"s"`
}

// TagScores is the classifier's evidence for a file: Tags[i] is a tag's
// ID and Scores[i] its probability in thousandths, by tag ID. The
// matcher's has the same form: 1000 for a tag that applies, 0 for one
// that does not, and Descs[i] the DescriptionHash of the description the
// tag was checked against. The match by face's has Boxes[i], the box of
// the face that gave the score: its corner, width and height as fractions
// of the picture (ADR 0065 §7). A trained rule's has Least[i], the lesser
// score of its two ways, which a rule of the owner's may ask of (ADR 0085).
type TagScores struct {
	Tags   []TagID      `json:"t"`
	Scores []uint16     `json:"s"`
	Descs  []uint32     `json:"d,omitempty"`
	Boxes  [][4]float64 `json:"b,omitempty"`
	Least  []uint16     `json:"l,omitempty"`
}

// Caption is free text about a view, optionally with structured fields the
// prompt asked for.
type Caption struct {
	Text   string            `json:"text"`
	Fields map[string]string `json:"fields,omitempty"`
	// Prompt is the version of the prompt a captioner wrote it with (ADR
	// 0059 §2), for the viewer's "Made by"; 0 when not known.
	Prompt int `json:"prompt,omitempty"`
}

// ReadCaption is the caption a caption row's payload holds; false, and the
// empty caption, when the payload does not read.
func ReadCaption(payload []byte) (Caption, bool) {
	var cp Caption
	if json.Unmarshal(payload, &cp) != nil {
		return Caption{}, false
	}
	return cp, true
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
