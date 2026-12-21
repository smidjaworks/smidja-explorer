package api

// ModelScreenAPI is what the model screens need beside ModelAPI (boards 9
// and 45): "Cancel the switch" of an embedder, the models folder shown in
// Explorer, the check of a folder to move it to (board 160), and an entry's
// own folder for its files got by hand (board 87).
type ModelScreenAPI interface {
	// CancelSwitch drops a role's pending model: the active one stays.
	CancelSwitch(role string) error
	// RevealFolder shows the models folder in Explorer.
	RevealFolder() error
	// CheckMove refuses a folder the models cannot move to, before the move
	// is asked about.
	CheckMove(path string) error
	// ShowModelFiles opens in Explorer the folder an entry's files go in by
	// hand, made first when it is not there.
	ShowModelFiles(id string) error
}
