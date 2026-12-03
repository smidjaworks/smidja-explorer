package api

// Descriptions (ADR 0008, 0059; boards 83 and 85): a description model
// writes what each picture shows, in the background, newest first, and at
// once for the pictures the owner picks.

// EvDescriptions is sent when descriptions are written, with the files:
// IDsChanged. The viewer reads a file's Description again.
const EvDescriptions = "descriptions.changed"

// The states of a file's description (DescriptionDTO.State), in the
// Queue's words (board 83).
const (
	DescriptionNone    = "none"     // not described yet; the backlog comes to it
	DescriptionPending = "pending"  // in the line
	DescriptionWorking = "working"  // being described now
	DescriptionHeld    = "held"     // Reason: what holds the models
	DescriptionPaused  = "paused"   // the owner paused the models
	DescriptionWaiting = "waiting"  // Reason: what the model server waits for (ReasonServerDown, ...)
	DescriptionFailed  = "failed"   // Reason: the job's code (cut, unreadable, refused, ...)
	DescriptionDone    = "done"     // described by the description model in use
	DescriptionNoModel = "no_model" // no description model is in use
)

// DescriptionDTO is a file's description, for the viewer's panel (board
// 83): the model's, never the owner's, in English as the model wrote it.
// Text is empty when the file has none.
type DescriptionDTO struct {
	Text string `json:"text"`
	// Fields are the other fields the model's schema asks for, by name
	// (subject, setting, style, text, people), in that order, then the
	// others by name.
	Fields []DescriptionField `json:"fields"`
	Model  string             `json:"model"`  // the model's ID; its catalogue entry names it
	Prompt int                `json:"prompt"` // the prompt's version
	MadeMs int64              `json:"madeMs"`
	// Current says the description model in use wrote it; an earlier
	// model's stays, as earlier, until the new one is written.
	Current bool   `json:"current"`
	State   string `json:"state"`  // a Description constant
	Reason  string `json:"reason"` // the code State names
}

// DescriptionField is one field of a description.
type DescriptionField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// DescribeNow is what "Describe now" did.
type DescribeNow struct {
	// Queued is how many pictures were put first in the line: the images
	// of the selection the worker decodes.
	Queued int `json:"queued"`
	// Ask is the hold the owner is asked to run past first, ReasonGame or
	// ReasonBattery: the pictures are queued, and wait for it unless Now
	// is called again with pastHolds.
	Ask string `json:"ask"`
}

// DescribeAPI is the description model's call surface.
type DescribeAPI interface {
	// Now puts the files first in the description model's line ("Describe
	// now", and "Describe again" on a described one). While a full-screen
	// program or the battery holds the models it asks first (Ask); with
	// pastHolds the models run past those holds until the picked files
	// are described, or the run-now limit. Without a description model it
	// is refused with ReasonNoDescriptionModel.
	Now(files []int64, pastHolds bool) (DescribeNow, error)
}

// ReasonNoDescriptionModel refuses "Describe now" while no description
// model is in use.
const ReasonNoDescriptionModel = "no_description_model"
