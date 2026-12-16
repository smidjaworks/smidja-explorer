package modelmanager

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/setting"
	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
)

// The files a model or the pack has in the models folder, and how they
// leave: only through the recycle bin, only while deleting is switched on
// (ADR 0033), and only files that are ours: each one's size and SHA-256
// checked against the manifest as installed, since these files have no
// library row to check them by (ADR 0047 §4).

// settingAllowDelete is the app's delete switch (internal/app's
// keyAllowDelete), read here as JSON.
const settingAllowDelete = "allowDelete"

// present keeps the files that are there.
func present(files []models.OwnFile) []models.OwnFile {
	return slices.DeleteFunc(slices.Clone(files), func(f models.OwnFile) bool { return !models.FileExists(f.Path) })
}

// ours says whether a file is still the one the app put there.
func ours(f models.OwnFile) bool {
	if f.SHA256 == "" {
		return true
	}
	sum, _, err := fetch.HashFile(f.Path)
	return err == nil && sum == f.SHA256
}

// deleteAllowed says whether the owner switched deleting on.
func (m *Manager) deleteAllowed(ctx context.Context) bool {
	on, err := setting.Read[bool](ctx, m.store, settingAllowDelete)
	return err == nil && on
}

// sendToBin sends the files that are ours to the recycle bin, in one call,
// and takes out the folders it emptied below dir. It returns how many went
// and the paths left: the rest of dir's files, and dir itself while it
// holds any.
func (m *Manager) sendToBin(files []models.OwnFile, dir string) (int, []string) {
	var paths []string
	for _, f := range present(files) {
		if ours(f) {
			paths = append(paths, f.Path)
		}
	}
	trashed := 0
	if len(paths) > 0 {
		if err := m.files.Trash(m.acting(), paths); err != nil {
			logger.Error("moving model files to the recycle bin", "err", err)
		} else {
			trashed = len(paths)
		}
	}
	m.removeEmptyBelow(dir)
	if models.FileExists(dir) {
		return trashed, []string{dir}
	}
	return trashed, []string{}
}

// removeEmptyBelow takes out the empty folders of dir, deepest first, and
// dir when it is left empty.
func (m *Manager) removeEmptyBelow(dir string) {
	var dirs []string
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			dirs = append(dirs, path)
		}
		return nil
	})
	slices.SortFunc(dirs, func(a, b string) int { return len(b) - len(a) })
	for _, d := range dirs {
		_ = m.files.RemoveEmptyDir(m.acting(), d)
	}
}

// Remove takes a model or the pack out of the app: the worker lets go of
// it first, its files go to the recycle bin while deleting is on, else
// they stay and are listed; its row goes, with its evidence (ADR 0047 §4).
func (m *Manager) Remove(ctx context.Context, id string) (api.ModelRemoval, error) {
	_, e, err := m.installed(ctx, id)
	if err != nil {
		return api.ModelRemoval{}, errUnknown(id)
	}
	if m.isMoving() {
		return api.ModelRemoval{}, errBusy(id)
	}
	m.halt(id)
	if e.ForVideos() {
		defer m.videosMoved() // also when the rest fails: another ffmpeg may be there
	}
	if err := m.letGo(ctx, e); err != nil {
		return api.ModelRemoval{}, err
	}
	dir := models.EntryDir(m.rootPath(ctx), e)
	out := api.ModelRemoval{Left: []string{}}
	if m.deleteAllowed(ctx) {
		out.Trashed, out.Left = m.sendToBin(models.OwnFiles(e, dir), dir)
	} else if models.FileExists(dir) {
		out.Left = []string{dir}
	}
	if err := m.store.DeleteModel(ctx, id); err != nil {
		return out, err
	}
	m.changed(id)
	m.rolesChanged()
	return out, nil
}

// letGo makes the worker let go of an entry's files: the model unloaded,
// or, for the pack, the worker started again without the runtime; the
// app's model servers stopped for llama-server and a model it runs; the
// videos no longer read for the video pack.
func (m *Manager) letGo(ctx context.Context, e models.CatalogueEntry) error {
	if e.ForVideos() {
		return m.letVideosGo(ctx)
	}
	if e.RunsIn == models.RunsInLlama || slices.Contains(e.Roles, c.RoleServerRuntime) {
		if m.StopServers == nil {
			return nil
		}
		return m.StopServers(ctx)
	}
	rt := m.runtime()
	if rt == nil {
		return nil
	}
	if e.Kind == models.KindRuntime {
		return rt.RestartWithoutRuntime(ctx)
	}
	return rt.UnloadModel(ctx, e.ID)
}

// relTo is path relative to root, with forward slashes.
func relTo(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return strings.ReplaceAll(rel, `\`, "/")
}

// acting is the context of a change to the models folder: the app's own,
// not recorded with the owner's files (ADR 0050 §6), but named all the same.
func (m *Manager) acting() context.Context {
	return m.appRun.Acting(context.Background(), c.ByModels, "")
}
