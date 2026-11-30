package contracts

import "context"

// Models (ADR 0007, 0014, 0047)

// ModelRole is a place a model fills: what it does, the file kind it
// serves, and a slot for a conditional model (ADR 0047 §10). A model for
// another file kind is another role, a row of model_roles, not a migration.
type ModelRole string

const (
	RoleEmbedderImage    ModelRole = "embedder:image"
	RoleTaggerImage      ModelRole = "tagger:image"
	RoleTaggerImagePhoto ModelRole = "tagger:image:photo" // runs where its When holds (ADR 0047 §3)
)

// RemoteFile is one downloadable file.
type RemoteFile struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// Preprocess is the image input a model expects. Keeping it in the manifest
// means a new model of a supported family needs no code change.
type Preprocess struct {
	Size   int        `json:"size"`              // square input edge in pixels
	Resize string     `json:"resize"`            // "squash", "crop" or "pad"
	Interp string     `json:"interp,omitempty"`  // "bilinear" (default) or "bicubic"
	PadRGB []int      `json:"pad_rgb,omitempty"` // the padding and transparency colour; white when empty
	Mean   [3]float32 `json:"mean"`
	Std    [3]float32 `json:"std"`
	Scale  float32    `json:"scale,omitempty"` // pixel values times this before mean and std; 1/255 when 0
	BGR    bool       `json:"bgr,omitempty"`
	NHWC   bool       `json:"nhwc,omitempty"` // channel-last input
}

// ModelManifest describes one entry of the model catalogue (models.json).
type ModelManifest struct {
	ID         string       `json:"id"` // stable, includes the version
	Role       ModelRole    `json:"role"`
	Family     string       `json:"family"` // "siglip", "danbooru-tagger": selects worker code
	Name       string       `json:"name"`
	License    string       `json:"license"`
	Files      []RemoteFile `json:"files"`
	Dim        int          `json:"dim,omitempty"` // embedding size
	VRAMMB     int          `json:"vram_mb"`       // rough requirement
	Preprocess Preprocess   `json:"preprocess"`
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
