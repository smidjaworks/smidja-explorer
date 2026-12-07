package modelmanager

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
)

// The models folder (ADR 0047 §4): models in the program folder by
// default, beside reflib.exe, or where the owner chose. It holds
// models\<model ID>\ and runtime\<pack version>\.

// The states of the folder, as api.ModelsFolder.State.
const (
	FolderMissing  = "missing"   // a drive unplugged, a folder renamed
	FolderReadOnly = "read_only" // it cannot be written
	FolderChoose   = "choose"    // the program folder cannot be written: there is no default
)

// Folder is the models folder now, with its state and free space.
func (m *Manager) Folder(ctx context.Context) (api.ModelsFolder, error) {
	chosen, err := m.chosenFolder(ctx)
	if err != nil {
		return api.ModelsFolder{}, err
	}
	f := api.ModelsFolder{Path: chosen, FreeBytes: -1}
	if chosen == "" {
		f.Path, f.Default = filepath.Join(m.ProgramDir, "models"), true
	}
	f.State = folderState(f.Path, f.Default)
	if f.State == FolderChoose {
		f.Path = ""
	}
	if f.State == "" {
		if free, err := m.plat.FreeSpace(existing(f.Path)); err == nil {
			f.FreeBytes = free
		}
	}
	return f, nil
}

// root is the folder to write to, or why there is none.
func (m *Manager) root(ctx context.Context) (string, error) {
	f, err := m.Folder(ctx)
	if err != nil {
		return "", err
	}
	if f.State != "" {
		return "", errFolder(f.State, f.Path)
	}
	return f.Path, nil
}

// FolderPath is the models folder as set, whatever its state: the file
// log leaves what happens inside it out (ADR 0050 §6).
func (m *Manager) FolderPath(ctx context.Context) string { return m.rootPath(ctx) }

// rootPath is the folder as set, whatever its state: where the installed
// files are looked for.
func (m *Manager) rootPath(ctx context.Context) string {
	return models.FolderFrom(ctx, m.store, m.ProgramDir)
}

func (m *Manager) chosenFolder(ctx context.Context) (string, error) {
	return models.ChosenIn(ctx, m.store)
}

func (m *Manager) setFolder(ctx context.Context, path string) error {
	text, err := json.Marshal(path)
	if err != nil {
		return err
	}
	return m.store.PutSetting(ctx, models.SettingFolder, string(text))
}

// folderState is "" for a folder that can be used. The default needs no
// folder yet, only a program folder that can be written.
func folderState(path string, isDefault bool) string {
	info, err := os.Stat(path)
	switch {
	case err == nil && !info.IsDir():
		return stateFor(isDefault, FolderMissing)
	case errors.Is(err, os.ErrNotExist) && isDefault:
		if !canWrite(filepath.Dir(path)) {
			return FolderChoose
		}
		return ""
	case err != nil:
		return stateFor(isDefault, FolderMissing)
	case !canWrite(path):
		return stateFor(isDefault, FolderReadOnly)
	}
	return ""
}

// stateFor is the default's state for any problem: the owner picks a
// folder.
func stateFor(isDefault bool, state string) string {
	if isDefault {
		return FolderChoose
	}
	return state
}

// canWrite makes a file in dir and abandons it: a drive that is read only,
// or refuses the file, cannot hold models.
func canWrite(dir string) bool {
	p, err := fetch.NewPart(filepath.Join(dir, models.ProbeName))
	if err != nil {
		return false
	}
	p.Abandon()
	return true
}

// existing is path, or the nearest folder above it that exists: where
// free space is asked for a folder not made yet.
func existing(path string) string {
	for {
		if _, err := os.Stat(path); err == nil {
			return path
		}
		up := filepath.Dir(path)
		if up == path {
			return path
		}
		path = up
	}
}

// LlamaProgram is llama-server's program as installed and ready, and the
// folders it loads its libraries from: the GPU pack's, for cuBLAS. exe is
// "" while either is not ready, or a file of llama-server's download is
// not the one its entry names (it is then failed: Download again).
func (m *Manager) LlamaProgram(ctx context.Context) (exe string, libs []string) {
	gpu, ok := m.RuntimeParams(ctx)
	if !ok {
		return "", nil
	}
	row, e, ok := m.readyRuntime(ctx, c.RoleServerRuntime)
	if !ok {
		return "", nil
	}
	dir := models.EntryDir(m.rootPath(ctx), e)
	m.packMu.Lock()
	bad, err := verifyPackFiles(e, dir)
	m.packMu.Unlock()
	if err != nil {
		m.setState(ctx, row.ID, c.ModelFailed, models.DetailPackFile+bad)
		return "", nil
	}
	return filepath.Join(dir, models.LlamaFile), []string{gpu.Dir}
}
