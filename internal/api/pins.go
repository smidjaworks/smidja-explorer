package api

import "context"

// Pins: folders and files at the top of the sidebar (ADR 0041)

// Pin is one pin as the sidebar draws it.
type Pin struct {
	ID   int64  `json:"id"`
	Kind string `json:"kind"` // "dir" or "file"
	// Dir is the folder pinned, or for a file pin the folder it is in; File
	// is the file pinned. 0 when the library holds no row for it.
	Dir  int64  `json:"dir"`
	File int64  `json:"file"`
	Path string `json:"path"`
	// Name is the folder's or file's own name; Label the pin's, empty until
	// the owner renames the pin.
	Name  string `json:"name"`
	Label string `json:"label"`
	Icon  string `json:"icon"`
	Tint  string `json:"tint"` // "ink", "cool" or "warm"
	// Away says why the target cannot be reached: an Unreachable constant,
	// empty when it can ("Not connected", "Not found").
	Away string `json:"away"`
	// Nsfw says the pinned folder is marked NSFW itself, and NsfwBy is the
	// nearest marked folder at or above it, as in DirNode; false and nil for
	// a file's pin (ADR 0079).
	Nsfw   bool        `json:"nsfw"`
	NsfwBy *NsfwFolder `json:"nsfwBy"`
}

// PinList is every pin in the owner's order. Used says a pin was ever made:
// until then the sidebar shows the hint where the pins go.
type PinList struct {
	Rev
	Pins []Pin `json:"pins"`
	Used bool  `json:"used"`
}

// The kinds of pin, and the tints a pin's icon takes.
const (
	PinDir   = "dir"
	PinFile  = "file"
	TintInk  = "ink"
	TintCool = "cool"
	TintWarm = "warm"
)

// EvPinsChanged says the pins changed, in any tab or window: the UI reads
// them again with PinAPI.Pins.
const EvPinsChanged = "pins.changed" // Rev

// PinAPI keeps the pins. Every change sends pins.changed.
type PinAPI interface {
	// Pins lists the pins, each with whether its target can be reached now.
	Pins(ctx context.Context) (PinList, error)
	// PinDir and PinFile pin a folder or a file of the library's rows at a
	// position (held between 0 and the end) with the icon a new pin takes.
	// A folder or file that has a pin already keeps it.
	PinDir(dir int64, at int) (Pin, error)
	PinFile(file int64, at int) (Pin, error)
	// Unpin removes a pin, never its folder or file.
	Unpin(pin int64) error
	// Rename gives the pin its own name; empty gives it its target's again.
	Rename(pin int64, label string) error
	// SetIcon changes the pin's icon and tint; one the sidebar does not
	// offer is ReasonPinIcon.
	SetIcon(pin int64, icon, tint string) error
	// Move puts the pin at another position (Move up, Move down, a drag).
	Move(pin int64, to int) error
	// LookAgain links a pin to the row at its path again, once its target
	// is back, and returns it.
	LookAgain(pin int64) (Pin, error)
	// PointAt gives a pin another folder, chosen by the owner with the
	// folder dialog; its icon and name stay.
	PointAt(pin int64, path string) (Pin, error)
}
