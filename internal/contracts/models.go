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
	RoleCaptionerImage   ModelRole = "captioner:image"    // the description model (ADR 0008, 0059)
	RoleEmbedderText     ModelRole = "embedder:text"      // embeds the descriptions (ADR 0008, 0059)
	RoleDetectorFace     ModelRole = "detector:face"      // finds the faces in photos (ADR 0065)
	RoleRecogniserFace   ModelRole = "recogniser:face"    // a face's vector; never an embedder: role (ADR 0065 §2)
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

// ModelServer is a server that answers OpenAI-style requests (ADR 0059
// §1): one the app runs (LlamaServer) or one the owner runs (OwnServer).
// Everything particular to a model is in its catalogue entry; locality
// comes from the address (ADR 0016), never from a setting.
type ModelServer interface {
	// Start makes the server ready to answer: one the app runs is started
	// when it is not running and waited for until healthy; the owner's is
	// only checked. Starting a running server is a no-op.
	Start(ctx context.Context) error
	// Stop ends a server the app runs and waits for it to exit; the
	// owner's is left alone. Stopping a stopped server is a no-op.
	Stop(ctx context.Context) error
	// Health says whether the server answers now: nil when it does.
	Health(ctx context.Context) error
	// BaseURL is the address of its OpenAI-style API,
	// "http://127.0.0.1:41234/v1"; empty while one the app runs is stopped.
	BaseURL() string
	// APIKey is the key its requests carry as a bearer token: the random
	// one the app gives its own server at each start, the owner's for
	// theirs; "" sends none. It is never logged.
	APIKey() string
}
