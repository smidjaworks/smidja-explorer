package modelmanager

import (
	"context"
	"regexp"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/models"
)

// What the model screens read and do beside the manager's answers: a
// licence row's version and acceptance, the switch of an embedder given
// up, and the folder shown in Explorer (boards 9, 17 and 45).

var _ api.ModelScreenAPI = (*Service)(nil)

// CancelSwitch drops a role's pending model; the active one stays.
func (s *Service) CancelSwitch(role string) error {
	return s.m.CancelSwitch(s.ctx(), c.ModelRole(role))
}

// RevealFolder shows the models folder in Explorer.
func (s *Service) RevealFolder() error { return s.m.RevealFolder(s.ctx()) }

// ShowModelFiles opens the folder an entry's files go in by hand.
func (s *Service) ShowModelFiles(id string) error { return s.m.ShowFiles(s.ctx(), id) }

// CancelSwitch drops a role's pending model, so the active one serves on
// and the pending one's describe jobs go.
func (m *Manager) CancelSwitch(ctx context.Context, role c.ModelRole) error {
	if err := m.store.SetPending(ctx, role, ""); err != nil {
		return err
	}
	m.changed("")
	m.rolesChanged()
	return nil
}

// RevealFolder shows the models folder in Explorer, or why it cannot.
func (m *Manager) RevealFolder(ctx context.Context) error {
	f, err := m.Folder(ctx)
	if err != nil {
		return err
	}
	if f.State != "" {
		return errFolder(f.State, f.Path)
	}
	return m.files.Reveal(m.appRun.Acting(ctx, c.ByOpen, ""), f.Path)
}

// commit is a revision a licence's source names: "at" and forty hex digits.
var commit = regexp.MustCompile(`\bat ([0-9a-f]{40})\b`)

// versionOf is what About lists as a downloaded part's version: the
// pack's version, or the last commit the source names, short.
func versionOf(e models.CatalogueEntry, l models.LicencePart) string {
	if e.Kind == models.KindRuntime {
		return e.Version
	}
	found := commit.FindAllStringSubmatch(l.Source, -1)
	if len(found) == 0 {
		return ""
	}
	return found[len(found)-1][1][:7]
}

// acceptedMs is when a model's licence was accepted, in Unix milliseconds.
func acceptedMs(row c.InstalledModel) int64 {
	if row.LicenceAccepted.IsZero() {
		return 0
	}
	return row.LicenceAccepted.UnixMilli()
}

// RolesMoved tells the UI the roles changed outside the manager: a switch
// ended when its pending model had described the library (ADR 0014).
func (m *Manager) RolesMoved() { m.changed("") }
