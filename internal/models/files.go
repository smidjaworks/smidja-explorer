package models

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/api"
	c "reflib/internal/contracts"
)

// The files a model or the pack has in the models folder, and how they
// leave: only through the recycle bin, only while deleting is switched on
// (ADR 0033), and only files that are ours: each one's size and SHA-256
// checked against the manifest as installed, since these files have no
// library row to check them by (ADR 0047 §4).

// settingAllowDelete is the app's delete switch (internal/app's
// keyAllowDelete), read here as JSON.
const settingAllowDelete = "allowDelete"

// ownFile is a file the app put in an entry's folder: a download, a file
// taken out of an archive, a licence text or a check image, with the
// SHA-256 it must have; or a file the app wrote itself (the manifest, the
// pack's record), which has none to check by.
type ownFile struct {
	path   string
	sha256 string // "" for a file the app wrote
}

// ownFiles lists an entry's files in dir.
func ownFiles(e CatalogueEntry, dir string) []ownFile {
	var out []ownFile
	at := func(name string) string { return filepath.Join(dir, filepath.FromSlash(name)) }
	for _, f := range e.Files {
		if len(f.Extract) == 0 {
			out = append(out, ownFile{path: at(f.Name), sha256: f.SHA256})
		}
		for _, x := range f.Extract {
			out = append(out, ownFile{path: at(x.To), sha256: x.SHA256})
		}
	}
	for _, l := range e.Licences {
		if l.Embedded != "" {
			out = append(out, ownFile{path: at(l.Text), sha256: l.SHA256})
		}
	}
	out = append(out, ownFile{path: at(manifestName)})
	if e.Kind == KindRuntime {
		return append(out, ownFile{path: at(packRecord)})
	}
	if sums, err := knownImageSums(); err == nil {
		for name, sum := range sums {
			out = append(out, ownFile{path: at("check/" + name), sha256: sum[1]})
		}
	}
	if name, _, sum, err := knownFaceSum(); err == nil && e.Faces != nil {
		out = append(out, ownFile{path: at("check/" + name), sha256: sum})
	}
	return out
}

// present keeps the files that are there.
func present(files []ownFile) []ownFile {
	return slices.DeleteFunc(slices.Clone(files), func(f ownFile) bool { return !fileExists(f.path) })
}

// ours says whether a file is still the one the app put there.
func (f ownFile) ours() bool {
	if f.sha256 == "" {
		return true
	}
	sum, _, err := hashFile(f.path)
	return err == nil && sum == f.sha256
}

// deleteAllowed says whether the owner switched deleting on.
func (m *Manager) deleteAllowed(ctx context.Context) bool {
	text, ok, err := m.store.Setting(ctx, settingAllowDelete)
	if err != nil || !ok {
		return false
	}
	var on bool
	return json.Unmarshal([]byte(text), &on) == nil && on
}

// sendToBin sends the files that are ours to the recycle bin, in one call,
// and takes out the folders it emptied below dir. It returns how many went
// and the paths left: the rest of dir's files, and dir itself while it
// holds any.
func (m *Manager) sendToBin(files []ownFile, dir string) (int, []string) {
	var paths []string
	for _, f := range present(files) {
		if f.ours() {
			paths = append(paths, f.path)
		}
	}
	trashed := 0
	if len(paths) > 0 {
		if err := m.files.Trash(m.acting(), paths); err != nil {
			log.Printf("models: to the recycle bin: %v", err)
		} else {
			trashed = len(paths)
		}
	}
	m.removeEmptyBelow(dir)
	if fileExists(dir) {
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
	if err := m.letGo(ctx, e); err != nil {
		return api.ModelRemoval{}, err
	}
	dir := entryDir(m.rootPath(ctx), e)
	out := api.ModelRemoval{Left: []string{}}
	if m.deleteAllowed(ctx) {
		out.Trashed, out.Left = m.sendToBin(ownFiles(e, dir), dir)
	} else if fileExists(dir) {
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
// app's model servers stopped for llama-server and a model it runs.
func (m *Manager) letGo(ctx context.Context, e CatalogueEntry) error {
	if e.RunsIn == RunsInLlama || slices.Contains(e.Roles, c.RoleServerRuntime) {
		if m.StopServers == nil {
			return nil
		}
		return m.StopServers(ctx)
	}
	rt := m.runtime()
	if rt == nil {
		return nil
	}
	if e.Kind == KindRuntime {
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
