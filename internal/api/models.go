package api

// Models

type ModelDTO struct {
	ID        string `json:"id"`
	Role      string `json:"role"`
	Name      string `json:"name"`
	License   string `json:"license"`
	SizeBytes int64  `json:"sizeBytes"`
	VRAMMB    int    `json:"vramMb"`
	Installed bool   `json:"installed"`
	Active    bool   `json:"active"`
	Pending   bool   `json:"pending"` // selected; taking over when its backlog is done
}

type DownloadStatus struct {
	ID    string `json:"id"` // a model ID, or "gpu-pack", "gallery-dl"
	Done  int64  `json:"done"`
	Total int64  `json:"total"`
	State string `json:"state"` // "downloading", "verifying", "done", "failed"
	Error string `json:"error"`
}

type EndpointDTO struct {
	Role    string `json:"role"` // "captioner" or "resolver"
	BaseURL string `json:"baseUrl"`
	Model   string `json:"model"`
	Local   bool   `json:"local"` // derived from the URL; shown, not set
	// State is "not_set_up", "not_running", "wrong_model" or "connected".
	State string `json:"state"`
}

type ModelAPI interface {
	Catalogue() ([]ModelDTO, error)
	Download(id string) error
	CancelDownload(id string) error
	Remove(id string) error
	Select(role, id string) error
	Endpoints() ([]EndpointDTO, error)
	SetEndpoint(e EndpointDTO) error
	// TestEndpoint sends one small request and reports what came back.
	TestEndpoint(role string) (string, error)
}
