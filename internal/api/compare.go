package api

// The comparison of the taggers (ADR 0047 §3, board 47): the active
// tagger and a candidate read the same sample of answered files, and
// their suggestions are checked against the owner's answers. Nothing is
// written to the library; the report is kept in the data folder.

// EvComparisonProgress is the compare.progress event: ComparisonProgress.
const EvComparisonProgress = "compare.progress"

// The comparison's states.
const (
	ComparisonIdle    = "idle"    // none runs
	ComparisonRunning = "running" // the taggers are reading the sample
	ComparisonHeld    = "held"    // held by the pause rules, as any GPU work
	ComparisonFailed  = "failed"  // the last one ended in an error, Reason
)

// The reasons a comparison is refused or failed.
const (
	ReasonCompareRunning   = "compare_running"    // one runs already
	ReasonCompareNoTagger  = "compare_no_tagger"  // no tagger is active
	ReasonCompareSame      = "compare_same"       // the candidate is the active tagger
	ReasonCompareNotTagger = "compare_not_tagger" // the candidate is not a tagger
	ReasonCompareFew       = "compare_few"        // no kind has enough answered files; values count, needed
)

// What a comparison group holds (rule 6).
const (
	ComparisonFound = "found" // files where one tagger found a confirmed tag the other did not
	ComparisonWrong = "wrong" // files where one gave a rejected tag the other did not
)

// ComparisonProgress is how far the comparison is: which tagger reads now
// (0 the active one, 1 the candidate) and how many of the sample each has
// read.
type ComparisonProgress struct {
	Rev
	State         string `json:"state"`
	Reason        string `json:"reason"` // why it is held or failed
	Active        string `json:"active"`
	Candidate     string `json:"candidate"`
	Files         int    `json:"files"` // the sample
	Reading       int    `json:"reading"`
	ActiveRead    int    `json:"activeRead"`
	CandidateRead int    `json:"candidateRead"`
}

// ComparedTagger names a tagger of the report.
type ComparedTagger struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ComparisonScore is one tagger's score in one kind: right, its
// suggestions the owner confirmed; wrong, those the owner rejected. Found
// is right out of the row's confirmed. Given is false when it names
// nothing of the kind.
type ComparisonScore struct {
	Right int  `json:"right"`
	Wrong int  `json:"wrong"`
	Given bool `json:"given"`
}

// ComparisonRow is a kind of the report ("" for all): the answers on the
// sample, the confirmed tags neither tagger knows, and each one's score.
type ComparisonRow struct {
	Kind      string          `json:"kind"`
	Confirmed int             `json:"confirmed"`
	Rejected  int             `json:"rejected"`
	Unknown   int             `json:"unknown"`
	Active    ComparisonScore `json:"active"`
	Candidate ComparisonScore `json:"candidate"`
}

// ComparisonGroup is a group of sampled files where the two differ, to
// open as a view: of a kind, what it holds, whose ("active" or
// "candidate"), how many, and their IDs (the first 1,000).
type ComparisonGroup struct {
	Kind   string  `json:"kind"`
	What   string  `json:"what"`
	Tagger string  `json:"tagger"`
	Count  int     `json:"count"`
	Files  []int64 `json:"files"`
}

// TaggerComparison is the report, kept until the next one. AtMs is 0 when
// there is none.
type TaggerComparison struct {
	AtMs      int64             `json:"atMs"`
	Active    ComparedTagger    `json:"active"`
	Candidate ComparedTagger    `json:"candidate"`
	Files     int               `json:"files"`   // the sampled files both read
	Skipped   int               `json:"skipped"` // sampled files either could not read
	Seed      int64             `json:"seed"`
	Kinds     []ComparisonRow   `json:"kinds"`
	All       ComparisonRow     `json:"all"`
	Groups    []ComparisonGroup `json:"groups"`
}

// ComparisonAPI is the comparison's call surface, on the tag service.
type ComparisonAPI interface {
	// CompareTaggers starts the comparison of the active tagger with an
	// installed, ready candidate; only when the owner starts it.
	CompareTaggers(candidate string) error
	// CancelComparison stops the comparison running; the last report stays.
	CancelComparison() error
	// ComparisonState is how far the comparison is now.
	ComparisonState() (ComparisonProgress, error)
	// ComparisonReport is the last report, AtMs 0 when there is none.
	ComparisonReport() (TaggerComparison, error)
}
