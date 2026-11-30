package models

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"reflib/internal/api"
	"reflib/internal/classify"
	c "reflib/internal/contracts"
)

// What the model manager's screen reads, and the owner's other answers:
// the licences' texts, a role, "Try again", the catalogue's updates.

// State is the manager's screen: the folder, the features, and every
// catalogue entry with what is installed of it, then the installed models
// the catalogue no longer lists.
func (m *Manager) State(ctx context.Context) (api.ModelsState, error) {
	folder, err := m.Folder(ctx)
	if err != nil {
		return api.ModelsState{}, err
	}
	rows, err := m.store.Models(ctx)
	if err != nil {
		return api.ModelsState{}, err
	}
	roles, err := m.store.Roles(ctx)
	if err != nil {
		return api.ModelsState{}, err
	}
	cat := m.Catalogue()
	out := api.ModelsState{Folder: folder, Features: m.Features(), CatalogueVersion: cat.Version, Models: []api.ModelDTO{}}
	byID := map[string]c.InstalledModel{}
	for _, row := range rows {
		byID[row.ID] = row
	}
	for _, e := range cat.Entries {
		row, ok := byID[e.ID]
		out.Models = append(out.Models, modelDTO(e, row, ok, roles))
		delete(byID, e.ID)
	}
	for _, row := range rows {
		if _, left := byID[row.ID]; left {
			if _, e, err := m.installed(ctx, row.ID); err == nil {
				out.Models = append(out.Models, modelDTO(e, row, true, roles))
			}
		}
	}
	return out, nil
}

// modelDTO is an entry as the screen shows it, with its row when there is
// one.
func modelDTO(e CatalogueEntry, row c.InstalledModel, installed bool, roles []c.RoleSlot) api.ModelDTO {
	d := api.ModelDTO{
		ID: e.ID, Kind: e.Kind, Name: e.Name, Roles: []string{}, Default: e.Default, Supported: e.Supported(),
		SizeBytes: e.Size(), VRAMMB: e.VRAMMB, Licences: []api.LicenceDTO{}, LicenceKey: e.LicenceKey(),
		Active: []string{}, Pending: []string{}, Verified: e.Verified, Unverified: e.Unverified, Total: e.Size(),
	}
	for _, r := range e.Roles {
		d.Roles = append(d.Roles, string(r))
	}
	for _, l := range e.Licences {
		d.Licences = append(d.Licences, api.LicenceDTO{
			Part: l.Part, SPDX: l.SPDX, Summary: l.Summary, CardURL: l.CardURL, Source: l.Source, Note: licenceNote(l.SPDX),
		})
	}
	if installed {
		d.State, d.Detail, d.Done, d.Total = string(row.State), row.StateDetail, row.BytesDone, row.BytesTotal
		d.Accepted = !row.LicenceAccepted.IsZero() && row.LicenceSHA256 == d.LicenceKey
	}
	for _, slot := range roles {
		if slot.Active == e.ID {
			d.Active = append(d.Active, string(slot.Role))
		}
		if slot.Pending == e.ID {
			d.Pending = append(d.Pending, string(slot.Role))
		}
	}
	return d
}

// permissive are the licences the catalogue offers in one click: they let
// the owner use a model for anything, with no terms passed on to what it
// makes (ADR 0047 §11). NVIDIA's are the runtime's, shown and accepted.
var permissive = []string{
	"Apache-2.0", "MIT", "BSD-2-Clause", "BSD-3-Clause", "ISC", "Unlicense", "CC0-1.0",
	"LicenseRef-NVIDIA-CUDA-EULA", "LicenseRef-NVIDIA-cuDNN-SLA",
}

// licenceNote is the warning a licence gets: "non_commercial" for a
// CC-BY-NC one, "unclear" for any other the catalogue would not list.
func licenceNote(spdx string) string {
	switch {
	case slices.Contains(permissive, spdx):
		return ""
	case len(spdx) >= 8 && spdx[:8] == "CC-BY-NC":
		return "non_commercial"
	}
	return "unclear"
}

// LicenceText is a licence part's text: the app's own copy, the one kept
// with the files, or, before NVIDIA's comes with its archive, where to
// read it.
func (m *Manager) LicenceText(ctx context.Context, id, part string) (api.LicenceText, error) {
	e, ok := m.Catalogue().Entry(id)
	if _, installed, err := m.installed(ctx, id); err == nil {
		e, ok = installed, true
	}
	if !ok {
		return api.LicenceText{}, errUnknown(id)
	}
	for _, l := range e.Licences {
		if l.Part != part {
			continue
		}
		out := api.LicenceText{Text: embeddedText(l), URL: l.CardURL}
		if out.Text == "" {
			if data, err := os.ReadFile(filepath.Join(entryDir(m.rootPath(ctx), e), filepath.FromSlash(l.Text))); err == nil {
				out.Text = string(data)
			}
		}
		return out, nil
	}
	return api.LicenceText{}, errUnknown(id + "/" + part)
}

// DownloadedLicences are About › Licences' rows for what is installed,
// read from the folders, so they show offline; a folder that is not there
// marks its rows.
func (m *Manager) DownloadedLicences(ctx context.Context) ([]api.DownloadedLicence, error) {
	rows, err := m.store.Models(ctx)
	if err != nil {
		return nil, err
	}
	out := []api.DownloadedLicence{}
	root := m.rootPath(ctx)
	for _, row := range rows {
		_, e, err := m.installed(ctx, row.ID)
		if err != nil {
			continue
		}
		dir := entryDir(root, e)
		for _, l := range e.Licences {
			path := filepath.Join(dir, filepath.FromSlash(l.Text))
			out = append(out, api.DownloadedLicence{
				ID: e.ID, Name: e.Name, Part: l.Part, SPDX: l.SPDX, Path: path, Missing: !fileExists(path),
			})
		}
	}
	return out, nil
}

// Select puts a ready model in a role. A role that has an active embedder
// takes the new one as pending, switched once its re-embed is done (ADR
// 0014); any other takes it at once.
func (m *Manager) Select(ctx context.Context, role c.ModelRole, id string) error {
	row, e, err := m.installed(ctx, id)
	switch {
	case err != nil:
		return errUnknown(id)
	case !slices.Contains(e.Roles, role) || role == c.RoleRuntime:
		return errRole(id, string(role))
	case row.State != c.ModelReady:
		return errState(id, string(row.State))
	}
	active, err := m.activeIn(ctx, role)
	if err != nil {
		return err
	}
	if e.Producer() == c.ProducerEmbedder && active != "" && active != id {
		err = m.store.SetPending(ctx, role, id)
	} else {
		err = m.store.SetActive(ctx, role, id)
	}
	if err == nil {
		m.changed(id)
	}
	return err
}

func (m *Manager) activeIn(ctx context.Context, role c.ModelRole) (string, error) {
	slots, err := m.store.Roles(ctx)
	if err != nil {
		return "", err
	}
	for _, s := range slots {
		if s.Role == role {
			return s.Active, nil
		}
	}
	return "", nil
}

// Retry is "Try again" and "Download again": a disabled model may load
// again with its count of crashes back at none; a failed download goes on
// (its parts were abandoned); a failed check runs again after the files
// are checked once more.
func (m *Manager) Retry(ctx context.Context, id string) error {
	row, err := m.store.Model(ctx, id)
	if err != nil {
		return errUnknown(id)
	}
	switch row.State {
	case c.ModelDisabled:
		if rt := m.runtime(); rt != nil {
			rt.RetryModel(id)
		}
		m.setState(ctx, id, c.ModelReady, "")
		return nil
	case c.ModelFailed, c.ModelFailedCheck:
		if err := m.store.SetModelState(ctx, id, c.ModelPaused, ""); err != nil {
			return err
		}
		return m.Resume(ctx, id)
	}
	return errState(id, string(row.State))
}

// CheckForUpdates fetches a newer catalogue, when updates come from
// somewhere; until the owner decides where, they come from nowhere.
func (m *Manager) CheckForUpdates(ctx context.Context) error {
	if m.Updates == nil {
		return errNoUpdates()
	}
	data, err := m.Updates.Fetch(ctx)
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.cat = newer(m.cat, data)
	m.mu.Unlock()
	m.changed("")
	return nil
}

// Scale is an installed embedder's calibration, for the classifier.
func (m *Manager) Scale(ctx context.Context, id string) (classify.Scale, error) {
	_, e, err := m.installed(ctx, id)
	if err != nil {
		return classify.Scale{}, err
	}
	return e.Scale(), nil
}

// Runner is what the registry needs of an installed, ready model: its
// info and load_model, with its files where the folder is now.
func (m *Manager) Runner(ctx context.Context, id string) (Entry, error) {
	row, e, err := m.installed(ctx, id)
	if err != nil {
		return Entry{}, err
	}
	if row.State != c.ModelReady {
		return Entry{}, errors.New(id + " is " + string(row.State))
	}
	return e.Runner(modelDir(m.rootPath(ctx), id), row.Labels), nil
}
