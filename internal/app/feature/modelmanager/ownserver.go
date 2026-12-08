package modelmanager

import (
	"context"
	"log"

	c "reflib/internal/contracts"
	"reflib/internal/models"
)

// A model llama-server runs, used through the owner's own model server
// (board 175): that server has its own copy of the model, so nothing of
// it is downloaded here; the model is checked there and is ready. When
// the owner's server is no longer set, such a model without its files is
// paused with DetailNeedsFiles, and resuming downloads them; when it is
// set again, the model is checked there and is ready again.

// servedElsewhere says whether the owner's own server runs the entry's
// model: it needs neither its files nor the card here.
func (m *Manager) servedElsewhere(e models.CatalogueEntry) bool {
	return e.Served() && m.ownServer()
}

// installServed writes the entry's manifest and licences, fetches
// nothing, and checks the model on the owner's server.
func (m *Manager) installServed(ctx context.Context, id string, e models.CatalogueEntry, dir string) error {
	if err := writeEntry(e, dir); err != nil {
		m.stopWith(ctx, id, e, dir, err)
		return err
	}
	return m.finish(ctx, id, e, dir)
}

// ServerChanged follows the owner's own server being set or unset: a
// model it ran without its files waits for them while it is unset, and
// is checked on it again once it is set.
func (m *Manager) ServerChanged(ctx context.Context) {
	rows, err := m.store.Models(ctx)
	if err != nil {
		log.Printf("models: the models after the model server changed: %v", err)
		return
	}
	root := m.rootPath(ctx)
	for _, row := range rows {
		m.followServer(ctx, row, root)
	}
}

// followServer pauses or queues one model after the owner's server
// changed; a model with its files, or not one a server runs, is left.
func (m *Manager) followServer(ctx context.Context, row c.InstalledModel, root string) {
	_, e, err := m.installed(ctx, row.ID)
	if err != nil || !e.Served() || m.running(row.ID) {
		return
	}
	switch {
	case m.ownServer() && row.State == c.ModelPaused && row.StateDetail == models.DetailNeedsFiles:
		m.enqueue(ctx, row.ID)
	case !m.ownServer() && usable(row.State) && remaining(e, models.EntryDir(root, e)) > 0:
		m.setState(ctx, row.ID, c.ModelPaused, models.DetailNeedsFiles)
	}
}

// usable says whether a model's state is one the registry runs it in, or
// one on the way there.
func usable(s c.ModelState) bool {
	return s == c.ModelReady || s == c.ModelChecking || s == c.ModelFailedCheck || s == c.ModelDisabled
}
