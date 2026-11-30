package api

// ModelScreenAPI is what the model screens need beside ModelAPI (boards 9
// and 45): "Cancel the switch" of an embedder, and the models folder shown
// in Explorer.
type ModelScreenAPI interface {
	// CancelSwitch drops a role's pending model: the active one stays.
	CancelSwitch(role string) error
	// RevealFolder shows the models folder in Explorer.
	RevealFolder() error
}
