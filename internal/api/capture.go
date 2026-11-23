package api

// Capture and batches

type CaptureStatus struct {
	Rev
	ID    int64   `json:"id"`
	URL   string  `json:"url"`
	State string  `json:"state"` // "running", "done", "failed"
	Files []int64 `json:"files"`
	Error string  `json:"error"`
}

type CaptureAPI interface {
	// Start begins a download of a post or gallery and returns its ID.
	// Progress arrives as capture.progress events.
	Start(url string) (int64, error)
	Cancel(id int64) error
	LabelBatch(batch int64, label string) error
}
