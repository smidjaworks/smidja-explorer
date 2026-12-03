package api

// "Suggest tags" (ADR 0036, board 27): the files asked for are scored by
// the classifier's rules at once (step 1), and, with a description model
// in use, each image is checked by it against the described tags step 1
// found plausible (step 2), its answers evidence of the matcher that the
// merge turns into suggestions. "Find images for this tag" checks the best
// matches of one described tag the same way. A run over more than
// SuggestAskOver files asks first, with the count and the time.

// EvSuggestProgress is the suggest.progress event: SuggestProgress, sent as
// the description model's checks are made.
const EvSuggestProgress = "suggest.progress"

// SuggestAskOver is how many files start at once; over it the UI shows the
// count and the time first (board 27, Q1).
const SuggestAskOver = 20

// SuggestPlan is what a run would do, before it runs.
type SuggestPlan struct {
	// Files are the images it covers: the library's images among those
	// asked for, or a tag's best matches not answered on them.
	Files int `json:"files"`
	// Checks are the images the description model would check now: those
	// with a described tag to check that it has not checked against the
	// same description. 0 without the model.
	Checks int `json:"checks"`
	// Seconds is the time the run takes, about: the checks at the pace
	// the model was seen to keep (a few seconds each before it was seen),
	// and its loading when its server is not running; at least 1 when
	// there are files.
	Seconds int `json:"seconds"`
	// Ask says the UI asks first: more than SuggestAskOver files.
	Ask bool `json:"ask"`
	// Model says the description model checks (step 2). Without it the
	// run is step 1 alone and Reason says why (ReasonNoDescriptionModel).
	Model  bool   `json:"model"`
	Reason string `json:"reason"`
}

// SuggestRun is what a run queued.
type SuggestRun struct {
	// Queued are the images put first for the description model's check;
	// Scored those the classifier scores at once (step 1).
	Queued int `json:"queued"`
	Scored int `json:"scored"`
}

// SuggestProgress is how far the description model's checks are: Done of
// Total since the checks last ran out, Failed for good, and the state of
// its line, JobWorking, JobWaiting (Reason: what the server waits for),
// JobHeld (Reason: the hold), JobPaused or JobIdle.
type SuggestProgress struct {
	Rev
	State  string `json:"state"`
	Reason string `json:"reason"`
	Done   int    `json:"done"`
	Total  int    `json:"total"`
	Failed int    `json:"failed"`
	// Seconds is about how long the checks left take, at the pace seen.
	Seconds int `json:"seconds"`
}

// SuggestLibrary is the whole-library switch of the checks (ADR 0036,
// board 93): off by default; while on, the description model checks every
// library picture against the described tags step 1 finds plausible, after
// the descriptions, then new pictures as they arrive.
type SuggestLibrary struct {
	On bool `json:"on"`
	// Checks are the library's pictures with a described tag to check
	// that the model has not checked against the same description;
	// Seconds about how long they take at the pace seen. Both 0 while it
	// cannot run.
	Checks  int `json:"checks"`
	Seconds int `json:"seconds"`
	// Reason says why it cannot run: ReasonNoDescriptionModel,
	// ReasonNoDescribedTag; "" when it can.
	Reason string `json:"reason"`
}

// ReasonNoDescribedTag says no tag has a description: the whole-library
// check has nothing to check.
const ReasonNoDescribedTag = "no_described_tag"

// SuggestAPI is "Suggest tags" and the check of "Find images for this
// tag". Without an image similarity model they are refused with
// ReasonNoEmbedder (the UI does not offer them).
type SuggestAPI interface {
	// Plan says what Run would do for the files: the count, the checks
	// and the time.
	Plan(files []int64) (SuggestPlan, error)
	// Run scores the files by the classifier's rules at once and, with a
	// description model, puts their checks first in its line.
	Run(files []int64) (SuggestRun, error)
	// PlanForTag says what RunForTag would do: the tag's best matches by
	// its description or examples, up to SuggestTagFiles, not answered on
	// them. A tag without a description is refused with
	// ReasonTagNotDescribed; without a description model, with
	// ReasonNoDescriptionModel.
	PlanForTag(tag int64) (SuggestPlan, error)
	// RunForTag puts the check of the tag on its best matches first in the
	// description model's line.
	RunForTag(tag int64) (SuggestRun, error)
	// Status is how far the checks are.
	Status() (SuggestProgress, error)
	// PlanLibrary is the whole-library switch: on or off, and what the
	// library's checks would take, for the time beside it.
	PlanLibrary() (SuggestLibrary, error)
	// SetLibrary switches the whole-library check on or off.
	SetLibrary(on bool) error
}

// SuggestTagFiles is how many of a tag's best matches its check covers:
// "the best few hundred" (ADR 0036).
const SuggestTagFiles = 300
