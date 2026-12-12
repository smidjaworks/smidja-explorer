package contracts

import (
	"encoding/json"
)

// Worker protocol (ADR 0006)

//
// One JSON object per line on the worker's stdin (requests) and stdout
// (responses). Stderr is for logs only. The field-by-field specification is
// protocol.md; protocol/schema.json and protocol/golden are what the tests use.

// ProtocolVersion is sent in hello and must equal the worker's. Version 2
// replaced embed_image and embed_text with embed, which takes an input with
// its kind (ADR 0047 §13).
const ProtocolVersion = 2

const (
	MethodHello       = "hello"
	MethodThumbnail   = "thumbnail"
	MethodHeader      = "header"
	MethodLoadRuntime = "load_runtime"
	MethodLoadModel   = "load_model"
	MethodUnloadModel = "unload_model"
	MethodEmbed       = "embed"
	MethodTag         = "tag"
	MethodDetect      = "detect"
)

type Request struct {
	ID     int64           `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	ID     int64           `json:"id"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *WorkerError    `json:"error,omitempty"`
}

// Error codes the app acts on.
const (
	ErrBadRequest    = "bad_request"     // malformed request: a bug; log and Fail
	ErrDecodeFailed  = "decode_failed"   // bad file: JobQueue.Fail
	ErrNotFound      = "not_found"       // file gone: mark missing
	ErrUnsupported   = "unsupported"     // format the worker cannot read: Fail
	ErrNoPreview     = "no_preview"      // a stand-in adapter's, never the worker's: the file carries no embedded preview (ADR 0056); Fail
	ErrNoRuntime     = "runtime_missing" // load_runtime has not succeeded
	ErrModelNotReady = "model_not_ready" // Retry after load_model
	ErrOutOfMemory   = "out_of_memory"   // GPU memory: Retry later
	ErrInternal      = "internal"
)

type WorkerError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *WorkerError) Error() string { return e.Code + ": " + e.Message }

// HelloParams opens the conversation. hello must be the first request.
type HelloParams struct {
	Protocol  int `json:"protocol"`
	MaxFileMB int `json:"max_file_mb,omitempty"` // refuse larger files; bounds worker memory
}

// HelloResult reports what the worker is, before any runtime is loaded.
type HelloResult struct {
	Protocol   int      `json:"protocol"`
	Version    string   `json:"version"`
	Formats    []string `json:"formats"`     // decodable formats
	OrtVersion string   `json:"ort_version"` // the ONNX Runtime version the worker was built against
}

// ThumbnailParams asks for a preview. The app also uses this with a larger
// size and Format "jpeg" to downscale an image before sending it to the
// caption server.
type ThumbnailParams struct {
	Path    string `json:"path"`
	Size    int    `json:"size"`             // longest side in pixels
	Quality int    `json:"quality"`          // 1..100
	Format  string `json:"format,omitempty"` // "webp" (default) or "jpeg"
	Probe   bool   `json:"probe,omitempty"`  // also return hashes and metadata
	// Frames asks for an animation in place of a still (ADR 0068): the
	// file's first frames as an animated WebP, this many at most and those
	// that start before MaxMs has played. Not with Probe or "jpeg".
	Frames int `json:"frames,omitempty"`
	MaxMs  int `json:"max_ms,omitempty"`
	// Cut asks for a part of the picture in place of the whole (ADR 0078):
	// cut from the decoded original, then shrunk to Size. Not with Frames
	// or Probe.
	Cut *PictureCut `json:"cut,omitempty"`
}

// PictureCut is a part of a picture: its box as fractions of the picture
// after its orientation tag, and the quarter turns clockwise the part is
// given once it is cut (files.turn, ADR 0042).
type PictureCut struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	W    float64 `json:"w"`
	H    float64 `json:"h"`
	Turn int     `json:"turn,omitempty"`
}

// ThumbnailResult carries the preview back to the app, which stores it. The
// worker reads the file once: the same bytes feed the MD5, the decoder, the
// perceptual hash and the metadata. encoding/json writes Data as base64; at
// around 10 KB per thumbnail that is acceptable on a pipe.
type ThumbnailResult struct {
	Width  int    `json:"width"` // of the original
	Height int    `json:"height"`
	Data   []byte `json:"data"`
	// The rest is present only when Probe was set.
	MD5          string            `json:"md5,omitempty"`           // 32 hex characters
	Grey         []byte            `json:"grey,omitempty"`          // 32x32 grey pixels; PerceptualHash turns it into ProbeInfo.PHash
	SourceFormat string            `json:"source_format,omitempty"` // from the content, not the extension
	Metadata     map[string]string `json:"metadata"`                // empty, not absent, when there is none
	// Frames is how many frames the file has, 1 for a picture that is no
	// animation, and DurationMs how long they play: a frame with a delay
	// of 10 ms or less plays for 100 ms, as the webview shows it; 0 for
	// one frame (ADR 0068).
	Frames     int   `json:"frames"`
	DurationMs int64 `json:"duration_ms"`
}

// HeaderParams names the file whose header is read.
type HeaderParams struct {
	Path string `json:"path"`
}

// HeaderResult is what a file's header says, no pixel decoded: the size
// after the orientation tag, the format from the content, and the frames
// and their length as ThumbnailResult has them.
type HeaderResult struct {
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	SourceFormat string `json:"source_format"`
	Frames       int    `json:"frames"`
	DurationMs   int64  `json:"duration_ms"`
}

// LoadRuntimeParams points the worker at the GPU pack. The app sends it after
// hello when a pack is installed, and again after every worker restart.
type LoadRuntimeParams struct {
	Dir string `json:"dir"`
}

type LoadRuntimeResult struct {
	OrtVersion string   `json:"ort_version"` // of the DLL that was loaded
	Providers  []string `json:"providers"`   // "cuda", "cpu"
}

// UnloadModelParams names the model unload_model frees.
type UnloadModelParams struct {
	Model string `json:"model"`
}

// LoadModelParams is the part of a catalogue entry the worker needs. The app
// builds it from the installed manifest; download addresses, licences,
// vocabulary and trust stay in the app.
type LoadModelParams struct {
	Model       string                   `json:"model"`  // ModelManifest.ID
	Family      string                   `json:"family"` // selects worker code: "siglip", "danbooru-tagger", "arcface" (a face recogniser, an embedder), "yunet" (a detector)
	Dir         string                   `json:"dir"`    // where the model's files are
	Inputs      []InputKind              `json:"inputs"` // the input kinds it reads
	ImageFile   string                   `json:"image_file,omitempty"`
	TextFile    string                   `json:"text_file,omitempty"`   // loaded only on the first tokens input
	LabelsFile  string                   `json:"labels_file,omitempty"` // taggers
	ImageOutput string                   `json:"image_output,omitempty"`
	TextOutput  string                   `json:"text_output,omitempty"`
	Outputs     []string                 `json:"outputs,omitempty"`    // detectors: the outputs detect returns, in this order; every output when empty
	Activation  string                   `json:"activation,omitempty"` // "none" (default) or "sigmoid", on a tagger's output
	Dim         int                      `json:"dim,omitempty"`
	Preprocess  map[InputKind]Preprocess `json:"preprocess"`              // per input kind that needs it: "image"
	MaxBatch    int                      `json:"max_batch,omitempty"`     // 16 when 0
	BatchWaitMs int                      `json:"batch_wait_ms,omitempty"` // 10 when 0
	// Device is "cuda" (the default). "cpu" exists for the worker's tests
	// with a tiny model; the app never sends it (no CPU fallback).
	Device        string `json:"device,omitempty"`
	GPUMemLimitMB int    `json:"gpu_mem_limit_mb,omitempty"`
}

// InputKind is the kind of an input on the wire. A later kind (an audio
// clip, a byte range) is a new value with its own fields.
type InputKind string

const (
	InputImage  InputKind = "image"  // Path: an image file
	InputTokens InputKind = "tokens" // IDs: token numbers, made in Go
	InputWarp   InputKind = "warp"   // Path and Matrix: an image file moved by an affine map into the model's square
)

// InputParams is one input of an embed, tag or detect request.
type InputParams struct {
	Kind InputKind `json:"kind"`
	Path string    `json:"path,omitempty"`
	IDs  []int32   `json:"ids,omitempty"`
	// Matrix is a warp's affine map, six numbers a, b, c, d, tx, ty: the
	// point (x, y) of the upright picture lands at (a*x + b*y + tx,
	// c*x + d*y + ty) of the model's input, both in pixels from the centre
	// of the top left one. It must have an inverse.
	Matrix []float64 `json:"matrix,omitempty"`
}

// Vector encodings of an embed reply.
const (
	EncodingF32 = "f32" // vector: a JSON array (the default)
	EncodingF16 = "f16" // vector_f16: base64 of the half-precision vector, as vectors.Encode writes it
)

// EmbedParams asks for one input's embedding.
type EmbedParams struct {
	Model    string      `json:"model"`
	Input    InputParams `json:"input"`
	Encoding string      `json:"encoding,omitempty"`
}

// EmbedReply is the wire answer to embed, L2-normalised. One of Vector and
// VectorF16 is set, by the request's encoding.
type EmbedReply struct {
	Model     string    `json:"model"`
	Vector    []float32 `json:"vector,omitempty"`
	VectorF16 []byte    `json:"vector_f16,omitempty"`
}

// DetectParams asks for a detector's outputs for one picture. Encoding is
// how each output's numbers come back: EncodingF32 (the default) or
// EncodingF16, in base64 either way.
type DetectParams struct {
	Model    string      `json:"model"`
	Input    InputParams `json:"input"`
	Encoding string      `json:"encoding,omitempty"`
}

// DetectReply is the wire answer to detect: every output of the model as
// it gave it, for Go to decode, and the picture's size after its
// orientation tag, to map the model's coordinates back to the picture.
type DetectReply struct {
	Model   string         `json:"model"`
	Width   int            `json:"width"`
	Height  int            `json:"height"`
	Outputs []DetectOutput `json:"outputs"`
}

// DetectOutput is one output tensor: its numbers row-major, little endian,
// 4 bytes each as float32 or 2 as half precision, by the request's
// encoding.
type DetectOutput struct {
	Name  string `json:"name"`
	Shape []int  `json:"shape"`
	Data  []byte `json:"data"`
}

// PerceptualHash computes the 64-bit hash from the worker's 32x32 grey image.
// The definition is fixed in worker.md; stored hashes depend on it.
type PerceptualHash func(grey [32 * 32]byte) uint64

// TagParams asks for one input's tags. Thresholds names a floor per
// namespace; Threshold is the floor of any namespace not named.
type TagParams struct {
	Model      string             `json:"model"`
	Input      InputParams        `json:"input"`
	Threshold  float32            `json:"threshold"`
	Thresholds map[string]float32 `json:"thresholds,omitempty"`
}

// TagReply is the wire answer to tag: highest score first.
type TagReply struct {
	Model string   `json:"model"`
	Tags  []RawTag `json:"tags"`
}
