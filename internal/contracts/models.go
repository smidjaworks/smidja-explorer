package contracts

import "context"

// Models (ADR 0007, 0014)

type ModelRole string

const (
	RoleImageEmbedding ModelRole = "image_embedding"
	RoleTextEmbedding  ModelRole = "text_embedding" // for documents; later
	RoleTagger         ModelRole = "tagger"
	RoleCaptioner      ModelRole = "captioner"
	RoleResolver       ModelRole = "resolver" // text model for the leftover resolver
)

// RemoteFile is one downloadable file.
type RemoteFile struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// Preprocess is the input a model expects. Keeping it in the manifest means a
// new model of a supported family needs no code change.
type Preprocess struct {
	Size   int        `json:"size"`   // square input edge in pixels
	Resize string     `json:"resize"` // "squash", "crop" or "pad"
	Mean   [3]float32 `json:"mean"`
	Std    [3]float32 `json:"std"`
	BGR    bool       `json:"bgr,omitempty"`
	NHWC   bool       `json:"nhwc,omitempty"` // channel-last input
}

// ModelManifest describes one entry of the model catalogue (models.json).
type ModelManifest struct {
	ID         string       `json:"id"` // stable, includes the version
	Role       ModelRole    `json:"role"`
	Family     string       `json:"family"` // "siglip", "clip", "wd-tagger": selects worker code
	Name       string       `json:"name"`
	License    string       `json:"license"`
	Files      []RemoteFile `json:"files"`
	Dim        int          `json:"dim,omitempty"` // embedding size
	VRAMMB     int          `json:"vram_mb"`       // rough requirement
	Preprocess Preprocess   `json:"preprocess"`
	// PhraseVectors are precomputed text embeddings for the default category
	// phrases, so zero-shot categories work before the text tokenizer exists.
	PhraseVectors map[string][]float32 `json:"phrase_vectors,omitempty"`
}

// RuntimeManifest describes one downloadable runtime component
// (runtime.json): the GPU pack, or a tool such as gallery-dl.
type RuntimeManifest struct {
	ID         string       `json:"id"`                    // "gpu-pack", "gallery-dl"
	Version    string       `json:"version"`               //
	OrtVersion string       `json:"ort_version,omitempty"` // GPU pack only; must equal HelloResult.OrtVersion
	Files      []RemoteFile `json:"files"`
}

// ModelEndpoint configures a chat-style model on an OpenAI-compatible local
// server: the captioner, and the leftover resolver. Locality is derived from
// BaseURL, never set by hand.
type ModelEndpoint struct {
	BaseURL   string // "http://localhost:8080/v1"
	Model     string
	Prompt    string
	MaxTokens int
	MaxEdge   int // captioner: downscale the image to this first, via the worker
	Parallel  int // concurrent requests
}

// ModelServer lists the models a caption server offers, where its API can
// say. The owner runs the server; the app never starts it or pulls into it.
type ModelServer interface {
	List(ctx context.Context) ([]string, error)
}

// ModelManager owns the catalogues, downloads and the per-role selection.
// Nothing is bundled; the app works with no models installed.
type ModelManager interface {
	Catalogue() []ModelManifest
	Installed() []ModelManifest
	// Download fetches a model's files with resume and checksum verification.
	Download(ctx context.Context, id string, progress func(done, total int64)) error
	Remove(id string) error

	// Select chooses the model for a role. For the image embedding role the
	// new model becomes pending: a re-embed runs in the background and the
	// active model keeps answering searches until Activate.
	Select(role ModelRole, id string) error
	Active(role ModelRole) (ModelManifest, bool)
	Pending(role ModelRole) (ModelManifest, bool)
	Activate(role ModelRole) error

	// EnsureRuntime downloads a runtime component if it is missing or out of
	// date and returns its folder. For "gpu-pack" it refuses a pack whose
	// OrtVersion differs from the worker's.
	EnsureRuntime(ctx context.Context, id string, progress func(done, total int64)) (dir string, err error)
}
