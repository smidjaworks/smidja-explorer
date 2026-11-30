package api

// The backlog of model work (ADR 0047 §17).

// EvDescribeProgress is the describe.progress event: DescribeProgress.
const EvDescribeProgress = "describe.progress"

// ModelProgress is how far one model's describe jobs are: the jobs in the
// queue in each state, and the files it described since the app started.
type ModelProgress struct {
	Model   string `json:"model"` // the model's ID
	Role    string `json:"role"`  // "tagger:image", "embedder:image", ...
	Pending int    `json:"pending"`
	Running int    `json:"running"`
	Failed  int    `json:"failed"`
	Done    int    `json:"done"`
}

// DescribeProgress is the describe.progress event: each model in a role.
type DescribeProgress struct {
	Rev
	Paused bool            `json:"paused"`
	Models []ModelProgress `json:"models"`
}
