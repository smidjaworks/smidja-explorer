package contracts

import (
	"context"
	"encoding/json"
)

// Worker protocol (ADR 0006)

//
// One JSON object per line on the worker's stdin (requests) and stdout
// (responses). Stderr is for logs only. The field-by-field specification is
// protocol.md; protocol/schema.json and protocol/golden are what the tests use.

// ProtocolVersion is sent in hello and must equal the worker's.
const ProtocolVersion = 1

const (
	MethodHello       = "hello"
	MethodThumbnail   = "thumbnail"
	MethodLoadRuntime = "load_runtime"
	MethodLoadModel   = "load_model"
	MethodUnloadModel = "unload_model"
	MethodEmbedImage  = "embed_image"
	MethodEmbedText   = "embed_text"
	MethodTag         = "tag"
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

// LoadModelParams is the part of a ModelManifest the worker needs. The app
// builds it from the manifest; catalogue fields such as download URLs and
// phrase vectors stay in the app.
type LoadModelParams struct {
	Model         string     `json:"model"`  // ModelManifest.ID
	Family        string     `json:"family"` // selects worker code
	Dir           string     `json:"dir"`    // where the model's files are
	ImageFile     string     `json:"image_file,omitempty"`
	TextFile      string     `json:"text_file,omitempty"`
	LabelsFile    string     `json:"labels_file,omitempty"` // taggers
	Dim           int        `json:"dim,omitempty"`
	Preprocess    Preprocess `json:"preprocess"`
	Device        string     `json:"device,omitempty"` // "cuda" (default) or "cpu"
	GPUMemLimitMB int        `json:"gpu_mem_limit_mb,omitempty"`
}

type EmbedImageParams struct {
	Path  string `json:"path"`
	Model string `json:"model"`
}

// EmbedTextParams carries token numbers, not text. Tokenizing is Go code
// (Tokenizer); the worker only runs the model.
type EmbedTextParams struct {
	IDs   []int32 `json:"ids"`
	Model string  `json:"model"`
}

// Tokenizer turns text into the token numbers one model family expects,
// already cut or padded to the model's length.
type Tokenizer interface {
	Family() string
	Encode(text string) ([]int32, error)
}

// PerceptualHash computes the 64-bit hash from the worker's 32x32 grey image.
// The definition is fixed in worker.md; stored hashes depend on it.
type PerceptualHash func(grey [32 * 32]byte) uint64

type EmbedResult struct {
	Model  string    `json:"model"`
	Vector []float32 `json:"vector"`
}

type TagParams struct {
	Path      string  `json:"path"`
	Model     string  `json:"model"`
	Threshold float32 `json:"threshold"`
}

type TagResult struct {
	Model string   `json:"model"`
	Tags  []RawTag `json:"tags"`
}

// Worker is the app's side of the protocol: one supervised worker process.
//
// The implementation puts a deadline on every request. A request that passes
// it means a hung decoder or GPU call: the worker is killed and restarted, and
// the queue is told through RequeueAfterCrash. After any restart the client
// replays load_runtime and load_model for whatever was loaded (from phase
// 4, when there is something to load).
type Worker interface {
	Hello(ctx context.Context, p HelloParams) (HelloResult, error)
	Thumbnail(ctx context.Context, p ThumbnailParams) (ThumbnailResult, error)
	LoadRuntime(ctx context.Context, p LoadRuntimeParams) (LoadRuntimeResult, error)
	LoadModel(ctx context.Context, p LoadModelParams) error
	UnloadModel(ctx context.Context, model string) error
	EmbedImage(ctx context.Context, p EmbedImageParams) (EmbedResult, error)
	EmbedText(ctx context.Context, p EmbedTextParams) (EmbedResult, error)
	Tag(ctx context.Context, p TagParams) (TagResult, error)
	// Close shuts the worker down by closing its stdin.
	Close() error
}
