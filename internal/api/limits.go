package api

// BackgroundLimits are the governor's numbers, settable under Settings ›
// Background work (ADR 0021, ADR 0047 §12). Until the owner changes one,
// each is its default, the value the governor was built with.
type BackgroundLimits struct {
	// QuietSeconds is how long a full-screen program must be gone, or
	// other programs' use of the card below GPUQuietPct, before the work
	// resumes.
	QuietSeconds int `json:"quietSeconds"`
	// GPUHoldPct and GPUHoldEncPct are other programs' mean use of the
	// card, and of its encoder, over GPUWindowSeconds that holds heavy work.
	GPUHoldPct    int `json:"gpuHoldPct"`
	GPUHoldEncPct int `json:"gpuHoldEncPct"`
	// GPUQuietPct is the use under which the card counts as quiet.
	GPUQuietPct      int `json:"gpuQuietPct"`
	GPUWindowSeconds int `json:"gpuWindowSeconds"`
	// RunNowMinutes is the longest "Run now" and "Resume now" last.
	RunNowMinutes int `json:"runNowMinutes"`
	// ModelHeadroomMB is the card's memory a model leaves free when it loads.
	ModelHeadroomMB int `json:"modelHeadroomMb"`
}

// BackgroundLimitsState is the limits as stored, with their defaults and the
// smallest and largest value each takes.
type BackgroundLimitsState struct {
	Values   BackgroundLimits `json:"values"`
	Defaults BackgroundLimits `json:"defaults"`
	Min      BackgroundLimits `json:"min"`
	Max      BackgroundLimits `json:"max"`
}

// The reasons of a limit or a pause the UI asked for and Go refused.
const (
	// ReasonLimitOutOfRange: values limit (its JSON name), min, max.
	ReasonLimitOutOfRange = "limit_out_of_range"
	// ReasonKindNotPausable: values kind; a kind with no pause of its own
	// (scan, check, prune, and the ones started elsewhere).
	ReasonKindNotPausable = "kind_not_pausable"
)
