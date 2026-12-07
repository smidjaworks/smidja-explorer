package modelmanager

import (
	"context"

	c "reflib/internal/contracts"
	"reflib/internal/models"
)

// The registry's reader of the installed models (ADR 0047 §15): each row's
// manifest is its catalogue entry as installed, read by the model manager,
// with its files in the manager's models folder as it is now.

// Reader is the reader of the installed models for the registry: their
// entries as installed, with the files where the models folder is now.
func (m *Manager) Reader() models.Reader {
	return func(row c.InstalledModel) (models.Installed, error) {
		return models.ReadInstalled(row, m.rootPath(context.Background()))
	}
}
