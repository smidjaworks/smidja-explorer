package modelmanager

import (
	"context"
	"os"
	"path/filepath"
	"slices"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/models"
)

// What the model manager's screen reads, and the owner's other answers:
// the licences' texts, a role, "Try again".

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
	out := api.ModelsState{Folder: folder, Features: m.Features(), CatalogueVersion: cat.Version, Updates: m.Updates(ctx), Models: []api.Model{}}
	root := m.rootPath(ctx)
	for _, s := range m.shown(ctx, cat, rows) {
		d := modelDTO(s.entry, s.row, s.installed, roles)
		withFiles(&d, s.entry, root)
		out.Models = append(out.Models, d)
	}
	return out, nil
}

// shownModel is an entry the screen shows, with its row when installed.
type shownModel struct {
	entry     models.CatalogueEntry
	row       c.InstalledModel
	installed bool
}

// shown are the catalogue's entries with their rows, then the installed
// models the catalogue no longer lists, as installed. The video pack is not
// among them: it is on Settings, Thumbnails (VideoPack).
func (m *Manager) shown(ctx context.Context, cat models.Catalogue, rows []c.InstalledModel) []shownModel {
	byID := map[string]c.InstalledModel{}
	for _, row := range rows {
		byID[row.ID] = row
	}
	out := make([]shownModel, 0, len(cat.Entries))
	for _, e := range cat.Entries {
		row, ok := byID[e.ID]
		if e.ForVideos() {
			continue
		}
		out = append(out, shownModel{entry: e, row: row, installed: ok})
		delete(byID, e.ID)
	}
	for _, row := range rows {
		if _, left := byID[row.ID]; left {
			if _, e, err := m.installed(ctx, row.ID); err == nil && !e.ForVideos() {
				out = append(out, shownModel{entry: e, row: row, installed: true})
			}
		}
	}
	return out
}

// modelDTO is an entry as the screen shows it, with its row when there is
// one.
func modelDTO(e models.CatalogueEntry, row c.InstalledModel, installed bool, roles []c.RoleSlot) api.Model {
	d := api.Model{
		ID: e.ID, Kind: e.Kind, Name: e.Name, ShortName: e.Short(), Roles: []string{}, Default: e.Default, Supported: e.Supported(), Served: e.Served(),
		SizeBytes: e.Size(), VRAMMB: e.VRAMMB, Licences: []api.Licence{}, LicenceKey: e.LicenceKey(),
		Active: []string{}, Pending: []string{}, Verified: e.Verified, Unverified: e.Unverified, Total: e.Size(),
		About: e.About, Homepage: e.Homepage, Manual: e.Manual,
	}
	for _, r := range e.Roles {
		d.Roles = append(d.Roles, string(r))
	}
	for _, l := range e.Licences {
		d.Licences = append(d.Licences, api.Licence{
			Part: l.Part, SPDX: l.SPDX, Summary: l.Summary, CardURL: l.CardURL, Source: l.Source, LicenceURL: l.LicenceURL,
			Note: licenceNote(l.SPDX), From: partFrom(e.Files, l.Text),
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

// partFrom is the address of the download a part comes in (board 217,
// 5): the file that is its licence's text, or the archive its text is
// taken from; "" for a text the app holds itself.
func partFrom(files []models.File, text string) string {
	for _, f := range files {
		if f.Name == text || slices.ContainsFunc(f.Extract, func(x models.Extract) bool { return x.To == text }) {
			return f.URL
		}
	}
	return ""
}

// permissive are the licences the catalogue offers in one click: they let
// the owner use a model for anything, with no terms passed on to what it
// makes (ADR 0047 §11). NVIDIA's are the runtime's, shown and accepted.
var permissive = []string{
	"Apache-2.0", "Apache-2.0 WITH LLVM-exception", "MIT", "BSD-2-Clause", "BSD-3-Clause", "ISC", "Unlicense", "CC0-1.0",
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
		out := api.LicenceText{Text: models.EmbeddedText(l), URL: l.CardURL}
		if out.Text == "" {
			if data, err := os.ReadFile(filepath.Join(models.EntryDir(m.rootPath(ctx), e), filepath.FromSlash(l.Text))); err == nil {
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
		dir := models.EntryDir(root, e)
		for _, l := range e.Licences {
			path := filepath.Join(dir, filepath.FromSlash(l.Text))
			out = append(out, api.DownloadedLicence{
				ID: e.ID, Name: e.Name, Part: l.Part, SPDX: l.SPDX, Path: path, Missing: !models.FileExists(path),
				Version: versionOf(e, l), Summary: l.Summary, Source: l.Source, CardURL: l.CardURL,
				AcceptedMs: acceptedMs(row),
			})
		}
	}
	return out, nil
}

// Select puts a ready model in a role. A role that has an active embedder
// or face recogniser takes the new one as pending, switched once its
// vectors are made (ADR 0014, 0065 §2); any other takes it at once.
func (m *Manager) Select(ctx context.Context, role c.ModelRole, id string) error {
	row, e, err := m.installed(ctx, id)
	switch {
	case err != nil:
		return errUnknown(id)
	case !slices.Contains(e.Roles, role) || c.IsRuntime(role):
		return errRole(id, string(role))
	case row.State != c.ModelReady:
		return errState(id, string(row.State))
	}
	active, err := m.activeIn(ctx, role)
	if err != nil {
		return err
	}
	if makesVectors(e) && active != "" && active != id {
		err = m.store.SetPending(ctx, role, id)
	} else {
		err = m.store.SetActive(ctx, role, id)
	}
	if err == nil {
		m.changed(id)
		m.rolesChanged()
	}
	return err
}

// makesVectors says the entry's model is one whose vectors the others'
// cannot stand in for: an embedder or a face recogniser.
func makesVectors(e models.CatalogueEntry) bool {
	p := e.Producer()
	return p == c.ProducerEmbedder || p == c.ProducerFaceRecogniser
}

func (m *Manager) activeIn(ctx context.Context, role c.ModelRole) (string, error) {
	slots, err := m.store.Roles(ctx)
	return c.ActiveIn(slots, role), err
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
